import assert from "node:assert/strict";
import test from "node:test";

/**
 * What the console asks of a tracker arrives with the answer to a delivery. The
 * collector enforces it by itself; this is about the page not spending anything
 * on events nobody will keep.
 */

class MemoryStorage {
  values = new Map();
  getItem(key) {
    return this.values.get(key) ?? null;
  }
  setItem(key, value) {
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

const realNow = Date.now;
let answer = {};
let requests = [];
let beacons = 0;

function page(storage = new MemoryStorage()) {
  requests = [];
  beacons = 0;
  setGlobal("window", globalThis);
  setGlobal("localStorage", storage);
  setGlobal("location", new URL("https://service.internal/a"));
  setGlobal("navigator", {
    userAgent: "Mozilla/5.0 Chrome/140.0",
    language: "ko-KR",
    doNotTrack: "0",
    sendBeacon: () => {
      beacons += 1;
      return true;
    },
  });
  setGlobal("screen", { width: 1, height: 1 });
  setGlobal("document", {
    title: "A",
    referrer: "",
    currentScript: null,
    visibilityState: "visible",
    readyState: "complete",
    documentElement: { scrollHeight: 1 },
  });
  setGlobal("history", { pushState() {}, replaceState() {} });
  setGlobal("addEventListener", () => {});
  setGlobal("PerformanceObserver", undefined);
  setGlobal("fetch", async (_url, init) => {
    requests.push(JSON.parse(init.body).events.map((event) => event.name));
    return { ok: true, status: 202, json: async () => answer };
  });
  return storage;
}

page();
const { MomentoTracker } = await import("../src/index.ts");

function start(overrides = {}) {
  const tracker = new MomentoTracker();
  return tracker.init({
    siteId: "SITE_CONTROL",
    endpoint: "https://analytics.internal",
    autoTrack: false,
    autoRUM: false,
    ...overrides,
  });
}
const later = (ms) => {
  const from = realNow() + ms;
  Date.now = () => from;
};
test.afterEach(() => {
  Date.now = realNow;
  answer = {};
});

test("수집을 멈추면 쌓인 것을 버리고, 시간이 지나면 한 번 물어본다", async () => {
  const storage = page();
  const tracker = start();
  answer = { accepted: 0, control: { mute: 600 } };
  for (let i = 0; i < 15; i += 1) tracker.track("click");
  await tracker.flush();
  assert.equal(requests.length, 1);
  tracker.track("click");
  await tracker.flush();
  await tracker.flush(true);
  assert.equal(requests.length + beacons, 1, "a muted tracker sent something");

  // The next page of the same visit knows without asking.
  page(storage);
  const next = start();
  next.track("click");
  await next.flush();
  assert.equal(requests.length, 0);

  // Resumed in the console: found out with the first delivery after the wait.
  answer = { accepted: 1 };
  later(601_000);
  next.track("purchase");
  await next.flush();
  assert.equal(requests.length, 1);
  assert.ok(requests[0].includes("purchase"));
  next.track("click");
  await next.flush();
  assert.equal(requests.length, 2);
  tracker.consent.deny();
  next.consent.deny();
});

test("끈 기능만 보내지 않고, 다시 켜면 돌아온다", async () => {
  const storage = page();
  const tracker = start();
  answer = { accepted: 1, control: { off: ["scroll", "web_vital"] } };
  tracker.track("page_view");
  await tracker.flush();
  tracker.track("scroll");
  tracker.track("purchase");
  await tracker.flush();
  assert.deepEqual(requests[1], ["purchase"]);

  page(storage);
  answer = { accepted: 1 };
  const next = start();
  next.track("scroll");
  next.track("page_view");
  await next.flush();
  assert.deepEqual(requests[0], ["page_view"]);
  next.track("scroll");
  await next.flush();
  assert.deepEqual(requests[1], ["scroll"]);
  assert.equal(
    [...storage.values.keys()].some((key) => key.startsWith("momento_control")),
    false,
  );
  tracker.consent.deny();
  next.consent.deny();
});

test("읽을 수 없는 응답은 전달된 것으로 보고 설정을 바꾸지 않는다", async () => {
  page();
  const tracker = start();
  answer = { control: { off: ["scroll"] } };
  tracker.track("page_view");
  await tracker.flush();
  const fine = globalThis.fetch;
  setGlobal("fetch", async (url, init) => ({
    ...(await fine(url, init)),
    json: async () => {
      throw new SyntaxError("<html>");
    },
  }));
  tracker.track("page_view");
  await tracker.flush();
  tracker.track("scroll");
  tracker.track("click");
  await tracker.flush();
  assert.equal(requests.length, 3, "a delivery was repeated");
  assert.deepEqual(requests[2], ["click"]);
  tracker.consent.deny();
});

test("식별자를 저장하지 않는 방식에서는 설정도 저장하지 않는다", async () => {
  const storage = page();
  const tracker = start({ mode: "cookieless" });
  answer = { control: { mute: 600 } };
  tracker.track("click");
  await tracker.flush();
  tracker.track("click");
  await tracker.flush();
  assert.equal(requests.length, 1);
  assert.equal(storage.values.size, 0);
  tracker.consent.deny();
});

test("시계를 되돌려도 정해진 시간보다 오래 멈추지 않는다", async () => {
  page();
  const tracker = start();
  answer = { control: { mute: 600 } };
  tracker.track("click");
  await tracker.flush();
  answer = {};
  later(-86_400_000);
  tracker.track("click");
  await tracker.flush();
  assert.equal(requests.length, 2);
  tracker.consent.deny();
});
