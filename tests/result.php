<?php
require 'sdk/php/Notify.php';
$n=new Notify;
$a=$n->sendWithResult('mail.received','alice','msg','fixed');
$b=$n->sendWithResult('mail.received','alice','msg','fixed');
if($b->status!=="DUPLICATE"||!$a->success||!$a->requestId||$a->notificationId!==$b->notificationId||$b->providerAccepted!==null)exit(1);
putenv('NEXVARY_NOTIFY_TOKEN=expired');
if($n->sendWithResult('mail.received','alice','msg')->status!=='UNAUTHORIZED')exit(2);
echo "PASS structured results, stable identity and unauthorized\n";
