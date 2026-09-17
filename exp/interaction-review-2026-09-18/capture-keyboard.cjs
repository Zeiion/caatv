const path = require('node:path');
const fs = require('node:fs');
const { chromium } = require(path.join(require('node:os').homedir(), '.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright'));
(async () => {
  const state = JSON.parse(fs.readFileSync(path.join(process.env.LOCALAPPDATA, 'com.zeiion.caatv.desktop/sidecar/.caatv/state.json'), 'utf8'));
  const token = state.pairedDevices?.[0]?.token;
  if (!token) throw Error('需要现有配对记录');
  const browser = await chromium.launch({headless:true, executablePath:process.env.CAATV_CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe'});
  try {
    const context = await browser.newContext({viewport:{width:375,height:812},serviceWorkers:'block'});
    await context.addCookies([{name:'caatv_token',value:token,url:'http://127.0.0.1:4545'}]);
    const page = await context.newPage();
    await page.goto('http://127.0.0.1:4545/remote?panel=remote');
    await page.locator('[data-mode="keyboard"]').click();
    await page.locator('#keyboardText').fill('今晚看什么？\n输入会保留，准备好再发送。');
    await page.locator('#keyboardText').blur();
    console.log(await page.evaluate(()=>({height:document.documentElement.scrollHeight,scroll:scrollY,padding:getComputedStyle(document.querySelector('#remoteScreen')).paddingBottom,lastKey:document.querySelector('.key-grid').getBoundingClientRect().bottom,mini:document.querySelector('#miniPlayer').getBoundingClientRect().top})));
    await page.locator('.key-grid button:last-child').scrollIntoViewIfNeeded();
    await page.screenshot({path:path.join(__dirname,'keyboard-installed-375.png'),fullPage:true});
    const feedback = await page.locator('#keyboardFeedback').count();
    if (feedback !== 1) throw Error('新版状态区域缺失');
    console.log('PASS installed keyboard UI; screenshot saved; no text sent');
  } finally { await browser.close(); }
})().catch(e=>{console.error(e.message);process.exitCode=1});
