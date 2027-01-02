<?php require __DIR__."/../sdk/php/Notify.php"; exit((new Notify)->send("mail.received","alice","r-php","php-demo")?0:1);
