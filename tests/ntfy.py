import bcrypt,os,pathlib,hashlib,sys
root=pathlib.Path(sys.argv[1]);root.mkdir(mode=0o700,exist_ok=True)
pw=bcrypt.hashpw(os.environ['NTFY_PASSWORD'].encode(),bcrypt.gensalt(10)).decode()
topic='nx-'+hashlib.sha256((sys.argv[2]+':'+sys.argv[3]).encode()).hexdigest()[:40]
(root/'server.yml').write_text(f"""listen-http: "127.0.0.1:8091"
base-url: "http://127.0.0.1:8091"
auth-file: "{root}/auth.db"
auth-default-access: deny-all
auth-users:
 - "notify:{pw}:user"
 - "reader:{pw}:user"
auth-access:
 - "notify:nx-*:wo"
 - "reader:{topic}:ro"
web-root: disable
""")
(root/'topic').write_text(topic)
