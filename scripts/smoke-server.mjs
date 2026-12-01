import { spawn } from "node:child_process";
import { createServer } from "node:net";
import { mkdtemp, rm, readFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { resolve, join } from "node:path";
import { once } from "node:events";
import assert from "node:assert/strict";

const binary = process.argv[2];
if (!binary) throw new Error("Usage: node scripts/smoke-server.mjs path/to/caatv");
const probe = createServer();
await new Promise((done) => probe.listen(0,"127.0.0.1",done));
const port = probe.address().port;
await new Promise((done) => probe.close(done));
const data = await mkdtemp(join(tmpdir(),"caatv-smoke-"));
const origin = `http://127.0.0.1:${port}`;
const child = spawn(resolve(binary), ["-addr", `127.0.0.1:${port}`, "-data-dir", data, "-disable-network-services"], {stdio:["ignore","ignore","pipe"]});
let stderr = "";
child.stderr.on("data", chunk => { stderr += chunk; });
const exited = once(child,"exit");
const startupError = new Promise((_,reject)=>child.once("error",reject));
async function request(path, options={}) {
 return fetch(origin+path,{...options,signal:AbortSignal.timeout(3000)});
}
try {
 await Promise.race([startupError,(async()=>{
  const deadline=Date.now()+15000;
  while(Date.now()<deadline){
   if(child.exitCode!==null)throw new Error(`server exited: ${stderr}`);
   try {const response=await request("/api/bootstrap");if(response.ok)return;}catch{}
   await new Promise(done=>setTimeout(done,100));
  }
  throw new Error(`startup timed out: ${stderr}`);
 })()]);
 const host = await (await request("/api/host")).json();
 assert.ok(host.pairCode && host.browserHelperToken);
 const shell = await request("/api/desktop-shell", {headers:{Origin:"http://tauri.localhost"}});
 assert.equal(shell.status,200);
 assert.equal(shell.headers.get("access-control-allow-origin"),"http://tauri.localhost");
 const desktop = await shell.json();
 const image = await request("/api/pair/qr.png");
 assert.equal(image.status,200);
 assert.equal(image.headers.get("content-type"),"image/png");
 assert.equal(desktop.pairURL,host.pairURL);
 assert.deepEqual(Buffer.from(desktop.pairQRPNG,"base64"),Buffer.from(await image.arrayBuffer()));
 const crossSiteImage = await request("/api/pair/qr.png",{headers:{"Sec-Fetch-Site":"cross-site"}});
 assert.equal(crossSiteImage.status,403);
 for(const path of ["/remote","/host","/desktop","/cast","/assets/remote-v2.js","/assets/host.js","/assets/design-system.css","/assets/remote-v2.css","/assets/desktop-v2.css","/assets/app.css","/sw.js"]){
  const response=await request(path);assert.equal(response.status,200,path);
  assert.ok((await response.text()).length>0,path);
 }
 const foreign = await request("/api/host/action",{method:"POST",headers:{Origin:"https://attacker.example","Content-Type":"application/json"},body:JSON.stringify({type:"media",action:"mute"})});
 assert.equal(foreign.status,403);
 const pair=await request("/api/pair",{method:"POST",headers:{Origin:origin,"Content-Type":"application/json"},body:JSON.stringify({code:host.pairCode,label:"smoke phone"})});
 assert.equal(pair.status,201);
 const device=await pair.json();assert.ok(device.token);
 const paired=await (await request("/api/bootstrap",{headers:{"X-CAATV-Token":device.token}})).json();assert.equal(paired.paired,true);
 const helper=await request("/api/cast/browser-source",{method:"POST",headers:{Origin:"https://video.example","Content-Type":"application/json","X-CAATV-Browser-Token":host.browserHelperToken},body:JSON.stringify({pageId:"smoke-page",url:"https://video.example/watch",title:"Smoke Video"})});
 assert.equal(helper.status,200);
 const state=JSON.parse(await readFile(join(data,"state.json"),"utf8"));assert.ok(state.pairedDevices.some(item=>item.token===device.token));
 console.log("Packaged server smoke passed: startup, embedded assets, desktop QR, pairing, persistence and scoped browser access.");
} finally {
 child.kill("SIGTERM");
 const force=setTimeout(()=>child.kill("SIGKILL"),8000);
 try {await exited;} finally {clearTimeout(force);await rm(data,{recursive:true,force:true});}
}
