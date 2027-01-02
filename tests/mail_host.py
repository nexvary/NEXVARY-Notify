"""Generate a disposable extension of the host's own mocked inbox test outside its checkout."""
from pathlib import Path
import sys
src=Path(sys.argv[1],'tests/Feature/MailCenterInboxTest.php').read_text()
assert 'Http::preventStrayRequests()' in src
src=src.replace('class MailCenterInboxTest','class NotifyLabTest')
needle="        $sync = route('admin.mail-center.inbox.sync', $mailbox);"
src=src.replace(needle,r"""
        require_once getenv('NOTIFY_ROOT').'/sdk/php/Notify.php';
        require_once getenv('NOTIFY_ROOT').'/integrations/mail-center/Mail.php';
        $created = [];
        MailMessage::created(function ($m) use (&$created) {
            // Collect IDs only. Send after the sync request returns successfully.
            $created[] = [(string)$m->mail_account_id,(string)$m->id];
        });
"""+needle,1)
src=src.replace('        $this->post($sync)->assertRedirect($inbox);',r"""
        $this->assertCount(1,$created);
        [$box,$id]=$created[0];
        $signal=new \MailSignal(new \Notify);
        $this->assertTrue($signal->dispatch('alice',$box,$id));
        $this->post($sync)->assertRedirect($inbox);
        $this->assertCount(1,$created);
        $this->assertTrue($signal->dispatch('alice',$box,$id));
""",1)
src=src.replace('        $this->assertTrue($message->unread);',r"""
        $this->assertTrue($message->unread);
        $this->assertSame('http://127.0.0.1:8082',getenv('NEXVARY_NOTIFY_URL'));
        $c=curl_init(getenv('NEXVARY_NOTIFY_URL').'/api/v1/notifications');
        curl_setopt_array($c,[CURLOPT_HTTPHEADER=>['Authorization: Bearer '.getenv('LAB_DEVICE')],CURLOPT_TIMEOUT=>3,CURLOPT_RETURNTRANSFER=>true]);
        for($i=0;$i<40;$i++){
            $raw=curl_exec($c);
            $rows=json_decode($raw,true);
            if(count($rows))break;
            usleep(100000);
        }
        $this->assertCount(1,$rows);
        $this->assertSame('mail.received',$rows[0]['kind']);
        $this->assertStringNotContainsString('Private subject',$raw);
        $this->assertSame((string)$message->id,$rows[0]['resource']);
        $target=route('admin.mail-center.inbox.message',$rows[0]['resource']);
        $this->actingAs($this->owner('denied'))->get($target)->assertNotFound();
        $this->actingAs($owner)->get($target)->assertOk();
""",1)
src=src.replace("        $this->actingAs($this->owner('three'))->get($inbox)->assertNotFound();","""        $message->delete();
        $this->get($target)->assertNotFound();
        $this->actingAs($this->owner('three'))->get($inbox)->assertNotFound();""",1)
assert "assertCount(1,$rows)" in src
Path(sys.argv[2],'NotifyLabTest.php').write_text(src)
