import assert from "node:assert/strict";
import test from "node:test";

/**
 * What the tracker may cost the application it is installed in. Each test here
 * is a way it used to slow somebody else's page down.
 */

class MemoryStorage {
  values = new Map();
  writes = 0;
  getItem(key) {
    return this.values.get(key) ?? null;
  }
  setItem(key, value) {
    this.writes += 1;
    this.values.set(key, String(value));
  }
  removeItem(key) {
    this.values.delete(key);
  }
}

function setGlobal(name, value) {
  Object.defineProperty(globalThis, name, {
    value,
    writable: true,
    configurable: true,
  });
}

const listeners = new Map();
const realSetInterval = globalThis.setInterval;
let layoutReads = 0;
let beacons = [];

function harness(respond = async () => ({ ok: true, status: 202 })) {
  listeners.clear();
  layoutReads = 0;
  beacons = [];
  setGlobal("window", globalThis);
  setGlobal("setInterval", (handler, ms) => {
    const timer = realSetInterval(handler, ms);
    timer.unref?.();
    return timer;
  });
  const storage = new MemoryStorage();
  setGlobal("localStorage", storage);
  setGlobal("location", new URL("https://service.internal/page/a"));
  setGlobal("navigator", {
    userAgent: "Mozilla/5.0 Chrome/140.0",
    language: "ko-KR",
    doNotTrack: "0",
    sendBeacon: (_url, blob) => {
      beacons.push(blob);
      return true;
    },
  });
  setGlobal("screen", { width: 1920, height: 1080 });
  setGlobal("scrollY", 0);
  setGlobal("innerHeight", 800);
  setGlobal("document", {
    title: "Page A",
    referrer: "",
    currentScript: null,
    visibilityState: "visible",
    readyState: "complete",
    documentElement: {
      get scrollHeight() {
        layoutReads += 1;
        return 4800;
      },
    },
    querySelector: () => null,
  });
  const move = (_state, _title, url) => {
    if (url) setGlobal("location", new URL(url, location.href));
  };
  setGlobal("history", { pushState: move, replaceState: move });
  setGlobal("addEventListener", (name, handler) => {
    if (!listeners.has(name)) listeners.set(name, []);
    listeners.get(name).push(handler);
  });
  setGlobal("PerformanceObserver", undefined);
  const requests = [];
  setGlobal("fetch", (_url, init) => {
    const request = { init, body: JSON.parse(init.body) };
    requests.push(request);
    return respond(request, requests.length);
  });
  return { storage, requests };
}

function dispatch(name, event = {}) {
  for (const handler of listeners.get(name) || []) handler(event);
}
const wait = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

harness();
const { MomentoTracker } = await import("../src/index.ts");

function start(overrides = {}) {
  const tracker = new MomentoTracker();
  tracker.init({
    siteId: "SITE_COST",
    endpoint: "https://analytics.internal",
    autoTrack: false,
    ...overrides,
  });
  return tracker;
}
const named = (requests, name) =>
  requests
    .flatMap((request) => request.body.events)
    .filter((event) => event.name === name);

test("응답하지 않는 Collector에는 연결을 하나만 쓴다", async () => {
  const { requests } = harness(() => new Promise(() => {}));
  const tracker = start();
  for (let i = 0; i < 60; i += 1) {
    tracker.track("click", { i });
    if (i % 10 === 0) await wait(5);
  }
  await wait(50);
  assert.equal(requests.length, 1);
  assert.ok(requests[0].init.signal, "a request that hangs can be given up on");
  // Aborting a keepalive request does not release its connection in Chrome.
  assert.ok(!requests[0].init.keepalive);
  tracker.consent.deny();
});

test("실패한 뒤에는 이벤트가 쌓여도 기다렸다가 다시 보낸다", async () => {
  const { requests } = harness(async () => ({ ok: false, status: 503 }));
  const tracker = start();
  for (let i = 0; i < 100; i += 1) {
    tracker.track("click", { i });
    await tracker.flush();
  }
  assert.equal(requests.length, 1, "every event past the tenth sent a request");
  dispatch("online");
  await tracker.flush();
  assert.equal(requests.length, 2, "being back online ends the wait");
  tracker.consent.deny();
});

test("이벤트마다 localStorage에 쓰지 않는다", () => {
  const { storage } = harness();
  const tracker = start();
  storage.writes = 0;
  for (let i = 0; i < 100; i += 1) tracker.track("click", { i });
  assert.equal(storage.writes, 0);
  tracker.consent.deny();
});

test("다른 Origin으로 보낼 때 프리플라이트를 만들지 않는다", async () => {
  const { requests } = harness();
  const tracker = start();
  tracker.track("click");
  await tracker.flush();
  assert.match(requests[0].init.headers["Content-Type"], /^text\/plain/);
  assert.equal(requests[0].init.priority, "low");
  tracker.consent.deny();
});

