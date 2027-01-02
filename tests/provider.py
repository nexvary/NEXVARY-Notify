import os,threading,http.server
class Hook(http.server.BaseHTTPRequestHandler):
 def do_POST(self):
  ok=self.headers.get('Authorization')=='Bearer '+os.environ['LAB_HOOK_TOKEN'] and self.path=='/notify'
  self.send_response(204 if ok else 403)
  self.end_headers()
  print('hook',ok,flush=True)
http.server.HTTPServer(('127.0.0.1',8093),Hook).serve_forever()
