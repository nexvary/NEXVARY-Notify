import os
from playwright.sync_api import sync_playwright
with sync_playwright() as p:
 b=p.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox'])
 page=b.new_page()
 base=os.environ['NEXVARY_NOTIFY_URL']
 page.route(base+'/react',lambda route:route.fulfill(content_type='text/html',body='<div id="root"></div><script src="/react.js"></script>'))
 page.route(base+'/react.js',lambda route:route.fulfill(path=os.environ['REACT_BUNDLE'],content_type='application/javascript'))
 page.goto(base+'/react')
 page.evaluate("token=>{NotifyReact.mount(document.getElementById('root'),token)}",os.environ['USER_TOKEN'])
 page.wait_for_selector('output',timeout=4000)
 assert 'mail.received' in page.locator('#root').inner_text()
 print('PASS React mount with live synthetic device')
 b.close()
