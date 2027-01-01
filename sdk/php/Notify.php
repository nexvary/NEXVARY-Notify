<?php
final class Notify {
 public function send(string $event,string $userId,string $resourceId,?string $id=null): bool {
  try {
   $url=getenv('NEXVARY_NOTIFY_URL');
   if(getenv('NEXVARY_NOTIFY_ENABLED')!=='true'||!preg_match('~^(https://|http://127\.0\.0\.1(:[0-9]+)?$)~',$url))return false;
   $data=json_encode(['event_id'=>$id??bin2hex(random_bytes(16)),'type'=>$event,'recipient'=>['user_id'=>$userId],'resource_id'=>$resourceId],JSON_THROW_ON_ERROR);
   $ctx=stream_context_create(['http'=>['method'=>'POST','header'=>['Content-Type: application/json','Authorization: Bearer '.getenv('NEXVARY_NOTIFY_TOKEN')],'timeout'=>2,'follow_location'=>0,'content'=>$data]]);
   for($i=0;$i<2;$i++){
    $result=@file_get_contents($url.'/api/v1/events',false,$ctx);
    if($result!==false)return isset(json_decode($result,true)['ids'][0]);
   }
  } catch(Throwable $e){}
  return false;
 }
}
