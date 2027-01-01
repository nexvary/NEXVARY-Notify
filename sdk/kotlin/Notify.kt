package com.nexvary.notify
import java.net.HttpURLConnection
import java.net.URI
// Invoke from an IO dispatcher. Supply a short-lived device credential.
class Notify(private val base:String,private val deviceToken:String){
 fun subscribe(type:String):Boolean = runCatching {
  require(type.matches(Regex("[A-Za-z0-9._-]{1,128}")))
  require(base.startsWith("https://"))
  val c=URI("$base/api/v1/subscriptions").toURL().openConnection() as HttpURLConnection
  try{
   c.instanceFollowRedirects=false
   c.connectTimeout=2000
   c.readTimeout=2000
   c.requestMethod="POST"
   c.doOutput=true
   c.setRequestProperty("Authorization","Bearer $deviceToken")
   c.setRequestProperty("Content-Type","application/json")
   c.outputStream.use{it.write("""{"type":"$type"}""".toByteArray())}
   c.responseCode==200
  }finally{c.disconnect()}
 }.getOrDefault(false)
}
