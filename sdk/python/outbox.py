"""Optional single-consumer spool. Store one private SQLite file per application environment."""
import os
import sqlite3
import time
from contextlib import closing
from notify import send

class Outbox:
    def __init__(self, path, scope):
        self.path, self.scope = path, scope
        if not scope:
            raise ValueError('supply an application and environment scope')
        fd=os.open(path,os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
        os.close(fd)
        with closing(sqlite3.connect(path)) as db, db:
            db.execute('create table if not exists pending(scope,key,event,uid,resource,expires,primary key(scope,key))')

    def enqueue(self,key,event,uid,resource,ttl=3600):
        if not key or not 0 < ttl <= 604800:
            raise ValueError('key or ttl')
        with closing(sqlite3.connect(self.path)) as db, db:
            db.execute('insert or ignore into pending values(?,?,?,?,?,?)',
                       (self.scope,key,event,uid,resource,int(time.time())+ttl))

    def flush(self,limit=50):
        sent=0
        with closing(sqlite3.connect(self.path)) as db, db:
            rows=db.execute('select key,event,uid,resource,expires from pending where scope=? order by rowid limit ?',
                            (self.scope,max(0,min(limit,100)))).fetchall()
            for key,event,uid,resource,expires in rows:
                ttl=expires-int(time.time())
                if ttl>0:
                    if not send(event,uid,resource,key,ttl):
                        break
                    sent+=1
                db.execute('delete from pending where scope=? and key=?',(self.scope,key))
        return sent
