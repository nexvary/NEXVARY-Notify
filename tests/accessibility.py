from playwright.sync_api import sync_playwright
import os
with sync_playwright() as p:
 b=p.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox'])
 page=b.new_page(viewport={'width':1440,'height':900})
 def audit(label):
  page.evaluate(open(os.environ['AXE_JS']).read())
  issues=page.evaluate("async()=> (await axe.run()).violations.map(v=>[v.id,v.impact,v.nodes.slice(0,2).map(x=>x.target)])")
  print(label,issues,flush=True)
  assert not any(i[1] in ('serious','critical') for i in issues)
 base=os.environ['NEXVARY_NOTIFY_URL']
 page.goto(base)
 page.fill('#token',os.environ['ADMIN_TOKEN'])
 page.press('#token','Enter')
 page.wait_for_selector('progress',timeout=5000)
 audit('overview')
 sel=page.locator('#view>select')
 assert sel.locator('option').count()==21
 for n in range(1,21):
  sel.select_option(str(n))
  assert page.locator('#view>article:visible table').count()==1
 sel.select_option("3")
 page.locator('#view>article:visible input').fill('alice')
 with page.expect_download() as d:page.locator('#view>article:visible button').click()
 assert 'alice' in d.value.path().read_text()
 audit('users')
 page.reload()
 page.select_option('#role','device')
 page.fill('#token',os.environ['USER_TOKEN'])
 page.press('#token','Enter')
 page.wait_for_selector('output')
 audit('inbox')
 page.goto(base+'/playground.html')
 page.fill('input',os.environ['USER_TOKEN'])
 page.press('input','Enter')
 page.wait_for_function("document.querySelector('pre').textContent.includes('mail.received')")
 print('PASS private GET sandbox, 21 sections, keyboard login and filtered export')
 b.close()
