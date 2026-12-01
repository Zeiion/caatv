import { readFileSync } from 'node:fs';
import vm from 'node:vm';
import assert from 'node:assert/strict';
const source=readFileSync(new URL('../ui/static/assets/remote-v2.js',import.meta.url),'utf8');
const code=source.slice(source.indexOf('  const touchpadCleanups ='),source.indexOf('  let shakeWebMotionListening'));
const messages=[];
const scope=vm.createContext({Map,performance,setTimeout,clearTimeout,pointerReady:()=>true,wsSend:m=>{messages.push(m);return true},vibrate:()=>{}});
vm.runInContext(code,scope);
class Pad {
 isConnected=true; events={}; captures=new Set();
 addEventListener(n,f){(this.events[n] ||= []).push(f)}
 setPointerCapture(id){this.captures.add(id)}
 hasPointerCapture(id){return this.captures.has(id)}
 releasePointerCapture(id){this.captures.delete(id);this.fire('lostpointercapture',id)}
 fire(name,id=1,x=10,y=10){for(const f of this.events[name]||[])f({pointerId:id,clientX:x,clientY:y,preventDefault(){}})}
}
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
async function test(name,fn){messages.length=0;scope.cancelTouchpads();await fn();console.log('PASS',name)}
await test('Lost capture cancels the pending long press and never clicks',async()=>{const p=new Pad();scope.setupTouchpad(p);p.fire('pointerdown');p.fire('lostpointercapture');await sleep(550);assert.equal(messages.length,0)});
await test('Cancel releases a held drag and next gesture moves normally',async()=>{const p=new Pad();scope.setupTouchpad(p);p.fire('pointerdown');await sleep(550);p.fire('pointercancel');p.fire('pointerdown',2);p.fire('pointermove',2,30,30);p.fire('pointerup',2);assert.deepEqual(messages.map(m=>m.type),['pointer.down','pointer.up','pointer.move'])});
await test('Page/tab/cast UI transition releases held drag once',async()=>{const p=new Pad();scope.setupTouchpad(p);p.fire('pointerdown');await sleep(550);scope.cancelTouchpads();scope.cancelTouchpads();assert.deepEqual(messages.map(m=>m.type),['pointer.down','pointer.up'])});
await test('Second finger releases a drag before scrolling',async()=>{const p=new Pad();scope.setupTouchpad(p);p.fire('pointerdown');await sleep(550);p.fire('pointerdown',2);p.fire('pointermove',2,30,30);p.fire('pointermove',2,30,50);p.fire('pointercancel',2);assert.deepEqual(messages.map(m=>m.type),['pointer.down','pointer.up','pointer.scroll'])});
await test('Canceled tap cannot issue a delayed click',async()=>{const p=new Pad();scope.setupTouchpad(p);p.fire('pointerdown');p.fire('pointerup');scope.cancelTouchpads();await sleep(300);assert.equal(messages.length,0)});
console.log('Touchpad lifecycle: 5/5 passed');
