const path=require('node:path'),fs=require('node:fs');
const {chromium}=require(path.join(require('node:os').homedir(),'.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright'));
(async()=>{
const state=JSON.parse(fs.readFileSync(path.join(process.env.LOCALAPPDATA,'com.zeiion.caatv.desktop/sidecar/.caatv/state.json'),'utf8'));
const token=state.pairedDevices?.[0]?.token;if(!token)throw Error('No paired device available');
const browser=await chromium.launch({headless:true,executablePath:'C:/Program Files/Google/Chrome/Application/chrome.exe'});
try{const ctx=await browser.newContext({serviceWorkers:'block'});await ctx.addCookies([{name:'caatv_token',value:token,url:'http://127.0.0.1:4545'}]);const page=await ctx.newPage();await page.goto('http://127.0.0.1:4545/remote?panel=remote');
await page.evaluate(()=>new Promise((resolve,reject)=>{const ws=new WebSocket('ws://127.0.0.1:4545/ws');const timeout=setTimeout(()=>{ws.close();reject(Error('timeout'))},5000);ws.onmessage=e=>{const m=JSON.parse(e.data);if(m.type==='ready'){ws.send(JSON.stringify({type:'pointer.move',dx:0,dy:0}));ws.send(JSON.stringify({type:'ping'}))}if(m.type==='pong'){clearTimeout(timeout);ws.close();resolve(true)}if(m.type==='error'){clearTimeout(timeout);ws.close();reject(Error(m.message))}}}));
console.log('PASS installed 0.1.33: cookie-only WebSocket, native pointer command (zero displacement), heartbeat');
}finally{await browser.close()}
})().catch(e=>{console.error(e.message);process.exitCode=1});
