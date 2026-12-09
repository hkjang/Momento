// 이전 기간 대비 변화. 이전 값이 0이면 비율이 정의되지 않는데, 예전에는 이를 0.0%로
// 그려서 「데이터가 처음 들어온 기간」이 「아무 변화 없음」처럼 읽혔다. 짧은 기간이
// 기본이 되면서 이전 기간이 비어 있는 일(새 사이트, 새 이벤트, 야간 배포 직후)이 잦다.
export type MetricChange =
  | { kind: "ratio"; percent: number }
  | { kind: "new" }
  | { kind: "none" };

export function metricChange(value: number, previous: number): MetricChange {
  if (!Number.isFinite(previous) || !Number.isFinite(value)) return { kind: "none" };
  if (previous === 0) return value === 0 ? { kind: "ratio", percent: 0 } : { kind: "new" };
  return { kind: "ratio", percent: ((value - previous) / Math.abs(previous)) * 100 };
}
