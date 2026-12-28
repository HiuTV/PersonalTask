import {chromium} from 'playwright-core';
import {readFileSync} from 'node:fs';
import assert from 'node:assert/strict';

const browser = await chromium.launch({executablePath:'C:/Program Files/Google/Chrome/Application/chrome.exe'});
const url = 'http://127.0.0.1:18058/';
const ready = p => p.waitForFunction(() => !document.querySelector('#list')?.hidden &&
  document.querySelectorAll('#list li').length === 20 && !document.querySelector('main').inert);
try {
  for (const latency of [0,150]) {
    const context = await browser.newContext();
    const p = await context.newPage();
    p.setDefaultTimeout(5000);
    await p.addInitScript({content:readFileSync('node_modules/web-vitals/dist/web-vitals.iife.js','utf8') + `
      window.vitals = {};
      for (const key of ['LCP','INP','CLS']) webVitals['on'+key](m=>vitals[key]=m.value,{reportAllChanges:true});`});
    const c = await p.context().newCDPSession(p);
    await c.send('Performance.enable');
    await c.send('Network.enable');
    if (latency) await c.send('Network.emulateNetworkConditions',{offline:false,latency,downloadThroughput:625000,uploadThroughput:125000});
    await p.goto(url);
    await ready(p);
    assert.match(await p.innerText('#ratio'),/^2500 \/ 10000/);
    const memory = async () => {
      await c.send('HeapProfiler.collectGarbage');
      const {nodes,jsEventListeners} = await c.send('Memory.getDOMCounters');
      return [nodes,jsEventListeners,Math.round((await c.send('Runtime.getHeapUsage')).usedSize/1024)];
    };
    console.log(latency,await memory());
    for (let i=0;i<3;i++) {
      await p.evaluate(()=>performance.clearResourceTimings());
      const start = Date.now();
      for (const selector of ['[data-filter=todo]','[data-filter=all]','#next','#prev','Router 1','']) {
        const response = p.waitForResponse(r=>r.url().includes('/api/tasks?'));
        if (selector.startsWith('#') || selector.startsWith('[')) await p.click(selector);
        else await p.fill('#query',selector);
        assert.equal((await response).status(),200);
        await ready(p);
        const titles = await p.locator('#list .task span').allTextContents();
        if (selector==='Router 1') assert(titles.every(t=>t.startsWith(selector)));
        if (selector==='[data-filter=todo]') assert.equal(await p.locator('#list [data-status=todo]').count(),20);
        if (selector==='#next') assert.match(await p.innerText('#page'),/^Trang 2 /);
      }
      const ms = Date.now()-start;
      const stats = await p.evaluate(()=>{
        const entries = performance.getEntriesByType('resource').filter(e=>e.name.includes('/api/'));
        const list = entries.filter(e=>e.name.includes('/tasks?'));
        return [entries.length,list.length,Math.round(list.reduce((n,e)=>n+e.responseStart-e.requestStart,0)/list.length),window.vitals];
      });
      assert.deepEqual(stats.slice(0,2),[process.env.BASELINE === '1' ? 12 : 6,6]);
      const metrics = (await c.send('Performance.getMetrics')).metrics;
      console.log(ms,stats,await memory(),metrics.filter(m=>['ScriptDuration','LayoutDuration'].includes(m.name)));
    }
    if (process.env.BASELINE === '1') { await context.close(); continue; }
    const other = await p.context().newPage();
    await other.goto(url);
    await ready(other);
    await other.locator('#list input').first().click();
    await other.waitForFunction(()=>document.querySelector('#ratio').textContent.startsWith('2499 /'));
    await p.bringToFront();
    await p.waitForFunction(()=>document.querySelector('#ratio').textContent.startsWith('2499 /'));
    await ready(p);
    await p.route('**/api/dashboard/summary',r=>r.fulfill({status:503,json:{error:{code:'database_unavailable'}}}));
    await p.click('#reload');
    await p.waitForFunction(()=>document.querySelector('#notice').textContent.includes('503'));
    await p.unroute('**/api/dashboard/summary');
    await p.click('#reload');
    await ready(p);
    await p.locator('#list input').first().click();
    await p.waitForFunction(()=>document.querySelector('#ratio').textContent.startsWith('2500 /'));
    await ready(p);
    console.log('write, second tab, 503, recovery OK');
    await p.context().close();
  }
} finally {
  await browser.close();
}
