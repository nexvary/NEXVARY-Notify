<?php
require 'sdk/php/Notify.php';
require 'integrations/mail-center/Mail.php';
$m=new MailSignal(new Notify);
foreach(['mail.important','mail.delivery.failed','mail.sync.failed','mail.sync.recovered','mail.attachment.ready','mail.quota.warning','mail.account.disconnected','mail.security.alert'] as $kind)
 if(!$m->dispatch('alice','box1','msg1',$kind))exit(1);
$d=new MailDigest($m);
foreach(['b01','b01','b01','b02'] as $bucket)if(!$d->received('alice','box1',$bucket))exit(2);
$get=fn($u,$id)=>['user'=>'alice','id'=>'msg1'];
if(MailDigest::open(null,'msg1',$get)||MailDigest::open('bob','msg1',$get)||!MailDigest::open('alice','msg1',$get))exit(3);