test("스크롤은 레이아웃을 가끔만 읽고, 끝까지 내리면 더 읽지 않는다", async () => {
  const { requests } = harness();
  const tracker = start({ autoTrack: true, frustrationSignals: false });
  for (let i = 0; i < 200; i += 1) dispatch("scroll");
  assert.equal(layoutReads, 0, "layout was read inside the scroll event");
  await wait(300);
  assert.equal(layoutReads, 1);
  setGlobal("scrollY", 4000);
  dispatch("scroll");
  await wait(300);
  const reads = layoutReads;
  dispatch("scroll");
  await wait(300);
  assert.equal(layoutReads, reads);
  await tracker.flush();
  await wait(0);
  dispatch("visibilitychange");
  document.visibilityState = "hidden";
  dispatch("visibilitychange");
  const sent = [
    ...requests.flatMap((r) => r.body.events),
    ...(await Promise.all(beacons.map(async (b) => JSON.parse(await b.text()))))
      .flatMap((b) => b.events),
  ];
  assert.deepEqual(
    sent.filter((e) => e.name === "scroll").map((e) => e.properties.percent),
    [25, 50, 75, 90],
  );
  tracker.consent.deny();
});

test("반복되는 오류는 페이지당 상한까지만 보고한다", async () => {
  const { requests } = harness();
  const tracker = start({ autoTrack: true, batchSize: 500 });
  for (let i = 0; i < 300; i += 1)
    dispatch("error", { message: "render failed", filename: "app.js" });
  for (let i = 0; i < 300; i += 1)
    dispatch("error", { message: `row ${i} failed`, filename: "app.js" });
  await tracker.flush();
  const errors = named(requests, "error");
  assert.equal(
    errors.filter((e) => e.properties.message === "render failed").length,
    5,
  );
  assert.equal(errors.length, 30);
  tracker.consent.deny();
});

test("주소가 그대로인 replaceState는 페이지뷰가 아니고, 연속된 변경은 한 번이다", async () => {
  const { requests } = harness();
  const tracker = start({ autoTrack: true, batchSize: 500 });
  await tracker.flush();
  requests.length = 0;
  for (let i = 0; i < 50; i += 1) history.replaceState({ i }, "");
  await wait(20);
  for (let i = 0; i < 20; i += 1) history.replaceState({}, "", `?zoom=${i}`);
  history.pushState({}, "", "/page/b");
  await wait(20);
  for (let i = 0; i < 20; i += 1) history.replaceState({}, "", `?zoom=${i}`);
  await wait(600);
  await tracker.flush();
  assert.deepEqual(
    named(requests, "page_view").map((e) => e.context.page.url),
    ["https://service.internal/page/b", "https://service.internal/page/b"],
  );
  tracker.consent.deny();
});

test("거절된 이벤트 하나가 나머지를 막지 않는다", async () => {
  const { requests } = harness(async ({ body }) =>
    body.events.some((event) => event.name === "bad")
      ? { ok: false, status: 422 }
      : { ok: true, status: 202 },
  );
  const tracker = start();
  for (const name of ["a", "b", "bad", "c"]) tracker.track(name);
  await tracker.flush();
  const delivered = requests
    .filter((r) => !r.body.events.some((e) => e.name === "bad"))
    .flatMap((r) => r.body.events.map((e) => e.name));
  assert.deepEqual(delivered, ["session_start", "a", "b", "c"]);
  const before = requests.length;
  await tracker.flush();
  assert.equal(requests.length, before, "the rejected event was sent again");
  tracker.consent.deny();
});

test("track은 서비스 코드로 예외를 던지지 않는다", async () => {
  const { requests, storage } = harness();
  const tracker = start();
  storage.setItem = () => {
    throw new Error("QuotaExceededError");
  };
  const circular = {};
  circular.self = circular;
  assert.doesNotThrow(() => {
    tracker.track("circular", { circular });
    tracker.track("after");
    tracker.setSessionProperties({ a: 1 });
  });
  await tracker.flush();
  assert.equal(named(requests, "after").length, 1);
  assert.equal(named(requests, "circular").length, 0);
  tracker.consent.deny();
});

test("페이지를 떠날 때 남은 이벤트를 모두 보낸다", async () => {
  harness();
  const tracker = start({ autoTrack: true });
  for (let i = 0; i < 35; i += 1) tracker.track("click", { i });
  document.visibilityState = "hidden";
  dispatch("visibilitychange");
  const sent = [];
  for (const blob of beacons) sent.push(...JSON.parse(await blob.text()).events);
  assert.equal(sent.filter((event) => event.name === "click").length, 35);
  tracker.consent.deny();
});

