import assert from "node:assert/strict";
import test from "node:test";
import {
  comparisonLabel,
  periodLabel,
  rangeLabel,
  trendBucketLabel,
} from "../src/components/periodLabels.ts";
import {
  DEFAULT_PERIOD_DAYS,
  PERIOD_PRESETS,
  parsePeriod,
} from "../src/components/periodParam.ts";

test("짧은 기간 선택지가 있고 기본은 3일이다", () => {
  assert.deepEqual([...PERIOD_PRESETS], [3, 4, 7, 14, 21, 28, 30, 90]);
  assert.equal(DEFAULT_PERIOD_DAYS, 3);
  assert.ok(PERIOD_PRESETS.includes(DEFAULT_PERIOD_DAYS));
  // 주소의 ?days= 로 새 선택지를 공유할 수 있다.
  for (const days of PERIOD_PRESETS)
    assert.equal(parsePeriod(String(days), DEFAULT_PERIOD_DAYS, PERIOD_PRESETS), days);
  assert.equal(parsePeriod("5", DEFAULT_PERIOD_DAYS, PERIOD_PRESETS), DEFAULT_PERIOD_DAYS);
});

test("4주까지의 7의 배수는 주로 부른다", () => {
  assert.deepEqual(
    PERIOD_PRESETS.map(periodLabel),
    ["최근 3일", "최근 4일", "최근 1주", "최근 2주", "최근 3주", "최근 4주", "최근 30일", "최근 90일"],
  );
  assert.equal(periodLabel(35), "최근 35일");
});

test("기간은 사이트 시간대의 달력 날짜로 적는다", () => {
  // 서울 12-07 00:00 ~ 12-10 00:00(배타) — 최근 3일.
  assert.equal(
    rangeLabel("2026-12-06T15:00:00Z", "2026-12-09T15:00:00Z", "Asia/Seoul"),
    "2026-12-07 ~ 2026-12-09",
  );
  assert.equal(
    rangeLabel("2026-12-07T00:00:00Z", "2026-12-10T00:00:00Z", "UTC"),
    "2026-12-07 ~ 2026-12-09",
  );
  // 알 수 없는 시간대는 UTC 로 읽고 화면을 깨뜨리지 않는다.
  assert.equal(
    rangeLabel("2026-12-07T00:00:00Z", "2026-12-10T00:00:00Z", "Not/AZone"),
    "2026-12-07 ~ 2026-12-09",
  );
});

test("진행 중인 기간의 비교는 같은 시점까지라고 말한다", () => {
  assert.equal(
    comparisonLabel("2026-12-03T15:00:00Z", "2026-12-06T05:30:00Z", true, "Asia/Seoul"),
    "비교 기간 2026-12-04 ~ 2026-12-06 14:30 (지금과 같은 시점까지)",
  );
  assert.equal(
    comparisonLabel("2026-12-03T15:00:00Z", "2026-12-06T15:00:00Z", false, "Asia/Seoul"),
    "비교 기간 2026-12-04 ~ 2026-12-06",
  );
});

test("추이 축은 시간 단위와 날짜 단위를 구분해 적는다", () => {
  assert.equal(trendBucketLabel("2026-12-07T14:00"), "12-07 14시");
  assert.equal(trendBucketLabel("2026-12-07"), "12-07");
});
