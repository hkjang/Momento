// 「수집 제어」의 기능 목록과, 지금 설정이 수치에 무엇을 뜻하는지 말하는 문장.
// 기능 이름의 정본은 서버의 CollectionFeatures(internal/service/collection_control.go)다.

export interface CollectionControl {
  collection_enabled: boolean;
  /** 측정하는 방문자의 비율. 이벤트의 비율이 아니다. */
  sample_rate: number;
  disabled_features: string[];
}

export const DEFAULT_CONTROL: CollectionControl = {
  collection_enabled: true,
  sample_rate: 100,
  disabled_features: [],
};

export const COLLECTION_FEATURES = [
  { key: "clicks", label: "클릭", help: "클릭, 외부 링크, 파일 다운로드" },
  { key: "scroll", label: "스크롤", help: "25·50·75·90% 도달" },
  { key: "forms", label: "양식", help: "입력 시작과 제출" },
  { key: "engagement", label: "참여 시간", help: "페이지를 실제로 본 시간" },
  { key: "errors", label: "오류", help: "스크립트 오류와 리소스 실패" },
  { key: "vitals", label: "성능 지표", help: "LCP, INP, CLS, 로딩 시간" },
  { key: "frustration", label: "불편 신호", help: "연타 클릭, 반응 없는 클릭 등" },
  { key: "search", label: "검색", help: "사이트 검색과 결과 클릭" },
] as const;

export const SAMPLE_RATES = [100, 50, 25, 10, 5, 1];

function featureNames(keys: string[]): string {
  return COLLECTION_FEATURES.filter((item) => keys.includes(item.key))
    .map((item) => item.label)
    .join(", ");
}

/**
 * collectionNotice 는 이 사이트의 수치를 읽는 모든 사람에게 보이는 문장이다.
 * 설정한 관리자와 리포트를 읽는 사람은 대개 다르고, 말하지 않으면 줄어든 수치를
 * 이용이 줄어든 것으로 읽는다. 말할 것이 없으면 null 이다.
 */
export function collectionNotice(
  control: CollectionControl | undefined,
): { severity: "warning" | "info"; text: string } | null {
  if (!control) return null;
  if (!control.collection_enabled)
    return {
      severity: "warning",
      text: "이 사이트는 수집이 중지되어 있습니다. 중지한 뒤의 방문은 어디에도 기록되지 않습니다.",
    };
  const parts: string[] = [];
  if (control.sample_rate < 100)
    parts.push(
      `방문자의 ${control.sample_rate}%만 수집하고 있습니다. 비율 지표는 그대로 읽고, 방문자·이벤트·매출 같은 합계는 실제보다 작습니다.`,
    );
  const off = featureNames(control.disabled_features);
  if (off) parts.push(`수집을 끈 항목: ${off}.`);
  return parts.length
    ? {
        severity: control.sample_rate < 100 ? "warning" : "info",
        text: parts.join(" "),
      }
    : null;
}

/** 저장하기 전에 무엇이 달라지는지 말한다. 되돌릴 수 없는 것만 묻는다. */
export function confirmationFor(
  before: CollectionControl,
  after: CollectionControl,
): string | null {
  if (before.collection_enabled && !after.collection_enabled)
    return "중지한 동안의 방문과 전환은 나중에 되살릴 수 없습니다. 서버에서 보내는 이벤트도 저장하지 않습니다.";
  if (after.collection_enabled && after.sample_rate < before.sample_rate)
    return `방문자의 ${after.sample_rate}%만 수집합니다. 나머지 방문자의 구매와 전환도 기록되지 않으며, 나중에 되살릴 수 없습니다.`;
  return null;
}
