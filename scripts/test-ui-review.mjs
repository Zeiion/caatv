import { createServer } from 'node:http';
import { readFile, mkdir, writeFile } from 'node:fs/promises';
import { resolve, extname } from 'node:path';
import { createRequire } from 'node:module';
import { homedir } from 'node:os';
import assert from 'node:assert/strict';
const require = createRequire(import.meta.url);
let playwright;
try { playwright=require(process.env.CAATV_PLAYWRIGHT || 'playwright'); }
catch { playwright=require(resolve(homedir(), '.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright')); }
const { chromium } = playwright;
const root = resolve(import.meta.dirname, '..');
const out = resolve(root, process.env.CAATV_UI_REVIEW_OUTPUT || 'exp/ui-review-2026-09-17');
await mkdir(out, {recursive:true});
const base = { paired:true, deviceName:'客厅电脑', deviceLabel:'我的手机', trustedLAN:true, pairCode:'123456', pairURL:'http://localhost/remote', qrCodeURL:'/assets/icon.svg', urls:[], platform:'windows', executor:'Windows', cast:{active:false}, castQueue:{items:[]}, displays:[{id:'screen-1',index:1,name:'主显示器',primary:true,width:1920,height:1080},{id:'screen-2',index:2,name:'客厅电视',width:3840,height:2160}], foregroundWindow:{title:'桌面',processName:'explorer',displayId:'screen-1'}, audioRouting:{devices:[{id:'speaker',name:'电脑扬声器',default:true}],applications:[]}, launchers:[{id:'demo',name:'常用网站',kind:'url',target:'https://example.com'}], tvProfiles:[{id:'tv-demo',name:'客厅影音'}], macros:[{id:'macro-demo',name:'观影准备',description:'切换播放环境',steps:[]}], files:[], pairedDevices:[], events:[], runningApplications:[], browserSources:[], mediaSessions:[] };
let data = structuredClone(base), actions=[];
const server=createServer(async(req,res)=>{
 try {
  const url=new URL(req.url,'http://localhost');
  if(url.pathname.startsWith('/api/')) {
   let body=''; for await (const chunk of req) body+=chunk;
   if(req.method==='POST') actions.push({path:url.pathname,headers:req.headers,body:body?JSON.parse(body):{}});
   res.setHeader('Content-Type','application/json');
   res.end(JSON.stringify(['/api/bootstrap','/api/host'].includes(url.pathname)?data:{}));return;
  }
  let name=({'/':'index.html','/remote':'index.html','/host':'host.html','/desktop':'desktop.html','/cast':'cast.html'})[url.pathname] || url.pathname.slice(1);
  const file=resolve(root,'ui/static',name);
  if(!file.startsWith(resolve(root,'ui/static'))) {res.writeHead(403);res.end();return;}
  res.setHeader('Content-Type',({'.html':'text/html','.js':'application/javascript','.css':'text/css','.svg':'image/svg+xml'})[extname(file)] || 'application/octet-stream');
  res.end(await readFile(file));
 } catch(e) {res.writeHead(404);res.end();}
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin=`http://127.0.0.1:${server.address().port}`;
const browser=await chromium.launch({headless:true,executablePath:process.env.CAATV_CHROME || (process.platform === 'win32' ? resolve(process.env.PROGRAMFILES || 'C:/Program Files','Google/Chrome/Application/chrome.exe') : undefined)});
const context=await browser.newContext({viewport:{width:375,height:812},serviceWorkers:'block'});
const page=await context.newPage();
const errors=[];page.on('pageerror',e=>errors.push(e.message));
const results=[]; const start=Date.now();
async function check(name,fn){await fn();results.push({name,result:'PASS'});console.log('PASS',name);}
async function open(path){await page.goto(origin+path);await page.waitForLoadState('networkidle');}
async function noOverflow(){assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),'horizontal overflow');}
try {
 await check('More: projection modes, 9 named tools and direct shortcuts',async()=>{
  await open('/remote?panel=more');await page.locator('#moreContent .display-settings').waitFor();
  assert.equal(await page.locator('#moreContent [data-action="display_mode_extend"]').count(),1);
  assert.equal(await page.locator('#moreContent a[href^="/host?tool="]').count(),9);
  assert.equal(await page.getByText('高级工具',{exact:true}).count(),0);
  await noOverflow();await page.screenshot({path:resolve(out,'more-375.png'),fullPage:true});
 });
 await check('Background refresh preserves unfinished timer input',async()=>{
  await page.locator('.power-extra summary').click();
  const input=page.locator('[data-power-minutes]');await input.fill('47');
  data={...data,scheduledShutdown:{active:true,action:'shutdown',at:new Date(Date.now()+1800000).toISOString()}};
  await page.waitForTimeout(3800);
  assert.equal(await input.inputValue(),'47');assert.equal(await input.evaluate(e=>e===document.activeElement),true);
  await input.blur();
 });
 await check('Launcher invokes the paired action API',async()=>{
  await page.locator('#moreContent [data-action-type="launcher"]').click();
  await page.waitForTimeout(100);assert.ok(actions.some(a=>a.path==='/api/action' && a.body.targetId==='demo'));
 });
 await check('Fullscreen stays visible in all four remote modes',async()=>{
  await page.locator('#bottomNav [data-tab-target="remote"]').click();
  for(const mode of ['context','dpad','touchpad','keyboard']){
   await page.locator(`[data-mode="${mode}"]`).click();
   assert.equal(await page.locator('#remoteFullscreenControls button').count(),2);
   assert.equal(await page.locator('#remoteFullscreenControls button:disabled').count(),2);
   assert.equal(await page.locator('#tab-remote [data-action="display_mode_extend"]').count(),0);
   await noOverflow();
  }
 });
 await check('Keyboard draft and touchpad survive background refresh',async()=>{
  await page.locator('[data-mode="keyboard"]').click();
  await page.locator('#keyboardText').fill('尚未发送的文字');
  await page.locator('#refreshButton').click();await page.waitForTimeout(150);
  assert.equal(await page.locator('#keyboardText').inputValue(),'尚未发送的文字');
  await page.locator('[data-mode="touchpad"]').click();
  await page.locator('#touchpad').evaluate(e=>e.dataset.testIdentity='retained');
  await page.locator('#refreshButton').click();await page.waitForTimeout(150);
  assert.equal(await page.locator('#touchpad').getAttribute('data-test-identity'),'retained');
 });
 await check('Keyboard mode changes and failed sends retain exact draft',async()=>{
  await page.locator('[data-mode="keyboard"]').click();
  const draft='  第一行\n第二行  ';
  await page.locator('#keyboardText').fill(draft);
  await page.locator('[data-mode="dpad"]').click();await page.locator('[data-mode="keyboard"]').click();
  assert.equal(await page.locator('#keyboardText').inputValue(),draft);
  await page.route('**/api/action',r=>r.fulfill({status:503,contentType:'application/json',body:'{"error":"网络暂时中断"}'}));
  await page.locator('#sendTextButton').click();await page.locator('#keyboardFeedback').filter({hasText:'发送失败'}).waitFor();
  assert.equal(await page.locator('#keyboardText').inputValue(),draft);
  await page.unroute('**/api/action');
 });
 await check('Sending prevents duplicates and preserves edits made during the request',async()=>{
  let finish;let count=0;let payload;
  await page.route('**/api/action',async r=>{count++;payload=r.request().postDataJSON();await new Promise(resolve=>finish=resolve);await r.fulfill({status:200,contentType:'application/json',body:'{}'});});
  await page.locator('#keyboardText').press('Control+Enter');
  await page.waitForFunction(()=>document.querySelector('#sendTextButton').disabled);
  await page.locator('#keyboardText').press('Control+Enter');
  await page.locator('#keyboardText').fill('下一段文字');
  assert.equal(count,1);assert.equal(payload.text,'  第一行\n第二行  ');
  finish();await page.locator('#keyboardFeedback').filter({hasText:'新文字已保留'}).waitFor();
  assert.equal(await page.locator('#keyboardText').inputValue(),'下一段文字');
  await page.unroute('**/api/action');
  await page.locator('#sendTextButton').click();await page.locator('#keyboardFeedback').filter({hasText:'文字已发送到电脑'}).waitFor();
  assert.equal(await page.locator('#keyboardText').inputValue(),'');
 });
 await check('Cast stopping updates fullscreen without replacing the touchpad',async()=>{
  data={...structuredClone(base),cast:{active:true,title:'测试影片',status:'playing',positionSeconds:30,durationSeconds:300}};
  await open('/remote?panel=remote');await page.locator('[data-mode="touchpad"]').click();
  await page.locator('#touchpad').evaluate(e=>e.dataset.identity='same-pad');
  assert.equal(await page.locator('#remoteFullscreenControls [data-cast-control="fullscreen"]').count(),1);
  data=structuredClone(base);await page.locator('#refreshButton').click();
  await page.waitForFunction(()=>document.querySelectorAll('#remoteFullscreenControls button:disabled').length===2);
  assert.equal(await page.locator('#touchpad').getAttribute('data-identity'),'same-pad');
 });
 await check('Fallback and watch media controls always use named SVG icons',async()=>{
  data=structuredClone(base);await open('/remote?panel=remote');await page.locator('[data-mode="context"]').click();
  const controls=page.locator('#remoteStage [data-action-type="media"]');
  assert.equal(await controls.count(),6);
  for(const button of await controls.all()) {assert.equal(await button.locator('svg').count(),1);assert.equal((await button.innerText()).trim(),'');assert.ok(await button.getAttribute('aria-label'));}
  await page.screenshot({path:resolve(out,'fallback-icons-375.png'),fullPage:true});
  await page.evaluate(()=>localStorage.setItem('caatv.v2.watchEnabled','on'));
  await page.setViewportSize({width:360,height:360});await open('/remote');
  await page.locator('[data-watch-mode="other"]').click();
  assert.equal(await page.locator('.watch-other-grid button:not(.watch-exit-mode)').count(),6);
  for(const button of await page.locator('.watch-other-grid button:not(.watch-exit-mode)').all()) {assert.equal(await button.locator('svg').count(),1);assert.equal((await button.innerText()).trim(),'');assert.ok(await button.getAttribute('aria-label'));}
  await noOverflow();await page.screenshot({path:resolve(out,'watch-icons-360.png')});
  await page.locator('[data-watch-mode-disable]').click();await page.setViewportSize({width:375,height:812});
 });
 await check('Cast fullscreen targets the cast API; entering More preserves navigation',async()=>{
  data={...structuredClone(base),cast:{active:true,title:'测试影片',status:'playing',positionSeconds:30,durationSeconds:300}};
  await open('/remote?panel=more');await page.locator('#moreContent .display-settings').waitFor();
  await page.locator('#bottomNav [data-tab-target="remote"]').click();
  await page.locator('#remoteFullscreenControls [data-cast-control="fullscreen"]').click();
  await page.waitForTimeout(100);assert.ok(actions.some(a=>a.path==='/api/cast/control'&&a.body.action==='fullscreen'));
 });
 await check('System media retains an explained, disabled fullscreen control',async()=>{
  data={...structuredClone(base),mediaSessions:[{id:'music',title:'测试音乐',appName:'Music',status:'playing',canPause:true,canSeek:true,durationSeconds:200,positionSeconds:30}]};
  await open('/remote?panel=remote');assert.equal(await page.locator('#remoteFullscreenControls button:disabled').count(),2);
  assert.match(await page.locator('#remoteFullscreenControls').innerText(),/系统媒体未提供/);
 });
 await check('Selected web player fullscreen preserves its page target',async()=>{
  data={...structuredClone(base),browserSources:[{pageId:'page-test',title:'测试网页',url:'https://example.com/watch',updatedAt:new Date().toISOString(),player:{present:true,status:'playing',durationSeconds:300,positionSeconds:30}}]};
  await open('/remote?panel=remote');await page.locator('[data-mode="context"]').click();
  await page.locator('#remoteFullscreenControls [data-action="video_helper_fullscreen"]').click();await page.waitForTimeout(100);
  assert.ok(actions.some(a=>a.body.action==='video_helper_fullscreen'&&a.body.targetId==='page-test'));
  await page.screenshot({path:resolve(out,'remote-375.png'),fullPage:true});
 });
 await check('Explicit web source survives refresh while a cast is active',async()=>{
  const source={title:'已选网页',url:'https://example.com/video',updatedAt:new Date().toISOString(),player:{present:true,status:'playing',durationSeconds:300,positionSeconds:20}};
  data={...structuredClone(base),cast:{active:true,title:'后台投屏',status:'playing',positionSeconds:10,durationSeconds:300},browserSources:[{...source,pageId:'first'},{...source,pageId:'chosen'}]};
  await open('/remote?panel=remote');await page.locator('[data-mode="context"]').click();
  await page.locator('[data-browser-source-select="chosen"]').click();
  await page.locator('#refreshButton').click();await page.waitForTimeout(150);
  assert.equal(await page.locator('#remoteFullscreenControls [data-action="video_helper_fullscreen"]').getAttribute('data-target-id'),'chosen');
 });
 await check('Selected foreground webpage enables window fullscreen',async()=>{
  data={...structuredClone(base),foregroundWindow:{title:'测试网页 - Chrome',processName:'chrome'},browserSources:[{pageId:'front-page',title:'测试网页',url:'https://example.com',updatedAt:new Date().toISOString(),player:{present:true,status:'playing'}}]};
  await open('/remote?panel=remote');
  assert.equal(await page.locator('#remoteFullscreenControls [data-action="browser_fullscreen"]:not(:disabled)').count(),1);
 });
 await check('Foreground Bilibili exposes three distinct fullscreen actions',async()=>{
  data={...structuredClone(base),foregroundWindow:{title:'Bilibili 测试视频',processName:'chrome'}};
  await open('/remote?panel=remote');assert.equal(await page.locator('#remoteFullscreenControls button:not(:disabled)').count(),3);
 });
 data=structuredClone(base);
 await check('All named tools show exactly one expanded panel and a return route',async()=>{
  for(const tool of ['launchers','tv','macros','files','browser','wake','discovery','devices','diagnostics','events','logs','displays']){
   await open('/host?tool='+tool);
   assert.equal(await page.locator('.host-grid > .host-panel:visible').count(),1,tool);
   assert.equal(await page.locator('.host-grid > .host-panel:visible.is-collapsed').count(),0,tool);
   assert.equal(await page.locator('.tools-back').getAttribute('href'),'/remote?panel=more');
   await noOverflow();
   if(tool==='files')await page.screenshot({path:resolve(out,'files-375.png'),fullPage:true});
  }
 });
 await check('Tool page action forwards pairing credentials to the remote endpoint',async()=>{
  await page.evaluate(()=>localStorage.setItem('caatv.token','test-token'));
  await open('/host?tool=displays');
  await page.evaluate(()=>hostRequest('/api/host/action',{method:'POST',body:{type:'system',action:'test-only'}}));
  assert.ok(actions.some(a=>a.path==='/api/action'&&a.headers['x-caatv-token']==='test-token'));
 });
 await check('Tool load failures have visible feedback',async()=>{
  await page.route('**/api/host',route=>route.fulfill({status:503,contentType:'application/json',body:JSON.stringify({error:'接收器暂时离线'})}));
  await open('/host?tool=files');assert.equal(await page.locator('#toolLoadError').isVisible(),true);
  assert.match(await page.locator('#toolLoadError').innerText(),/接收器暂时离线/);
  await page.unroute('**/api/host');
 });
 await check('Phone landscape, tablet, desktop and reduced motion layouts',async()=>{
  await page.emulateMedia({reducedMotion:'reduce'});
  for(const [width,height] of [[812,375],[768,1024],[1440,900]]){
   await page.setViewportSize({width,height});
   for(const path of ['/remote?panel=more','/remote?panel=remote','/host?tool=files','/host?tool=displays','/desktop']){await open(path);await noOverflow();}
  }
  await page.setViewportSize({width:375,height:812});await open('/remote?panel=more');
  await page.addStyleTag({content:'html { font-size: 200%; }'});await noOverflow();
 });
 await check('Disconnect clears both cookie and local token instead of reconnecting',async()=>{
  await context.addCookies([{name:'caatv_token',value:'test-cookie',url:origin}]);
  await open('/remote?panel=more');
  await page.evaluate(()=>localStorage.setItem('caatv.token','test-cookie'));
  await page.route('**/api/bootstrap',r=>r.fulfill({status:200,contentType:'application/json',body:JSON.stringify({...base,paired:(r.request().headers().cookie || '').includes('caatv_token=')})}));
  await page.locator('#forgetButton').click();await page.locator('#pairScreen:visible').waitFor();
  assert.equal((await context.cookies()).some(c=>c.name==='caatv_token'),false);
  assert.equal(await page.evaluate(()=>localStorage.getItem('caatv.token')),null);
  await page.unroute('**/api/bootstrap');
 });
 assert.deepEqual(errors,[]);
 results.push({name:'No browser JavaScript errors',result:'PASS'});
} finally {
 await writeFile(resolve(out,'results.json'),JSON.stringify({date:new Date().toISOString(),elapsedMs:Date.now()-start,results,errors},null,2));
 await browser.close();await new Promise(r=>server.close(r));
}
