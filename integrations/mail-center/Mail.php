<?php
final class MailSignal {
 public function __construct(private Notify $notify){}
 public function dispatch(string $user,string $accountId,string $opaqueId,string $kind='mail.received'):bool{
  if(!in_array($kind,['mail.received','mail.important','mail.delivery.failed','mail.sync.failed','mail.sync.recovered','mail.attachment.ready','mail.quota.warning','mail.account.disconnected','mail.security.alert'],true))return false;
  return $this->notify->send($kind,$user,$opaqueId,hash('sha256',json_encode([$user,$accountId,$opaqueId,$kind])));
 }
}

// Host supplies durable time buckets and an authorized internal mailbox resolver.
final class MailDigest {
 public function __construct(private MailSignal $signal){}
 public function received(string $user,string $accountId,string $bucketId):bool{
  return $this->signal->dispatch($user,$accountId,$bucketId,'mail.received');
 }
 public static function open(?string $authenticatedUser,string $opaqueId,callable $authorizedLookup):mixed{
  if(!$authenticatedUser||!preg_match('/^[a-zA-Z0-9_.:-]{1,128}$/D',$opaqueId))return null;
  $record=$authorizedLookup($authenticatedUser,$opaqueId);
  if(!is_array($record)||($record['user']??null)!==$authenticatedUser||($record['id']??null)!==$opaqueId)return null;
  return $record;
 }
}
