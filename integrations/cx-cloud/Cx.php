<?php
// Run in a queued Laravel listener after commit. Transition UUID comes from the host ledger.
final class Cx {
 public function __construct(private Notify $notify){}
 public function balance(string $user,string $transition,bool $wasLow,bool $low):bool{
  if($wasLow===$low)return true;
  return $this->signal($user,$low?'billing.balance.low':'billing.balance.restored',$transition);
 }
 public function signal(string $user,string $event,string $opaque):bool{
  if(!in_array($event,['billing.balance.low','billing.balance.restored','billing.balance.exhausted','voicemail.received','fax.received','fax.sent','fax.failed','fax.partial','call.missed','gateway.unavailable','gateway.recovered'],true))return false;
  return $this->notify->send($event,$user,$opaque,hash('sha256',json_encode([$event,$user,$opaque])));
 }
}
