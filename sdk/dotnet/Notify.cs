using System;
using System.Net.Http;
using System.Net.Http.Json;
using System.Threading.Tasks;
public static class Notify {
 static readonly HttpClient client=new(new HttpClientHandler{AllowAutoRedirect=false}){Timeout=TimeSpan.FromSeconds(2)};
 public static async Task<bool> Send(string type,string user,string resource,string key){
 try{
 if(Environment.GetEnvironmentVariable("NEXVARY_NOTIFY_ENABLED")!="true")return false;
 var uri=new Uri(Environment.GetEnvironmentVariable("NEXVARY_NOTIFY_URL")+"/api/v1/events");
 if(uri.Scheme!="https" && uri.Host!="127.0.0.1")return false;
 using var req=new HttpRequestMessage(HttpMethod.Post,uri);
 req.Headers.Authorization=new("Bearer",Environment.GetEnvironmentVariable("NEXVARY_NOTIFY_TOKEN"));
 req.Content=JsonContent.Create(new{type,recipient=new{user_id=user},resource_id=resource,event_id=key});
 using var r=await client.SendAsync(req);
 return (int)r.StatusCode==202;
 }catch(Exception){return false;}
 }}
