import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import {
  COLLECTION_FEATURES,
  DEFAULT_CONTROL,
  collectionNotice,
  confirmationFor,
} from "../src/pages/collectionControl.ts";

test("기능 목록이 서버와 같다", () => {
  const server = readFileSync(
    new URL("../../internal/service/collection_control.go", import.meta.url),
    "utf8",
  );
  const block = server.slice(server.indexOf("var CollectionFeatures"));
  const keys = [
    ...block.slice(0, block.indexOf("\n}")).matchAll(/^\t"(\w+)":/gm),
  ].map((match) => match[1]);
  assert.ok(keys.length > 5);
  assert.deepEqual(COLLECTION_FEATURES.map((item) => item.key).sort(), keys.sort());
});

test("전부 수집하면 아무 말도 하지 않는다", () => {
  assert.equal(collectionNotice(DEFAULT_CONTROL), null);
  assert.equal(collectionNotice(undefined), null);
});

test("수치가 전부가 아닐 때 읽는 사람에게 말한다", () => {
  const stopped = collectionNotice({ ...DEFAULT_CONTROL, collection_enabled: false, sample_rate: 10 });
  assert.match(stopped.text, /중지/);
  assert.doesNotMatch(stopped.text, /10%/);
  const some = collectionNotice({ ...DEFAULT_CONTROL, sample_rate: 25, disabled_features: ["scroll", "vitals"] });
  assert.equal(some.severity, "warning");
  assert.match(some.text, /25%.*스크롤, 성능 지표/);
  assert.equal(collectionNotice({ ...DEFAULT_CONTROL, disabled_features: ["scroll"] }).severity, "info");
});

test("되살릴 수 없는 것을 잃을 때만 묻는다", () => {
  const stop = { ...DEFAULT_CONTROL, collection_enabled: false };
  const quarter = { ...DEFAULT_CONTROL, sample_rate: 25 };
  assert.match(confirmationFor(DEFAULT_CONTROL, stop), /되살릴 수 없/);
  assert.match(confirmationFor(DEFAULT_CONTROL, quarter), /25%/);
  assert.equal(confirmationFor(stop, DEFAULT_CONTROL), null);
  assert.equal(confirmationFor(quarter, DEFAULT_CONTROL), null);
  assert.equal(confirmationFor(DEFAULT_CONTROL, { ...DEFAULT_CONTROL, disabled_features: ["scroll"] }), null);
});