test("페이지가 바쁜 동안 전송이 쌓이지 않는다", async () => {
  const { requests } = harness();
  const idle = [];
  setGlobal("requestIdleCallback", (work) => idle.push(work));
  try {
    const tracker = start();
    for (let i = 0; i < 30; i += 1) {
      tracker.track("click", { i });
      await wait(2);
    }
    await wait(50);
    assert.equal(idle.length, 1, "one delivery waits for the page, not many");
    idle[0]();
    await wait(20);
    assert.equal(requests.length, 1);
    tracker.consent.deny();
  } finally {
    setGlobal("requestIdleCallback", undefined);
  }
});

/** engagement drives the clock the tracker measures active time with. */
function engagement() {
  const { requests } = harness();
  let clock = 1000;
  let tick;
  setGlobal("performance", { now: () => clock, getEntriesByType: () => [] });
  setGlobal("setInterval", (handler) => {
    tick = handler;
    return 0;
  });
  const tracker = start({ autoTrack: true, autoRUM: false, batchSize: 500 });
  return {
    tracker,
    requests,
    advance: (ms) => (clock += ms),
    tick: () => tick(),
    seconds: (tracker) =>
      tracker.queue
        .filter((event) => event.name === "user_engagement")
        .map((event) => event.properties.active_seconds),
  };
}

test("자리를 비운 화면은 활성 시간을 보내지 않는다", () => {
  const e = engagement();
  // One minute of use from the arrival itself, then eight hours of nobody.
  for (let i = 0; i < 480; i += 1) {
    e.advance(60_000);
    e.tick();
  }
  assert.deepEqual(e.seconds(e.tracker), [60]);
  // Somebody comes back and reads for half a minute, moving the pointer.
  for (let i = 0; i < 30; i += 1) {
    dispatch("pointermove");
    e.advance(1000);
  }
  e.tick();
  assert.deepEqual(e.seconds(e.tracker), [60, 30]);
  e.tracker.consent.deny();
});

test("떠날 때 1분이 안 된 활성 시간도 보내고, 숨겨진 동안은 세지 않는다", async () => {
  const e = engagement();
  e.advance(20_500);
  document.visibilityState = "hidden";
  dispatch("visibilitychange");
  const read = async () =>
    (await Promise.all(beacons.map(async (b) => JSON.parse(await b.text()))))
      .flatMap((payload) => payload.events)
      .filter((event) => event.name === "user_engagement")
      .map((event) => event.properties.active_seconds);
  assert.deepEqual(await read(), [20]);
  e.advance(300_000);
  e.tick();
  document.visibilityState = "visible";
  dispatch("visibilitychange");
  e.advance(5_000);
  document.visibilityState = "hidden";
  dispatch("visibilitychange");
  assert.deepEqual(await read(), [20, 5]);
  e.tracker.consent.deny();
});

test("오래 비운 탭을 닫는 것은 새 방문이 아니다", async () => {
  harness();
  const tracker = start({ autoTrack: true });
  tracker.track("click");
  const session = tracker.sessionId;
  const last = tracker.lastEventAt;
  tracker.queue = [];
  const realNow = Date.now;
  Date.now = () => realNow() + 2 * 60 * 60_000;
  try {
    tracker.trackLate("web_vital", { metric: "LCP" });
  } finally {
    Date.now = realNow;
  }
  assert.deepEqual(
    tracker.queue.map((e) => [e.name, e.session_id, e.timestamp]),
    [["web_vital", session, last]],
  );
  tracker.consent.deny();
});

test("전송 중에 페이지를 떠나도 그 묶음을 잃지 않는다", async () => {
  const { storage } = harness(() => new Promise(() => {}));
  let clock = 1000;
  setGlobal("performance", { now: () => clock, getEntriesByType: () => [] });
  const tracker = start();
  tracker.track("checkout");
  void tracker.flush();
  tracker.track("later");
  const names = (list) => list.map((event) => event.name);
  void tracker.flush(true);
  assert.deepEqual(names(JSON.parse(await beacons[0].text()).events), [
    "session_start",
    "checkout",
    "later",
  ]);

  // Open for longer than a healthy collector takes: another beacon would hold
  // another connection, so it is kept for the next page instead.
  clock += 5000;
  tracker.track("last");
  void tracker.flush(true);
  assert.equal(beacons.length, 1);
  const saved = JSON.parse(storage.getItem("momento_offline_queue:SITE_COST:prd"));
  assert.deepEqual(names(saved), ["session_start", "checkout", "last"]);
  assert.deepEqual(names(tracker.queue), ["last"]);
  tracker.consent.deny();
});
