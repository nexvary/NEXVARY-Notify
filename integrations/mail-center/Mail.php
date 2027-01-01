<?php
final class MailSignal {
 public function __construct(private Notify $notify){}
 public function dispatch(string $user,string $accountId,string $opaqueId,string $kind='mail.received'):bool{
  if(!in_array($kind,['mail.received','mail.important','mail.delivery.failed','mail.sync.failed','mail.sync.recovered','mail.attachment.ready','mail.quota.warning','mail.account.disconnected','mail.security.alert'],true))return false;
  return $this->notify->send($kind,$user,$opaqueId,hash('sha256',json_encode([$user,$accountId,$opaqueId,$kind])));
 }
}
