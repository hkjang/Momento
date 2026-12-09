import assert from "node:assert/strict";
import test from "node:test";
import { metricChange } from "../src/components/metricChange.ts";

test("이전 기간이 0이면 0%가 아니라 새로 발생이다", () => {
  assert.deepEqual(metricChange(120, 0), { kind: "new" });
  assert.deepEqual(metricChange(0, 0), { kind: "ratio", percent: 0 });
});

test("이전 값이 있으면 비율로 말한다", () => {
  assert.deepEqual(metricChange(150, 100), { kind: "ratio", percent: 50 });
  assert.deepEqual(metricChange(50, 100), { kind: "ratio", percent: -50 });
  assert.deepEqual(metricChange(5, -10), { kind: "ratio", percent: 150 });
  assert.deepEqual(metricChange(5, Number.NaN), { kind: "none" });
});
