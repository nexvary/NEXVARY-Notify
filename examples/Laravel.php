<?php
// Call after an authorized transition in the host transaction.
function notifyBalance(string $user,string $id,bool $old,bool $new):void {
 dispatch(static function()use($user,$id,$old,$new){
  (new Cx(new Notify))->balance($user,$id,$old,$new);
 })->afterCommit();
}
