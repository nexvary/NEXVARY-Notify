<?php
final class Notify {
    public function __construct(
        private int $connectMs=500, private int $requestMs=2000,
        private int $maxAttempts=1
    ) {}

    public function send(string $event,string $userId,string $resourceId,?string $id=null): bool {
        return $this->sendWithResult($event,$userId,$resourceId,$id)->success;
    }

    public function sendWithResult(string $event,string $userId,string $resourceId,
        ?string $eventId=null,?string $correlationId=null): object {
        $eventId ??= bin2hex(random_bytes(16));
        $result=(object)['success'=>false,'eventId'=>$eventId,'notificationId'=>null,
            'requestId'=>null,'httpStatus'=>0,'status'=>'DISABLED','errorCode'=>'DISABLED',
            'retryable'=>false,'retryAfter'=>null,'providerAccepted'=>null,'message'=>'DISABLED'];
        if(getenv('NEXVARY_NOTIFY_ENABLED')!=='true') return $result;
        $base=rtrim((string)getenv('NEXVARY_NOTIFY_URL'),'/');
        $token=(string)getenv('NEXVARY_NOTIFY_TOKEN');
        $body=json_encode(['event_id'=>$eventId,'type'=>$event,'recipient'=>['user_id'=>$userId],'resource_id'=>$resourceId]);
        $status='INVALID_REQUEST';
        if(!$body || !preg_match('~^(?:https://[a-z0-9.-]+|http://127\.0\.0\.1)(?::\d+)?$~iD',$base)
            || !preg_match('/^[!-~]+$/D',$token) || !preg_match('/^[a-zA-Z0-9_.:-]{1,128}$/D',$correlationId??$eventId))
            return self::finish($result,$status);
        if(!function_exists('curl_init')) return self::finish($result,'CURL_REQUIRED');
        for($i=1;;$i++){
            $result->retryAfter=$result->requestId=null;
            $ch=curl_init($base.'/api/v1/events');
            curl_setopt_array($ch,[
                CURLOPT_POSTFIELDS=>$body,CURLOPT_RETURNTRANSFER=>true,CURLOPT_FOLLOWLOCATION=>false,
                CURLOPT_CONNECTTIMEOUT_MS=>max(1,$this->connectMs),CURLOPT_TIMEOUT_MS=>max(1,$this->requestMs),
                CURLOPT_HTTPHEADER=>['Content-Type: application/json','Authorization: Bearer '.$token,'Correlation-ID: '.($correlationId??$eventId)],
                CURLOPT_HEADERFUNCTION=>static function($ch,$line)use($result){
                    if(preg_match('/^request-id:\s*([\w.-]+)$/i',trim($line),$m)) $result->requestId=$m[1];
                    if(preg_match('/^retry-after:\s*(\d+)$/i',trim($line),$m)) $result->retryAfter=(int)$m[1];
                    return strlen($line);
                }
            ]);
            $raw=curl_exec($ch);
            $code=$result->httpStatus=curl_getinfo($ch,CURLINFO_RESPONSE_CODE);
            $data=json_decode((string)$raw,true);
            $id=$data['ids'][0]??null;
            $status=match(true){
                $raw===false=>curl_errno($ch)===28?'TIMEOUT':'NETWORK_ERROR',
                $code===202 && is_string($id) && $id!==''=>($data['duplicate']??false)?'DUPLICATE':'ACCEPTED',
                $code===401=>'UNAUTHORIZED',$code===403=>'FORBIDDEN',$code===429=>'RATE_LIMITED',
                $code>=500=>'SERVICE_UNAVAILABLE',$code>=400=>'INVALID_REQUEST',default=>'UNKNOWN_RESULT'
            };
            $result->retryable=in_array($status,['TIMEOUT','NETWORK_ERROR','RATE_LIMITED','SERVICE_UNAVAILABLE'],true);
            if(!$result->retryable || $i>=min(5,$this->maxAttempts) || $result->retryAfter>0) break;
            usleep(100000 << ($i-1));
        }
        if(in_array($status,['ACCEPTED','DUPLICATE'],true)){
            $result->success=true;
            $result->notificationId=$id;
        }
        return self::finish($result,$status);
    }

    private static function finish(object $r,string $status): object {
        $r->message=$r->status=$status;
        $r->errorCode=$r->success?null:$status;
        return $r;
    }
}
