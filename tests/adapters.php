<?php
require 'sdk/php/Notify.php';
require 'integrations/cx-cloud/Cx.php';
require 'integrations/mail-center/Mail.php';
$n=new Notify;
$c=new Cx($n);
foreach([[false,true],[true,true],[true,false],[false,true]] as $i=>[$old,$new])
 if(!$c->balance('alice',"tx$i",$old,$new))exit(1);
foreach(['fax.received','fax.sent','fax.failed','voicemail.received'] as $kind)
 if(!$c->signal('alice',$kind,'resource'))exit(2);
$m=new MailSignal($n);
foreach(['box1','box1','box2'] as $box)if(!$m->dispatch('alice',$box,'msg1'))exit(3);
