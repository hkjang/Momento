// 기간과 비교 기간을 사람이 읽는 말로 바꾼다. 서버는 기간 경계를 UTC 순간으로 돌려주고
// (끝은 배타적), 화면은 그것을 사이트 시간대의 달력 날짜로 읽어야 한다. 앞 10글자를
// 잘라 쓰면 UTC 날짜가 나오므로, 서울 기준 12-07~12-09 기간이 「12-06 ~ 12-09」로
// 보였다 — 양의 오프셋 시간대에서는 시작일이 늘 하루 앞서 있었다.

const WEEK = 7;

/** 선택지 이름. 7의 배수인 4주까지는 주로 부른다 — 「최근 21일」보다 「최근 3주」가 읽힌다. */
export function periodLabel(days: number): string {
  if (days >= WEEK && days <= 4 * WEEK && days % WEEK === 0)
    return `최근 ${days / WEEK}주`;
  return `최근 ${days}일`;
}

function parts(value: Date, timezone: string) {
  const formatted = new Intl.DateTimeFormat("en-CA", {
    timeZone: timezone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(value);
  const pick = (type: string) =>
    formatted.find((part) => part.type === type)?.value ?? "";
  return {
    date: `${pick("year")}-${pick("month")}-${pick("day")}`,
    time: `${pick("hour")}:${pick("minute")}`,
  };
}

function safeZone(timezone?: string): string {
  if (!timezone) return "UTC";
  try {
    new Intl.DateTimeFormat("en-CA", { timeZone: timezone });
    return timezone;
  } catch {
    return "UTC";
  }
}

/** 시작(포함)과 끝(배타) 순간을 사이트 시간대의 「시작일 ~ 마지막 날」로. */
export function rangeLabel(from: string, to: string, timezone?: string): string {
  const zone = safeZone(timezone);
  const start = new Date(from);
  const end = new Date(to);
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime()))
    return `${from.slice(0, 10)} ~ ${to.slice(0, 10)}`;
  return `${parts(start, zone).date} ~ ${parts(new Date(end.getTime() - 1), zone).date}`;
}

/**
 * 비교 기간. 진행 중인 기간과 비교할 때 서버는 이전 기간을 같은 시점에서 자르므로
 * (partial), 그때는 끝을 날짜가 아니라 시각까지 적고 그렇게 자른 이유를 덧붙인다.
 */
export function comparisonLabel(
  previousFrom: string,
  previousTo: string,
  partial: boolean | undefined,
  timezone?: string,
): string {
  if (!partial) return `비교 기간 ${rangeLabel(previousFrom, previousTo, timezone)}`;
  const zone = safeZone(timezone);
  const start = new Date(previousFrom);
  const end = new Date(previousTo);
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime()))
    return `비교 기간 ${rangeLabel(previousFrom, previousTo, timezone)}`;
  const last = parts(end, zone);
  return `비교 기간 ${parts(start, zone).date} ~ ${last.date} ${last.time} (지금과 같은 시점까지)`;
}

/** 추이 차트의 축 이름. 시간 단위(2026-12-07T14:00)는 「12-07 14시」, 날짜는 「12-07」. */
export function trendBucketLabel(bucket: string): string {
  const hourly = /^\d{4}-(\d{2}-\d{2})T(\d{2}):\d{2}$/.exec(bucket);
  if (hourly) return `${hourly[1]} ${hourly[2]}시`;
  return bucket.length >= 10 ? bucket.slice(5, 10) : bucket;
}
