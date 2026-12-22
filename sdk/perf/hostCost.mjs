/**
 * hostCost holds the built tracker to a budget in a real browser.
 *
 * It is a copy of a page that was slow: thousands of rows, a scroll handler that
 * writes to the layout, a button that changes many elements, and a collector that
 * answers, hangs, or fails. The limits that can be counted — requests, open
 * connections, storage writes — are close to what is measured. Time depends on the
 * machine, so its limit is several times the measured value and is there for a
 * regression of the size this was written after: 1,200ms where it is now about 50.
 *
 *   npm run build && CHROME=/path/to/chrome npm run perf
 */
import http from "node:http";
import { existsSync, readFileSync } from "node:fs";
import { gzipSync } from "node:zlib";
import { chromium } from "playwright-core";

const BUDGET = {
  gzipBytes: 11_000,
  trackerMs: 400,
  storageWrites: 15,
  preflights: 0,
  openRequests: 1,
  releasedAfterMs: 13_000,
  // The whole run is about twelve seconds of somebody clicking and scrolling.
  requests: { ok: 14, hang: 3, down: 4 },
};

const executablePath =
  process.env.CHROME ||
  ["/usr/bin/google-chrome", "/usr/bin/chromium"].find(existsSync);
if (!executablePath) {
  console.error("Set CHROME to a Chrome or Chromium executable.");
  process.exit(2);
}

const tracker = readFileSync(new URL("../dist/tracker.js", import.meta.url));
const failures = [];
const check = (name, value, limit) => {
  const over = value > limit;
  console.log(`${over ? "OVER" : "  ok"}  ${name}: ${value} (limit ${limit})`);
  if (over) failures.push(name);
};
check("gzip bytes", gzipSync(tracker, { level: 9 }).length, BUDGET.gzipBytes);

// Each run posts to an address of its own. A page sends what it has left as it is
// closed, and that delivery can arrive after the next run has begun.
const runs = {};
let mode = "ok";
const listen = (server) =>
  new Promise((resolve) =>
    server.listen(0, "127.0.0.1", () => resolve(server.address().port)),
  );

const collectorPort = await listen(
  http.createServer((request, response) => {
    if (request.url === "/tracker.js") {
      response.setHeader("content-type", "text/javascript");
      return response.end(tracker);
    }
    response.setHeader("access-control-allow-origin", "*");
    response.setHeader("access-control-allow-headers", "content-type");
    const target = request.url.split("/")[1];
    const run = runs[target];
    if (request.method === "OPTIONS") {
      run.preflights += 1;
      return response.end();
    }
    run.requests += 1;
    run.log.push(
      `${((Date.now() - run.started) / 1000).toFixed(1)}s ${request.headers["sec-fetch-mode"]} ${request.headers["content-length"]}B`,
    );
    run.open += 1;
    run.maxOpen = Math.max(run.maxOpen, run.open);
    run.firstAt ||= Date.now();
    response.on("close", () => {
      run.open -= 1;
      run.firstClosedAt ||= Date.now();
    });
    request.resume();
    if (target === "hang") return;
    request.on("end", () => {
      response.statusCode = target === "down" ? 503 : 202;
      response.end("{}");
    });
  }),
);
const rows = "<div class=r><span>a</span><span>b</span></div>".repeat(6000);
const hostPort = await listen(
  http.createServer((_request, response) => {
    response.setHeader("content-type", "text/html");
    response.end(`<!doctype html><style>.r{display:flex;height:20px}</style>
<button id=b>x</button><div id=t></div>${rows}<script>
const write=Storage.prototype.setItem;window.writes=0;
Storage.prototype.setItem=function(...a){writes++;return write.apply(this,a)};
addEventListener("scroll",()=>{document.getElementById("t").style.height=(scrollY%7)+"px"},{capture:true});
document.getElementById("b").addEventListener("click",()=>{for(let i=0;i<300;i++)document.querySelectorAll(".r")[i].dataset.k=Math.random()});
</script><script async src="http://127.0.0.1:${collectorPort}/tracker.js" data-site-id=S data-endpoint="http://127.0.0.1:${collectorPort}/${mode}"></script>`);
  }),
);

const browser = await chromium.launch({ executablePath });
for (mode of ["ok", "hang", "down"]) {
  const sent = (runs[mode] = {
    requests: 0,
    preflights: 0,
    open: 0,
    maxOpen: 0,
    log: [],
    started: Date.now(),
  });
  const context = await browser.newContext({
    viewport: { width: 1200, height: 800 },
  });
  const page = await context.newPage();
  const cdp = await context.newCDPSession(page);
  await page.goto(`http://127.0.0.1:${hostPort}/`);
  await page.waitForFunction(() => window.analytics);
  await cdp.send("Emulation.setCPUThrottlingRate", { rate: 4 });
  await cdp.send("Profiler.enable");
  await cdp.send("Profiler.setSamplingInterval", { interval: 200 });
  await page.evaluate(() => (window.writes = 0));
  await cdp.send("Profiler.start");
  await page.mouse.move(600, 400);
  for (let i = 0; i < 80; i += 1) {
    await page.mouse.wheel(0, 120);
    await page.waitForTimeout(16);
  }
  await page.evaluate(() => scrollTo(0, 0));
  for (let i = 0; i < 40; i += 1) {
    await page.evaluate(() => document.getElementById("b").click());
    await page.waitForTimeout(40);
  }
  const { profile } = await cdp.send("Profiler.stop");
  const nodes = new Map(profile.nodes.map((node) => [node.id, node]));
  const parents = new Map();
  for (const node of profile.nodes)
    for (const child of node.children || []) parents.set(child, node.id);
  let micros = 0;
  profile.samples.forEach((sample, index) => {
    for (let at = sample; at; at = parents.get(at))
      if (nodes.get(at).callFrame.url.includes("tracker.js")) {
        micros += profile.timeDeltas[index];
        break;
      }
  });
  check(`${mode}: main thread ms`, Math.round(micros / 1000), BUDGET.trackerMs);
  check(
    `${mode}: storage writes`,
    await page.evaluate(() => window.writes),
    BUDGET.storageWrites,
  );
  check(`${mode}: requests`, sent.requests, BUDGET.requests[mode]);
  check(`${mode}: requests open at once`, sent.maxOpen, BUDGET.openRequests);
  check(`${mode}: preflights`, sent.preflights, BUDGET.preflights);
  if (mode === "hang") {
    // Giving up on a request has to give its connection back. Aborting one that
    // is keepalive does not, and only the server can see the difference.
    const left = sent.firstAt + BUDGET.releasedAfterMs + 500 - Date.now();
    if (left > 0) await page.waitForTimeout(left);
    check(
      "hang: ms until the connection is released",
      (sent.firstClosedAt || Infinity) - sent.firstAt,
      BUDGET.releasedAfterMs,
    );
  }
  console.log(`      sent: ${sent.log.join(", ")}`);
  if (!sent.requests) failures.push(`${mode}: nothing was sent`);
  await context.close();
}
await browser.close();
if (failures.length) console.error(`Over budget: ${failures.join(", ")}`);
process.exit(failures.length ? 1 : 0);
