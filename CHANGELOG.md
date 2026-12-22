# Changelog

## v0.34.69

- **스크립트를 심은 서비스가 느려지던 원인을 tracker에서 없앴습니다.** 스크롤 이벤트마다 레이아웃을 강제로 계산했고, 이벤트마다 `localStorage`에 여러 번 동기로 썼으며, 클릭 뒤 1.2초 동안 문서 전체의 변경을 기록했습니다. 스크롤 확인은 최대 0.25초에 한 번으로 줄이고, 저장은 전송할 때 한 번 하며, 변경 감시는 첫 변경에서 끝냅니다. 6,000행 화면에서 스크롤과 클릭을 재생하면 tracker가 쓰는 메인 스레드 시간이 약 1.2초에서 0.05초가 됩니다(Chromium, CPU 4배 감속. 이전 값에는 앞당겨 일어난 레이아웃 계산이 포함됩니다).
- **Collector가 느리거나 멈춰도 서비스의 연결을 차지하지 않습니다.** 동시에 여는 요청은 1개, 제한 시간 10초이고, 실패하면 5초부터 5분까지 간격을 늘립니다. 이전에는 큐가 10건을 넘으면 이벤트마다 새 요청을 열었습니다.
- **다른 Origin으로 보낼 때 프리플라이트 요청이 없습니다.** 이미 배포된 이전 tracker를 위해 서버도 프리플라이트 응답을 2시간 캐시하게 합니다. `tracker.js`는 1시간, 콘솔의 해시된 파일은 1년 캐시합니다.
- 반복 오류는 페이지당 30건(같은 메시지 5건)까지 보고하고, 주소가 그대로인 `replaceState`는 페이지뷰로 세지 않습니다. **해당하는 서비스는 `error`와 `page_view` 건수가 줄어듭니다.**
- 거절되는 이벤트 하나가 뒤의 모든 전송을 막던 문제를 고쳤습니다. 거절된 것만 버리고 `collection_dropped`로 셉니다. 페이지를 떠날 때 10건만 보내던 것을 모두 보내고, 최종 LCP·CLS·INP가 마지막 전송보다 늦게 기록되어 유실되던 순서를 바로잡았습니다.
- Collector API: 데이터베이스 장애는 400·404 대신 503(`COLLECTOR_UNAVAILABLE`), 등록되지 않은 환경은 400 대신 404(`UNKNOWN_ENVIRONMENT`)로 답합니다.
- **v0.34.68 결함 수정:** 정기 배달의 개요·인사이트가 진행 중인 기간을 이전 기간 전체와 비교해 화면과 증감률이 달랐습니다. 배달도 같은 시점까지 비교합니다.

## v0.34.68

- **분석 기간에 3일·4일·1주·2주·3주·4주를 더하고 기본을 최근 3일로 바꿨습니다.** 개요·유입/페이지/이벤트 리포트·방문자 인사이트·검색·Frustration·Experience·AI 분석·이커머스·Workspace Roll-Up 이 3일로 열립니다. 30·90일과 직접 선택은 그대로이며, 고른 기간은 주소(`?days=`)에 남습니다. 사이트 정책(`max_exact_days`)이 허용하지 않는 기간은 목록에 나오지 않습니다.
- **진행 중인 기간은 같은 시점까지 비교합니다.** 오늘 14시에 최근 3일을 보면 이전 3일도 셋째 날 14시까지만 셉니다. 예전에는 하루가 덜 찬 기간을 꽉 찬 이전 기간과 비교해 짧은 기간일수록 매일 아침 급감처럼 보였습니다. 개요·방문자 인사이트·MCP·플랫폼 분석에 적용되며, 응답에 `previous_from`·`previous_to`·`comparison_partial` 이 실리고 도구 모음에 실제 비교 구간이 표시됩니다. 채널 인사이트도 같은 비교 구간을 씁니다.
- **7일 이하 기간의 사용 추이를 한 시간 단위로 그립니다.** 3일을 하루 단위로 그리면 점 세 개뿐이었습니다. 활동이 없던 시간·날은 0으로 채워 야간 공백과 장애 구간이 보입니다. API 는 `granularity=hour|auto` 를 줄 때만 시간 단위로 답하고(콘솔은 `auto`), 기본은 지금처럼 일 단위입니다. 일 단위 추이도 빈 날을 0으로 채웁니다.
- **기간 표기를 사이트 시간대 날짜로 고쳤습니다.** 방문자 인사이트 화면과 Markdown 요약이 UTC 날짜를 잘라 써서 서울 사이트의 시작일이 하루 앞서 보였습니다. 이커머스 화면의 고정 「최근 30일」 표시는 실제 선택한 기간으로 바뀝니다.
- **이전 기간이 0이면 「0.0%」 대신 「새로 발생 · 이전 기간 0」으로 표시합니다.** 데이터가 처음 들어온 기간이 「변화 없음」처럼 읽혔습니다.
- 조회 시간 초과 안내의 「기간 줄이기」는 절반 이하의 선택지를 제안합니다(30일 → 2주, 2주 → 1주).
- 데이터베이스 스키마와 설정 항목은 바뀌지 않았습니다.

## v0.34.67

- **콘솔 의존성의 보안 권고 12건(critical 1·high 3 포함)을 없앴습니다.** v0.34.66 을 올린 직후 CI 의 콘솔 `npm audit` 이 새로 공개된 권고로 실패했습니다. 콘솔 번들에 실리는 `react-router-dom` 을 7.18.2 → 7.18.7(meta refresh XSS, open redirect, Origin 검증 CSRF 우회, `matchPath` ReDoS 등), `zod` 를 4.1.5 → 4.6.7(제약 걸린 큰 컬렉션 검증 시 메모리 고갈)로 올렸고, 빌드 도구 `vite` 를 7.3.6 → 7.3.8, `typescript-eslint` 를 8.48.0 → 8.75.0 으로 올렸으며 잠금 파일의 `cross-spawn`·`minimatch` 를 갱신했습니다.
- v0.34.66 의 적재 성능 개선과 보안 조치(감사 IP, 응답 헤더, 유휴 트랜잭션 제한, Go 1.26.12, chi v5.3.0)를 모두 포함합니다. **v0.34.66 대신 이 버전을 설치하십시오.**
- 서버 코드, API, 데이터베이스 스키마(마이그레이션 019 는 v0.34.66 과 같습니다), 설정 항목은 v0.34.66 과 같습니다.

## v0.34.66

- **이력이 쌓일수록 적재가 느려지던 원인을 없앴습니다.** `user_id` 를 실은 Event 하나마다 Worker 가 사이트 전체를 읽는 문장 세 개를 실행했습니다 — 연결 사용자 전파 UPDATE 가 바뀐 것이 없어도 방문자의 모든 요약 행을 다시 썼고, `daily_site_visitors`·`daily_site_sessions` 에는 `(site_id, visitor_id)` 로 시작하는 인덱스가 없어 매번 일별 행 전체를 순차 스캔했으며, 고아 프로필 정리가 사이트의 `identified_users` 전체를 anti-join 했습니다. 이제 연결이 그대로면 전파를 건너뛰고, 바뀌었을 때만 다른 이름을 적은 행을 고치며, 떠난 사용자 한 명만 정리합니다. 200만 Event 사이트에서 식별 Event 처리량이 **초당 3건에서 약 340건**이 되었습니다.
- **수집 요청이 Worker 의 batch 가 끝나기를 기다리지 않습니다.** Collector 와 Worker 가 같은 `data_quality_daily` 카운터 행을 갱신하는데, Worker 가 batch 의 첫 Event 부터 commit 까지 그 행 잠금을 쥐고 있어 백로그가 클수록 `POST /collect/v1/events` 가 느려졌습니다. Worker 는 카운터를 메모리에 모았다가 commit 직전에 한 번씩 쓰고, Collector 는 Event 마다가 아니라 Event 이름마다 한 번 씁니다. 두 쪽 모두 정해진 순서로 잠가 교착을 만들지 않습니다.
- Worker 가 꽉 찬 batch(100건) 뒤에는 다음 100ms tick 을 기다리지 않고 이어서 처리합니다. 요약 upsert 일곱 개를 한 번의 왕복으로 보내고, batch 안에서 이미 기록한 cardinality 값과 전환 정의는 다시 묻지 않습니다.
- 지연 Event 재집계(`late_event`)가 하루치를 다시 만들 때 사이트 전체 이력을 세 번 읽던 것을 그 날의 시간 범위로 좁혔고, Frustration·Search 보고서의 대상 집단 집계는 그 보고서가 쓰는 Event 만 읽습니다(결과는 같습니다).
- **마이그레이션 `019_ingest_indexes.sql`** 이 인덱스 네 개를 만듭니다. 기동 시 자동으로 적용되며, 일별 요약 테이블이 큰 설치에서는 첫 기동이 인덱스 생성 시간만큼 길어지고 그동안 해당 테이블 쓰기가 대기합니다.
- **보안:** 감사 기록 54곳이 로그인과 같은 신뢰 프록시 인식 판독기로 접속자 IP 를 적습니다(`trusted_proxy_cidrs` 가 비어 있으면 값은 같습니다). `/api/` 응답에 `Cache-Control: no-store`, 콘솔에 `Cross-Origin-Opener-Policy: same-origin`, TLS 요청에만 HSTS 를 보냅니다. 연결마다 `idle_in_transaction_session_timeout = 10min` 을 겁니다. Go toolchain·빌더 이미지를 1.26.12 로 올려 GO-2026-6859(HTTP/1 서버 크래시)를, 라우터 `go-chi/chi` 를 v5.3.0 으로 올려 그 권고 네 건을 없앴습니다.
- 화면 구성, API 의 요청·응답 본문, 설정 항목은 바뀌지 않았습니다.

## v0.34.65

- **리버스 프록시 뒤에서 로그인 속도 제한이 설치 전체를 한 덩어리로 세던 것을 고쳤습니다.** `login` 핸들러가 제한 키에 원시 `RemoteAddr` 판독기 `clientIP(r)` 를 써서, 안내된 nginx 배치에서는 모든 로그인 시도가 **프록시 주소 하나**로 묶였습니다 — `newRateLimiter(10)` 의 분당 10회가 IP 별이 아니라 설치 전체의 합계가 되어, 한 사람의 실패 10번이 전 직원의 로그인을 1분간 429 `RATE_LIMITED` 로 막는 한편 개별 출처에 대한 brute-force 제한으로는 동작하지 않았습니다. 이제 collector 와 같은 신뢰 프록시 인식 `s.clientIP(r)` 를 씁니다. `docs/ADMIN_GUIDE.md` 가 이 429 에 대해 안내해 온 「프록시 뒤에서 모든 사용자가 한 IP로 보이면 `trusted_proxy_cidrs` 를 설정합니다」가 이 릴리스에서 처음으로 사실이 됩니다.
- **`login`·`login.failed` 감사 기록이 프록시가 아니라 실제 접속자를 적습니다.** 같은 원인으로 두 감사 행의 `client_ip` 에 프록시 주소만 남아, 로그인 실패 추적이 「어디서 들어온 시도인가」에 답하지 못했습니다. 핸들러 첫 줄에서 `ip := s.clientIP(r)` 를 한 번 계산해 제한 키와 두 감사 기록이 같은 값을 쓰게 했습니다 — 세 자리에서 따로 부르는 동안에는 언제든 다시 어긋날 수 있었습니다. 이미 저장된 행은 추정값으로 덮어쓰지 않습니다.
- **`trusted_proxy_cidrs` 가 비어 있으면(기본값 `[]`) 동작은 한 비트도 달라지지 않습니다.** 신뢰 대역이 없으면 `s.clientIP` 는 `X-Forwarded-For` 를 무시하고 원시 `RemoteAddr` 을 돌려주므로 이전과 같은 값입니다. 반대로 신뢰 대역을 실제 프록시보다 **넓게** 적어 둔 설치에서는 신뢰된 범위에서 오는 요청이 헤더를 바꿔 제한을 우회할 수 있습니다 — 이 릴리스가 만든 성질이 아니라 그 설정이 collector 의 속도 제한과 쿠키 `Secure` 판정에 대해 이미 갖고 있던 성질이며, 로그인이 합류하면서 영향 범위가 넓어진 것입니다. 올리기 전에 그 설정에 실제 프록시 대역만 적혀 있는지 확인하십시오.
- 두 판독기는 역할이 달라 **통합하거나 이름을 바꾸지 않았습니다** — 원시 `clientIP` 는 `s.clientIP`·`requestSecure` 자신이 쓰는 단계입니다. 로그인 외의 감사 호출 55 곳(10 파일)은 같은 결함이 남아 있으며, 한 번에 묶지 않고 뒤 회차에서 파일 단위로 옮깁니다.
- 검증은 손으로 만든 핸들러가 아니라 `s.Handler()` 가 등록한 실제 라우트 `POST /api/v1/auth/login` 으로 했고, 감사 IP 는 실제 PostgreSQL 의 `audit_logs.client_ip` 를 읽어 확인했습니다. 빌드한 프로덕션 이미지를 PostgreSQL 17 과 함께 기동해 한도가 전달된 클라이언트별로 세어지는 것(A 가 429 인 직후 B 는 401)과 `login`·`login.failed` 행이 전달된 클라이언트를 적는 것을 직접 측정했습니다. 화면 구성, API 의 요청·응답 모양, 데이터베이스 스키마, 설정 항목은 바뀌지 않았습니다.

## v0.34.64

- **CI 가 돌리는 게이트를 밀기 전에 로컬에서 그대로 돌리는 `make verify` 를 만들었습니다.** 빠른 루프용 `make test` 에는 `-race`·`govulncheck`·`npm ci`·`npm audit`·SDK 의 `npm run build` 가 하나도 없어, 로컬에서 녹색을 보고 올린 커밋이 CI 에서 빨간불을 만났습니다 — 이 저장소가 겪은 verify-failed 두 건(`golang.org/x/text` 권고, 표준 라이브러리 권고 10건)이 모두 `govulncheck` 단계였고, 그 단계는 `make test` 에 아예 없었습니다. `verify:` 타깃은 `.github/workflows/ci.yml` 의 `test` job 이 돌리는 다섯 명령을 **같은 글자·같은 순서**(Go → SDK → 콘솔)로 실행합니다.
- **`make test` 는 한 글자도 바꾸지 않았습니다.** 빠른 루프는 빠른 루프로 남겨 두고, 밀기 전 검사만 새 타깃으로 분리했습니다.
- **두 선언이 어긋나면 테스트가 실패합니다.** `internal/version/buildgates_test.go` 는 `toolchain_test.go` 의 go.mod↔Dockerfile 짝 맞추기와 같은 방식으로, 「게이트가 최신인가」가 아니라 「ci.yml 과 Makefile 이 여전히 일치하는가」를 봅니다 — ci.yml 의 `run:` 단계 개수가 표의 항목 수와 다르면 실패하고, 각 항목의 CI 명령이 ci.yml 에 있는지와 로컬 명령이 `verify` 레시피 안에 그 순서로 있는지를 양쪽으로 확인합니다. `docker build` 는 `--build-arg` 값이 의도적으로 달라 면제로 적고 이유를 주석에 남겼습니다.
- 이 테스트는 텍스트만 읽으므로 `make verify` 가 통과한다는 것까지 증명하지는 않습니다. 그래서 이번 회차에 실제로 끝까지 한 번 돌려 exit 0 을 확인했습니다. `make verify` 의 녹색이 CI 의 녹색을 보장하지도 않습니다 — DSN 없이는 데이터베이스 통합 테스트가 건너뛰어지며(측정 120건), CI 는 `postgres:17-alpine` 서비스를 띄워 `MOMENTO_TEST_POSTGRES_DSN` 을 줍니다. 주석에 그대로 적어 두었습니다.
- 서비스·콘솔·SDK 코드, API 계약, 데이터베이스 마이그레이션, 설정 항목, `.github/workflows/*.yml` 은 바뀌지 않았습니다. **운영자가 할 일도, 화면에서 달라지는 것도 없습니다.**

## v0.34.63

- **「망 대역 추가」가 호스트 비트 켜진 CIDR 에 500 으로 답하던 것을 고쳤습니다.** `createNetwork` 가 `net.ParseCIDR` 이 이미 계산해 둔 대역을 버리고 사용자가 적은 글자를 `cidr cidr NOT NULL` 컬럼에 그대로 넣었습니다. PostgreSQL 의 `cidr` 타입은 넷마스크 오른쪽에 비트가 켜진 값을 거절하므로(SQLSTATE 22P02), `net.ParseCIDR` 이 통과시키고 화면(`cidrRule.ts`, v0.34.58)도 막지 않는 `10.20.30.1/24` 가 500 `NETWORK_CREATE_FAILED` 와 pgx 원문으로 돌아왔습니다. 이제 새 `normalizeCIDR` 의 결과를 INSERT 와 감사 기록에 넘겨, 사용자가 말한 뜻 그대로(`10.20.30.1` 이 속한 `10.20.30.0/24`) 저장됩니다. 400 `INVALID_CIDR` 의 판정 범위·코드·메시지는 그대로입니다.
- **그 정규화가 IPv4-mapped IPv6 대역을 IPv4 로 접어 넓히던 것을 막았습니다.** `(*net.IPNet).String()` 은 `::ffff:a.b.c.d` 표기를 IPv4 점표기로 접으면서 넷마스크의 96 비트를 같이 지워 `::ffff:0:0/96` 을 `0.0.0.0/0` 으로, `::ffff:10.0.0.0/104` 를 `10.0.0.0/8` 로 바꿔 놓습니다. 저장값만 틀리는 것이 아니라 collector 의 `$1::inet <<= cidr` 판정이 달라져 — `203.0.113.9` 는 `::ffff:0.0.0.0/96` 에 안 걸리지만 `0.0.0.0/0` 에는 걸립니다 — 엉뚱한 IPv4 방문자가 그 망으로 분류됩니다. 넷마스크가 128 비트 폭이면 `net/netip` 으로 직접 글자를 만들어 사용자가 적은 주소 체계를 유지하고, 호스트 비트만 그 체계 안에서 깎습니다.
- 이 정규화는 「망 대역 추가」 경로 하나만 씁니다. 다른 핸들러와 `trusted_proxy_cidrs` 설정 경로는 각자의 계약이 있어 건드리지 않았습니다. 회귀 테스트는 `internal/httpapi/network_cidr_test.go` 에 있고, 실제 PostgreSQL 에 저장된 글자까지 확인합니다.
- 콘솔·SDK 코드 변경과 데이터베이스 마이그레이션, 워크플로 파일 변경은 없습니다.

## v0.34.62

- **운영자에게 가는 바이너리를 만드는 Go 버전을 1.26.7에서 1.26.9로 올렸습니다.** `govulncheck`가 `net/http`·`net/textproto`·`crypto/tls`에 올라온 표준 라이브러리 권고 10건(`GO-2026-6603`·`6605`·`6607`·`6608`·`6609`·`6610`·`6611`·`6612`·`6613`·`6617`)으로 실패하고 있었습니다. 전부 `go1.26.7`에서 발견되어 `go1.26.9`에서 고쳐진 것이라 올릴 대상은 의존성 패키지가 아니라 toolchain 자체였습니다.
- `go.mod`의 `toolchain`과 `Dockerfile`의 빌더 이미지를 **함께** 올렸습니다. `go.mod`만 올리면 `actions/setup-go`가 읽는 값이 바뀌어 CI는 녹색이 되지만, 릴리스 이미지는 여전히 `golang:1.26.7`로 컴파일되어 권고가 짚은 코드가 그대로 배포됩니다.
- 그 반쪽 수정을 막는 회귀 테스트 `internal/version/toolchain_test.go`가 추가되었습니다. 판정 기준은 "toolchain이 최신인가"가 아니라 **"두 선언이 일치하는가"**이며, 한쪽만 고쳤을 때에만 실패합니다.
- 언어 버전 지시자 `go 1.26.0`은 요구 최소 버전이고 이번 권고와 무관하므로 그대로 두었습니다. 서버·API·콘솔 동작 변경과 데이터베이스 마이그레이션, 워크플로 파일 변경은 없습니다.

## v0.34.61

- **「JSON Schema」 칸이 저장을 누르기 전에 JSON 구문 오류를 말합니다.** 콘솔 관리 화면의 Event Schema 카드에서 깨진 JSON을 입력하면 칸 아래에 중괄호·대괄호의 짝, 쉼표 위치, 겹따옴표를 확인하라는 한국어 안내가 나오고 「저장」이 비활성화됩니다. 이전에는 저장을 누른 뒤 뮤테이션의 `JSON.parse`가 실패해야 안내를 읽을 수 있었습니다. 새 순수 모듈 `schemaTextRule.ts`의 `JSON_SCHEMA_RULE`을 칸 아래 안내와 저장 실패 Alert이 함께 읽습니다.
- 빈 칸·공백만 있는 값도 저장을 막되 오류 색은 쓰지 않고, 규격을 비워 둘 때는 `{}`를 적으라고 안내합니다. 올바른 JSON에는 평상시 설명을 보여 줍니다. 판정은 저장 시 쓰는 것과 같은 `JSON.parse`의 구문 검사이며, `{}`·`null`·배열·문자열·숫자 등 파싱 가능한 값은 통과시킵니다. 서버의 타입·규격 검증과 요청 본문은 바뀌지 않습니다.
- Go 의존성 `golang.org/x/text`를 v0.39.0에서 v0.41.0으로 갱신해 `GO-2026-6629`로 막힌 `govulncheck`를 해결한 변경을 포함합니다. 함께 `golang.org/x/sync`가 v0.21.0에서 v0.22.0으로 갱신되었습니다.
- 콘솔 회귀 테스트 11건이 추가되었습니다(248 → 259건). 서버·API 동작 변경과 데이터베이스 마이그레이션은 없습니다.

## v0.34.60

- **보존 정책 다섯 칸이 저장을 누르기 전에 허용 범위를 말합니다.** 지난 릴리스가 고친 것은 **실패한 뒤에 뜨는 문장**이었고, 이번에는 같은 폼에서 그 실패 자체를 저장 전에 알립니다. 허용 범위의 정본은 서버의 `validateRetention`(`internal/httpapi/advanced_analytics.go:80-97`)인데 같은 숫자가 세 곳에 따로 적혀 있어 **두 칸은 helperText 가 범위를 아예 말하지 않았습니다** — 「Session 요약 (개월)」 은 요약의 뜻만, 「Aggregation (개월)」 은 무기한의 뜻만 적어, 읽는 사람은 저장을 눌러 400 을 받은 뒤에야 1~120 을 읽었습니다. 이제 다섯 칸이 모두 자기 범위를 칸 아래에 먼저 적습니다(`1~120개월`·`1~1200개월`·`1~168시간`·`1~90일`).
- **안내와 저장 실패 문장이 같은 상수에서 나옵니다.** 새 순수 모듈 `web/src/pages/retentionRule.ts` 가 범위·라벨·단위를 화면에서 한 번만 적습니다(`cidrRule.ts`·`passwordRule.ts` 와 같은 자리). helperText·저장 실패 Alert(`describeRetentionError`)·칸의 label 이 모두 이 상수를 읽으므로 세 문장이 갈라질 수 없고, Alert 이 화면에 없는 칸을 가리키는 일이 구조적으로 생기지 않습니다. 기존 설명 문장(「Realtime (시간)」 의 '현재 적용되지 않습니다', 「Aggregation (개월)」 의 사람 단위 기록 경고)은 그대로 두고 범위만 앞에 붙였습니다.
- **비울 수 없는 네 칸을 지우면 `Number("")` 가 0 을 만들어 그대로 저장되던 것을 막습니다.** 정수 판정이 범위 판정보다 앞에 있습니다 — 서버의 다섯 필드는 `int`·`*int` 라 `1.5` 는 범위에 닿기도 전에 JSON 디코딩에서 떨어집니다. 글자 입력을 가로막거나 「보존 정책 저장」 을 닫지는 않습니다: 서버가 범위의 정본이고 화면은 그 거울입니다. 경계값과 빈 「Aggregation (개월)」 은 그대로 실려 가며 전송되는 요청 본문은 바뀌지 않습니다.
- **SDK 의 `npm test` 가 상위 경로의 Node 에 가려지지 않습니다.** npm 은 lifecycle 스크립트의 PATH 에 상위 디렉터리의 `node_modules/.bin` 을 모두 앞에 붙이므로, 맨 `node` 였던 `sdk/package.json` 의 `test` 가 npm 자신을 돌리는 Node 가 아닌 그쪽으로 해석돼 `ERR_UNKNOWN_FILE_EXTENSION ".ts"` 로 떨어졌습니다. v0.34.53 이 콘솔 쪽을 같은 방식으로 고쳤는데 SDK 는 남아 있던 자리입니다. 이제 `${npm_node_execpath:-node}` 를 쓰고 회귀 가드를 `sdk/test/testCommand.test.mjs` 에 두었습니다. 게이트를 느슨하게 한 것은 없습니다.
- 콘솔 테스트 14건(234 → 248건), SDK 테스트 2건(27 → 29건)이 추가되었습니다.
- 서버·API 변경과 데이터베이스 마이그레이션은 없습니다. 보존기간의 허용 범위와 저장 성공 흐름은 그대로입니다.

## v0.34.59

- **보존 정책을 저장하다 실패하면 고칠 칸과 허용 범위를 한국어로 말합니다.** 다섯 숫자 입력칸의 저장 실패에 화면에 없는 영문 컬럼명(`raw_event_months` 등)이 그대로 표시되던 문제를 고쳤습니다. `describeRetentionError`가 서버의 `INVALID_RETENTION` 문장에서 항목을 찾아 「Raw Event (개월)」·「Session 요약 (개월)」·「Aggregation (개월)」·「Realtime (시간)」·「Debugger / Dead Letter (일)」을 화면 라벨 그대로 부릅니다. 개월·시간·일 단위와 Aggregation의 빈 값 허용도 안내합니다.
- **저장 장애는 한국어 안내를 먼저 보여 주고 서버 원문은 상세에 남깁니다.** `RETENTION_SAVE_FAILED`를 중복 정책이라고 단정하지 않습니다. 알려진 다섯 항목에 없는 `INVALID_RETENTION`은 중립 안내로 되돌리고 원문을 보존합니다. 사이트를 찾지 못하면 새로 고침을 권하며 요청 본문·전송 오류에는 기존 공용 문장을 재사용합니다.
- 콘솔 잠금 파일의 `source-map-js`를 1.2.1에서 1.2.2로 갱신했습니다. 보존 정책 오류 안내 회귀 테스트 11건을 추가했습니다(223 → 234건).
- 서버·API 변경과 데이터베이스 마이그레이션은 없습니다. 기존 보존기간 범위와 저장 성공 흐름은 그대로입니다.

## v0.34.58

- **「망 대역 추가」 의 CIDR 칸이 틀린 표기를 보내기 전에 걸러 냅니다.** 앞의 네 릴리스가 고친 것은 **실패한 뒤에 뜨는 문장**이었고, 이번에는 같은 폼에서 그 실패 자체를 없앱니다. 「CIDR」 칸은 콘솔에서 CIDR 을 손으로 적는 유일한 칸인데 「추가」 가 `!form.name || !form.cidr` 로 **빈 칸만** 막아, `10.20.30`(비트 수 없음)·`10.20.30.0/33`(범위 밖)·`10.20.30.0/abc`(숫자 아님)·`1.2.3.4.5/24`(옥텟 5개)는 모두 네트워크를 한 번 왕복하고 서버의 400 `INVALID_CIDR`(`internal/httpapi/admin.go:812` `net.ParseCIDR`)을 받아야 알 수 있었습니다 — **칸 바로 위 placeholder 에 올바른 모양이 이미 떠 있는데도** 그랬습니다. 이제 새 순수 모듈 `web/src/pages/cidrRule.ts` 의 `judgeCIDR` 가 폼에서 판정해 「추가」 를 닫고 왜 막혔는지를 칸 아래에 한국어로 보입니다.
- **안내 문장의 정본을 하나로 모았습니다.** 올바른 표기를 설명하는 문장은 지금까지 `adminErrors.ts` 의 `describeNetworkError` **안에만** 있어서, 사용자는 **틀린 뒤에만** 올바른 표기법을 읽을 수 있었습니다. `cidrRule.ts` 가 그 문장을 `CIDR_RULE` 로 내보내고 폼의 helperText 와 `INVALID_CIDR` 의 Alert 이 같은 상수를 읽습니다 — 두 곳이 같은 말을 하는 것이 누가 양쪽을 다 고치기로 기억하는 일이 아니라 구조상 참입니다(`PASSWORD_RULE` 선례). 칸 아래에는 늘 읽을 거리가 있습니다: 막혔으면 이유, 아니면 알아 둘 것, 그것도 없으면 규칙 자체.
- **화면이 서버보다 좁아지지 않게 했습니다.** 차단은 `net.ParseCIDR` 이 **확실히 거절하는** 값만 합니다 — 화면이 더 엄격해지면 서버가 받아 줄 값을 넣을 방법이 사라집니다. 호스트 비트가 켜진 `10.20.30.1/24` 는 ParseCIDR 이 통과시키므로 막지 않고 오류 색도 쓰지 않으며 계산한 시작 주소만 중립 안내로 보입니다(Postgres `cidr` 컬럼이 이 값을 어떻게 다루는지는 **데이터베이스로 재현하지 못했으므로** 아무 주장도 하지 않습니다). IPv6 본문과 IPv4 주소의 선행 0 도 통과시킵니다. **비트 수의 선행 0**(`/024`·`/00000000024`)은 Go 로 29개 값을 실제로 넣어 보고 ParseCIDR 이 **통과시킨다**는 것을 확인했기에, 정규식으로 모양을 보지 않고 서버의 `dtoi` 와 같이 십진수 **값**으로 읽습니다 — 기억에 기댔으면 바로 여기서 화면이 서버보다 좁아졌을 자리입니다.
- **'막힘' 과 '오류 색' 을 갈라 두었습니다.** `10.20.30` 처럼 아직 적는 중일 수 있는 미완성 입력은 버튼만 닫고 빨간색을 쓰지 않습니다. 폼을 열자마자 빨간 글씨가 보이는 일도 없습니다.
- `web/test/cidrRule.test.mjs` 가 이 성질을 고정합니다(211 → 223건). 순수 함수 테스트에 더해 ① **부분집합 증명** — 890개 생성 코퍼스(중복 제거 888개)를 Go `net.ParseCIDR` 과 `judgeCIDR` 양쪽에 돌려 화면이 막은 727건 중 서버가 받아 줄 값이 하나도 없음을 확인했고(위반 0건), ② **실제 프로덕션 배선** — `npm run build` 의 dist 를 `/api/v1/me`·`/api/v1/sites`·`/api/v1/networks` 를 흉내 낸 임시 서버에 올리고 headless Chrome 으로 `/admin?section=networks` 의 칸을 채워 「추가」 를 눌러 버튼 `disabled`·helperText DOM·`Mui-error` 색·**서버에 도달한 POST 건수**를 읽었습니다(네 값 모두 POST 0건, `10.20.30.1/24` 는 1건이 적은 값 그대로 전송). 변경을 되돌린 대조에서는 같은 하네스가 20건 실패하고 POST 가 5건 도달합니다. `INVALID_CIDR` 문장을 글자 그대로 묶은 기존 단언(`adminErrors.test.mjs:619`)은 한 글자도 고치지 않고 통과합니다.
- 바꾼 것은 프로덕션 3파일과 테스트 1파일입니다. 서버는 손대지 않았습니다(`admin.go` 가 검증의 정본). 설정 화면의 「신뢰할 Reverse Proxy CIDR」 은 다른 엔드포인트의 다른 검사라 포함하지 않았습니다. Go·API 변경과 데이터베이스 마이그레이션은 없습니다.

## v0.34.57

- **Event Schema 를 저장하다 실패하면 무엇을 고칠지 한국어로 말합니다.** 앞의 세 릴리스가 고친 것은 서버 영문이었지만 이번 것은 **브라우저 엔진의 문장**입니다 — 네 폼 중 유일하게 가장 흔한 실패가 서버에 닿지조차 않습니다. 「JSON Schema」 칸은 다섯 줄짜리 자유 입력이고 `save` 뮤테이션이 `mutationFn` **안에서** `JSON.parse(form.schemaText)` 를 평가하므로, 한 글자만 깨져도 요청이 만들어지기 전에 V8 이 던지고 react-query 가 그 **동기** throw 를 `save.error` 에 담아 Alert 이 `Unexpected token '}', "{"properties": }" is not valid JSON` 를 그대로 띄웠습니다. 화면에 자유 입력 칸이 셋인데 엔진의 문장은 그중 어느 것도 가리키지 않았습니다. 서버까지 간 실패도 같았습니다 — `upsertEventDefinition`(`internal/httpapi/admin.go:1395-1446`)이 `INVALID_MODE` 의 영문과 `DEFINITION_SAVE_FAILED` 의 `err.Error()` 를 돌려주므로 pgx 원문이 브라우저까지 흘렀습니다. 이제 `web/src/pages/adminErrors.ts` 의 새 `describeEventDefinitionError` 가 「짝·쉼표를 확인하고 키와 문자열 값은 겹따옴표로 감싸세요, 비울 때는 `{}`」 처럼 고칠 것을 말하고 **어느 칸인지를 이름으로** 가리킵니다. 모르는 코드는 서버 메시지로 되돌아갑니다.
- **JSON 구문 분기는 `switch` 앞에 둡니다.** 이 에러에는 `code` 가 **없어** 코드만 보고 분기하면 `default` 로 떨어져 엔진의 영문이 그대로 나갑니다. 판정은 `error instanceof SyntaxError` 로 하고, 메시지 패턴 `/JSON/` 은 **`code` 가 없을 때만** 보는 보조로 뒀습니다 — 코드가 붙은 서버 거절의 메시지에 'JSON' 이 들어 있어도 구문 분기가 가로채지 않는 것까지 단언합니다.
- **500 은 원인을 말하지 않습니다.** `DEFINITION_SAVE_FAILED` 의 문구를 중립으로 뒀습니다. 이 500 은 **여섯 자리**가 함께 쓰고(Begin·INSERT·버전 조회·두 Exec·Commit), INSERT 가 `site_key` 로 사이트를 고르므로 맞는 사이트가 없으면 0행 삽입 → `pgx.ErrNoRows` 로 같은 500 이 되어 DB 장애와 가를 표지가 없습니다. 특히 **'이미 등록된 이벤트' 라고 설명하지 않습니다** — INSERT 에 `ON CONFLICT(site_id,name) DO UPDATE` 가 붙어 이름 중복은 거절이 아니라 갱신으로 흡수되므로 중복이라 말했다면 거짓입니다. 데이터베이스로 재현하지 않았으므로 원인을 특정하지 않았습니다. 서버 원문은 지우지 않고 앞의 세 Alert 과 같은 모양의 detail caption 으로만 남깁니다.
- `describeUserError`·`describeSiteError`·`describeNetworkError` 와 **합치지 않았습니다.** `upsertEventDefinition` 은 자기 코드 셋을 답하고 고쳐야 할 칸이 다릅니다. 대신 에러에서 코드·메시지를 읽어내는 `refusal` 하나만 네 경로가 공유합니다. 공용 상수 `UNREADABLE_PAYLOAD`·`LOST_REQUEST`·`PASS_TO_ADMIN` 은 재사용만 하고 문장은 그대로 뒀습니다 — 기존 단언들이 글자 그대로 묶고 있어 통과가 곧 불변의 증명입니다.
- `web/test/adminErrors.test.mjs` 가 이 성질을 고정합니다(199 → 211건). 순수 함수 테스트에 더해 **실제 프로덕션 배선**을 확인했습니다 — `npm run build` 의 dist 를 `/api/v1/me`·`/api/v1/sites`·`/api/v1/event-definitions` 를 흉내 낸 임시 서버에 올리고 headless Chrome 으로 `/admin?section=schemas` 의 「JSON Schema」 칸을 채워 「저장」 을 눌러 Alert DOM 을 읽었습니다(에러 객체는 대역이 아니라 앱 자신이 만든 진짜 `SyntaxError` 와 `api()` 가 HTTP 응답에서 만든 진짜 `APIError`). 19개 확인 전부 기대대로였고, 고치기 전 dist 로 같은 하네스를 돌리면 17건이 실패했습니다. '요청이 가기 전에 던져진다' 는 진단도 함께 증명했습니다 — 깨진 JSON 으로 「저장」 을 누른 뒤 **서버에 도달한 POST 가 0건**이었습니다.
- 바꾼 것은 프로덕션 2파일과 테스트 1파일입니다. 서버는 손대지 않았습니다(`admin.go` 가 검증의 정본). 나머지 Alert 세 곳(설정 저장·보존 정책·dimensions)은 각각 다른 핸들러의 코드 집합이라 이번에 포함하지 않았습니다. Go·API 변경과 데이터베이스 마이그레이션은 없습니다.

## v0.34.56

- **망 구분을 추가하다 실패하면 서버의 영문 문장 대신 무엇을 고칠지 한국어로 말합니다.** 「망 구분 추가」 의 Alert 이 `{create.error.message}` 로 서버 문장을 그대로 띄웠습니다. 이 폼은 콘솔에서 **CIDR 을 손으로 적는 유일한 칸**을 가지고 있어 가장 흔한 실패가 서버의 세 낱말 `CIDR is invalid` 로 올라왔고(`internal/httpapi/admin.go:813`), 칸 바로 위 placeholder 에 올바른 모양이 떠 있는데도 **무엇을 적어야 하는지는 말하지 않았습니다**. 500 으로 떨어지면 `createNetwork` 가 `err.Error()` 를 그대로 실어(`admin.go:823`) `SQLSTATE`·`relation`·`invalid cidr value` 가 스키마에서 브라우저까지 흘렀습니다. 이제 `web/src/pages/adminErrors.ts` 의 새 `describeNetworkError` 가 「`10.20.30.0/24` 처럼 주소 뒤에 「/」 와 비트 수를 붙여 적으세요」 처럼 고칠 것을 말하고, 모르는 코드는 서버 메시지로 되돌아갑니다. 안내가 드는 예시는 **칸 자신의 placeholder 와 같은 값**이라 화면에서 두 곳을 맞춰 볼 수 있습니다.
- **「넷마스크 경계」 라고 쓰지 않았습니다.** `net.ParseCIDR` 이 거절하는 것은 표기 자체(비트 수 누락·범위 초과)이고, 넷마스크 오른쪽에 비트가 선 값(`10.0.0.5/24`)은 **통과시킵니다**. 그러니 이 400 은 넷마스크 경계 때문에 날 수 없고, 그렇게 안내했다면 실제로 틀린 것을 가리키지 못했을 것입니다.
- **500 은 원인을 말하지 않습니다.** `NETWORK_CREATE_FAILED` 의 문구를 중립으로 뒀습니다. 특히 **'이미 등록된 망' 이라고 설명하지 않습니다** — `network_ranges` 에는 UNIQUE 가 아예 없으므로(`internal/database/migrations/001_initial.sql:64-70` 은 `id PRIMARY KEY` 와 평범한 네 칸뿐입니다) 중복이라 말했다면 거짓입니다. `cidr` 컬럼이 `ParseCIDR` 을 통과한 값을 거절할 가능성은 이 기계에서 **재현하지 못했으므로** 그 추측에 기대지 않았습니다. 서버 원문은 지우지 않고 `UserErrorAlert`·`SiteErrorAlert` 과 같은 모양의 detail caption 으로만 남깁니다.
- `describeUserError`·`describeSiteError` 와 **합치지 않았습니다.** `createNetwork` 는 자기 코드 셋을 답하고 고쳐야 할 칸이 다릅니다. 대신 에러에서 코드·메시지를 읽어내는 `refusal` 하나만 세 경로가 공유합니다. 공용 상수 `PASS_TO_ADMIN`·`UNREADABLE_PAYLOAD`·`LOST_REQUEST` 는 재사용만 하고 문장은 그대로 뒀습니다 — 기존 13건이 글자 그대로 단언하고 있어 통과가 곧 불변의 증명입니다.
- `web/test/adminErrors.test.mjs` 가 이 성질을 고정합니다(191 → 199건). 순수 함수 테스트에 더해 **실제 프로덕션 배선**을 확인했습니다 — `npm run build` 의 dist 를 `/api/v1/me`·`/api/v1/sites`·`/api/v1/networks` 를 흉내 낸 임시 서버에 올리고 headless Chrome 으로 `/admin?section=networks` 의 추가 칸을 채워 「추가」 를 눌러 Alert DOM 을 읽었습니다(에러 객체는 대역이 아니라 `api()` 가 HTTP 응답에서 만든 진짜 `APIError`). 5개 시나리오 전부 기대대로였고, 변경을 되돌린 대조에서는 `CIDR is invalid`·`SQLSTATE`·`relation` 이 Alert 본문에 그대로 떠 4건이 실패했습니다.
- 바꾼 것은 프로덕션 2파일과 테스트 1파일입니다. 서버는 손대지 않았습니다(`admin.go` 가 검증의 정본). 나머지 Alert 들은 각각 다른 핸들러의 코드 집합이라 이번에 포함하지 않았습니다. Go·API 변경과 데이터베이스 마이그레이션은 없습니다.

## v0.34.55

- **사이트 추가·설정이 실패하면 서버의 영문 문장 대신 무엇을 고칠지 한국어로 말합니다.** 「새 분석 사이트」·「사이트 분석 설정」 두 다이얼로그의 Alert 이 `{create.error.message}`·`{update.error.message}` 로 서버 문장을 그대로 띄웠습니다. 「IANA 시간대」 는 고를 목록이 없는 자유 입력 칸이라 `Asia/Seoul` 대신 `Seoul` 이라고 적는 실수가 가장 흔한데, 돌아오는 것은 `timezone must be a valid IANA timezone` 뿐이어서 **올바른 이름이 어떤 모양인지는 말하지 않았습니다**. 500 으로 떨어지면 `createSite`·`updateSite` 가 `err.Error()` 를 그대로 실어(`internal/httpapi/admin.go:269`·`352`·`376`) pgx 원문이 데이터베이스에서 브라우저까지 흘렀습니다. 이제 `web/src/pages/adminErrors.ts` 의 새 `describeSiteError` 가 「`Asia/Seoul` 처럼 지역/도시 형태로 적으세요」 처럼 고칠 것을 말하고, 모르는 코드는 서버 메시지로 되돌아갑니다. 「이름이 비어 있다」 는 **공백만 적은 경우라는 사실까지** 말합니다 — 「생성」 버튼은 칸이 빈 동안 눌리지 않으므로(`AdminPage.tsx`) 이 거절은 공백뿐인 칸에서만 오고, "이름을 입력하세요" 라고만 말하면 비어 있지 않은 칸을 보는 사람에게 거짓말로 읽힙니다.
- **500 은 원인을 말하지 않습니다.** `SITE_CREATE_FAILED` 의 문구를 중립으로 뒀습니다. 이 500 은 workspaces 표가 비는 경우(`admin.go:264` 의 `QueryRow` 가 `no rows in result set` 을 돌려줍니다)와 DB 장애가 함께 쓰고, 둘을 확실히 가를 표지가 없습니다. 특히 **'이미 있는 사이트 이름' 이라고 설명하지 않습니다** — `sites` 에는 `site_key` 에만 UNIQUE 가 있고 `name` 에는 없으므로(`internal/database/migrations/001_initial.sql:34-49`) 이름 중복이라 말했다면 거짓입니다. 서버 원문은 지우지 않고 `UserErrorAlert` 과 같은 모양의 detail caption 으로만 남깁니다 — 관리자에게 전달할 유일한 단서입니다.
- `describeUserError` 와 **합치지 않았습니다.** 두 핸들러는 `INVALID_PAYLOAD` 말고는 코드 이름 몇 개만 겹치고, 같은 이름이어도 뜻과 고쳐야 할 것이 다릅니다. 대신 에러에서 코드·메시지를 읽어내는 `refusal` 하나만 공유해, 두 경로가 같은 입력을 같은 값으로 읽는 것을 구조로 보장했습니다. 화면 쪽도 같은 모양입니다 — `AdminNoticeAlert` 이 배치를 맡고 `UserErrorAlert`·`SiteErrorAlert` 은 어느 `describe*` 에 물을지만 정합니다.
- `web/test/adminErrors.test.mjs` 가 이 성질을 고정합니다(184 → 191건). 사이트 핸들러가 실제로 내는 코드를 전부 적어 두고, 아는 코드의 안내에 서버 영문이 섞이지 않은 것과 pgx 표지가 **Alert 본문에는 없고 detail 에는 남아 있는 것**을 함께 단언합니다 — 원문을 지우는 것은 고치는 것이 아니라 단서를 버리는 것이기 때문입니다.
- 콘솔 의존성에서 `braces` 취약 경로를 끊었습니다. `typescript-eslint` 를 8.42.0 → 8.48.0 으로 올려 `npm audit` 가 `found 0 vulnerabilities` 입니다. 개발 의존성만 바뀌므로 배포 산출물에는 영향이 없습니다.
- 서버는 손대지 않았습니다(`admin.go` 가 검증의 정본). 사용자 쪽 안내 문구·성공 토스트, 다른 섹션의 Alert 들은 각각 다른 핸들러의 코드 집합이라 이번에 포함하지 않았습니다. Go·API 변경과 데이터베이스 마이그레이션은 없습니다.

## v0.34.54

- **사용자 추가·편집이 실패하면 서버의 영문 문장 대신 무엇을 고칠지 한국어로 말합니다.** 두 다이얼로그가 `error.message` 를 그대로 띄워, 가장 흔한 거절인 이메일 중복이 pgx 원문째로 화면에 올라왔습니다 — `createUser`(`internal/httpapi/admin.go`)가 실패한 INSERT 를 `writeError(w, 409, "USER_CREATE_FAILED", err.Error())` 로 답하므로 `ERROR: duplicate key value violates unique constraint "users_email_key" (SQLSTATE 23505)` 가 스키마에서 브라우저까지 흘렀고, 읽는 사람이 거기서 '이메일이 이미 있다' 를 추측해야 했습니다. 나머지도 `you cannot grant more authority than your own`, `password must be at least 12 characters` 처럼 전부 영문이었습니다. 새 순수 모듈 `web/src/pages/adminErrors.ts` 의 `describeUserError` 가 `components/queryError.ts` 의 선례대로 코드를 shape 으로 읽어 한국어 안내를 돌려주고, **모르는 코드는 서버 메시지로 되돌아갑니다**(서버에 거절이 늘어도 삼켜지지 않습니다). 전역 `onError` 가 없으므로(`main.tsx`) 이 모듈이 말하지 않는 것은 어디에서도 말해지지 않습니다.
- 한 코드에 원인이 둘 실려 오는 곳은 문장을 보고 갈랐습니다 — `INVALID_USER` 는 `PasswordProblem` 이 내는 `password must be` 로(역할 쪽 문장에도 "password" 라는 낱말이 있어 단순 포함 검사로는 갈리지 않습니다), `ROLE_ABOVE_CALLER` 는 상위 계정 관리에만 나오는 `administer` 로, `USER_CREATE_FAILED` 는 유일성 위반 표지(`duplicate key`/`unique constraint`/`23505`)로 갈랐습니다. **409 라는 것만으로 중복이라 단정하지 않습니다** — 그 INSERT 는 무엇이 틀려도 409 로 답하므로 상태 코드로 갈랐다면 끊긴 연결을 '이미 등록된 이메일' 로 설명하게 됩니다. 표지가 없으면 "계정을 만들지 못했습니다" 라고 말하고 서버 문장을 작은 글씨로 함께 둡니다.
- `web/test/adminErrors.test.mjs` 가 이 성질을 고정합니다(178 → 184건). 순수 함수 테스트에 더해 **실제 프로덕션 배선**을 확인했습니다 — `npm run build` 의 dist 를 `/api/v1/me`·`/api/v1/users` 를 흉내 낸 임시 서버에 올리고 headless Chrome 으로 `/admin?section=users` 의 생성 다이얼로그를 채워 「생성」을 눌러 Alert DOM 을 읽었습니다(에러 객체는 대역이 아니라 `api()` 가 HTTP 응답에서 만든 진짜 `APIError`). 6개 시나리오 전부 기대대로였고, 변경을 되돌린 대조에서는 `users_email_key`·`SQLSTATE 23505` 가 Alert 에 그대로 떠 5건이 실패했습니다.
- 바꾼 것은 프로덕션 2파일과 테스트 1파일입니다. 서버·`internal/auth`·성공 토스트, 다른 섹션의 Alert 세 곳은 손대지 않았습니다. Go·API 변경과 데이터베이스 마이그레이션은 없습니다.

## v0.34.53

- **`npm test` 가 콘솔 테스트 38개 파일 중 30개를 돌리지 못할 수 있었습니다.** `web/test/*.test.mjs` 는 순수 로직 모듈을 `.ts` 확장자까지 적어 import 하므로 테스트를 돌리는 Node 가 타입 스트리핑을 할 수 있어야 합니다. 그런데 npm 은 lifecycle 스크립트의 PATH 에 **상위 디렉터리의 `node_modules/.bin` 을 모두 앞에 붙이므로**, 홈이나 상위 경로에 `node` 패키지가 하나 깔려 있으면 `npm test` 안의 `node` 가 npm 자신을 돌리는 Node 가 아니라 그 쪽으로 해석됩니다. 릴리즈 검증이 두 번 그렇게 멈췄습니다 — npm 은 v22.23.1 로 도는데 `~/node_modules/.bin/node`(v20.19.2)가 PATH 를 가려 30개 파일이 `ERR_UNKNOWN_FILE_EXTENSION ".ts"` 로 떨어졌고, 자식 프로세스가 찍은 `# Node.js v20.19.2` 가 그 증거였습니다. 이제 `web/package.json` 의 test 명령이 PATH 의 `node` 대신 **npm 이 알려주는 인터프리터 경로**(`npm_node_execpath`)를 쓰고, npm 없이 셸에서 바로 돌릴 때를 위해 `node` 로 되돌아갑니다. 요구하는 Node 범위도 `engines` 에 적었습니다(`^22.18 || >=24` — 확장자 없는 타입 스트리핑이 기본으로 켜지는 범위). `.github/workflows` 와 `node --test` 자체, 테스트 단언은 아무것도 느슨하게 하지 않았습니다.
- `web/test/testCommand.test.mjs` 가 `package.json` 의 실제 문자열을 읽어 이 성질을 고정합니다(176 → 178건). 타입 스트리핑을 못 하는 `node` 를 PATH 앞에 세우고 `.ts` 를 import 하는 진짜 테스트 파일을 돌려, 설정된 명령은 통과하고 같은 PATH 에서 맨 `node` 는 같은 `ERR_UNKNOWN_FILE_EXTENSION` 으로 깨지는 것을 **함께** 단언합니다(가림이 진짜임을 보이는 대조). 두 Node 메이저로 확인했습니다 — nvm v22.23.1 의 npm 10.9.8, `/usr/bin/npm` 11.12.1(Node v25.9.0), 그리고 `npm_node_execpath` 가 없는 되돌림 경로까지 모두 178/178 입니다.
- 콘솔 화면·Go·API·데이터베이스 변경은 없습니다. 사용자가 보는 것은 달라지지 않습니다.

## v0.34.52

콘솔 사용성 개선 24가지입니다. 표는 62곳이 같은 `DataTable` 을 쓰므로 표 항목은 모든 표에 적용됩니다.

- **표**
  - **열 표시/숨김:** 메뉴로 열을 숨기고 켭니다. 표마다 기억하고, 마지막 남은 열은 숨길 수 없습니다.
  - **밀도 전환:** 촘촘하게/넓게를 고르면 모든 표가 함께 바뀌고, 그 선택을 기억합니다.
  - **숫자 열 오른쪽 정렬:** 값이 모두 숫자인 열을 자동으로 오른쪽 정렬합니다. 그동안 정렬을 지정하지 않은 숫자 열은 왼쪽에 붙어 자릿수가 어긋났습니다.
  - **검색 지우기:** 검색어 지우기 버튼과 Esc 로 지웁니다.
  - **일치 부분 강조:** 검색어와 일치한 부분을 표시합니다. 형식이 지정된 칸은 그대로 둡니다.
  - **모든 표에 CSV:** CSV 내보내기가 28곳에서 **모든 표**로 늘었습니다. 이름이 없으면 제목에서 파일 이름을 만들고, 보이는 열을 정렬된 순서로 내보냅니다.
- **탐색**
  - **이동 단축키:** `g` 다음 글자로 화면을 엽니다(`g o` 개요, `g e` 이벤트, `g p` 페이지, `g s` 세션, `g u` 사용자 탐색, `g a` 관리 등).
  - **검색 단축키:** `/` 는 이 화면의 표·사람 검색으로 갑니다.
  - **도움말:** `?` 는 단축키 목록을 엽니다. 글자를 쓰는 중이거나 창·메뉴가 열려 있으면 단축키가 동작하지 않습니다.
  - **즐겨찾기:** 사이드바 메뉴에 ★ 를 누르면 맨 위 「즐겨찾기」에 최대 8개까지 고정됩니다.
  - **사이드바 기억:** 그룹을 펼쳐 둔 상태를 기억합니다.
  - **사이드바 접기:** 데스크톱에서 사이드바를 접어 폭을 넓힐 수 있고, 접힌 상태를 기억합니다.
  - **탭 제목:** 브라우저 탭 제목이 「이벤트 · 사내 포털 · Momento」 처럼 화면과 사이트를 말합니다.
  - **스크롤 위치:** 화면을 옮기면 맨 위에서 시작합니다.
  - **본문으로 건너뛰기:** 키보드 사용자는 사이드바를 건너뛰고 바로 본문으로 갈 수 있습니다.
- **안내**
  - **오프라인 배너:** 네트워크가 끊기면 한 곳에서 한 번 알립니다.
  - **환경 안내 띠:** STG·DEV 데이터를 보는 동안에는 모든 화면 위에 그렇다고 적힙니다.
- **분석 화면**
  - **실제 날짜:** 기간 선택 옆에 「최근 30일」이 실제로 가리키는 날짜를 사이트 시간대 기준으로 보여 줍니다.
  - **링크 복사:** 기간과 환경을 포함한 이 화면의 주소를 복사합니다. 클립보드가 거부되면 직접 복사할 수 있게 보여 줍니다.
  - **상대 시각:** 표의 최근 1주 시각은 「7분 전」 처럼 보이고, 마우스를 올리면 정확한 시각이 나옵니다. 리포트·감사·자동화·API 키·검색 표에 적용했습니다.
  - **정확한 값:** 「12.3만」 처럼 줄여 보이는 지표는 마우스를 올리면 정확한 값이 보입니다.
  - **움직임 줄이기:** 이 설정을 켠 사람에게는 차트 애니메이션을 끕니다.
- **폼과 인쇄**
  - **저장 안 한 변경 경고:** 일반·개인정보·보존 설정과 Segment 편집기는 저장하지 않은 변경이 있을 때 탭을 닫거나 새로고침하면 먼저 묻습니다. 편집을 되돌려 원래 값과 같아지면 묻지 않습니다. 콘솔 안의 메뉴 이동은 막지 않습니다.
  - **인쇄:** 인쇄하면 사이드바·헤더·페이지 이동·아이콘 버튼·알림이 빠지고, 본문이 전체 폭을 쓰며 표가 잘리지 않습니다.
- **검증**
  - **단위 테스트:** `tablePrefs`·`shortcuts`·`navPrefs`·`relativeTime` 이 새로 쓴 규칙을 고정합니다(162 → 176건).
  - **headless Chrome:** API 를 흉내 낸 **실제 콘솔**에서 다음을 DOM 으로 확인했습니다.
    - 탭 제목이 「이벤트 · 사내 포털 · Momento」 입니다.
    - 첫 Tab 에 건너뛰기 링크가 잡힙니다.
    - 검색 강조(`hom`), 지우기 버튼, Esc 가 동작합니다.
    - 표의 시각이 「7분 전」 으로 보입니다.
    - 숨긴 열과 넓은 밀도가 새로고침 뒤에도 유지됩니다.
    - `/` 가 표 검색에 포커스하고, `?` 가 도움말을 엽니다.
    - `g p` 가 페이지 화면으로 가면서 스크롤이 0 이 되고, 탭 제목이 바뀝니다.
    - 즐겨찾기와 사이드바 접기가 새로고침 뒤에도 유지됩니다.
    - 오프라인 배너가 나타났다 사라집니다.
    - STG 안내 띠가 보입니다.
    - `beforeunload` 는 실제 편집이 있을 때만 발생합니다.
    - 인쇄 미디어에서 사이드바와 헤더가 숨고 본문 여백이 0 입니다.
    - 페이지 오류는 0건입니다.
- Go·API·데이터베이스 변경은 없습니다.

## v0.34.51

- **분석 기간을 날짜로 고를 수 없었습니다.** 모든 기간 선택은 오늘로 끝나는 최근 7·30·90일뿐이라 「지난달」이나 「캠페인이 돈 2주」는 물을 방법이 없었습니다. 기간 선택 끝에 **「직접 선택…」** 이 붙어 시작일·종료일을 고르는 다이얼로그가 열립니다. 날짜는 사이트 시간대 기준이고 양 끝을 포함합니다(최근 N일과 같은 뜻). 적용 전에 `rangeProblem` 이 시작일이 종료일보다 늦은 경우, 종료일이 오늘 이후인 경우, 사이트 조회 정책(`max_exact_days`)보다 긴 경우를 **이유와 함께** 막습니다. 직접 기간은 주소의 `?from=&to=` 에 남아 공유·새로고침이 같은 기간을 열고, `?days=` 와는 서로를 지웁니다. 달력에 없는 날짜나 거꾸로 된 기간은 무시합니다. 조회 캐시 키는 `period.key` 를 실으므로 30일짜리 직접 기간과 최근 30일이 한 항목으로 섞이지 않습니다. 주소에 기간을 남기던 12개 화면에 적용했습니다.
- **차트가 화면이 다시 그려질 때마다 새로 만들어졌습니다.** `Chart` 는 option 객체가 바뀔 때마다 echarts 인스턴스를 버리고 새로 만들었는데, 모든 호출부가 객체 리터럴을 넘기므로 도구 모음의 로딩 표시·재조회·무관한 상태 변화 같은 **어떤 재렌더에도** 화면의 모든 차트가 해체되고 진입 애니메이션과 함께 다시 그려졌습니다. 이제 인스턴스는 요소와 수명을 같이 하고, `optionSignature`(형식 함수의 소스까지 포함한 JSON 형태)가 달라졌을 때만 `notMerge` 로 적용합니다. StrictMode 의 headless Chrome 에서 같은 데이터로 세 번 재렌더해도 **같은 canvas 요소**가 유지되고(수정 전: 매번 교체), 데이터가 바뀌면 다시 그려지는 것을 확인했습니다.
- **저장·삭제가 끝나도 아무 말이 없었습니다.** 버튼이 잠깐 비활성이 되었다 돌아올 뿐이라 성공했는지를 목록이 바뀐 것으로 짐작해야 했습니다. 쿼리 클라이언트의 `MutationCache` 가 `meta.successMessage` 를 선언한 조작이 성공하면 화면 아래에 알림을 3초 보여 줍니다. 실패는 원래대로 각 화면의 오류 표시가 맡습니다. 관리·Segment·Exploration·프로필·자동화·거버넌스 화면의 저장·삭제·등록·실행 **36개 조작**이 문구를 선언합니다. 이미 인라인 확인이 있는 프로필 저장과 Journey 저장은 선언하지 않았습니다.
- `web/test/periodParam.test.mjs`(날짜 검증·윤년·월말·주소 상호 배제)·`chartOption.test.mjs`·`toast.test.mjs` 가 순수 함수를 고정하고(153 → 162건), `queryScope.test.mjs` 는 `periodQuery` 도 환경을 싣는 요청으로 셉니다 — 바꾼 뒤 자기 하한 아래로 줄어든 것으로 이 누락을 알아챘습니다. 그에 더해 headless Chrome 으로 진짜 도구 모음에서 거꾸로 된 기간·정책 초과(「최대 90일입니다 (선택한 기간 258일)」)가 적용 버튼을 막고, 적용하면 주소가 `?from=2026-09-01&to=2026-09-15`, 요청이 `from=2026-09-01&to=2026-09-15&environment=prd` 가 되며, 최근 7일을 고르면 `?days=7` 로 돌아가는 것과 성공한 조작만 알림이 뜨는 것을 확인했습니다. Go·API·데이터베이스 변경은 없습니다.

## v0.34.50

- **CI 의 `npm audit` 가 새 권고로 막혔습니다.** 콘솔 개발 의존성 아래의 `brace-expansion`(eslint·typescript-eslint 경유)에 고위험 DoS 권고(GHSA-q2hr-2g5m-vwhr·GHSA-qhr7-859c-m2p7·GHSA-6j4f-fj2g-mc7p)가 나와, `npm audit fix` 로 잠금 파일만 2.1.4→2.1.7, 1.1.18→1.1.21 로 올렸습니다. 빌드 산출물에는 들어가지 않는 도구 의존성이며 `package.json` 은 바뀌지 않았습니다.
- **명령 팔레트(Ctrl/Cmd+K)를 키보드로 끝낼 수 없었습니다.** Enter 는 언제나 첫 번째 결과로 갔고 방향키는 아무 일도 하지 않았으므로, 두 번째 결과로 가려면 마우스를 잡아야 했습니다. 이제 ↑↓ 가 선택을 옮기고(끝에서 반대쪽 끝으로 돎) Enter 가 선택한 항목을 엽니다. `combobox`·`listbox`·`option` 역할과 `aria-activedescendant` 가 붙습니다. 검색어 없이 열면 **최근 방문한 화면 5개**가 「최근」 칩과 함께 먼저 나옵니다 — `routeFor` 가 주소에 맞는 메뉴 중 가장 구체적인 것(`/admin?section=users` 등)을 고르고, 메뉴가 모르는 조건(`?days=90`)은 무시하며, 권한이 바뀌어 사라진 메뉴는 목록에 있어도 나오지 않습니다. 저장소 접근이 막힌 브라우저에서는 그 탭 안에서만 기억합니다. 규칙은 순수 모듈 `web/src/components/commandPalette.ts` 에 있습니다.
- **감사 로그는 최신 500건이 전부였습니다.** 그보다 오래된 「누가 이 키를 회전했나」는 콘솔에서 답할 수 없었고, 남겨 둔 `detail` 은 표에 나오지도 않았습니다. `GET /api/v1/audit` 가 `action`·`actor`(이름·이메일)·`resource`(유형·ID) 필터를 **글자 그대로**(`LikeLiteral`, 대소문자 무시) 받고, `limit`(1–1000, 기본 500 — 예전 응답과 같음)과 기본 키 기반 `before_id` 페이징을 받습니다. 화면에는 세 필터와 「이전 기록 더 보기」, 상세 JSON 열, CSV 내보내기가 붙었습니다.
- **사용자·망 구분·스키마 화면은 불러오기에 실패하면 빈 화면이 될 수 있었습니다.** 세 화면에 오류 상태를 넣고, 관리 화면의 다른 오류 상태들에도 「다시 시도」를 붙였습니다. 저장된 Segment 목록은 클릭만 받던 `Box` 라 키보드로 열 수 없었으므로, 포커스를 받고 Enter·Space 로 열리는 버튼이 되었습니다.
- **같은 분석 조회를 동시에 여러 번 계산했습니다.** 팀이 같은 시각에 첫 화면을 열면 같은 스캔이 나란히 돌았고, 요청 하나가 연결 8개까지 쓰므로 네 사람이 개요를 함께 열면 풀 전체가 같은 답을 네 번 계산했습니다. 개요·방문자 인사이트·인사이트·이상 감지·기여도·이벤트·페이지·Ecommerce·Experience·Cohort·Adoption·Workspace·Feature·검색·Frustration·AI·경로 **17개 리포트**는 이제 이미 돌고 있는 **같은 조회에 합류**합니다(`internal/httpapi/shared_reads.go`). 캐시가 아닙니다 — 진행 중인 조회에만 합류하므로 어떤 답도 그것을 받은 요청보다 오래되지 않았고, 끝나면 다음 요청은 새로 읽습니다. 키는 확인된 사이트·리포트·정렬된 쿼리 문자열이고, 합류 전에 `resolveSite` 로 그 사이트를 볼 권한을 확인합니다. Segment 를 싣는 조회(비공개 Segment 는 주인만 봄)와 개인 단위 조회(방문자 목록·검색·타임라인, 조회마다 감사 기록)는 공유하지 않습니다. 앞선 요청이 취소되면(창을 닫음) 기다리던 요청은 스스로 계산합니다. 공유된 응답에는 `X-Momento-Shared-Read: 1` 이 붙습니다.
- 2백만 이벤트 부하 시험에서 같은 개요 4건을 동시에 보내면 **따로 계산 4.151s → 합류 3.312s**, 4건 중 3건이 진행 중인 조회로 답했습니다. PostgreSQL 이 네 조회를 병렬로 돌리고 있었으므로 벽시계 시간은 약 20% 줄어드는 데 그치지만, **전체 스캔 네 번 중 세 번과 그 연결이 사라집니다.** 부하 시험은 이제 이 비교를 출력하고 하나도 공유되지 않으면 실패합니다. 같은 측정에서 가장 느린 리포트는 Cohort+Segment 6.8s, 방문자 인사이트 6.2s, Workspace 90일 5.7s였고 모두 15초 예산 안입니다.
- `web/test/commandPalette.test.mjs`·`auditQuery.test.mjs` 가 순수 함수를 고정합니다(145 → 153건). `TestAuditLogFiltersAndPagesBackwards` 는 밑줄 미끼로 글자 그대로의 일치, 겹치지 않는 페이지, 잘못된 페이징의 400 을 확인합니다. `TestIdenticalReadsInFlightRunOnce`·`TestACancelledLeaderDoesNotAnswerForOthers`·`TestSegmentQueriesAreNeverShared` 가 합류 규칙을 race 검사와 함께 고정합니다. 그에 더해 vite dev 로 **진짜 명령 팔레트**를 마운트하고 headless Chrome 으로 최근 화면이 먼저 나오고(사라진 `/gone` 은 빠짐) ↓↓ 가 세 번째 항목을, ↑ 가 끝에서 마지막 항목을 가리키며 「세션」 검색 뒤 Enter 가 `/sessions` 로 이동하는 것을 DOM 에서 확인했습니다. `go test -race ./cmd/... ./internal/...` 는 PostgreSQL 17 에 대해 통과합니다. 데이터베이스 마이그레이션은 없습니다.

## v0.34.49

- **콘솔의 어떤 표도 정렬할 수 없었습니다.** `DataTable` 을 쓰는 62곳의 표는 서버가 준 순서대로만 행을 보여 줬으므로, 리포트를 사용자 수나 전환 수로 다시 줄 세울 방법이 없었습니다. 이제 열 제목을 누르면 정렬됩니다. 새 순수 모듈 `web/src/components/tableSort.ts` 가 규칙을 정합니다 — 숫자는 크기로 비교하고 **내림차순**에서 시작하며, 글자는 `ko-KR` collator(`numeric`)로 비교해 `/p/2` 가 `/p/10` 앞에 오고 가나다순에서 시작합니다. 빈 값은 방향과 무관하게 **맨 뒤**, 값이 같으면 서버 순서를 지키는 안정 정렬이며, 세 번째로 누르면 서버 순서로 돌아갑니다. 제목이 없거나 값이 하나도 없는 열(버튼 열)에는 정렬이 붙지 않고, 제목이 있는 두 버튼 열(「관리」·「Decision」)은 `sortable: false` 로 껐습니다. CSV 내보내기는 정렬된 순서를 따릅니다. 헤더에는 `aria-sort` 가 붙습니다.
- **키 회전과 삭제가 클릭 한 번에 실행됐습니다.** Tracking·Server 키 회전, 개인 API 키 회전·폐기, Custom Dimension·망 구분·Segment·저장된 Exploration·Channel·Schedule 삭제, 재암호화 — **11개 버튼**이 확인 없이 곧바로 요청을 보냈습니다. 앱 루트의 `ConfirmProvider` 하나가 `await confirm({...})` 로 묻고, 각 다이얼로그는 무엇이 끊기는지 말합니다(예: 「현재 Tracking 키는 즉시 무효가 됩니다」 — `rotateSiteKey` 가 실제로 그렇게 동작합니다). 취소·Esc·바깥 클릭은 모두 「아니오」입니다.
- **분석 기간이 주소에 남지 않았습니다.** 기간은 화면마다 `useState` 였으므로 다른 메뉴에 다녀오면 기본값으로 돌아갔고, 「최근 90일」을 보던 링크를 보내도 받는 사람은 30일을 봤습니다. `usePeriodParam` 이 기간을 `?days=` 에 두고(방문 기록을 쌓지 않도록 replace), **그 화면이 내주는 선택지만** 받아들이며 기본값이면 주소에서 뺍니다. 개요·리포트 5종·방문자 인사이트·Ecommerce·Workspace·Feature·검색·Frustration·Cohort·Adoption·Experience·AI 화면에 적용했습니다.
- **화면을 떠나도 조회가 서버에서 계속 돌았습니다.** `get`/`post` 가 React Query 의 `AbortSignal` 을 받고 모든 `useQuery` 가 그것을 넘기므로, 화면을 떠나거나 기간을 바꾸면 요청이 끊기고 서버의 context 도 취소되어 무거운 분석 쿼리가 끝까지 돌지 않습니다. signal 을 받으면서 queryFn 이 문맥 의존이 되자 `keepWithinScope` 의 제네릭이 `useQuery` 의 타입 추론을 가져가 버렸으므로, 이제 제네릭 함수를 돌려줍니다. 리포트 화면은 기간을 바꿀 때 전체 스켈레톤 대신 **새 답이 올 때까지 이전 표를 유지**합니다(다른 리포트·사이트로 넘어가면 비움).
- **방문자 타임라인의 「이전 기록 더 보기」가 이벤트를 건너뛰었습니다.** 커서가 마지막 이벤트의 시각뿐이었고 다음 페이지는 `event_timestamp < before` 로 읽었으므로, 페이지가 **같은 시각의 이벤트 묶음**(한 beacon 으로 flush 된 batch, 서버 import) 한가운데서 끝나면 나머지는 어느 페이지에도 나오지 않았습니다. 응답 `paging` 에 마지막 행의 `raw_events.id` 인 **`next_before_id`** 가 붙고, `before` + `before_id` 는 페이지를 읽은 순서 그대로 `(시각, id)` 에서 이어 읽습니다. 인덱스 범위를 위해 `event_timestamp <= $5` 를 남겼고, `before_id` 없는 커서는 예전 의미 그대로이며 잘못된 값은 **400** 입니다. bigserial 이 JavaScript 숫자 범위를 넘을 수 있으므로 id 는 문자열입니다. 같은 요청의 독립적인 네 조회(페이지·요약·식별 연결·다른 사이트)는 차례로 돌던 것을 `insight.RunParallel` 로 함께 돌립니다.
- `web/test/tableSort.test.mjs`·`periodParam.test.mjs`·`visitorTrace.test.mjs` 가 순수 함수를 고정합니다(135 → 145건). `TestTimelineCursorDoesNotSkipEventsSharingATimestamp` 는 한 시각의 이벤트 5건과 이전 2건을 `limit=2` 로 끝까지 넘겨 **7건을 한 번씩** 보는지, 그리고 시각만의 커서는 일부를 잃는지(픽스처가 경계 동률을 계속 만든다는 증명)를 확인합니다. 그에 더해 vite dev 로 **진짜 `DataTable`·`ConfirmProvider`** 를 마운트하고 headless Chrome 으로 `{"usersFirst":["100","25","9","—"],"ariaFirst":"descending","usersSecond":["9","25","100","—"],"pageAsc":["/p/1","/p/2","/p/3","/p/10"],"noteAsc":["가방","나무","하나","—"],"afterCancel":"false","afterConfirm":"true","afterEscape":"false"}` 를 DOM 에서 읽었고, 이름 없는 버튼 열에는 정렬 라벨이 없었습니다. `go test -race ./cmd/... ./internal/...` 는 PostgreSQL 17 에 대해 통과합니다. 데이터베이스 마이그레이션은 없습니다.

## v0.34.48

- **자기 계정을 편집하면 저장한 뒤에야 영문 오류를 만났습니다.** `updateUser` 는 요청을 보낸 사람이 자기 계정의 역할을 바꾸거나(`SELF_ROLE`) 자기 계정을 끄면(`SELF_DISABLE`) **400** 으로 거절하는데, 「사용자 편집」 다이얼로그는 자기 행을 열어도 권한 select 와 「계정 활성화」 체크박스를 그대로 열어 두었습니다. 세 제약 중 비밀번호 재설정만 거울이 있었고, 그것도 다이얼로그 본문에 `edit.id !== user?.id` 로 **인라인으로 박혀** 있어 나머지 둘이 빠진 것이 보이지 않았습니다.
- **판정을 한 곳으로 모았습니다.** 세 분기가 모두 "자기 계정이냐" 하나로 갈리므로 `web/src/pages/roleScope.ts` 에 순수 함수 `selfAccountLimits(callerId, targetId)` 를 두고, 권한 select(`disabled` + 「자기 계정의 권한은 바꿀 수 없습니다.」)·활성화 체크박스·비밀번호 필드가 **같은 답**을 읽습니다. 안내 문구는 `helperText` 가 아니라 `Typography variant="caption"` 입니다 — MUI 는 `helperText` 를 disabled 된 필드와 함께 흐리게 만드는데, 이유를 말하는 유일한 줄이 그렇게 되어서는 안 됩니다.
- **서버보다 넓지도 좁지도 않습니다.** 서버가 막지 않는 것은 화면도 막지 않습니다 — 역할을 그대로 둔 채 다른 항목만 고쳐 저장하는 것, **중지된 자기 계정을 다시 켜는 것**(체크박스는 `edit.active && !limits.canDeactivate` 이므로 이미 꺼져 있으면 열립니다), 비밀번호 칸을 비워 두는 것은 그대로입니다. `callerId` 가 아직 없는 상태에서는 아무것도 제한하지 않습니다. 서버·`internal/auth`·역할 서열 함수·사용자 생성 다이얼로그는 손대지 않았습니다(서버 검사가 권한의 정본). 프로덕션 파일은 **두 개**입니다.
- `web/test/roleScope.test.mjs` 가 순수 함수를 고정합니다(130 → 135건). 그에 더해 `npm run build` 의 dist 를 `/api/v1/me`·`/api/v1/users` 를 흉내 낸 서버에 올리고 headless Chrome 으로 **실제 배선**을 확인했습니다 — 자기 행 `{"roleDisabled":true,"roleClickOpensMenu":false,"roleNote":true,"checkboxDisabled":true,"activeNote":true,"passwordFieldShown":false}`, 남의 행은 여섯 값이 모두 반대이며, 수정 전에는 자기 행도 남의 행과 같았습니다. Go·SDK·API·데이터베이스 변경은 없습니다.

## v0.34.47

- **설명이 있는 표는 검색해도 몇 건을 찾았는지 말해 주지 않았습니다.** `DataTable` 의 캡션은 `description` 과 `N개 항목` 중 하나를 `||` 로 골랐으므로, `description` 을 넘긴 표에서 건수 쪽은 **닿지 않는 가지**였습니다. 1,240건이 3건으로 줄어도 캡션은 검색 전과 글자 하나 다르지 않았습니다.
- **건수가 남아 있을 다른 자리도 함께 사라졌습니다.** 일치 건수를 말해 줄 수 있는 곳은 `TablePagination` 의 `1–N / N` 뿐인데 그것은 `filtered.length > 10` 일 때만 붙습니다. 일치가 10건 이하로 좁혀지면 — 즉 숫자가 가장 필요한 순간에 — 규모를 알 수단이 **0** 이 되어 0건과 3건과 「검색이 안 걸렸나」를 화면만 보고 구별할 수 없었습니다. `description` 을 넘기는 표는 **16곳**이고(`FunnelPage.tsx:350`, `VisitorInsightsPage.tsx:764`, `EnterpriseAdminPage.tsx` 의 9개 표 등), 검색 상자는 `searchable ?? rows.length > 8` 로 **행이 8개를 넘으면 기본으로** 켜집니다.
- **검색 중에는 설명과 건수를 둘 다 보여줍니다.** 새 순수 모듈 `web/src/components/tableSummary.ts` 의 `tableCaption({description, total, matched, searching})` 하나가 캡션을 정하고 `DataTable.tsx` 는 그 호출로 바뀐 한 줄입니다. 검색 중이면 `설명 · 전체 1,240개 중 3개 일치`(description 이 없으면 건수만), 일치가 0건이어도 전체 규모와 0을 함께 말합니다. **검색 전 출력은 이전과 한 글자도 같습니다.** `searching` 은 `query.trim()` 으로 판정하므로 공백만 입력해도 캡션이 움직이지 않습니다. `filtered` 의 useMemo, 페이지를 되돌리는 effect, `clampPage`/`safePage`/`slice`, 기본 `rowKey`, Empty 분기, 10건 페이저 조건, CSV 내보내기는 그대로입니다.
- `web/test/tableSummary.test.mjs` 가 순수 함수를 고정합니다(121 → 130건). 그에 더해 vite dev 로 **진짜 `DataTable`** 을 실제 React·MUI 로 마운트하고 headless Chrome 으로 1,240행 표를 여섯 경우 확인해, 수정 전 `{"caption":"첫 페이지별 … 대상입니다.","pager":null,"rows":3}` 이던 것이 수정 후 `… · 전체 1,240개 중 3개 일치` 가 되는 것을 DOM 에서 읽었습니다. Go·SDK·API·데이터베이스 변경은 없습니다.

## v0.34.46

- **뒤쪽 페이지에 있다가 결과가 줄면 행도 안내문도 없는 빈 표가 남았습니다.** `DataTable`은 `filtered.slice(page * pageSize, …)`로 자르면서 `page`를 범위 안으로 끌어오지 않았고, `Math.min`으로 clamp한 것은 화면에 **표시되는 페이지 번호**뿐이었습니다. 그래서 4페이지를 보던 중 일치가 5건으로 줄면 잘라낸 배열이 비는데, Empty 안내문은 필터 결과가 **아예 없을 때만** 나오므로 표는 행도 설명도 없이 남았습니다.
- **빠져나올 수 없는 경우가 있었습니다.** 페이지를 0으로 돌리는 effect는 `[query, rows.length]`에 걸려 있어 렌더 뒤에 돕니다 — 검색 직후에는 한 프레임 깜빡이고, **행 수가 그대로인 채 내용만 바뀐 재조회**에서는 아예 돌지 않습니다. 결과가 10건 이하이면 페이지 이동 컨트롤도 사라지므로 되돌아갈 방법이 없었습니다.
- **자르기 전에 페이지를 범위 안으로 끌어옵니다.** 새 순수 모듈 `web/src/components/tablePaging.ts`의 `clampPage(page, pageSize, total)` 하나를 두고, `slice`·`TablePagination`의 페이지 번호·기본 `rowKey` fallback이 **모두 같은 값**을 읽습니다. 행이 없거나 `pageSize`가 0 이하이면 첫 페이지를 돌려주므로 호출자는 언제나 유효한 시작 위치를 얻습니다. effect의 의존성 배열, Empty 분기, 10건 임계, `onPageChange`/`onRowsPerPageChange`, CSV 내보내기는 그대로입니다.
- `web/test/tablePaging.test.mjs`가 순수 함수를 순회로 고정합니다. 그에 더해 vite dev로 **진짜 `DataTable`** 을 실제 React·MUI로 마운트하고 headless Chrome으로 결함 시나리오를 재현해, 수정 전 `{"rows":0,"empty":false,"pager":null}`이던 것이 수정 후 5행으로 채워지는 것을 확인했습니다. `DataTable`을 쓰는 62곳이 같은 수정을 받습니다. Go·SDK·API·데이터베이스 변경은 없습니다.

## v0.34.45

- **사용자 관리가 서버가 이미 거절할 편집을 계속 내주었습니다.** `createUser`·`updateUser`는 `auth.RoleAbove`로 자기보다 높은 역할의 계정을 `ROLE_ABOVE_CALLER`(403)로 막는데, 화면은 모든 행에 편집 버튼을 주고 「사용자 추가」·「사용자 편집」 두 다이얼로그가 다섯 역할을 그대로 하드코딩해 보여 줬습니다. `organization_admin`이 `super_admin` 행을 열거나 그 역할을 고르면, 값을 다 채우고 저장을 누른 뒤에야 한국어 화면 위에 영문 오류를 만났습니다 — 막힌 조작이 실패한 조작처럼 보였습니다.
- **같은 서열 규칙이 화면에도 한 곳에 있습니다.** `web/src/pages/roleScope.ts`의 `ROLE_ORDER`·`roleRank`·`canAdministerRole`·`assignableRoles`는 `internal/auth/auth.go`의 `roleRank`와 같은 순서이고, 모르는 **대상** 역할은 서버의 맵 기본값처럼 0이 됩니다. **호출자** 역할을 모를 때만 서버보다 엄격하게 닫습니다 — 화면이 편집을 내주지 않는 쪽이 무해한 방향이기 때문입니다. 서버 검사가 여전히 경계이며, 화면이 가린다는 이유로 느슨해진 곳은 없습니다.
- 편집할 수 없는 행의 버튼은 **비활성**이고 Tooltip이 이유를 말합니다 — 「내 권한보다 높은 계정은 편집할 수 없습니다」(비활성 버튼은 포인터 이벤트를 내지 않으므로 `span`으로 감쌌습니다). 두 권한 select는 `assignableRoles(내 역할)`만 나열하므로 부여할 수 없는 역할이 목록에 없습니다.
- `web/test/roleScope.test.mjs`가 서버 `roleRank` 복제본과 5×5 순회로 두 규칙이 갈라지지 않음을 고정합니다. Go·SDK·API·데이터베이스 변경은 없습니다.

## v0.34.44

- **`/mcp`가 개인 키로만 열렸습니다.** MCP 클라이언트를 붙이려면 사람마다 `mom_key_` 키를 만들어 건네야 했고, 그 키는 만료도 폐기 경로도 Keycloak과 무관했습니다. MCP 인가 규격(2025-06-18)은 OAuth 2.1이라 클라이언트에 URL 하나만 주면 스스로 로그인해 토큰을 받아 옵니다. Momento가 **리소스 서버**가 됩니다 — `/authorize`·`/token`·동적 등록은 하지 않고, 토큰은 저장하지 않고 요청마다 검사합니다. 기본은 꺼짐이고, 켜도 키는 그대로 함께 동작합니다.
- **`/.well-known/oauth-protected-resource`와 `…/mcp`** 가 인증 없이 메타데이터(`resource`·`authorization_servers`·`bearer_methods_supported`·`scopes_supported`·`resource_name`)를 CORS `*`로 냅니다. `/mcp`의 401에는 `WWW-Authenticate: Bearer realm="Momento", resource_metadata="…"`(토큰이 있었으면 `error="invalid_token"`)가 붙어, 거절이 막다른 길이 아니라 로그인 시작점이 됩니다. MCP 경로에서만이고 REST 401은 그대로입니다.
- **토큰 검사는 Keycloak JWKS로** 서명(RS/ES/PS만)·`iss`·`exp`·`nbf`·`typ`(ID 토큰 거부)·`cnf`(있으면 거부)·`sub`·대상을 봅니다. 대상은 `aud`에 리소스 식별자가 있거나 `aud`/`azp`가 `mcp.oauth.audience`에 있어야 하며, 거부 메시지가 **본 `aud`/`azp`와 고칠 값**을 적습니다. 계정은 만들지 않습니다 — `sub`(`oidc_subject`), 없으면 `oidc.claim_email`로 **이미 등록된 활성 계정만** 찾고 없으면 "웹으로 먼저 로그인"으로 거부합니다. 토큰의 `role`은 보지 않습니다.
- **리소스 식별자가 없으면 SSO 토큰을 아예 받지 않습니다.** 예전에는 `mcp.oauth.resource`와 `general.public_url`이 모두 비면 **요청의 Host 헤더**로 식별자를 만들었는데, Host는 보내는 쪽이 정하므로 그것에 맞춘 `aud`는 아무것도 증명하지 못하고 도전 응답의 메타데이터 주소도 헤더가 말한 곳을 가리켰습니다. 이제 둘 다 비면 `mcp.oauth.enabled` 저장이 400으로 거부되고, 이미 켜져 있었다면 꺼진 것처럼 동작하며 그 이유를 로그에 적습니다.
- **OIDC discovery가 락 밖에서 발급자당 한 번만** 돕니다. 예전에는 뮤텍스를 쥔 채 Keycloak 왕복을 해서, Keycloak이 느리면 MCP 요청 전체가 한 줄로 기다렸습니다. 먼저 도착한 요청이 자기 컨텍스트로 discovery 하고 나머지는 그 결과나 자기 컨텍스트 중 먼저 끝나는 쪽을 기다립니다. 실패는 **30초** 동안 기억해 Keycloak 장애가 매 요청 왕복이 되지 않게 하고, 그 요청이 취소돼 끝난 결과는 다음 호출자가 다시 시도합니다.
- **`admin`·`orgAdmin` 게이트가 "API 키인가"를 묻던 것을 `Principal.Programmatic` 하나로** 모았습니다 — 그렇게 묻는 방식이었다면 세 번째 자격(OAuth)이 관리자 문을 그냥 지났습니다. OAuth 토큰은 `/mcp`에서만 받으며, 라우터를 순회해 모든 `/api/v1` 경로가 유효한 토큰에 401을 주는지 확인합니다. 모든 거절은 `requireMCPAuth` 한 곳에서 하위 원인·`client_ip`·**`request_id`** 와 함께 로그에 남습니다(`middleware.RequestID` 추가).
- 설정은 settings `mcp.oauth` 그룹(`enabled`·`resource`·`audience`·`scopes`, **018 마이그레이션**)이고 `oidc.issuer_url`·`oidc.claim_email`·`general.public_url`을 재사용합니다. 관리 화면 `SSO · 일반`에 「MCP SSO (OAuth)」 카드가 붙어 켜도 꺼진 것처럼 동작할 이유를 저장 전에 말합니다. `docs/ADMIN_GUIDE.md` 3.5에 설정 표·Keycloak 클라이언트/Audience 매퍼·`curl` 확인·거부 메시지별 조치를, `docs/MCP.md`에 「키 없이 SSO 로 연결하기」를, `docs/openapi.yaml`에 새 경로를 적었습니다.

## v0.34.43

- **비밀번호를 잃은 사람을 다시 들여보내는 길이 데이터베이스 직접 수정뿐이었습니다.** 비밀번호를 바꾸는 경로는 현재 비밀번호를 묻는 프로필 하나뿐이라, 그것을 잊은 사람이나 비밀번호를 더 믿을 수 없게 된 계정은 관리자가 `users` 테이블을 직접 고쳐야 했습니다. `PATCH /users/{id}`가 선택 항목 `password`를 받아 프로필과 같은 검사(`PasswordProblem`)를 거쳐 저장하고, **그 사용자의 로그인 세션을 모두 끝내며**, 감사 로그 `user.update`에 `password_reset`을 적습니다. 해시는 행을 건드리기 전에 확정되므로 만들 수 없는 해시가 행에 닿지 않습니다.
- **편집 대상 계정도 부여하는 역할과 같은 방식으로 제한됩니다.** `super_admin`의 비밀번호를 설정할 수 있는 `organization_admin`은 `super_admin`으로 로그인할 수 있고, 강등하거나 비활성화할 수 있다면 배포에 관리자가 하나도 남지 않을 수 있습니다. 자기보다 높은 역할의 계정에는 `ROLE_ABOVE_CALLER`(403)로 답합니다. 자기 자신은 `SELF_PASSWORD`(400)로 거부하고 현재 비밀번호를 묻는 프로필로 보냅니다. 없는 id는 조용한 200이 아니라 404입니다.
- **12자 최소 길이가 글자 수를 셉니다.** `PasswordProblem`이 바이트를 세어 한글 4자(12바이트)가 콘솔이 "12자 이상"이라고 적은 검사를 통과했습니다. `utf8.RuneCountInString`으로 세어 문구와 검사가 같은 것을 뜻합니다. 72바이트 상한은 bcrypt의 한계이므로 그대로 바이트입니다.
- 콘솔의 사용자 편집에 **「비밀번호 재설정」** 항목이 로컬 계정(OIDC 아님)이면서 자기 자신이 아닐 때 나타나고, 비워 두면 그대로입니다. 두 한계를 모두 말하는 문구와 검사는 `web/src/pages/passwordRule.ts` 한 곳에서 나오며 사용자 생성·프로필·재설정이 같은 것을 씁니다.

## v0.34.42

- **방문자 검색의 빈 결과가 수집 장애처럼 읽혔습니다.** 방문자 검색은 `policyRange(90, max_exact_days)` 기간만 조회하는데, 0건이면 `DataTable`의 기본 Empty("아직 데이터가 없습니다 / SDK에서 이벤트가 수집되면…")가 나와 사이트에 아무것도 도착하지 않은 것처럼 보였습니다. 100일 전에만 활동한 사람을 찾는 사용자는 몇 일 안에서 못 찾은 것인지, 정책 상한 때문에 기간이 줄었는지 알 수 없었습니다. `visitorTrace.ts`의 `SEARCH_DAYS`·`searchWindowLabel`·`searchEmptyDescription`이 요청과 같은 상수·같은 `policyRange`를 읽어, 빈 결과는 「검색 결과가 없습니다 — 최근 90일 안에 "kim"과 일치하는 방문자가 없습니다.」(상한이 걸리면 「최근 60일(조회 정책 상한) 안에 …」), 결과가 있으면 표 설명 앞에 같은 기간 문구를 붙입니다. 로딩·오류 분기, `DataTable`, `policyRange`, 서버는 그대로입니다.
- `web/tsconfig.app.json`에 `allowImportingTsExtensions`를 켰습니다 — 순수 모듈이 처음으로 다른 순수 모듈(`queryError.ts`)을 import 하는데 node:test 의 ESM 로더는 확장자를 추측하지 않습니다(`tsconfig.node.json`과 같은 설정).

## v0.34.41

- **정책 초과 안내에 관리자용 「조회 정책 바꾸기」 링크가 붙습니다.** `RANGE_EXCEEDS_POLICY` 안내는 "관리자가 정한 최대 정확 조회 기간"을 말하면서 그 정책이 어디에 있는지는 알려주지 않았습니다. 방문자 추적·검색·변경 달력처럼 기간 조절이 없는 화면에서는 관리자가 손댈 수 있는 것이 정책뿐인데 누를 것이 없었습니다. `ErrorState`가 관리자 페이지와 같은 역할 게이트로 `canEditPolicy`를 넘기고, `describeQueryError`가 Query Cost 패널(`/admin/analytics-engineering?panel=query-cost`) 링크를 기간 줄이기 다음·정기 배달 앞에 둡니다. analyst·viewer에게는 열리지 않는 페이지이므로 링크를 주지 않습니다.

## v0.34.40

- **긴 비밀번호로 프로필을 한 번 저장하면 계정이 영구히 잠겼습니다.** bcrypt는 72바이트를 넘는 입력을 거부하는데 `updateMe`는 그 오류를 보지 않고 **빈 결과를 그 사람의 해시 위에 덮어썼고**(한글 25자면 충분합니다), 데이터베이스 바깥에서 비밀번호를 되돌리는 경로가 없습니다. `createUser`도 같아서 아무도 들어갈 수 없는 계정이 주소를 차지했습니다. 이제 해시 전에 길이를 확인하고, 해시나 UPDATE 실패는 `updated:true` 대신 실패로 보고하며, 감사 로그가 비밀번호가 바뀌었는지를 적습니다.
- **방문자가 쓴 셀은 스프레드시트에서 텍스트입니다.** Raw CSV Export와 콘솔 표 CSV의 거의 모든 열은 방문자의 브라우저가 쓴 것이고, Excel·LibreOffice는 `=` `+` `-` `@`로 시작하는 셀을 수식으로 읽습니다. `exportEvents`와 `DataTable`이 그런 셀 앞에 아포스트로피를 붙입니다. id·시각·JSON·숫자·보통 문자열은 그대로입니다.
- **Segment의 contains·startsWith·endsWith와 방문자 검색이 입력값을 ILIKE 패턴으로 읽었습니다.** `report_daily`는 `reportXdaily`도 잡았고, URL 인코딩된 한글 경로 `%EA%B0%80`은 그 16진수가 순서대로 있는 모든 페이지와 일치했습니다 — 더 느슨한 모집단이 아니라 틀린 모집단. `segment.LikeLiteral`이 세 문자를 이스케이프하고 두 경로가 그것을 거칩니다.
- **「추적」 버튼이 기본 정책의 모든 사이트에서 `RANGE_EXCEEDS_POLICY`로 실패했습니다.** 방문자 추적은 1년치를 요청했고 기본 정책은 대화형 읽기 180일입니다. 기간을 고정한 열 개의 fetch가 `policyRange`를 거치고, 소스 스캔 테스트가 그렇지 않은 새 `rangeQuery(<숫자>, …)`를 거부합니다.
- **Event Catalog**가 이벤트를 쓰는 메트릭을 정의 텍스트에 대한 LIKE로 세어 `purchase`가 `purchase_completed`의 메트릭과 일치했습니다 — 정의 트리의 `event_name` 값을 jsonpath로 비교합니다. **Data Lineage**는 최상위만 읽어 ratio가 아무도 먹이지 않는 메트릭으로 보였습니다 — 분자·분모를 따라가고 `metric_goals` 질의는 오류를 버리지 않습니다.
- **이벤트 워커와 교착에서 진 재구축은 실패가 아니라 다시 시도됩니다** — 70일 백필이 재구축 17건을 그 이유로 failed로 남겼습니다. Aggregate 탭은 사유가 적힌 pending 행을 **재시도 대기**로 표시하고 시도 횟수를 보여 줍니다.
- 사이트를 볼 수 있는가의 판정이 아홉 곳에 손으로 적혀 있었습니다 — `siteVisibleTo`·`siteAdministeredBy`로 모았습니다. 어긋난 사본은 실패하지 않고 남의 데이터를 담아 대답합니다.
- **마이그레이션은 advisory lock 아래 한 번에 하나만 돕니다.** 같은 데이터베이스를 여러 프로세스가 동시에 마이그레이션하면 늦은 쪽이 `CREATE TYPE`·`CREATE EXTENSION`의 카탈로그 유일 인덱스에 걸렸습니다.
- `compose.yml`이 적재한 릴리즈 이미지는 `--no-build`로 띄운다고 적습니다. 사용자·관리자 가이드를 실제 화면 캡처가 실린 완성본으로 다시 썼고 `scripts/guide/`로 다시 찍을 수 있습니다. CI: httpapi fixture를 한 배치로(5분 35초→56초), 사용량 비율 검사는 읽기가 겹칠 수 있는 곳에서만, js-yaml 4.3.2.

## v0.34.39

- **25초 분석 제한 규칙이 `analytics_events`라는 View 이름 하나로 쓰여 있어서, 그 View를 만드는 테이블로 같은 데이터를 읽는 여섯 핸들러를 본 적이 없었습니다.**
- **Tracking Debugger**가 가장 나빴습니다 — **지금까지 도착한 모든 이벤트를 관리자가 볼 수 있는 모든 사이트에 걸쳐 정렬해** 200건을 가져옵니다. 기간 제한도, 그 정렬을 받치는 인덱스도 없습니다. 그리고 이 화면은 **수집이 멈춘 것 같을 때 여는 화면**이므로, 테이블이 가장 크고 답이 가장 중요할 때 실행될 가능성이 가장 높습니다.
- **Event Catalog**는 정의마다 `raw_events` 전체를 기간 제한 없이 세고, **Identity 리포트**는 사이트의 `visitor_identities` 전체를 GROUP BY 하며, **Session·Path 리포트와 설치 진단**은 읽는 사람이 고른 기간을 그대로 읽습니다. 어느 것도 안내와 함께 실패할 수 없었고 브라우저가 포기할 때까지 커넥션을 붙들었습니다.
- `observedOrigins`가 Request 대신 Context를 받아 진단 화면의 읽기도 같은 제한 안에 들어갑니다.
- **규칙은 이제 읽기를 이름으로 부릅니다** — `analytics_events`와 그 아래 event·session·visitor 테이블. 세 핸들러는 면제이고 **테스트가 이유를 적습니다**: 두 Export는 의도적으로 스트리밍하고, `deleteAnalyticsData`는 의도적으로 파괴합니다. **아무도 적어 두지 않은 면제는 구멍과 구별되지 않습니다.**

## v0.34.38

- **v0.34.30의 규칙이 `Scan`이라는 이름으로 쓰여 있어서, `rows.Values()`로 읽는 세 반복문이 그대로 지나갔습니다.**
- **쿼리 빌더**는 실패한 행을 `continue`로 버렸습니다 — 사람이 행동할 작정으로 질문을 던지는 화면에서, 답이 **데이터가 가진 것보다 작은 숫자**가 되고 응답 어디에도 **정말 그만큼 조용했던 기간과 다른 점이 없었습니다.**
- **두 Event Export**는 오류를 버리고 곧바로 슬라이스를 인덱싱했습니다 — `Values`가 오류와 함께 돌려주는 **nil**에 `vals[13]`. panic은 recover되고 `writeError`가 **이미 200이고 이미 다운로드인 응답**에 쓰이므로, **잘린 NDJSON에 JSON 오류 객체가 중간에 덧붙은 파일**이 도착하고 **끝나지 않았다고 말하는 상태 코드는 없었습니다.** 두 Export 모두 이 경우를 위한 안내 문구를 갖고 있었지만 거기 도달한 적이 없었습니다.
- **진짜 고침은 규칙입니다.** 반복문이 우연히 부르는 메서드 이름으로 쓴 규칙은 누군가 떠올린 호출만 덮습니다. 이제 **읽기**를 이름으로 부르고(`Scan`·`Values`·`RawValues`), 오류를 버리는 세 번째 방법인 **`_`에 대입하기**를 추가했습니다.

## v0.34.37

- **이상 감지가 하지 않은 비교로 알림을 설명하고 있었습니다.** 이 감지기는 사내 서비스의 요일 주기 때문에 **같은 요일끼리** 비교하고, 같은 요일 표본이 3개 미만이면 최근 28일 평균으로 대체합니다. 그런데 판정 근거 문장은 **어느 쪽이든 `같은 요일 기준선`**이라고 적었습니다. **배포 3주가 지나지 않은 사이트는 항상 대체 기준선을 쓰므로**, 그 기간의 모든 알림이 **주말이 섞인 창과 견준 월요일**을 **월요일들과 견준 월요일**이라고 설명했습니다. 두 경우의 숫자는 똑같이 생겨서, 무엇과 비교했는지 말하는 것이 유일한 일인 필드 말고는 읽는 사람에게 알려 줄 것이 없었습니다.
- `Anomaly`가 `baseline_kind`를 갖고 근거 문장이 그것을 이름으로 부릅니다 — `같은 요일 8주 기준선` 또는 `최근 10일 기준선(같은 요일 표본 부족, 요일 혼합)`. 알림 상태 전이가 근거를 그대로 옮기므로 Webhook·메일이 화면과 같은 말을 합니다.
- **감지 자체는 바뀌지 않았습니다.** 대체 기준선 판정의 강도를 낮추는 것은 별개의 결정입니다.

## v0.34.36

- **같은 설정 화면의 두 목록이 서로 다르게 매칭했습니다.** `token` 규칙은 `?token=`을 마스킹하고 `?Token=`은 통과시켰지만, 같은 규칙이 `Token`이라는 Property는 차단했습니다 — **화면에는 어느 쪽이 어느 쪽인지 없었습니다.** 엔터프라이즈 애플리케이션이 보내는 파라미터는 소문자만큼 자주 PascalCase(`?SessionId=`, `?Email=`)이므로, 자기 URL에서 본 이름을 입력한 운영자는 **동작하는 규칙이나 아무것도 하지 않는 규칙** 중 하나를 얻었고 그 차이는 저장된 행을 열기 전까지 보이지 않았습니다.
- **세는 쪽과 지우는 쪽이 달랐습니다.** `countPrivacyBlocked`는 설정된 이름을 trim했고 `filteredProperties`는 하지 않아, `" email "`처럼 공백이 붙어 저장된 규칙(콘솔은 trim하지만 API는 그대로 받습니다)이 **Data Quality 화면에 "차단됨"으로 보고되고 값은 저장됐습니다.** 규칙이 동작한다고 말하는 것이 유일한 일인 숫자가, 행 안에 그대로 있는 값에 대해 그렇게 말했습니다. 이제 하나의 `matchSet`이 양쪽이 비교하는 것을 만듭니다.
- **화면이 이 설정들이 무엇에 적용되는지 말합니다.** 브라우저 SDK는 Query String을 전송하지 않고 `utm_*`와 설정된 검색 파라미터만 읽어 origin + pathname을 보냅니다. 따라서 마스킹 목록과 「URL Query String 전체 제거」는 **Server API Key로 전송되는 Event**에 적용됩니다.

## v0.34.35

- **보존 작업이 `visitor_sessions`에서 행을 지운 적이 한 번도 없었습니다.** 이 테이블은 site·visitor·session과 **수집기가 뒤에 채우는 SSO User ID**, 그리고 그 사람이 그 세션에서 처음·마지막으로 보인 시각을 갖고 있습니다 — 신원 테이블과 같은 매핑입니다. v0.32.4의 수정이 `visitor_identities`·`visitors`·`identified_users`를 덮으면서 이 테이블을 지나쳤고, 그래서 **Raw Event와 Session이 사라진 뒤에도 사람 단위 기록이 무기한 남았습니다.** 의무를 지키려고 보존 기간을 설정한 운영자는 그것을 지키지 못한 상태였습니다.
- **개인 단위 삭제는 영향이 없었습니다** — 개인정보 요청 경로는 살아남은 이벤트로부터 파생 테이블을 재구축하기 때문입니다. 지나친 것은 증분으로 지우고 아무것도 재구축하지 않는 **기간 기반 보존**입니다.
- 이 테이블은 세션을 기술하므로 **세션과 함께 만료**합니다 — `sessions`가 쓰는 것과 같은 규칙, 같은 정책 컬럼. 테스트는 400일 전 행과 한 시간 전 행을 한 달 보존 기간 아래 두고 앞만 사라질 것을 요구합니다.
- 관리자 가이드의 보존 적용 범위 표에 이 색인을 명시했습니다.

## v0.34.34

- **저장한 Segment가 조회 기간 도중에 뜻을 바꾸고 있었습니다.** v0.34.33이 사내망 여부의 덮어쓰기를 멈추면서, **같은 직원이 릴리스 이전에는 `internal_traffic`이고 이후에는 `normal`**이 됐습니다. `traffic.class = normal`로 저장한 Segment는 날짜의 한쪽에서 그 사람을 포함하고 다른 쪽에서 떨어뜨렸습니다 — **하나의 기간 안에서**, 화면에는 이유를 말해 주는 것 없이. 리포트는 데이터가 바뀔 때 바뀌어야지 정의가 바뀔 때 바뀌면 안 됩니다.
- `analytics_events`에 **`client_class`**가 생겼습니다 — "어떤 클라이언트가 보냈는가"에 대한 답이며 경계의 양쪽에서 같게 읽힙니다. `internal_traffic`으로 저장된 Event는 **그 클라이언트가 다른 무엇으로도 분류되지 않았다는 뜻**이므로 `normal`로 읽힙니다.
- `raw_events.traffic_class`는 실제로 쓰인 값을 유지합니다 — Tracking Debugger가 보여 주는 값이자, 어떤 행이 왜 그렇게 보이는지 물을 때 필요한 값입니다.
- 분석을 위해 분류를 읽는 두 곳(Segment 필드 `traffic.class`, Semantic Metric의 `traffic_class` 필터)이 `client_class`를 읽습니다.

## v0.34.33

- **봇을 걸러내라는 가이드의 안내가 사내 인원 전체를 지우고 있었습니다.** `traffic_class`가 **서로 관계없는 두 사실**을 담고 있었기 때문입니다 — 수집기는 User-Agent로 클라이언트를 분류한 뒤, 주소가 등록된 사내망에 맞으면 그 답을 **`internal_traffic`으로 덮어썼습니다.** 온프레미스에서는 구조상 대부분이 사내망이므로 가이드가 권한 `traffic.class = normal`은 **모든 직원을 떨어뜨렸고**, 사내망 크롤러는 **크롤러가 아니라 사내 트래픽으로 기록되어** 어떤 `traffic.class` 필터로도 찾을 수 없었습니다. 안내의 양쪽이 서로 반대 방향으로 못 쓰게 되어 있었습니다.
- 네트워크 사실에는 이미 자기 자리가 있었습니다 — `is_internal` 컬럼과 Segment 필드 `traffic.internal`. **이제 각자 하나씩만 말합니다.** 사내망 크롤러는 `known_bot`이면서 `traffic.internal = true`입니다.
- 이전에 수집된 Event는 저장된 값을 유지하고, `internal_traffic`은 Semantic Metric에서 계속 유효하므로 저장한 정의는 그대로 열립니다.
- 테스트는 테스트 클라이언트의 대역을 사내망으로 등록한 뒤 직원 브라우저와 Uptime 감시를 보내 각각 `normal`·`monitoring`이면서 **둘 다 `is_internal = true`**일 것을 요구합니다.
- 사용자·관리자 가이드의 분류 표와 제외 안내를 고쳤습니다.

## v0.34.32

- **모든 직접 유입이 "사내망"으로 보고되고 있었습니다.** 개요의 유입 채널은 직접 유입을 `Direct`와 `Direct (사내망)`으로 나누는데 — 온프레미스 제품에서 그 행이 존재하는 이유인 구분입니다 — **"이벤트에 네트워크 이름이 붙어 있는가"**로 판단했습니다. **수집기는 모든 이벤트에 이름을 붙입니다**(대역에 맞지 않으면 `External / Unclassified`). 그래서 조건은 트래커로 도착한 **모든** 이벤트에 참이었고, **네트워크 대역을 하나도 설정하지 않은 사이트** — 정의상 모든 방문이 외부인 사이트 — 에서도 전부 사내망으로 보고됐습니다. 기록하는 컬럼은 같은 행의 `is_internal`이었습니다.
- 테스트는 대역 밖 주소에서 수집기를 통해 직접 방문을 넣고 **수집기가 실제로 쓴 값을 확인한 뒤** 사내망 항목에 들어가지 않을 것을 요구하며, 이어 같은 주소를 덮는 대역을 사내망으로 등록해 **안에서 온 방문은 거기 들어갈 것**을 요구합니다.
- Tracking Debugger의 어느 컬럼이 null인지에 대한 주석을 바로잡았습니다 — `network_name`은 외부 트래픽이 아니라 **수집기가 아닌 것이 쓴 행**에서 null입니다.

## v0.34.31

- **"프라이버시 정책이 무엇인가"를 일곱 곳이 각자의 인라인 SQL과 각자의 기본값으로 물었고, 기본값이 서로 달랐습니다.** Visitor Explorer의 다섯 표면 중 **둘은 `visitor_profiles`를 기본값 true로, 셋은 false로** 읽었습니다. 그 항목의 이름을 대지 않는 정책에서는 **타임라인과 검색은 동작하고 프로필 목록·Identity 리포트·`query_identity_graph`는 "관리자가 껐다"고 답했습니다.** 어디에도 오류는 없습니다 — 양쪽 다 쓰인 그대로 동작합니다.
- **Do Not Track은 배포 기본값이 true인데 false로 폴백했고, 설정 읽기가 실패하면 추적을 거부한 사람의 이벤트를 수집했습니다.** 모르는 것이 곧 수집하지 않는 것이어야 하는 자리입니다.
- **수집기는 정책을 결과를 버린 채 파싱했습니다.** 파싱되지 않는 값은 구조체 zero value가 되고 그것은 **IP 전체 보존·마스킹 없음·차단 없음·PII 탐지 없음**입니다 — 그렇게 저장되는 동안 콘솔은 설정된 정책을 보여 줍니다. 이제 파싱 실패는 배치를 거절합니다.
- 뿌리는 하나입니다: 이 보호 설정들에서 **zero value는 제품이 배포하는 값의 정반대**입니다. `internal/privacy`가 정책·배포 기본값·기본값 위에 얹는 파싱을 한 곳에서 갖습니다.
- **`PUT /api/v1/settings/{key}`가 그룹 전체를 교체했습니다.** 항목 네 개만 보낸 쓰기가 masked_parameters·blocked_properties·pii_detection_mode를 지웠습니다. 이제 저장된 값 위에 병합합니다.
- **콘솔 프라이버시 폼에는 오류 분기가 없었습니다.** 설정 읽기가 실패하면 **모든 보호 장치가 꺼진 화면**이 그려지고 클릭 한 번이면 그대로 기록됐습니다.
- 세 가지 규칙을 추가했습니다 — 기본값을 마이그레이션 seed에 붙들고, 다른 곳에서 프라이버시 항목을 꺼내는 것을 금지하고, 항목이 없는 정책에서 다섯 표면이 같은 답을 낼 것을 요구합니다.

## v0.34.30

- **중간에 멈춘 읽기가 짧은 목록이 되어 200과 함께 돌아가고 있었습니다.** 이 서비스의 행 반복문 93개 중 **52개가 행이 오지 않은 이유를 버렸고**, 그 밖의 **28개는 `rows.Err()`는 보면서 스캔 실패는 전부 떨어뜨렸습니다.** 스캔 실패는 나쁜 행 하나가 아닙니다 — 스캔은 모든 행에 같으므로 null을 돌려주기 시작한 컬럼 하나가 **모든 행을 한꺼번에 실패시키고** 화면은 빈 상태를 그립니다. 이 제품에서 빈 상태는 "여기서는 아무 일도 없었다"는 뜻이고, 그것이 아무도 보지 못했을 때 절대 말해서는 안 되는 단 하나입니다.
- **Data Quality 리포트**는 두 쿼리 오류를 모두 버리고 rows 핸들의 nil 여부만 봤기 때문에, 읽기가 실패하면 **"카디널리티 높은 차원 없음"과 "이슈 없음"**을 그렸습니다.
- **암호화 상태**는 세 컬럼을 세다가 실패하면 그때까지의 숫자를 그대로 답해, 끝까지 읽지 못한 컬럼에 대해 **복구 불가 키 0개**라고 보고할 수 있었습니다.
- **재암호화는 읽지도 못한 컬럼에 대해 "N건 재암호화, 0건 실패"라고 답했습니다.** 다음 키 폐기 때 여전히 옛 키로 봉인된 비밀값이 사라집니다. 이제 처리한 것을 감사 로그에 남기고 `REKEY_INCOMPLETE`로 컬럼을 지목하며 거절합니다.
- Visitor Search의 네 반복문은 실패로 빠져나갈 때 rows를 닫고 나갑니다.
- `TestEveryRowLoopReportsItsFailures`가 `internal/`의 모든 반복문을 읽고, 스캔 오류를 묶어 반복문 밖으로 내보낼 것(맨 `continue`는 같은 침묵입니다)과 뒤이어 `rows.Err()`를 확인할 것을 요구합니다 — 읽기는 행과 행 사이에서도 멈추고, 그건 `Scan`이 보지 못합니다.

## v0.34.29

- **Tracking Debugger가 네트워크 없는 이벤트를 전부 버리고 있었습니다.** `network_name`을 `string`으로 읽는데 그 값은 **이름 붙은 사내망 밖에서 온 모든 것에 대해 null**입니다 — 대부분의 사이트에서 대부분의 이벤트이고, **사내망을 설정하지 않은 사이트에서는 모든 이벤트**입니다. 스캔은 그 행들 전부에서 실패했고 실패는 버려졌으므로, **운영자가 이벤트 도착을 지켜보려고 여는 화면이 그것들을 조용히 빠뜨렸고**, 사내망이 없는 사이트에서는 아무것도 보여 주지 않았습니다 — **"아무것도 도착하지 않고 있다"와 정확히 같은 모습**으로. 이 화면이 존재하는 이유인 바로 그 결론입니다.
- **원인은 열일곱 곳이 지나가는 헬퍼였습니다.** `rowsToList`는 스캔 실패한 행을 **버리고** `rows.Err()`도 보지 않았습니다. 그리고 **스캔 실패는 나쁜 행 하나가 아닙니다** — 스캔은 모든 행에 같으므로 타입이 안 맞게 된 컬럼 하나가 **모든 행을 실패시키고**, 화면은 **데이터 없는 사이트와 똑같이 생긴 빈 목록**을 그립니다. (이 서비스의 행 반복문 93개 중 **52개**가 `rows.Err()`를 보지 않습니다.)
- 다른 열여섯 곳은 이제 주변 코드가 하는 방식대로 실패를 보고합니다 — 클로저는 오류를 반환하고 핸들러는 `writeQueryError`로 답합니다. 테스트는 네트워크 없는 이벤트 수를 세고 디버거가 그중 일부를 보여 줄 것을 요구합니다.

## v0.34.28

- **개인정보 내보내기가 한 행도 읽기 전에 "완전하다"고 선언하고 있었습니다.** 사람이 *"나에 대해 무엇을 갖고 있느냐"* 고 물었을 때 받는 파일인데, 응답 헤더와 감사 기록에 **완전함을 먼저 쓰고** 스트리밍했습니다 — **주장이 먼저 나가고 되돌릴 수 없습니다.** 중간에 실패한 읽기는 여전히 완전하다고 말하는 **더 짧은 파일**을 만들었고, `rows.Err()`는 확인되지 않았고, **디코딩되지 않는 행은 `continue`로 건너뛰었습니다** — 물어본 사람에게서 데이터를 빼놓는 일을, 주석을 달자면 "넘어감"이라고밖에 쓸 수 없는 한 줄이.
- **이제 보내기 전에 만듭니다.** 모든 실패는 파일 대신 **오류**로 답하고, 헤더와 감사 기록은 **참이 된 뒤 마지막에** 씁니다. 너무 큰 내보내기는 상태 코드와 해결책과 함께 **거부**합니다 — 요청에는 선택적 기간이 있어 좁히는 것은 운영자가 할 수 있는 일이고, **완전하다고 주장하는 반쪽 파일은 아무도 할 수 있는 일이 없습니다.**
- **같은 읽기가 삭제 경로에도 있었고 거기서도 오류를 무시했습니다.** 거기서 놓친 기기는 더 짧은 파일이 아니라 **그 사람이 지워 달라고 한 데이터가, 완료로 기록된 요청 안에서, 그대로 남아 있는 것**입니다.
- 기존 테스트는 200에 빈 본문이 아닌지만 봤습니다. 이제 **데이터베이스가 그 사람에 대해 갖고 있는 건수**를 세어 파일이 정확히 그만큼 담는지 요구합니다 — 한 건만 빼면 `the export carries 1 events and the database holds 955 for this person`으로 실패합니다.

## v0.34.27

- **짧게 끝난 내보내기가 온전해 보였습니다.** 내보내기는 스트리밍이고 첫 행과 함께 헤더가 나가므로 **무언가 잘못될 시점에는 이미 200이고 이미 다운로드**입니다 — 바꿀 상태가 남아 있지 않습니다. 그래서 파일은 짧게 끝나고 **깨끗하게 열리는 CSV, 아무도 짚을 수 없는 빠진 행**, 끝까지 읽히지 않은 기간을 대신하는 파일이 되었습니다.
- 두 경로 다 흔적이 없었습니다. **`rows.Err()`를 한 번도 읽지 않아** 중간에 실패한 읽기가 그냥 루프를 끝내고 반환했고(csv writer 오류도 버려졌습니다), **행 수 제한이 조용했습니다** — 10만 건은 실패가 아니지만 **정확히 10만 건을 받은 사람은 완전한 것과 잘린 것을 구분할 수 없고**, 그 차이는 그들이 갖고 있다고 생각하는 기간입니다.
- 이제 **마지막 줄이 어느 쪽인지 말합니다**: 실패는 이유와 몇 건까지 나갔는지, 제한은 도달한 숫자와 어떻게 해야 하는지. NDJSON은 객체 하나, CSV는 **`#momento`로 시작하는 보이는 행**. **완전한 내보내기는 아무것도 덧붙이지 않습니다** — 온전한 파일에 붙는 안내는 안내를 무시하는 법을 가르칩니다. 제한은 이름 붙은 상수라 쿼리와 메시지가 어긋날 수 없습니다.
- 보다가 확인하고 멀쩡했던 것: CI가 **콘솔·SDK 스위트도** 돌리고 콘솔 빌드가 `tsc -b`라 타입 오류가 main에 닿을 수 없으며, 정기 배달 **여덟 종류 전부**가 payload를 들여다보는 테스트로 검사됩니다.

## v0.34.26

- **Funnel의 경로 분석이 사이트가 거부할 기간을 제시하고 있었습니다.** 기간 규칙은 *두 공유 컨트롤이 정책을 적용하는가*와 *그것을 붙이는 화면이 한도를 넘기는가*를 보는데, **둘 다 "공유 컨트롤을 쓰는 화면"에 대한 것**입니다. 경로 분석은 둘 중 어느 것도 쓰지 않고 **7·30·90을 하드코딩**했습니다 — `AnalysisToolbar`가 갖고 있던 바로 그 결함이, **그것을 잡은 규칙이 들여다보지 않는 유일한 화면**에서. 규칙이 컨트롤을 기준으로 쓰였기 때문에 **컨트롤을 쓰지 않는 화면이 지나갔습니다.**
- 14일로 제한된 사이트에서 그 선택기는 `RANGE_EXCEEDS_POLICY`로 답할 기간 두 개를 제시했습니다. 이제 다른 모든 곳처럼 `RangeSelect`를 지나갑니다.
- **규칙은 질문을 반대로 놓습니다**: *어떤 화면도 자기 기간 선택지를 직접 그려서는 안 된다.* 선택기를 되돌리면 파일 이름과 제시한 숫자를 대며 실패합니다 — 전에는 아무것도 보고하지 않았습니다.

## v0.34.25

- **규칙에 정확히 MCP 크기만큼 구멍이 뚫려 있었습니다.** *"모든 무거운 조회는 분석 제한 시간 아래에서"* 규칙의 테스트가 `(w, r)` 모양 핸들러만 찾는데, `mcpCall`은 디코딩된 요청을 **세 번째 매개변수**로 받습니다 — 그래서 **도구 스물두 개**(에이전트가 기간과 절단면을 고르고, **일곱은 기간 없이 전체 이력**을 읽는)가 **한 번도 검사되지 않았습니다.** 제품에서 가장 자유롭게 넓혀지는 표면이고, **아무도 스피너를 보며 포기하지 않는** 곳입니다. **구멍이 뚫린 규칙은 규칙과 똑같이 읽힙니다** — "규칙이 닿지 않는 자리 찾기"가 찾았고 코드를 읽는 것은 못 찾았습니다.
- 매처는 이제 **매개변수가 몇 개든** 응답 writer와 요청을 받는 함수를 찾아 **열일곱 개**를 봅니다. 제한 시간은 변수가 아니라 **요청에 붙입니다** — 도구들이 `*http.Request`를 받아 스스로 컨텍스트를 읽는 헬퍼로 데이터베이스에 닿기 때문입니다.
- **제한 시간이 생기면 할 말도 필요합니다.** 도구는 드라이버의 말을 그대로 답해서, 시간이 다 된 조회가 에이전트에게 `context deadline exceeded`라고 말했습니다 — **행동할 것이 없고, 그런 에이전트는 같은 호출을 반복합니다.** 이제 화면과 같은 코드와 안내(기간 줄이기·Segment·정기 배달)를 답합니다. 인식되지 않는 오류는 **자기 말을 유지합니다** — "Semantic metric not found"를 query failure로 꾸미는 건 무엇이 잘못됐는지에 대해 거짓을 말하는 것입니다.
- **이벤트 내보내기는 의도적으로 그대로입니다**: `raw_events`를 읽어 규칙이 부르지 않고 그게 맞습니다 — 내보내기는 다운로드이지 누군가 기다리는 화면이 아니며, 이미 행 수 제한과 클라이언트가 떠나면 취소되는 요청으로 묶여 있습니다.

## v0.34.24

- **JSON이 아닌 200이 "데이터 없음"으로 도착하고 있었습니다.** 콘솔의 모든 요청이 지나가는 `api()`가 본문을 `response.json().catch(() => ({}))`로 읽고 그것을 돌려줬습니다 — **JSON이 아닌 것을 실은 200은 필드가 없는 객체**가 되고, 거기서 읽은 모든 숫자가 `undefined`가 되고, 화면은 **이벤트를 한 번도 보내지 않은 사이트에 그리는 그 빈 상태**를 그렸습니다. 프록시의 오류 페이지, 게이트웨이의 점검 페이지, 앞단의 로그인 리디렉션이 전부 **200에 HTML**을 실어 답하고, **온프레미스가 바로 서비스 앞에 무언가가 서 있는 곳**입니다.
- 이제 오류이고 화면이 설명합니다: *"요청이 Momento가 아닌 무언가에 닿았습니다 … **데이터가 없는 것이 아니라 답이 도착하지 않은 것입니다**"*. 다시 시도를 제안합니다 — 앞단의 로그인 리디렉션은 다른 곳에서 로그인하면 풀리기 때문입니다.
- **파싱과 판정을 분리했습니다**: 실패한 요청의 본문도 JSON이 아닐 수 있고 그때는 **상태 코드가 유일한 정보**이므로, 그것을 "JSON이 아님"으로 덮어쓰지 않고 502를 502라고 말합니다.
- **이 파일에는 테스트가 하나도 없었습니다.** 이제 넷입니다: 파싱 안 되는 성공은 거부, 정상·빈 성공은 그대로 통과, 서버가 준 오류 코드와 메시지가 화면까지 살아 도착, 본문이 JSON이 아닌 오류는 여전히 502.

## v0.34.23

- **네트워크가 잠깐 끊기면 멀쩡한 세션이 로그아웃됐습니다.** 세션 확인이 **어떤 실패든** "로그인 안 됨"으로 다뤄서 — 네트워크 끊김, 500, 타임아웃 전부 — 사용자를 비우고 **로그인 폼**을 보여 줬습니다. 다시 로그인해도 같은 이유로 실패하고 화면은 **왜인지 말하지 않습니다.** 멀쩡한 세션을 가진 사람이 로그아웃되고 **해결책은 비밀번호를 다시 치는 것**이라고 안내받았습니다.
- **서버가 거부한 것(401·403)만이 그 질문에 대한 답입니다.** 그 밖은 알아내지 못한 것이고, 이제 둘은 화면에 다르게 도착합니다: 거부는 로그인 폼, 확인 실패는 *"로그아웃된 것이 아니라 서버에 닿지 못한 것입니다"* 와 오류 내용, **다시 확인** 버튼.
- **로그아웃은 서버 응답과 무관하게 로컬 상태를 비웁니다** — 나가겠다고 한 사람은 나간 것이고, 요청 실패가 그를 로그인된 것처럼 남겨 둬서는 안 됩니다.
- 한 컨텍스트에서 둘, 지난 릴리스에 `SiteContext`에서 둘. **넷의 공통점은 어디에 있는가입니다** — 셸의 컨텍스트는 **React Query 밖**에 있어서 이 콘솔이 실패한 읽기를 보고하려고 갖고 있는 **어떤 규칙도 닿지 않고**, 모든 화면이 그 위에 서 있습니다.

## v0.34.22

- **늦게 도착한 이전 사이트의 응답이 이길 수 있었습니다.** 사이트의 환경 목록을 읽는 effect에 **취소가 없어서**, 사이트를 빠르게 바꾸면 두 읽기가 동시에 날고 느린 쪽이 이전 사이트의 것이면 **나중에 도착해 이깁니다.** 선택기는 **이전 사이트의 환경 목록을 새 사이트 이름 아래** 제시하고, 거기서 고른 값이 **새 사이트에는 없을 수도 있는 채로** 모든 화면에 전달됩니다 — 지난 릴리스의 조회 키 문제와 같은 모양이 **한 층 아래에서**. 요청은 옳았고, 읽는 사람이 보게 된 것은 아니었습니다.
- **그리고 선택된 환경에 의존하면서 그 환경을 설정하고 있었습니다** — prd와 stg를 오갈 때마다 목록을 다시 가져와 아무것도 새로 배우지 않았습니다. 이제 현재 값을 **ref로 읽습니다**: effect가 필요로 하지만 다시 시작할 이유는 아닌 입력.
- 테스트가 effect의 **의존성 배열을 직접 읽어** 사이트 하나뿐일 것과 **정리 함수가 있을 것**을 요구합니다. 환경을 되돌리면 거기 무엇이 들어 있는지 대며, 정리 함수를 지우면 어느 응답이 이기는지 말하며 실패합니다.

## v0.34.21

- **"사이트가 없습니다"가 "목록을 못 읽었습니다"와 같은 말이었습니다.** `AppShell`은 *"모든 화면이 React Query로 읽으므로 구독 하나가 전부를 덮는다"* 고 적어 뒀고 화면들에 대해서는 참인데, **셸 자신의 부팅은 화면이 아닙니다.** `SiteContext`는 사이트·환경 목록을 React Query 밖에서 **catch 없이** 읽었습니다. 사이트 목록이 실패하면 `site`가 null이 되어 그것을 가드로 쓰는 **화면 열다섯 개가 전부** *"분석할 사이트가 없습니다 — 첫 사이트를 만들고 Tracking SDK를 설치해 보세요"* 를 **사이트 만들기 버튼과 함께** 그렸습니다.
- 세션이 만료됐거나 네트워크가 끊긴 사람은 사이트가 없다는 말을 듣고 **이미 가진 사이트의 중복본을 만들어 고치라는 권유**를 받았습니다 — 오류 메시지보다 나쁜, **행동이 딸려 오는 오답**입니다. 이제 실패를 기록하고 `NoSite`가 둘을 구분해, **열다섯 화면 전부가 어느 것도 고치지 않고** 그 구분을 갖습니다. 환경 목록도 잡습니다 — 사이트에는 환경이 최소 하나 있으므로 **못 읽은 것은 실패이지 빈 답이 아닙니다.**
- **테스트 첫 판본이 주입된 결함을 통과했습니다.** `States.tsx`에서 문자열 `loadError`만 찾았는데 `const loadError = null`에도 그게 있어, 컨텍스트 읽기를 상수로 바꿔도 초록이었습니다. 이제 그 값이 **`useSite()`에서 오는지**를 봅니다.

## v0.34.20

- **화면 넷이 환경 전환을 무시하고 있었습니다.** `keepPrevious.ts`는 *"빈 화면보다 나쁜 단 하나는 한 사이트의 숫자가 다른 사이트 이름 아래 표시되는 것 … 모든 분석 조회 키는 둘 다 담습니다"* 라고 적어 뒀는데 넷은 아니었고, 결과는 그 문장이 막으려던 것보다 **나쁩니다**. `rangeQuery`가 환경을 URL에 넣으므로 **요청은 옳았지만**, React Query는 **가져올지 말지를 키로 판단**합니다 — 키가 안 바뀌면 **아무 요청도 일어나지 않고**, 화면은 **방금 떠난 환경의 캐시**로 **새 환경 이름 아래** 답합니다.
- 이커머스·사내 사용 현황·방문자 검색·방문자 추적. 프로덕션에서 스테이징으로 바꾸면 **툴바 칩만 바뀌었습니다.** 그 숫자들은 읽는 사람이 알아챌 방식으로 낡지 않았습니다 — **이제 아무도 묻지 않는 질문에 대한 진짜 답**이었으니까요. 나머지 열아홉 개는 이미 옳았고, 그래서 읽어서는 알아채기 어려웠습니다.
- **규칙은 목록이 아니라 소스에서 읽습니다**: *URL을 `rangeQuery`로 만드는 조회는 답이 환경에 따라 달라지므로 키가 그렇게 말해야 한다.* 테스트가 `useQuery` 블록을 직접 찾고 **스무 개 미만이면 통과시키지 않습니다**(매처가 망가지면 "전부 올바르다"고 보고하는 대신 실패해야 하므로).

## v0.34.19

- **같은 사이트가 식별자가 들어온 문에 따라 다른 답을 받고 있었습니다.** `identify()` 주석은 *"수집기의 개인정보 필터는 이 값을 보지 않으므로 여기가 유일하게 결정하는 자리"* 라고 했는데, v0.34.0부터 사실이 아닙니다 — 서버 대 서버 수집은 브라우저를 거치지 않고, 그 점이 "트래커가 유일한 자리"인 것을 설계가 아니라 결함으로 만들었습니다. 주석을 고치자 나머지가 나왔습니다: 두 반쪽은 **두 언어로 쓰인 하나의 규칙**이고 트래커는 둘이 "같은 것을 거부한다"고 주장하는데, **아니었습니다.** 트래커는 식별자 속 **긴 숫자 나열**을 거부하고 수집기는 탐지하지 않아, 브라우저는 `user-9988776655`를 보낼 수 없고 **서버 대 서버 통합은 보낼 수 있었습니다.**
- 수집기가 이제 그 규칙을 적용하되 **사용자 ID에만** 적용합니다. `maskPIIString`에는 **의도적으로 넣지 않았습니다** — 그건 모든 속성을 훑고, 주문 번호·거래 ID·타임스탬프가 전부 긴 숫자 나열이라 **아무것도 보호하지 않으면서 평범한 데이터를 파괴**하게 됩니다. 사용자 ID는 **그 값이 사람이 되는 값**이라 다릅니다.
- 형태들은 `testdata/pii_identifiers.json`에 있고 **양쪽 테스트가 같은 파일을 읽습니다** — 한쪽에 추가한 예시는 다른 쪽이 통과해야 하는 예시가 됩니다. 파일은 **양면을 담습니다**: 거부할 식별자와, `identify()`가 담으라고 있는 것들(사번·불투명 ID·계정명). 전부 거부하는 규칙은 아무것도 보호하지 않으면서 한쪽만 보는 테스트를 통과하기 때문입니다.

## v0.34.18

- **나란히 놓인 두 전환율에 설명이 없었습니다.** `metricMeaning`은 자기 목적을 *"서로 헷갈릴 수 있는 지표 이름을 설명한다"* 고 적어 뒀는데, 쿼리 빌더는 `user_conversion_rate`와 `session_conversion_rate`를 나란히 제공하면서 **둘 다 설명하지 않았습니다.** 한 단어만 다른 두 이름에 **서로 다른 분모** — 두 번 전환한 사람은 앞에서는 1, 뒤에서는 2입니다. 이 모듈이 존재하는 정확히 그 경우이고, 고르는 사람에게는 이름 말고 아무것도 없었습니다. 이제 둘 다 **무엇을 무엇으로 나누는지** 말합니다.
- **규칙은 기억해야 할 두 번째 목록이 아니라 제공 목록에서 끌어냅니다**: *제공되는 다른 지표와 단어를 나눠 쓰는 지표는 설명이 있어야 한다.* 테스트가 쿼리 빌더의 `metrics` 배열을 직접 읽어 해당하는 것들을 계산하므로, **기존 지표 옆에 새 지표를 추가하면 이미 규칙에 걸립니다.**
- 함께 확인하고 참이었던 것: `sessions`/`sessions_started`가 *"어느 쪽이 어느 쪽인지 말하는 이름으로 둘 다 존재한다"* — 둘 다 제공되고 설명도 있습니다. `compareFunnelSeries`는 모든 Segment를 baseline과 비교하고 **20명 미만 Cohort는 거부**합니다.

## v0.34.17

- **"보존이 한 번도 안 돌았다"와 "읽기가 실패했다"가 같은 답이었습니다.** `retentionRun`은 자기에 대해 *"정책만으로는 운영자가 요청한 것을 알 뿐 실제로 일어나고 있는지는 알 수 없었습니다 — 한 달째 실패하는 작업이 할 일 없는 작업과 똑같아 보였습니다"* 라고 적어 뒀고, 기록 자체는 실패도 남깁니다. 그런데 **읽는 쪽이 어떤 에러에서도 `nil`을 돌려줬고**, `nil`은 한 번도 안 돌았을 때 화면이 보여 주는 것입니다 — **운영자가 "뭔가 일어나고 있나"를 물으러 여는 화면이** "아무 일도 없었습니다"라고 답했습니다. 그 기록이 없애려던 모호함이 다른 문으로 들어온 것입니다.
- **Workspace 집계가 존재하는 이유는 한 번도 테스트된 적이 없었습니다.** *"두 서비스에서 보인 사람은 여기서 한 사람"* 이라는 주장은 참이고 응답도 중복 제거 인원과 서비스별 합을 나란히 싣지만, 픽스처는 자기를 *"두 서비스, 양쪽에서 활동하는 SSO 사용자"* 라고 설명하면서 **두 번째 서비스에 이벤트가 하나도 없습니다.** 이제 테스트가 그 사람을 실제로 만듭니다(수집기를 통해 전송) — **Workspace 5명, 서비스별 합 6명.** 서비스 행들이 옆에 적힌 합과 더해지는지도 확인하고, 고유 인원을 서비스별로 세게 만들면 실패합니다.

## v0.34.16

- **정책 화면이 한도가 아닌 것을 한도로 보여 주고 있었습니다.** Query Policy 엔드포인트는 다섯 한도와 함께 `defaults`(저장된 정책이 있는지 여부를 말하는 **불리언**)를 답하는데, 화면은 응답 **전체를 폼에 캐스팅**했습니다(`policy.data as typeof policyForm`) — TypeScript는 받아들이고 브라우저는 신경 쓰지 않습니다. 폼은 자기가 가진 키마다 컨트롤을 그리므로, 관리자는 **여섯 번째 숫자 입력란**을 봤습니다: 라벨 맵에 항목이 없어 **원본 키 `defaults`** 가 라벨이 되고 **숫자 입력란에 불리언**이 앉은 채로. 이건 **어떤 한도가 적용 중인지 알려 주는 화면**입니다.
- 이제 다섯 개를 **이름으로** 가져오고, 응답이 빠뜨린 값은 **화면에 있는 값을 유지**하며(부분 응답이 보고 있는 컨트롤을 비우지 않도록), **유한한 숫자가 아닌 값은 받아들이지 않습니다.** 이번 조사를 시작하게 한 주석의 주장 — 가드와 관리 화면이 같은 정의를 읽는다 — 은 **참이었습니다.**
- **적어 두되 고쳤다고 하지 않는 것**: 세션 중 전체 스위트 한 번이 **부하 하네스의 지연 표를 출력하며** 실패했는데, 그 하네스는 opt-in이고 그 명령에서 켜져 있지 않았습니다. 이후 전체 실행 세 번(둘은 캐시 무시)이 통과했습니다. **재현하지 못했고 그것을 이유로 아무것도 바꾸지 않았습니다.**

## v0.34.15

- **콘솔이 사이트 정책이 거부할 기간을 제시하고 있었습니다.** 서버는 `max_exact_days`를 보내며 *"콘솔은 이 값으로 기간 선택지를 만들므로 정책이 거부할 범위를 제시하는 일이 없습니다"* 라고 적어 뒀는데, 그건 `RangeSelect`에서만 참이었습니다. `AnalysisToolbar`는 **7·30·90을 하드코딩**했고, 그건 **개요와 방문자 인사이트 화면의 컨트롤**입니다. 14일로 제한된 사이트에서 드롭다운은 `RANGE_EXCEEDS_POLICY`로 답할 기간 두 개를 제시했습니다 — 사람들이 가장 먼저 여는 두 화면에서, **기다린 뒤에야**. 관리자는 데이터베이스를 지키려고 한도를 내리는데 콘솔은 모든 읽는 사람에게 그것을 넘으라고 권하고 있었습니다.
- **기간을 제시하는 컨트롤이 한도 적용 여부를 스스로 정할 수는 없습니다.** 테스트가 소스를 읽어 모든 기간 컨트롤이 `allowedRanges`로 거르는지, 그것을 붙이는 모든 화면이 사이트 한도를 넘기는지 확인하고, 마운트된 컨트롤을 **8개 미만으로 찾으면 통과시키지 않습니다.**
- **사이트 관리 라우트를 한 곳의 멤버십 검사에 묶었습니다.** `resolveSiteByID`가 존재하는 이유는 여섯 관리 핸들러가 각자 정하다 **넷이 틀리게 정했기** 때문입니다 — 한 Workspace에만 속한 `workspace_admin`이 다른 Workspace의 사이트를 이름 바꾸고, 키를 회전시키고, **삭제할 수 있었습니다.** 미들웨어는 호출자가 **어딘가의** `workspace_admin`인지만 검사합니다. 테스트는 핸들러가 아니라 **라우트를 읽습니다** — 그 속성은 호출자가 준 uuid로 주소 지정된다는 것에 속하기 때문입니다.

## v0.34.14

- **Segment의 행동 기반 집계가 한 문장 안에서 두 번 실행되고 있었습니다.** `entity.sessions >= 3` 같은 조건은 `entity_id IN (SELECT ... GROUP BY entity_id HAVING ...)`로 컴파일되고, 그 서브쿼리는 **상관되어 있지 않습니다** — 필터링 중인 행을 참조하는 것이 없습니다. 그런데 Cohort 그리드는 Segment 조건을 **두 번** 적용합니다(Cohort 정의에 한 번, 재방문 활동에 한 번 — 세지도 않은 사람을 유지시키면 안 되므로). 그래서 같은 서브쿼리가 두 번 나타나고 PostgreSQL은 **사이트 전체 이력에 대해 두 번 실행**했습니다.
- `CompileHoisted`가 각 집계를 **이름 붙은 CTE로 끌어올리고** 그 자리에 참조를 남깁니다. **이것들만 움직입니다** — `event.has`는 바깥 행에 대한 상관 EXISTS라 제자리에 남습니다. **cohort-90d+segment 6.838s → 5.410s**, cohort 365d+segment 6.979s → 5.869s.
- **"같은 조건"은 SQL에 대한 주장이므로 같은 데이터에 양쪽을 실행해 누가 나오는지 비교합니다.** 다섯 정의는 부주의한 hoist가 어긋날 자리들입니다: 집계 단독, 이벤트 수준 조건과 AND, 이벤트 수준 조건과 OR, 집계 둘, 중첩 그룹. **양쪽 모두 누군가를 골라야 합니다** — 빈 집합 둘은 어느 쪽이 틀렸든 일치하므로. 실제로 "집계 둘"의 첫 판본이 아무도 고르지 않아 둘 다 매칭되는 쌍으로 바꿨습니다.
- `Compile`은 조건이 한 번만 나타나는 호출부를 위해 기존 동작을 그대로 유지합니다 — 거기서는 CTE가 아무것도 벌어 주지 않습니다.

## v0.34.13

- **Cohort 그리드가 한 분기를 묻는데 사이트 전체를 묶고 있었습니다.** 사람의 Cohort은 첫 활동이 떨어지는 구간이고 그건 전체 이력이 필요하므로, 그리드는 **수집한 모든 이벤트를 묶어** 답했습니다 — 200만 이벤트에서 그 묶기는 **130MB를 디스크로 정렬**했습니다. 일별 방문자 롤업이 이미 답을 갖고 있고(`insight.FirstSeenCTE`, 개요의 신규 사용자 수가 읽는 정의), **둘 중 더 진실한 쪽**이기도 합니다 — Raw Event는 만료되지만 롤업은 유지되므로 초기 이벤트가 만료된 사람을 이벤트 판본은 **다시 신규라고 불렀습니다.** 같은 행에 **쿼리 2.59s → 1.93s**, API 경유 2.456s → 2.164s.
- **두 정의가 어긋날 수 없게 했습니다.** Cohort 이벤트나 Segment는 어떤 이벤트가 Cohort을 정의하는지 좁히므로 그 경우는 이벤트를 계속 읽습니다 — 즉 "처음 본 시점"의 정의가 둘 남고, **오늘 일치하는 둘은 어긋날 수 없는 둘과 다릅니다.** 테스트가 같은 기간에 그리드를 양쪽 경로로 실행해(모집단이 동일하도록) **셀 단위로 같은 답**을 요구합니다. 롤업 읽기에서 신원 조인을 빼면 `cohort 0 size: the rollup says 3 and the events say 2`로 실패합니다.
- **실패한 조회가 "그런 사람 없음"으로 읽히고 있었습니다.** `resolveTraceSubject`가 존재 확인 두 개를 버려서 **데이터베이스 실패가 "찾지 못함"** 이 되었고, 누군가를 찾던 관리자는 그 사람이 존재하지 않는다는 답을 받았습니다. 첫 조회의 어떤 에러든 "행 없음"으로 다루던 것도 고쳤습니다 — 그 뜻인 것은 `pgx.ErrNoRows` 하나뿐입니다.
- **재지만 싣지 않은 것**: 행동 기반 집계는 `entity_id IN (서브쿼리)`로 컴파일되는데 `entity_id`는 뷰가 계산하는 값이라 통계가 없어 PostgreSQL이 **66억 행으로 추정**하고 정렬을 고릅니다. 멤버십을 materialized CTE로 끌어올려 조인하면 **6.9s → 5.2s**로 일관되게 빨라집니다. 싣지 않은 이유는 Segment 컴파일러가 집계를 **이름 붙은 CTE로 내보내게** 해야 하고, 부주의하면 **이벤트 수준과 사람 수준이 섞인 조건이 고르는 대상이 바뀌기** 때문입니다.

## v0.34.12

- **데이터 품질 화면의 수집 적체 수치는 한 번도 동작한 적이 없습니다.** 쿼리가 `event_inbox.received_at`을 읽는데 **그런 컬럼은 없습니다**(그 테이블에는 `created_at`이 있습니다) — 작성된 날부터 모든 요청에서 실패해 왔고, **에러가 버려졌으므로** 화면은 "대기 0건, 지연 0초"를 보고했습니다. 운영자는 그 두 숫자로 수집이 건강한지 판단하는데, 받을 수 있는 답은 **"전부 정상" 하나뿐**이었습니다 — 건강 화면이 기본값으로 절대 주면 안 되는 답입니다. 테스트가 실제 작업을 받은 편지함에 넣고 화면이 그것을 보는지 확인합니다.
- **찾은 방법은 찾아서가 아니라 에러 버리기를 그만둬서입니다.** **도입 모집단**은 화면의 모든 Adoption 비율의 분모라 버려진 실패가 **모든 기능을 아무도 안 쓰는 것처럼** 만듭니다. **실험 변형 수**는 버려지면 사용자 0명·전환 0건이 되고 비교는 그것을 **진 변형**으로 읽습니다. **검색 요약**은 아무도 검색하지 않는 사이트를 보고합니다. 그리고 **진단 화면의 네 읽기**가 가장 나쁩니다 — 그 화면의 모든 검사가 거기서 파생되므로, 실패한 쿼리는 "지난 24시간 이벤트 0건"이 되고 검사는 그것을 **"수집이 안 되고 있습니다"** 로 바꿉니다. 운영자는 **자기 쿼리가 깨진 화면으로부터 트래킹이 깨졌다는 말을 듣고** 트래커를 보러 갑니다.
- 전부 `writeQueryError`를 지나갑니다. **Cardinality 한도만 의도적으로 관대한 읽기를 유지합니다** — 그건 측정이 아니라 설정이고, 행이 없는 환경은 정당하게 설정하지 않은 것입니다.
- **검색 리포트가 세 번 기다리고 있었습니다.** 독립적인 세 읽기(합계·검색어·조치 대상)가 차례로 돌아 페이지가 셋의 합을 기다렸습니다. 이제 한 번에 나갑니다: **4.592s → 2.910s**(90일 4.486s → 2.806s).

## v0.34.11

- **무거운 조회 열 개가 제한 시간 밖에 있었습니다.** `analyticalContext`는 자기를 이렇게 설명합니다 — *"제한이 없으면 10년짜리 범위 하나가 브라우저가 포기할 때까지 연결을 붙잡고, 운영자는 이유 대신 멈춘 페이지를 봅니다. **그래서 모든 무거운 조회는** 제한 시간 아래에서 실행됩니다."* 이벤트·페이지·방문자 목록, **쿼리 빌더**, 검색 리포트, 기능 인텔리전스, Journey 분석 둘, 실험 리포트, 자연어 분석이 전부 `analytics_events`를 **요청 자신의 컨텍스트로** 읽고 있었습니다. 넓힌 범위 하나가 연결을 붙잡고 **탭을 닫는 것만이 그것을 끝냅니다** — 제한 시간이 존재하는 바로 그 실패입니다. 그중 쿼리 빌더가 가장 나쁩니다: 기간·차원·Segment를 읽는 사람이 **자유롭게 고르는** 유일한 화면입니다.
- 열 개 모두 제한 시간 아래로 들어갔고 실패는 `writeQueryError`를 지나갑니다 — 시간이 다 된 조회는 드라이버 메시지를 실은 맨 500이 아니라 **안내가 붙은 `QUERY_TIMEOUT`** 으로 답합니다.
- **테스트가 그 주장을 붙잡습니다.** 소스를 읽습니다 — 행동 기반으로 쓰려면 쿼리를 일부러 느리게 만들어야 하고 그건 규칙이 아니라 픽스처를 고정합니다. `analytics_events`를 읽는 핸들러를 15개 미만으로 찾으면 **실행을 거부합니다**(정규식이 매칭을 멈추면 "전부 묶여 있다"고 보고하는 대신 실패해야 하므로). 하나를 되돌리면 이름과 줄 번호를 대며 실패합니다.
- **경험 리포트가 두 번 기다리고 있었습니다.** 사이트 전체 측정과 코호트별 측정이 두 단계였고 **두 번째가 첫 번째에서 필요로 하는 것은 없었습니다** — Segment 3개면 네 개 중 가장 느린 것을 기다린 뒤 다시 네 개 중 가장 느린 것을 기다렸습니다. 이제 같은 `QueryConcurrency` 천장 안에서 한 번에 나갑니다: **7.524s → 5.145s**(90일 7.378s → 4.847s). 더 이상 제품에서 가장 느린 리포트가 아닙니다.

## v0.34.10

- **`GROUP BY` 안의 `count(DISTINCT ...)`도 같은 문제입니다.** 그 집계는 해시로 답할 수 없어 PostgreSQL이 `(그룹, distinct 키)`로 기간 전체를 정렬합니다 — 이벤트 리포트는 **200만 행을 묶어 여섯 줄을 답합니다.** 두 번 묶으면(이벤트와 사람으로, 그다음 이벤트로) 해시 집계 두 번으로 같은 행에 도달합니다: **쿼리 4.06s → 1.57s**(행 동일), **API 경유 4.230s → 1.408s**.
- **접지 않은 것들과 그 이유.** 현재 기간 채널 읽기는 고유 인원과 고유 세션 **두 개의 다른 키**를 세므로 그대로 뒀습니다 — 하나로 접으려면 "세션은 평생 한 사람의 것"을 가정해야 하고, 그건 **누군가 세션 중간에 로그인하기 전까지만** 맞습니다. 사내 사용 현황의 여섯 기준, 기기별 행, 그룹된 오류 목록도 같은 이유입니다. 방문자 목록은 **정렬된 `array_agg`** 가 어차피 정렬을 강제해 얻을 것이 없고, 정렬된 집계 주위를 접는 것은 답을 조용히 바꾸기 좋은 방법이라 그대로 뒀습니다.
- 부하에서 모든 프로브가 더 빠르거나 같고 하네스는 통과합니다.

## v0.34.9

- **`count(DISTINCT ...)`는 해시로 답할 수 없습니다** — PostgreSQL은 그걸 위해 입력 전체를 정렬하고, 200만 이벤트에서 그 정렬은 **디스크로 넘칩니다**(임시 파일 100MB). 같은 데이터베이스·연결·캐시에서 측정: **지표 집합 2.50s → 1.25s**, **인사이트 기간 집계 3.64s → 2.40s**, 단순 고유 인원 수 **2.17s → 0.98s**. 지표 집합은 개요마다 두 번·인사이트 리포트마다 두 번·정기 배달마다 한 번 돕니다. 둘 다 **사람 단위로 먼저 접고** 그룹을 셉니다 — 이벤트 수도 같은 패스에서 나오므로 두 번 읽지 않습니다. 다시 쓴 쿼리가 원본과 **바이트 단위로 같은 행**을 답하는지 적용 전에 확인했습니다. 엔터프라이즈 리포트의 같은 모양 셋도 함께 고쳤습니다.
- **동봉하던 `compose.yml`이 데이터베이스에 `/dev/shm`을 주지 않고 있었습니다.** Docker 기본값은 64MB이고 PostgreSQL은 병렬 질의의 공유 해시 테이블을 거기에 둡니다. 부하 하네스가 `could not resize shared memory segment ... No space left on device`로 **500을 반환**했습니다. 위 재작성이 만든 문제는 아니지만(어떤 병렬 계획도 그럴 수 있습니다) 재작성이 병렬 계획을 흔하게 만들고, 뜻은 정확히 이렇습니다 — **리포트는 커질수록 느려지지 않습니다. 되고, 되고, 되다가, 플래너가 병렬로 가기로 한 날 실패합니다.** `shm_size: 1gb`를 설정하고, 오프라인 가이드는 직접 운영하는 컨테이너에도 같은 값을 주라고 말하며, 테스트가 둘 다 고정합니다.
- **그 실패에 말이 붙습니다.** `shared memory`가 들어간 `53100`은 기간이 넓어서 생긴 실패가 아닌데, 일반 실패로 보고하면 읽는 사람을 **문제가 아닌 기간을 좁히러** 보냅니다. API가 설정 이름을 대고, 콘솔은 **계획이 바뀌는 날 나타나므로 어제 되던 화면이 오늘 실패할 수 있다**고 설명합니다. 진짜 디스크 가득참도 `53100`이라, 그것이 이쪽으로 잘못 분류되지 않는지 테스트가 확인합니다.
- 부하에서 모든 프로브가 더 빠르거나 같고 하네스는 통과합니다. **끝단 수치의 일부는 SQL이 아니라 공유 메모리 때문일 수 있어**(기준선이 64MB 컨테이너였습니다) 쿼리별 수치는 격리해서 측정했습니다.

## v0.34.8

- **Confluence에 JSON 덩어리를 게시하고 있었습니다.** Webhook은 payload를 다른 것에게 넘기고 메일 게이트웨이는 자기가 포맷하지만, **Confluence 페이지는 완성된 결과물**이고 렌더링을 우리가 책임지는 유일한 채널입니다. 이제 페이지입니다: 이번 기간과 이전 기간, 각 지표가 **어느 쪽으로 움직였는지**, 순위 매긴 findings와 각각의 조치, AI 행과 합계, 방문자 인사이트의 headline·KPI. 숫자는 `1.2043e+04`가 아니라 `12,043`으로 인쇄합니다. **원본 문서는 접힌 섹션에 그대로** 둡니다 — 이 페이지를 파싱하는 팀이 잃는 것이 없어야 합니다.
- **페이지에 닿는 모든 값을 이스케이프합니다.** storage format은 XHTML이고 거기 닿는 값은 이벤트 속성 — 사이트가 보낸 무엇이든입니다. 이벤트 속성이 Confluence 매크로가 될 수 없다는 테스트가 있습니다.
- **제일 느린 리포트가 전체 행을 실체화하고 있었습니다.** Segment 비교를 켠 경험 리포트는 15초 예산에 11.9초로 제품에서 가장 느렸는데, 코호트별 쿼리가 `SELECT e.*`로 시작합니다 — 무엇을 세기도 전에 해당 기간 전체가 jsonb 두 덩이를 달고 실체화됩니다. 개요의 지표 집합에서 이미 고쳤던 실수가, **비교 대상마다 한 번씩 도는 쿼리**에 있었습니다. 집계가 읽는 세 컬럼으로 좁혀 200만 이벤트 중앙값 **11.886s → 8.047s**(90일 변형 12.075s → 8.126s)입니다.
- **1년짜리 코호트 프로브 두 개가 아무것도 재지 않고 있었습니다.** 사이트는 질의 정책보다 넓은 기간을 거부하고 기본값은 180일이라, 둘은 **2밀리초에 400을 받고** 있었습니다 — 푸시마다 돌지 않는 opt-in 하네스라 그대로 남았습니다. 1년 코호트는 한도를 올린 관리자가 실제로 돌리는 것이므로 프로브를 좁히는 대신 **하네스가 한도를 올립니다.** 이제 2.607s·6.692s로 실제로 돕니다.
- **가드 하나가 세션 없이 통과하고 있었습니다.** 통합 픽스처의 `session` 헬퍼는 토큰이 고정 문자열이라 해시가 매 실행 같은데 `ON CONFLICT DO NOTHING`이 이미 있던 행을 그대로 뒀습니다. 한 시간 뒤 그 행은 만료되고, 헬퍼는 성공했다고 보고하고, 테스트는 세션과 무관한 요청에서 `invalid session`으로 실패합니다. 저장된 세션을 만료시키고 되돌리면 **같은 줄에서 원래 실패가 재현됩니다.**

## v0.34.7

- **개요 다이제스트가 기간의 절대값만 보내고 있었습니다.** "12,043 users"는 요약이 아닙니다 — 받은 사람은 그게 올해 최고의 주인지 지난주의 절반인지 알 수 없고, 그 이름을 딴 화면은 모든 수치 옆에 지난 기간을 놓습니다. 이제 `current`·`previous`와 **둘 사이의 변화율**을 화면과 같은 읽기에서 함께 싣습니다.
- **`인사이트 요약`에 인사이트가 없었습니다.** 같은 분기를 공유해서 개요와 똑같은 다섯 숫자를 보냈습니다 — 변화도 심각도도 권고도 순위도 없이. 그 화면의 내용 전부가 순위 매긴 findings인데, **리포트가 대신 해 주기로 한 비교를 읽는 사람이 직접** 해야 했습니다. 순위는 `insight.RankInsights`로, 기간 수치는 `insight.Metrics`·`PreviousRange`로 옮겨 양쪽이 같은 정의를 씁니다.
- **`ProcessPending`이 한 배치 100행만 처리하고 있었습니다.** 이름은 "받은 편지함을 비운다"이고 모든 호출부가 그렇게 쓰는데 — 통합 가드들은 배치를 보내고 이걸 부른 뒤 **전부 도착했다는 전제로** 테이블을 읽습니다. 100행을 넘으면 **일부만 도착한 기간을 측정하고 그 빈틈을 자기가 보던 것의 결함으로 보고합니다.** 이 저장소에서 실제로 일어났습니다: 전체 스위트에서 세션 가드가 "방문에 이벤트가 하나뿐"이라며 실패했고 혼자서는 세 번 연속 통과했습니다. 이제 남은 것이 없을 때까지 돕니다.
- 새 가드는 250행을 넣고 `150 of 250 rows are still waiting after one call to ProcessPending`으로 실패합니다. 그 가드는 **자기 사이트를 스스로 만듭니다** — 첫 판은 기존 사이트를 빌렸다가 httpapi 픽스처가 실행 중에 지워서 외래 키로 실패했습니다. `go test`는 패키지를 같은 데이터베이스에 대해 동시에 실행합니다.
- 배달 경로가 사이트 시간대를 세 가지 방법으로 읽던 것을 하나로 모았고, 이상 감지 분기는 시간대를 못 읽을 때 **조용히 UTC로 떨어지지 않습니다** — 그건 아무 말 없이 다른 날의 이상을 보고하는 것입니다.

## v0.34.6

- **콘솔에서 만든 Segment를 정기 배달할 수 없었습니다.** Scheduled Report 화면은 "분석에서 Action까지 연결합니다: Segment → Webhook → CRM/Mail/AI Agent/사내 메시지"를 내걸고 `Segment 집계` 종류를 제공하는데, **그 종류가 뜻하던 것은 Event 이름·Feature·부서 세 속성의 일치**였습니다. Segment 화면이 만드는 중첩 조건, 사람의 전체 이력에 대한 행동 집계(`entity.sessions >= 3 AND entity.conversions = 0`), 막힘 신호 규칙은 **하나도 배달할 수 없었습니다.** 같은 낱말이 어느 문으로 들어왔느냐에 따라 다른 사람들을 가리켰고, 작동하지 않던 쪽이 제품이 내세우는 그 선이었습니다.
- **실수가 아니라 구조였습니다** — 컴파일러가 HTTP 패키지 안에 있었고 스케줄러는 그것을 import할 수 없습니다(`httpapi`→`service` 한 방향). `internal/segment`로 옮겼습니다: 콘솔도, MCP도, 정기 배달도 **같은 정의를 평가해야 하는 것**이기 때문입니다. `httpapi`는 예전 이름을 별칭으로 유지해 호출부는 그대로입니다.
- 정의가 **저장된 Segment를 가리킬 수 있고**, 화면이 쓰는 컴파일러가 그대로 평가합니다. 속성 세 조건은 남아서 그 위에 **겹쳐 좁힙니다** — 기존 스케줄이 쓰고 있고, Segment를 저장하지 않고 좁은 질문을 던지는 정당한 방법입니다. 스케줄러는 주체 없이 읽고(새벽 2시에는 아무도 없습니다), 다른 사이트에 닿지 못하게 막는 것은 사이트 범위입니다.
- 가드는 실제로 배달해 **같은 기간·같은 Segment를 읽은 Query Builder**의 인원과 대조하고, **전원을 담은 Segment 위에서는 통과시키지 않습니다** — 사이트 전체를 고르는 정의라면 정의를 무시한 배달도 일치하기 때문입니다.

## v0.34.5

- **정기 배달 다이제스트 두 개가 자기 화면보다 작은 리포트를 보내고 있었습니다.** 화면은 숫자를 차트와 기간 선택기 옆에 놓아 언젠가 누군가 비교하지만, **메일이나 Confluence로 받은 리포트는 혼자 도착합니다** — 옆에 대조할 것이 없습니다.
- **AI 다이제스트에 비용도 성공률도 지연도 모델별 분해도 없었습니다.** 호출 수·사용자 수·입력/출력 토큰만 보냈는데, 이건 v0.34.3 이전 AI 화면의 쿼리가 멈춰 있던 자리이자 MCP 도구가 고쳐지기 전까지 멈춰 있던 자리입니다 — **다이제스트는 같은 쿼리의 세 번째 사본**이었습니다. 주간 AI 다이제스트를 구독하는 사람은 얼마 들었고 잘 돌아갔는지를 묻는데, 둘 다 없었습니다.
- **Experience 다이제스트에 Web Vitals가 한 줄도 없었습니다.** 그 화면의 주제가 Web Vitals인데 오류 수와 영향받은 사용자 수만 보냈고, **오류가 전환에 무엇을 했는지**도 없었습니다 — 오류 수만으로는 그게 문제였는지 알 수 없고, 그게 이 리포트를 보내는 이유입니다.
- 두 쿼리 모두 화면과 MCP 도구가 읽는 `insight`로 옮겼습니다. 합계는 **호출 수로 가중**해 접고(평균의 평균이면 두 번 호출된 모델이 만 번 호출된 모델과 같은 무게를 갖습니다), 고유 사용자 수는 행에서 접어낼 수 없어 자기 읽기를 갖습니다. `insight.Experience`는 절반으로 나뉘어 화면은 **인쇄하지 않는 수치를 사느라 쿼리를 더 내지 않습니다.** `analyze_experience`는 없던 전환 영향을 갖게 됐습니다.
- 가드는 웹훅 경로로 **실제 발송**해 payload를 화면과 대조하고, **사이트 달력으로** 비교합니다 — UTC+9 사이트에서는 두 경계가 서로 다른 UTC 날짜에 떨어져 하루짜리 다이제스트가 이틀짜리 화면과 비교됩니다. 배달된 비용이 0이거나 성공률이 양 끝이거나 오류를 겪은 사람이 없으면 **실행을 거부합니다.**

## v0.34.4

- **에이전트에게 목표 달성 여부를 물으면 목표를 되읽어 주고 있었습니다.** `get_metric_goals`는 "목표와 **현재 달성 상태**를 조회합니다"로 소개되는데, 실제로는 `metric_goals` 정의(이름·지표·목표값·비교연산자·기간·담당자)만 답하고 **달성 상태가 한 글자도 없었습니다.** 숫자가 어긋난 게 아니라 애초에 없어서, 읽는 쪽이 틀렸다는 것을 알아차릴 수 없는 종류의 답입니다. 목표 화면의 평가를 하나의 메서드로 꺼내 양쪽이 부르게 했고, 이제 도구도 현재값·달성 여부·진척률·전망을 함께 답합니다.
- **Retention이 아직 판단할 수 없는 Cohort를 "안 돌아온 Cohort"로 세고 있었습니다.** `analyze_retention`은 Cohort 쿼리의 사본을 갖고 있었고, 사본은 원본과 일치했지만 **성숙도가 빠져 있었습니다.** 기간이 닫히기 나흘 전에 시작한 Cohort는 아직 1주차가 없는데, 화면의 통합 곡선은 `cohortMaturity`로 그것을 제외하고 도구의 행은 **아무도 돌아오지 않은 Cohort**로 내놓았습니다. 에이전트가 평균을 내면 어린 Cohort들만큼 정확히 Retention이 낮게 나옵니다 — 낮은 숫자는 그럴듯해 보여 아무도 반박하지 않습니다. 이제 화면과 같은 `runCohortGrid`·`pooledRetentionCurve`를 실행합니다.
- 두 비교 모두 **0끼리 일치하는 것을 통과로 세지 않습니다** — 모든 목표가 0으로 평가되거나 0주차 이후 돌아온 사람이 없으면 실행을 거부합니다. 결함을 되돌리면 각각 빠진 필드 이름과 `pooled week 11 cohort_users: the tool says 2 and the screen says 0`으로 실패합니다.

## v0.34.3

- **도커 이미지 이름을 `momento:v<version>`으로, 릴리스 아카이브를 `momento-v<version>.tar.gz`로 정리했습니다.** 릴리스는 `-t momento-v0.34.2`로 빌드하고 있었는데, 도커는 이것을 **태그 없는 저장소 이름**으로 읽어 `momento-v0.34.2:latest`로 저장합니다 — 버전이 저장소 이름에 들어가고 태그는 아무 말도 하지 않습니다. Makefile의 로컬 타깃은 `momento:0.34.2`로, 버전은 제자리지만 다른 모든 곳이 달고 있는 `v`가 빠져 있었습니다. **아카이브 이름은 그대로**이므로 게시된 자산과 기존 링크는 바뀌지 않고, 그 안의 이미지 이름만 달라집니다.
- 두 이름은 **의도적으로 나란하고, 종류가 달라서 형태가 다릅니다** — 이미지는 저장소와 태그, 아카이브는 한 단어. 오프라인 가이드가 그 둘을 나란히 인쇄하는 곳이라 중요합니다: 지금은 `docker load`가 `Loaded image: momento:v0.34.3`을 출력하고 그게 바로 다음 명령에 쓰는 이름입니다. 빌드·저장·체크섬·로드까지 실제로 해서 확인했습니다.
- **MCP 도구가 자기 화면보다 작은 리포트를 답하고 있었습니다.** `analyze_ai_operations`의 쿼리는 토큰 수에서 멈춰 있어서, 화면에는 있는 **성공률·비용·폴백 수**가 도구에는 없었습니다. 에이전트에게 AI 사용 비용을 물으면 **비용이 없는 리포트**를 받습니다 — 틀린 숫자는 아니지만 읽는 사람에게 의심할 거리조차 없어 더 나쁩니다. 이제 하나의 정의를 양쪽이 부릅니다.
- `get_workspace_rollup`과 `get_feature_scores`도 화면과 행·필드 단위로 대조했습니다. 둘은 이미 일치했고, 하나가 어긋난 뒤가 아니라 비교를 쓰는 김에 고정했습니다.

## v0.34.2

- **MCP 도구가 화면과 다른 답을 하고 있었습니다.** `analyze_internal_usage`는 사내 사용 현황 화면과 같은 질문에 — 읽는 사람 대신 에이전트에게 — 답하는데, 둘이 각자 사본을 갖고 있었고 **그룹핑이 어긋날 수 있는 세 가지 모두에서** 어긋나 있었습니다: 빈 속성을 화면은 `(미지정)`으로 접지만 도구는 독자 라벨로 뒀고, 화면은 값이 없으면 사이트 자신의 서비스 이름으로 대체하지만 도구는 `(미지정)`이라 했고, 화면은 버튼 이름에 `element_id`까지 보지만 도구는 보지 않았습니다. 픽스처에서 이건 **화면이 `포털`이라 부르는 것을 도구가 `(미지정)`이라 부르는** 차이입니다.
- **MCP 도구들은 "에러 없이 답하는지"만 검사되고 있었습니다.** 22개 전부 호출되지만 **무엇이라고 답하는지는 아무도 확인하지 않았습니다** — 그래서 이 결함이 통과하는 테스트 안에 앉아 있었습니다. 틀린 숫자가 살기에 더 어려운 자리이기도 합니다: 화면은 차트와 기간 선택기 옆에 숫자를 놓아 결국 누군가 비교하지만, **에이전트는 문장 하나로 숫자를 말하고 옆에 아무것도 없습니다.**
- 자기 SQL을 가진 도구 셋(검색·데이터 품질·이커머스)을 화면과 값 단위로 비교합니다. **비교는 0이 아닌 숫자로 해야 합니다** — 픽스처에는 검색이 없고 수집기를 통과한 것도 없어서 양쪽이 0을 답하며 **무엇이 틀렸든 일치**했습니다. 그래서 검사할 활동을 먼저 수집기로 전송하고, 각 비교는 화면이 판별 지표(검색 수·탐지된 PII·매출)에서 0을 보고하면 **실행을 거부합니다.**

## v0.34.1

- **거부된 식별자가 "없는 식별자"로 집계되고 있었습니다.** 데이터 품질 화면은 사용자 ID 없이 도착한 이벤트를 세어 담당자가 "식별을 시작하라"고 말할 수 있게 합니다. v0.34.0부터 개인정보 필터가 사용자 ID를 검사해 보관할 수 없는 값을 비우는데, 그 이벤트가 **같은 카운터에 들어갔습니다.** 정반대의 문제입니다 — 한쪽은 `identify()`를 아예 안 부르고, 다른 쪽은 전화번호로 부르고 있습니다. 앞엣것을 보고 담당자는 **이미 하고 있는 일을 하라고** 팀에 말하러 가고, 진짜 문제는 계속 도착합니다. 이제 따로 세고, 화면이 조치로 이어지는 말로 알려주며, 둘 중 하나만 표시합니다.
- **업그레이드 테스트가 이번 마이그레이션이 건드리는 테이블을 채우지 않고 있었습니다.** 그 테스트의 존재 이유는 "빈 스키마에서는 멀쩡하고 데이터가 있는 스키마에서 실패하는 마이그레이션"인데, `data_quality_daily`는 채워지는 테이블 목록에 없어서 **빈 테이블에만 적용되고 있었습니다.** 이제 카운터 행을 심고, 업그레이드 후 그 값이 그대로이고 새 컬럼이 기본값에 도달했는지 확인합니다. 마이그레이션에서 `DEFAULT`를 빼면 **15개 과거 스키마 지점 전부에서** `contains null values`로 실패합니다 — 그게 아니었다면 담당자가 폐쇄망에서, 이전 이미지는 이미 멈춘 채로 마주쳤을 실패입니다.

## v0.34.0

- **사용자 ID를 아무 탐지기도 보지 않고 있었습니다.** 요청이 싣는 다른 모든 문자열은 내구성 있는 저장 전에 개인정보 탐지기를 통과합니다 — 사용자 속성, 세션 속성, 이벤트 속성, 항목, 페이지 URL·제목·리퍼러. `user_id`만 아니었습니다. 전화번호를 식별자로 보내면 그대로 저장되어 인덱싱되고, 신원 그래프에 연결되고, 신원 화면에 표시되고, 모든 Export에 들어갔습니다. v0.33.9가 브라우저 쪽을 막았지만 **서버 대 서버 수집은 브라우저를 거치지 않습니다** — 서버 API 키를 가진 통합은 그대로 보낼 수 있었습니다.
- **`mask` 모드에서 사용자 ID는 마스킹하지 않고 비웁니다.** 식별자를 상수로 치환하면 거부된 식별자를 가진 사람들이 **전부 한 사람으로 합쳐지고** 그들의 모든 1인당 지표가 조용히 망가집니다 — 신원 화면에는 기기 수천 개를 가진 방문자 하나가 뜹니다. "보관하지 않는다"는 정책 아래 정직한 기록은 "이 사람이 누구인지 모른다"이므로 이벤트를 익명으로 만듭니다. 브라우저에서 `identify()`가 거부했을 때와 같은 결과입니다.
- **URL 옆에 앉아 있던 필드들도 검사합니다.** 유입 필드는 페이지의 쿼리 문자열에서 뽑아내는데 그 문자열은 이미 검사됩니다 — 그래서 **같은 값이 URL에서는 마스킹되고 바로 옆 `traffic.term`에서는 원문 그대로 남아 있었습니다.** 채널·캠페인 리포트가 그 필드로 묶고, `utm_term`은 유료 검색이 사용자가 입력한 것을 넣는 자리입니다. 이벤트 이름도 같은 요청에서 같은 테이블에 도달하므로 함께 검사합니다.
- 방문자 ID와 세션 ID는 **다시 쓰지 않고 보고합니다.** 이벤트는 그것들 없이 귀속될 수 없고, 상수로 치환하면 영향받은 모든 방문이 하나로 합쳐집니다. `reject` 모드에서는 배치를 거부하고, 다른 모드에서는 어떤 탐지기가 이름을 댔는지와 함께 데이터 품질 화면에 나타납니다. **`mask` 모드가 사람인 식별자를 어떻게 다뤄야 하는가는 의도적으로 열어둔 결정입니다** — 가명화가 답일 수 있지만, 지나가는 김에 정할 일이 아닙니다.

## v0.33.9

- **전화번호를 전화번호처럼 쓰면 사용자 ID로 저장되었습니다.** `identify()`는 `@`가 있거나 숫자 8자리가 연속되면 거부했는데, 한국 휴대폰 번호는 `010-1234-5678`이고 주민등록번호는 `860101-1234567`입니다 — **둘 다 연속 8자리가 없어서 그대로 통과했습니다.** 그리고 다른 무엇도 잡지 못합니다: 수집기의 개인정보 필터는 사용자 속성·세션 속성·이벤트 속성·항목·페이지 URL/제목/리퍼러를 훑지만 **사용자 ID는 보지 않습니다.** 이 가드가 유일하게 판단하는 곳인데 **테스트가 하나도 없었습니다** — `identify()`는 SDK 테스트에서 한 번도 호출된 적이 없습니다. 이제 수집기가 이미 다른 모든 곳에서 마스킹하는 형태를 트래커도 거부합니다. 기존 8자리 규칙은 함께 남겨서 **어제 통과하던 사내 식별자는 오늘도 통과합니다.**
- **새 세션이 이전 세션의 캠페인에 귀속되지 않는지 확인합니다.** 세션의 유입 정보는 세션 시작 시 한 번 정해지고 그 세션의 모든 이벤트가 같은 답을 싣습니다 — 채널 표와 기여도 리포트가 의미를 갖는 이유입니다. 방문 안에서의 규칙은 이미 검사되고 있었지만 **경계는 아니었습니다.** 만료된 세션이 이전 캠페인을 물려받으면 그 사람의 이후 모든 방문이 처음 데려온 캠페인에 영영 귀속되고, **이벤트 자체가 그렇게 말하므로 하류의 무엇도 반박할 수 없습니다.**
- 사내 사용 현황 화면을 사용자 가이드에 설명합니다. 콘솔의 이동 가능한 화면 40개를 두 가이드와 대조한 결과 어떤 이름으로도 언급되지 않은 유일한 화면이었습니다. 여섯 기준(망·부서·조직·서비스·기능·버튼)이 각각 어디서 오는지와, `(미지정)`이 대부분인 화면이 데이터 없음이 아니라 **속성을 안 보내는 것**이라는 점을 씁니다.
- **두 운영 가이드가 자기 자신에 대해 거짓말을 하고 있었습니다.** 헤더가 `문서 버전: v0.21.0`인데 본문은 v0.33.1에 도입된 동작을 설명합니다. 온프레미스 제품에서 가이드는 지원 채널이고, v0.33을 돌리는 담당자가 v0.21로 찍힌 문서를 열면 내용을 못 믿거나 필요한 부분이 빠졌다고 넘겨짚습니다. 가드는 신선함이 아니라 **자기 일관성**을 검사합니다 — 어떤 버전을 인용하는 문서는 최소한 그만큼 최신이라고 인정해야 합니다. 로드맵은 아직 없는 버전을 의도적으로 이름 붙이므로 제외했습니다.
- 사용자 가이드 3.5절 번호가 `3.5.1 → 3.5.0 → 3.5.1`로 나가서 두 절이 번호를 공유하고 앵커가 충돌했습니다.

## v0.33.8

- **화면이 대응할 수 없는 실패 세 가지를 설명합니다.** `VISITOR_PROFILES_DISABLED`는 실패가 아니라 관리자가 개인정보 정책에서 방문자·신원 화면을 끈 것인데, 읽는 사람에게는 일반 오류와 **한국어 콘솔에 영어 문장**과 **설정을 고치라는 "다시 시도" 버튼**이 나왔습니다. `INVALID_TIMEZONE`은 그 사이트의 모든 리포트가 실패한다는 뜻이므로 사이트 설정으로 보냅니다. `RESPONSE_NOT_ENCODABLE`은 같은 요청이 같은 값을 만들어내므로 재시도를 제안하지 않습니다.
- **이커머스·기능·AI 화면이 "안 일어난 것"과 "측정되지 않는 것"을 구분합니다.** 셋 다 사이트가 직접 보내야 하는 데이터를 읽으므로 0으로 가득한 표는 어느 쪽이든 똑같아 보입니다. 특히 **거래 12건에 매출 0원**은 제품 버그처럼 보이지 `purchase` 이벤트에 `value` 속성이 없는 것처럼 보이지 않습니다. 상품 정보(`items`) 누락, `feature` 속성 미태깅, AI 이벤트의 구분 속성이 전부 `(not set)`인 경우도 각각 자기가 무엇인지 말합니다. **전부 계측된 화면은 아무 말도 하지 않습니다** — 사라지지 않는 안내는 읽히지 않게 됩니다.
- 그 안내들이 읽는 응답 필드 이름을 서버가 직접 확인합니다. 필드 이름이 바뀌면 아무것도 눈에 띄게 깨지지 않고 **안내만 조용히 사라져서**, 화면은 설명 없는 0의 표로 되돌아갑니다 — 원래 그 상태였으니 아무도 돌아온 것을 모릅니다. 콘솔 자신의 테스트는 객체를 손으로 만들어 쓰므로 이걸 잡을 수 없습니다(이번 주에 제가 정확히 그 실수를 했고 실제 응답만이 그것을 보여줬습니다).
- **릴리스 복구 장치가 스스로를 반복할 수 없었습니다.** 조정 워크플로는 릴리스가 없거나 아티팩트가 둘 중 하나뿐인 태그에 릴리스 워크플로를 디스패치하는데, 릴리스 워크플로는 `gh release create`로 발행하고 **이건 릴리스가 이미 있으면 그냥 실패합니다.** 즉 "반쯤 발행된 릴리스"라는 고치라고 만들어진 바로 그 경우를 고칠 수 없었습니다. 같은 에러가 정상 릴리스를 빨갛게 만들기도 했습니다 — v0.33.7이 19:03에 정상 발행됐는데 19:02에 들여다본 조정이 중복 실행을 띄웠습니다.
- **아티팩트가 자기 것이 아닌 커밋을 달고 있었습니다.** `GITHUB_SHA`는 태그 푸시에서는 태그의 커밋이지만 **디스패치에서는 워크플로를 던진 브랜치**입니다 — 체크아웃은 태그를 하는데도요. 같은 v0.33.7을 두 번 빌드해 `2a90aee80a9e`와 `b1216bf9052b`가 나왔고 후자는 그 태그에 없는 커밋입니다. 복구 경로에서만 나타나므로, 이미 뭔가 잘못됐을 때만 조사하는 사람을 이미지에 없는 코드로 보냅니다.

## v0.33.7

- **구매 금액 계산이 두 패키지 일곱 곳에 각각 적혀 있었습니다.** 금액이 `value`로도 `revenue`로도 오고, 캐스팅 전에 검사해야 하고, 환불은 음수 — 이 세 결정이 개요·쿼리 빌더·이커머스·플랫폼 롤업·MCP·예약 다이제스트·일별 롤업에서 따로 내려지고 있었습니다. 일곱 개가 일치했지만 **일치하는 것과 어긋날 수 없는 것은 다릅니다** — 이 저장소는 그중 하나가 `value`만 읽어 매출 0을 답한 버전을 이미 배포한 적이 있습니다. 이제 정의는 `insight.RevenueAmountSQL` 하나이고, 그 밖에서 이 합계를 직접 쓰면 파일과 줄 번호를 대며 실패합니다.
- **예약 다이제스트의 숫자를 화면과 비교한 적이 없었습니다.** 다이제스트는 자기 이름이 가리키는 화면과 **다른 패키지에서 자기 쿼리로** 만들어집니다. 확인해 온 것은 모양뿐이었습니다 — 도착했는가, 종류가 맞는가. 화면이 3천 명이라 할 때 다이제스트가 4천 명이라 해도 **읽는 사람 앞에는 대조할 화면이 없습니다.** 이제 방문자·세션·이벤트·전환·매출 다섯이 일치해야 하고, 기간을 하루 옮기면 넷에서 두 숫자를 모두 대며 실패합니다.
- **engagement 규칙이 네 곳에 각각 적혀 있는데 서로 같은 답을 하는지 확인한 적이 없었습니다.** 수집기·재구축·폴백·마이그레이션이 각자 다른 컬럼을 다른 별칭으로 읽어서 문자열 하나로 합칠 수 없습니다. 대신 같은 답을 하도록 붙잡았습니다 — 네 경로마다 방문 하나씩과 어느 경로도 안 타는 방문 하나. **재구축은 개인정보 삭제 요청 안에서 실행되므로**, 수집기와 어긋나면 삭제 요청 하나가 사이트의 과거를 조용히 바꿉니다.
- **방문자별 집계에 들어간 이벤트를 세어본 적이 없었습니다.** 신원 화면과 방문자 검색이 읽는 카운터인데, 어긋나도 **그럴듯합니다** — 9와 8은 봐서 구분이 안 되고 두 화면이 같은 행을 읽으니 서로 일치합니다. 익명으로 2건 뒤 로그인해 3건을 만든 기기와 처음부터 식별된 기기를 보내, 5+4=9건·전환 2·기기 2가 나오는지 확인합니다.
- **사이트의 Session Timeout 설정이 실제로 무언가를 하는지 확인한 적이 없었습니다.** 이 값은 콘솔에서 스니펫의 `data-session-timeout`으로, 다시 트래커 옵션으로 전달되고 **세션 구분은 트래커에서 일어납니다** — 수집기는 받은 session_id를 그대로 씁니다. 기존 트래커 테스트는 전부 기본값 30을 쓰고 시계를 움직이지 않아서, 트래커가 이 값을 초로 읽거나 무시해도 스위트 전체가 통과했을 것입니다. 5분 설정에 4분·6분·6초 간격을 넣어 단위까지 고정합니다.

## v0.33.6

- **표현할 수 없는 값이 들어간 응답이 200으로 나가고 있었습니다.** `writeJSON`이 상태 헤더를 먼저 쓰고 인코딩하면서 인코더가 뭐라 하든 버렸습니다. NaN이나 무한대 — Go가 0으로 나눈 결과이자, 분모가 0인 비율이 되는 값 — 이 하나라도 있으면 **200과 잘린 본문**이 나가고 어디에도 기록이 남지 않았습니다. 콘솔은 파싱 실패를 보여주는데 서버 로그는 성공한 요청으로 남습니다. 이제 인코딩을 먼저 하고, 실패하면 자기 이름을 대는 500입니다.
- **아무것도 없는 기간을 아무도 물어본 적이 없었습니다.** 모든 화면의 모든 비율은 나눗셈이고 분모는 데이터베이스가 돌려준 개수인데, 빈 기간은 그 분모를 전부 한꺼번에 0으로 만듭니다 — 활동이 가득한 픽스처는 절대 도달하지 못하는 경우입니다. 리포트 18개에게 400일 전 하루를 물어보고 모든 숫자가 자기 이름이 주장하는 바를 지키는지 확인합니다. 살아있는 결함은 없었고, 가드를 하나 빼면 화면 이름을 대며 실패합니다.
- **개요의 차트와 그 위의 총계를 아무도 비교한 적이 없었습니다.** 총계는 이벤트에서 세고 일별 시계열은 롤업에서 읽습니다 — 두 소스, 한 숫자. 수집기로 3일치를 실제로 보내 "보낸 것"이라는 제3의 근거에 맞추고, 70일 이력이 있는 사이트에서 30일 범위로 다시 확인합니다. 후자는 원래 불가능했습니다: 픽스처가 롤업에 이벤트와 무관하게 하루 60/12/3을 써넣고 있어서 그 사이트에서는 두 소스가 구조적으로 어긋나 있었습니다.
- **세션 테이블이 측정된 적이 없었습니다.** 화면의 모든 세션 숫자를 여기서 읽는데, 이 테이블은 수집기가 이벤트 하나씩 유도합니다. 알려진 모양의 방문(6분·이벤트 4개·페이지뷰 2개·구매 1개)을 보내고 그대로 읽히는지, 페이지뷰 하나뿐인 방문이 이탈로 남는지, 화면이 테이블이 가진 것을 보고하는지 확인합니다. **오프라인 큐가 만드는 역순 도착** — 세션의 마지막 이벤트가 첫 이벤트보다 먼저 도착하는 경우 — 도 같은 방문으로 읽혀야 합니다.
- **모든 테스트가 UTC보다 9시간 앞선 사이트에서만 돌고 있었습니다.** UTC 서쪽 사이트는 반대로 변환하고, 제품 전체가 그 변환 위에 서 있습니다. 뉴욕 사이트의 현지 자정 30분 전후 페이지뷰 두 개가 **하나의 UTC 날짜가 아니라 실제로 일어난 두 날짜에** 기록되는지 확인합니다. 살아있는 결함은 없었고, UTC 날짜로 분류하게 만들면 `0 on 2026-08-06 and 2 on 2026-08-07`로 실패합니다.
- 마찰 리포트가 한 줄짜리 관계를 CROSS JOIN하고 `max()`로 사이트 전체 총계를 가져오느라 리포트의 5분의 4를 썼습니다 — 스칼라 서브쿼리로 바꿔 **470ms → 91ms**, 값 하나까지 동일. 워크스페이스 롤업은 `SELECT e.*`로 모든 컬럼(집계가 읽지 않는 jsonb blob 둘 포함)을 머티리얼라이즈하고 두 번째 읽기가 첫 번째를 기다렸습니다 — **400ms → 211ms**.
- **규모 테스트가 자기가 만든 데이터의 뒷정리를 재고 있었습니다.** 5만 이벤트를 넣고 파생 테이블을 재구축한 직후 측정을 시작하면 autovacuum이 그 사이 테이블을 훑고, 매번 다른 프로브와 경쟁합니다. 이론이 아니라 실제로 저를 없는 결함을 찾게 만들었습니다 — 안정된 테이블에서 134ms인 화면이 시드 직후엔 423ms였습니다. 이제 `VACUUM (ANALYZE)`로 그 작업을 먼저 끝냅니다.

## v0.33.5

- **방문자 인사이트가 필요 없는 조인 하나에 묶여 있었습니다.** 방문 빈도·최근성 집계가 리포트 전체 시간이었습니다 — 445ms 응답 중 452ms. 네 갈래 중 셋은 기간만 읽는데, "첫 방문 시점"이 네 갈래 전부에 조인되어 있었습니다. 같은 20만 이벤트에서 **조인 없이 97ms, 조인 있이 454ms** — 플래너는 한 기간에 사람이 몇 명인지 알 수 없어 400명인 곳을 10만으로 추정하고 600만 행짜리 조인을 계획합니다. 필요한 한 갈래로 옮겨 답은 그대로, 단계는 109ms. **리포트 전체 445ms → 198ms.**
- 라이프사이클 집계는 기간의 모든 이벤트를 정렬해 그룹별 distinct를 셌습니다. 사람 단위로 먼저 접으면 사람 수만큼의 해시 집계입니다 — **485ms → 135ms**, 같은 네 숫자. 채널 표는 기간과 비교 기간을 한 번에 스캔하면서 카운트를 전부 타임스탬프 FILTER로 써서, 채널당 숫자 하나만 기여하는 비교 기간 때문에 대상 기간의 두 배를 읽었습니다 — 경계 있는 두 읽기로 나눠 동시 실행, **528ms → 192ms + 158ms**.
- **콘솔이 한 덩어리로 배포되고 있었습니다.** 로그인 화면조차 차트 라이브러리 570KB를 포함한 전체 콘솔을 받은 뒤에야 비밀번호 입력란을 그렸고, 두 화면만 쓰는 사람이 스물두 화면 값을 냈습니다. 이제 화면을 열 때 받습니다 — **첫 로드 1.49MB → 676KB (gzip 474KB → 211KB).** 라우트를 일반 import로 추가하면 그 화면이 다시 첫 로드에 들어가는데 콘솔에서는 아무 이상도 안 보이므로, 그렇게 한 라우트의 이름을 대는 테스트를 넣었습니다.
- 이커머스는 요약·상품 표·퍼널을 순서대로 읽었고(**290ms → 223ms**), 실시간은 같은 30분을 네 번 순서대로 읽었습니다(**20ms → 10ms**) — 타이머로 갱신되는 화면이라 매 틱마다 그 대기를 냈습니다. 손대지 않은 개요를 대조군으로 함께 재서(256ms vs 254ms) 호스트 부하와 구분했습니다.
- **CI가 race detector를 한 번도 돌린 적이 없었습니다.** 이번 릴리스에서 여섯 개 핸들러가 goroutine을 쓰고 호출자가 나중에 읽는 변수에 씁니다. 테스트가 CPU가 아니라 데이터베이스를 기다리기 때문에 스위트가 3분에서 4분 30초가 되는 정도입니다. 현재 트리에서는 아무것도 보고하지 않는데, 할 말이 생기기 전에 넣는 것이 요점입니다.
- **실시간 화면은 CI가 돌리지 않는 opt-in 부하 테스트에서만 호출되고 있었습니다** — 저장된 범위가 아니라 최근 30분을 읽는 유일한 화면인데, 그 네 쿼리를 동시 실행으로 바꾸는 시점에 커버리지가 0이었습니다. 이제 수집기로 이벤트를 넣고 화면이 그것을 보는지 요구합니다.
- **규모 테스트 픽스처가 자기가 검사한다는 범위 밖에 있었습니다.** 시드가 `i % 5184000`(60일치 초)로 이벤트를 뿌렸는데 `i`는 5만까지만 가서 그 나머지 연산에 도달하지 못합니다 — 모든 이벤트가 최근 14시간 안에 있었습니다. 30일·60일 필터가 아무것도 걸러내지 않았고, 주간 코호트는 6개가 아니라 1개 버킷이었고, 모든 이전 기간 비교가 빈 기간을 읽었습니다. 이제 세션이 하루에 들어가고 방문자는 여러 날에 걸쳐 재방문합니다.

## v0.33.4

- **한 번의 잘못된 날짜가 서비스를 죽였습니다.** 기간을 파싱하는 모든 리포트 엔드포인트가 거치는 `writeRangeError`가, 정책 위반이 아닌 모든 경우에 자기 자신을 다시 호출했습니다. `?from=not-a-date` 요청 하나가 `fatal error: stack overflow`로 끝나고 프로세스가 죽습니다. Go의 스택 오버플로는 recoverer가 잡을 수 있는 panic이 아니라서, 진행 중이던 다른 요청까지 전부 함께 사라집니다. 로그인한 사용자가 날짜를 잘못 타이핑하는 것만으로 재현됩니다.
- **프로필 메뉴가 서비스 버전 자리에 "dev"를 보여주고 있었습니다.** 버전이 바이너리에 들어가는 경로는 `-ldflags` 하나뿐이었고, 그 값을 넘기는 것은 릴리스 워크플로뿐이었습니다 — `Dockerfile`, `Makefile`, `compose.yml`, README의 빌드 명령 모두 `dev`였습니다. 이제 버전 선언은 `internal/version` 한 곳이고, 어떤 빌드 경로도 그 자리에 자리표시자를 넣지 않습니다. 버전을 선언하는 네 파일이 서로 어긋나면 실패하는 테스트와, 세 빌드 파일에 자리표시자가 돌아오면 실패하는 테스트가 함께 들어갑니다.
- **모든 응답이 압축 없이 나가고 있었습니다.** 콘솔 JavaScript 약 1.5MB와 리포트 JSON 전부입니다. 브라우저는 첫 요청부터 gzip을 요청하고 있었습니다. 세션 목록은 **42,755 bytes → 1,359 bytes**로, 콘솔 첫 로딩은 **1.49MB → 474KB**로 줄었습니다 — 빌드한 이미지를 실제로 띄워 잰 값입니다.
- **리포트가 서로 무관한 조회를 하나씩 순서대로 실행했습니다.** 사용 현황은 같은 기간을 차원마다 한 번씩, 여섯 번 스캔하고 그 합을 기다렸습니다 — 20만 건 기준 **2.09s → 447ms**. 기여도 분석은 세 번 중 두 번이 각각 터치포인트 경로를 처음부터 다시 만들었습니다 — **809ms → 546ms**. 한 리포트의 동시 조회 한도는 4에서 8로, 커넥션 풀은 20에서 32로 올렸습니다 — 방문자 인사이트 **904ms → 679ms**. 집계 정렬이 4MB 기본값에서 매번 디스크로 넘어가던 것도 커넥션마다 32MB로 정리했습니다.
- **보존 기간이 지나면 재방문자가 다시 신규 방문자가 되었습니다.** 신규 여부를 원본 이벤트 전체를 그룹핑해 판단했는데, 원본 이벤트는 사이트 보존 정책에 따라 만료되고 일별 롤업은 별도 설정이 없으면 남습니다. 1년치를 보관하는 사이트에서는 모든 재방문자가 1년마다 한 번씩 신규가 됩니다. 이제 롤업에서 읽고, 정의는 `insight.FirstSeenCTE` 한 곳입니다. 개요와 방문자 인사이트가 같은 정의를 호출합니다.
- **기간을 바꿀 때마다 화면이 깜빡였습니다.** 새 쿼리 키에는 데이터가 없어서 화면 전체가 스켈레톤으로 교체되었다가 다시 그려졌습니다. 이제 다음 답이 올 때까지 이전 답을 유지하되, 사이트나 환경이 바뀌면 유지하지 않습니다 — 다른 사이트의 숫자를 이 사이트 이름 아래 보여주는 것은 빈 화면보다 나쁩니다. 로딩 표시는 헤더와 분석 툴바 두 곳에 있고, 잠깐 뒤에 나타나므로 빨리 끝나는 갱신에서는 아무것도 깜빡이지 않습니다.
- 세그먼트와 그룹핑이 합계를 보존하는지 확인했습니다. 전원이 매칭되는 세그먼트는 세그먼트 없는 결과와 정확히 같아야 하고, 인구를 둘로 나누는 두 세그먼트는 다시 합쳐서 전체가 되어야 합니다. 픽스처의 모든 사람이 전환하기 때문에 전환/미전환 분할은 "전체 + 0"이 되어 무엇이든 통과했을 것이라, 전환하지 않는 방문자를 먼저 수집시킨 뒤 비교합니다.

## v0.33.3

- Asked one question through every screen that can answer it and compared: sessions, page views, events, conversions, revenue, transactions, buyers, the ecommerce and analysis funnels, the query builder and the workspace rollup. **21 numbers across seven screens, all agreeing.** Every report builds its own SQL, and when two disagree there is no error to find — an operator with both screens open simply stops trusting each.
- The fixture alone could not have shown that: it reports 90 sessions, 90 page views and 90 conversions, so a report returning the wrong one of those would have looked like agreement. The test ingests a batch first to pull the numbers apart, and refuses to run if any two of them are still equal.
- Confirmed the comparison catches a real drift by making the pages report count every event instead of page views: `page views: the overview says 97, the pages report says 667`.
- `/api/v1/funnel` had no request body in the OpenAPI document, and its `description` key was written twice so the file silently kept one. Its date range is also flat `from` and `to` while `/api/v1/query` nests them under `date_range` — the difference cost a request to discover. The body is now specified, the duplicate is gone, and the difference is stated where a reader will meet it.

## v0.33.2

- Swept what a personal API key can reach, with real requests against every mutating route rather than by reading the middleware. **No defect: 51 of 57 refuse a key outright, and the six that reach a handler are reads that use POST only because the question does not fit in a query string** — the query builder, the funnel, natural-language query, two journey analyses and contract validation. None of them writes.
- That confinement rests entirely on each route being wrapped, and a route added without the wrapper would hand a key whatever its owner's role allows with nothing to say so. A test now walks the router and fails, naming the route, when a mutating one answers a key. Confirmed by adding one. The key it uses belongs to a super administrator, so a leak would leak at full authority.
- The RBAC table in the admin guide still said a Workspace Admin can change PII rules, which stopped being true in v0.33.1. Corrected, along with what a workspace administrator can now reach and the rule that no one may change their own role or grant one above it.
- Documented what an API key can do, which was nowhere: never administration regardless of the owner's role, no writes, every site the owner can see and no way to narrow that, and `scopes` carries the same value on every key — the limits come from the authentication layer, not from that field.

## v0.33.1

- **A workspace_admin could promote itself to super_admin.** `PATCH /api/v1/users/{id}` sat behind the admin middleware, which means "at least workspace_admin", and nothing bounded the role being granted. Measured: as a workspace_admin of one workspace, `{"role":"super_admin"}` on its own account answered 200 and the next request satisfied every workspace check in the service. `POST /api/v1/users` was the same door — it accepted any role, so a super_admin account could be created outright with a known password.
- The same middleware guarded the rest of instance administration: `PUT /api/v1/settings/{key}`, which sets the PII policy, security and automation for every site in every workspace, and the network ranges that decide what counts as internal traffic — a workspace_admin deleted one and it was gone.
- Those five routes now require an organization administrator, and no caller may grant a role above their own or change their own role at all — the second bound so an organization_admin cannot make itself a super_admin either. Each guard is verified independently: removing the middleware and removing the role bound each fail the test on their own.
- Checked what still has to work, at every level: an organization_admin grants roles below its own and edits instance settings; a super_admin grants super_admin; neither can raise its own role, and a super_admin cannot demote itself, which would leave a deployment with no administrator.
- The console no longer offers a workspace administrator the sections it can no longer write. Reaching one by link explains that the setting applies to the whole deployment rather than failing on the request.
- Swept the other 18 uuid-addressed routes the same way, with real requests from outside the owning workspace or user: personal API keys, segments, saved reports, dimensions, delivery channels, scheduled reports, annotations, journeys, adoption targets and privacy requests all refuse correctly, including a child id from another site addressed through a site the caller does own.

## v0.33.0

- **A workspace_admin could rename, rotate the keys of, and delete a site in another workspace.** The administrative routes on `/api/v1/sites/{id}` take the site's uuid from the path; their middleware checks the caller is at least a workspace_admin and never checks which workspace, and four of the six handlers parsed the uuid and acted on it without checking either. Measured as an admin whose only membership was one workspace: PATCH renamed a neighbouring site, both key rotations succeeded, and DELETE returned 204 and took every event, session and aggregate with it. Rotating a key stops that site collecting until someone redeploys its tracker; the deletion cannot be undone. All six now resolve the site through one helper that applies the same workspace rule the report paths use, and the owner keeps full control of their own site — checked in both directions, because a fix that locks the owner out is not a fix.
- Two of the six handlers had the membership predicate written inline and were correct, which is how this survived: the routes looked guarded because some of them were. There is one place to call now, so it is no longer a per-handler decision.
- Every table with a `site_id` is checked to cascade from `sites`. Deleting a site is one statement and a cascade, and nothing verified what it reaches — a table added later without the foreign key would keep that site's rows forever, and since every read path resolves a site first, nobody could ever see them. All 37 cascade today; the guard names the table when one does not.
- Site deletion is now covered end to end: it refuses anything but an exact confirmation and does not delete on a refusal, removes every trace across the 13 tables the fixture fills, leaves a neighbouring site's data untouched, and still records the deletion in the audit log — the only thing left afterwards.

## v0.32.9

- Applied last release's lesson to the other guards that read the source: each one was measured for what it actually inspects, not what it appears to. All three were covering a fraction of their subject.
- **`DELETE /api/v1/sites/{id}` was absent from the OpenAPI contract.** It erases a site and every event, session and aggregate belonging to it, irreversibly. The contract guard compared paths in both directions and passed, because the path was listed for its PATCH — methods were never compared. Documented now, including the confirm parameter that must match the Site ID exactly, and the guard compares operations rather than paths. 130 operations served, 130 documented.
- The revenue-property guard inspected **3 of the 28** reads of `properties->>'value'` in the tree, and never opened `internal/service`, where the digest and the daily rollups compute revenue. It matched only what sat within 400 characters after `event_name='purchase'`. It now classifies every read — 17 paired with `revenue`, 11 web vitals where the property has no second name, 0 unclassified — and catches a defect introduced in `internal/service/derived.go`, which the old one could not see. No live defect: every revenue expression already read both names.
- The query-policy guard checked 7 of the 22 reports that take a date range, described as a representative spread. It covers all 22 now, and a new check fails when a handler that reads a range is added without coverage, naming it. Confirmed by adding one. Verified separately that all 22 refuse a 300-day range under a 14-day policy, and that the four ranged-looking endpoints which answer it — realtime, catalog, identities, anomalies — take no date range at all.

## v0.32.8

- **A site with a strict contract lost the first batch of every session.** `session_start` was missing from the collector's list of automatic events, so a reject-mode environment answered 422 to the batch carrying it — and one event refuses the whole batch, so the first page view and the web vital sent with it went too. The guard that exists to prevent this had been passing: it matched `track()` and `signal()` calls, and `session_start` is queued directly because `track()` starts a session and would recurse. The guard now matches both paths and fails on the omission, and the integration test sends a real first batch instead of single events.
- A page hidden while the browser is offline no longer hands its batch to `sendBeacon`. Beacon reports whether the browser accepted the payload, never whether it arrived, and measured: after an accepted beacon nothing was left in storage, so the batch was gone — and the batch at page exit holds the last page view, the exit page and a completed purchase. Offline is the one case knowable in advance and the one the offline queue exists for, so it is treated as the failure it is and the next page load delivers it. A browser killed hard while online can still lose an accepted beacon; nothing the page can observe would say so, and this does not claim to fix it.
- The queue's 200-event cap dropped the oldest silently — measured, 260 tracked became 200 persisted with nothing recording the 60. It now counts what it could not keep, including a quota failure, and reports it as `collection_dropped` with `events_dropped` on the next page load, once. A gap an operator can measure beats numbers that are quietly low.
- Re-verified before relying on it: delivering the same batch three times leaves raw events, session counters, visitor totals and the daily rollups at their first-delivery values.

## v0.32.7

- The SDK delivers queued events under the session they happened in. A queue entry carried no session of its own and the collector reads the session from the payload, so a batch queued while the network was down went out under whatever session was current when it reconnected. Measured end to end on the server: three events from 26 hours earlier delivered under a fresh session produced a session **26 hours long**, took its landing page from the previous visit, and raised `avg_session_duration` on the overview. A flush now sends one payload per session and visitor; the ids are stripped before sending, so the wire format is unchanged.
- Re-sending is safe, which is what makes that fix simple: measured that delivering the same batch three times leaves raw events, session counters, visitor totals and the daily rollups at their first-delivery values. Every event carries an id and the insert ignores one it has seen.
- The tracker measures its in-page windows with `performance.now()` instead of `Date.now()`. The wall clock is not a clock that only moves forward, and this was caught in the act: a wait of 2099ms by the monotonic clock read as **120ms** of wall time, which put two searches two seconds apart inside the 2000ms window that suppresses a repeated keystroke and dropped the `repeated_search` signal. Event timestamps and the session timeout stay on the wall clock, the first because the server needs real times and the second because it has to survive a page load.
- That was a CI flake, failing about one run in ten before this change and none in fourteen after. Diagnosed rather than retried: the fix is the product's, not the test's.
- The test harness stubbed `performance` without `now()`, which sent the tracker back to the wall clock and hid the monotonic path from every test. Both new guards fail against the code they replace.

## v0.32.6

- The retention screen now reports the last unattended pass: when it ran, how long it took, how many rows it removed per table, and the error if it failed. Retention runs hourly with nobody watching and left no evidence anywhere — the screen showed the policy and when someone last edited it, and a failing pass produced one line on stderr. In a closed network without a log pipeline, a job that had been failing for a month looked exactly like one with nothing to do, and the operator found out when the disk filled.
- The three states an operator has to tell apart are now distinguishable: never ran, ran and removed nothing, ran and failed. A pass with nothing to do is reported as a completed pass with zero rows, so a quiet screen is not the same as a stopped job.
- The failure case is induced in the test rather than written by hand — a table the pass deletes from is renamed away — so this checks the pass records its own failure and names what broke, not merely that a failed row would display.
- The record is bounded to the last 200 passes. The table that accounts for the trimming would otherwise be the next one nothing ever trims.
- Migration 015 adds `retention_runs`. The upgrade test covers it from all fourteen earlier schema points.

## v0.32.5

- Retention deletes in committed batches instead of one statement per table. Measured the old shape on the load harness: 2,001,497 expired events removed in a single 20.7s statement, leaving 2.9GB of table bloat, with nothing committed until it finished. That is the problem — an operator lowering a thirteen month policy to three on a large site, or a restart or statement timeout mid-pass, made no progress at all, and the hourly job then started over from the beginning forever. Batches of 20,000 rows commit as they go, so an interrupted pass keeps what it did and the next one continues. The same 2M events now take 30.9s, 49% slower for continuous progress, and 95ms at the 50,000-event scale the CI guard measures.
- Found a bug in the first version of that loop by running the whole suite rather than the one test: it stopped when a batch removed fewer rows than it selected, which is not the same as being finished. A ctid chosen by the inner select can already be gone when the delete runs it — a second instance running its own hourly pass, or the event worker trimming the inbox — so under any concurrency the loop exited early and left rows behind. It now stops only on a statement that removed nothing.
- The new test tells the two shapes apart rather than merely passing: a cancelled pass must leave part of the work done and the rest recoverable, and one statement per table can only ever leave every row or none. Confirmed it fails on the unbatched code — `a cancelled pass left 0 of 678 events, so the deletion is not split into committed batches`.
- The admin guide now states what retention actually does per pass, and that the daily visitor and session rollups hold a row per visitor per day with the visitor and user id on it.

## v0.32.4

- Retention now expires the identity tables with the events they describe. `visitor_identities`, `identified_users` and `visitors` had no policy and no expiry: once retention deleted a person's events and sessions, the visitor-to-user mapping and the per-visitor aggregate stayed behind forever. Measured it — after a site fully expired, 0 events and 0 sessions remained while 2 mappings, 1 identified user and 3 visitor aggregates survived, and the identities screen still named the employee with 100 events and both of their device ids, reading the count off the aggregate. An operator who set a window to satisfy a retention obligation had not met it, and the console said the opposite. A row is now kept exactly as long as an event or session it describes still exists, which needs no new setting and cannot remove anything still referenced.
- The new test checks both directions, because an over-eager prune is the worse failure: identities must survive a partial expiry untouched and disappear entirely once nothing is left. Confirmed it fails without the fix — `2 visitor_id to user_id mappings outlived every event and session they describe`.
- The scale guard now times a retention pass: it runs unattended, so a missing index would turn a nightly job into one that stops finishing with nobody watching. 50ms over 50,000 events, against a 30s budget.
- The Aggregation retention field said it trimmed "일별 집계 테이블". Two of those tables hold one row per visitor per day carrying the visitor and user id, so leaving the field blank keeps person-level records after the raw events are gone. The field now says that.

## v0.32.3

- The in-place upgrade path is now verified in CI. Every release note has promised it and it had only ever been checked by hand. The test rebuilds the schema each past release shipped, fills it with data — a site, events, sessions, an API key, a delivery channel, a scheduled report, an anomaly alert — and applies the current migration set on top, then asserts the upgrade completes, no row was lost, `analytics_events` still resolves over rows written before the columns it reads existed, and a restart re-runs nothing. All thirteen historical points, in 6 seconds.
- The failure this exists for is a migration that is fine on an empty schema and fails on a populated one: a CHECK or NOT NULL that stored rows violate. The service exits when a migration fails, so that upgrade leaves an operator with nothing running. Confirmed the guard catches all three shapes — a violated CHECK, a NOT NULL column with no default, and a migration that quietly deletes rows — by introducing each one and watching it fail.
- `database.MigrateThrough` and `database.Versions` make a historical schema reachable; `Migrate` is unchanged for callers.
- Verified the real upgrade first, v0.21.2 → v0.32.2 on one database: migration 014 applied, all 72 events and 12 sessions intact, the tracking key, server key and personal API key issued by v0.21.2 still authenticated, secrets encrypted by the old release decrypted, and all 43 read endpoints answered 200 over the old data.

## v0.32.2

- Every release now verifies its own offline artifact before publishing. The tarball is the product for an air-gapped deployment and nothing had ever loaded one and started it: the workflow published whatever `docker save` produced. It now loads the archive it is about to publish — not the image still in the local daemon — starts it with the environment variables the release notes give, waits for `/health/ready` so the migrations are known to have run, checks the reported version matches the tag, fetches the console, and logs in as the bootstrapped administrator. A tarball that cannot start is no longer published.
- Verified the current artifact by hand first, following the documented install exactly: checksum, load, run, ready, version, console, login. It worked, so the automation encodes a passing path rather than a fix.

## v0.32.1

- A missed release now repairs itself. A tag push is a one-shot trigger and a platform incident dropped it twice, leaving a tag whose version was announced and whose offline install artifact did not exist — a state nobody notices without looking for it. An hourly job compares recent tags against their releases and dispatches the release workflow for any that is missing, or that has only half of its two assets.
- Only tags from the last seven days are considered: an older tag without a release was a decision by then, and rebuilding it would be surprising.
- The repair path was executed rather than assumed. A reconciler that has only ever reported "nothing to do" has not demonstrated that it can act, so the dispatch was forced once against a cheap target to prove the token, the permission and the call, then reverted.
- No product code changed in this release.

## v0.32.0

- Documented that reports include bot, monitoring and internal traffic. The collector classifies every event by user agent and network and stores the result, and nothing filters on it, so an uptime monitor hitting a page every minute contributes fourteen hundred page views a day to the numbers a reader takes at face value. Nothing in the documentation said so.
- `traffic.internal` is a segment field now. The collector has always recorded whether an event came from a network an administrator marked internal, and nothing could read it — so excluding one's own staff meant naming every internal network by hand.
- The batch size limit and the traffic classification are tested. A batch at the configured limit is accepted, one over it is refused with the limit named, and the four user agent classes come out as expected.
- That reports include every class is now asserted rather than merely true, so changing it later is a deliberate act with a failing test to acknowledge.
- Two workflow fixes from after the v0.31.6 tag: CI and the release workflow both accept a manual trigger, because a platform incident dropped a push and a tag and neither could be recovered. The release trigger needed a second attempt — the first shadowed `GITHUB_REF_NAME`, which the runner overrides, so it tried to release a tag named "main".

## v0.31.6

- Server-side ingestion is tested. A request with no Origin is server to server and must present the site's server API key; the tracking key is not enough there, because it is published in the HTML of every page the site serves. No test had ever sent a request without an Origin, so that rule had never been exercised.
- The fixture stored a literal string in place of the server key hash, so no request could present a valid server key. It now stores a real hash, which is what made the path testable.
- Login rate limiting is tested at the wiring rather than the limiter. The limiter had unit tests; nothing had checked that the login endpoint consults it, which is the only thing between a reachable console and an unlimited password guessing loop.
- Added a manual trigger to the CI workflow. A push to main went unscheduled during a platform incident and, with only push and pull_request triggers, that commit could not be verified afterwards. The trigger worked on its first use.

## v0.31.5

- The personal API key path is tested. Every other test arrives with a session cookie, so the way a BI job or another service actually connects had never been exercised — including the refusals that stop a key being used as an administrator.
- A key reads analytics and the raw export, is refused on administrator endpoints even when its owner is a super administrator, is refused on interactive writes with `SESSION_REQUIRED`, and stops working the moment it is revoked, expires, or its owner is deactivated.
- Removed the Scope column from the API key list. Keys carry a scopes field that nothing reads, and the console never sets it, so the column was always empty while implying the key was restricted. No scope model was invented to fill it; what a key can and cannot do is documented instead.

## v0.31.4

- Access control is tested. Every test had signed in as a super administrator, which short-circuits the workspace membership check entirely, so neither that branch nor any administrator refusal had ever executed. On a shared internal deployment those two rules are what keep one team's analytics out of another team's console.
- An analyst reaches sites in their own workspace and receives 404 for a site in another organisation's — not 403, which would confirm the site exists. That site is also absent from their site list.
- Administrator endpoints refuse an analyst: users, settings, the audit log, the tracking debugger and the query policy.
- Turning visitor profiles off blocks the visitor list, the identity list and the person timeline even for a super administrator, because it is a privacy policy rather than a permission level, while the overview still answers because it names nobody.
- The membership rule is shown to be load-bearing rather than incidentally correct: granting the analyst a role in the other workspace makes the same refused request succeed, and revoking it refuses again.

## v0.31.3

- Environment isolation is tested. Every test had run against a site with only a production environment, so nothing had ever checked that staging traffic stays out of production reports. Most of these queries assemble their environment predicate by string concatenation, which is where one gets dropped; a leak would have appeared as production numbers that were quietly too high. Removing one filter to check makes the test fail, so it is doing its job.
- Adoption's declared target population is tested. Adoption is a rate, and its denominator is an administrator's declared eligible population when one exists and the observed population when it does not. No fixture ever declared a target, so only the fallback had run — and a rate against the wrong denominator is worse than no rate.
- A static sweep for analytical queries missing an environment filter found none; all four candidates build the predicate dynamically. Worth recording as checked rather than assumed.
- Both behaviours were already correct.

## v0.31.2

- The ecommerce funnel is exercised for the first time. It measures four steps and the fixture created only the last one, so the funnel and the cart and checkout user counts had never produced a number.
- The product table is exercised for the first time. It reads an `items` array from the purchase payload and no seeded purchase carried one, so that whole table was empty in every test run. Purchases now carry a realistic array whose price times quantity equals the purchase value, and the assertions check that relationship rather than a fixed total.
- Search refinements, exits and successes are exercised for the first time. Those three figures were zero for want of the event names, not for want of the behaviour.
- All of these were already correct. The point is that the suite could not have told the difference between correct and broken for any of them.

## v0.31.1

- Four reports are verified against known inputs for the first time. The shared fixture created no refund, no engaged-time event, no resource error and no AI call, so the ecommerce refund arithmetic, the engagement path, the resource-error half of the experience report and the whole AI operations report ran, answered zero and passed. All four were correct; that could not be known before.
- Refunds now check that net revenue is revenue minus refunds; engagement checks that an unparseable `active_seconds` is ignored rather than counted or fatal; the experience report checks the resource error count; the AI report checks calls, success rate, token totals, average latency and cost against the seeded values.
- The added fixture events belong to the sessions that already existed for that visitor and day. Writing events without a session row is something the collector never does, and it made the event-derived and table-derived session counts disagree for a reason no deployment would produce — which an earlier test caught.

## v0.31.0

- Completed the OpenAPI document. Thirty-five paths were missing from it, including the page, event and visitor reports, the raw event export, the personal API key surface, user and settings administration, the audit log and every delete and rotate operation. For an on-premise deployment that document is how a BI team or another service learns what the server offers, and nearly a third of it was undescribed.
- Added a test that walks the real router and compares it with the document in both directions: a path the server serves but the document omits, and a path the document describes but the server does not serve. The second matters more, because a reader will build against it.
- The test needs no database, so it runs on every push. The document drifted because it was maintained by hand next to the router with nothing comparing the two.

## v0.30.4

- Verified the search report's numbers against known inputs for the first time. The fixture carried no search events, so nothing in the suite had ever checked a search figure; six searches by five people with one returning nothing and one result clicked now pin the count, the distinct user count, the zero-result rate and the click-through rate.
- Pinned the agreement between the screens and the MCP tools for search and retention. Both pairs own separate copies of their query — the arrangement that let one defect ship three times in the adoption report — and they agree today, so a test is what keeps them agreeing.
- No new disagreement was found in this pass. Search, retention and experience each answer the same from the screen and the tool, which is worth stating rather than implying by silence.

## v0.30.3

- `analyze_feature_adoption` returns the adoption report. It ran its own query and answered with feature events and users, so an agent asked about adoption received no adoption rate, no eligible population and no dormant users — the same defect fixed in the digest last release, in a third place. All three now call one implementation.
- The site's query period limit applies to the funnel and to every MCP tool. It was added to the helper the reports use, and these callers had their own, so a limit lowered to protect the database still left an agent free to ask for five years. Enforcement is the default in both helpers now, and the one caller that must exceed it — privacy deletion, which has to reach as far back as the data goes — says so explicitly.
- Compared the rest of the MCP surface against the screens: `query_metrics` shares the overview's implementation and matches it including session duration, `analyze_experience` agrees with the experience report's impact figures, and `analyze_frustration` carries the same per-signal impact the screen shows.

## v0.30.2

- The adoption digest carries the adoption report. It ran its own query and answered with feature events and users — the feature intelligence report's content under the adoption report's name — so a schedule called Adoption 요약 delivered no adoption rate, no eligible population and no dormant users.
- The adoption computation now lives in one place that the screen and the digest both call, which is the fix for the cause rather than the instance: the digest drifted because it had its own copy of the query.
- Checked the other delivery kinds against their screens: the experience digest's error count and affected users agree with the experience report's impact figures, the AI digest reports what the AI screen reports, and the segment digest is its own definition rather than a screen's.
- The test compares every field of a delivered row against the screen's row rather than checking that the payload is non-empty.

## v0.30.1

- A scheduled report now covers the period the screen it is named after covers. Every delivery measured from the moment the schedule happened to fire, while every screen reads the site's calendar and ends at local midnight, so a seven day digest and the seven day screen described different spans — and the digest's span moved every time the send time drifted. Both windows now come from the same rule.
- The window travels with the payload, so a reader can see what was measured instead of reconstructing it from the send time.
- The overview digest reports sessions and engaged sessions, counted from the sessions table by when they started, which is the definition the screens settled on in v0.29.2. It previously omitted sessions altogether.
- The test asserts the window directly rather than inferring it from counts: whether the counts differ depends on whether any event falls in the band where the two windows disagree, which for the fixture depends on the hour the test runs. Restoring the previous window fails it with a six hour discrepancy.

## v0.30.0

- Separated the two session counts that shared one name. A dimensional breakdown needs the sessions active in a range — the ones that saw a page or arrived from a channel — while the overview reports the ones that began in it, and the difference is every session open at the boundary. On a two day window with one session carried over from before, the overview said six and the query builder said seven.
- `sessions` in the query builder keeps the active meaning that a breakdown requires, and `sessions_started` is the overview's number, so the same question can be asked there and get the same answer.
- The metric picker shows what each metric counts. Two session counts, a conversion count that is events rather than people, and a revenue that reads either property name are not distinguishable from a list of identifiers.
- Checked the report tables while looking for this: the page and event tables count users the same way as the overview, and their view, event and conversion columns sum to the overview totals.

## v0.29.2

- The overview and the insight report agree about sessions. Both answer how many sessions a period had, how many were engaged and how long the average one lasted; the overview measured the span of events inside the query window while the insight report read the sessions table, so the same period was a sixteen minute average session on one screen and twelve on the other.
- Everything about a session now comes from the sessions table, which the collector maintains and which is the only place that knows a session's real span. Sessions are counted by when they started, so consecutive periods add up instead of both claiming a session that spanned midnight.
- The events answer only when no session row exists for the period, which means the derived data is behind rather than that nothing happened. That replaces taking the larger of the two counts, which mixed definitions to avoid showing a zero.
- Session conversion rate now shares that denominator, so the rate and the session count on the same card refer to the same set of sessions.
- Bounded the insight report's first-seen scan, which was missed when the others were bounded in v0.24.2: it read the site's whole history to count new people in a period.
- A test asserts the two screens agree on all three numbers, and fails with 960 against 720 on the previous definitions.

## v0.29.1

- Revenue means the same thing on every screen. A purchase may carry its amount as `value` or `revenue`, and every report read both — except the query builder, which read only the first and answered zero for a site that sends the other. Nothing failed; one screen was simply wrong, which is harder to notice than an error.
- The amount now comes from one definition shared by the overview and the query builder, and a test reads the source to check that no purchase-amount expression accepts only one of the two names, so the next report cannot drift the same way.
- The visitor list says what it counts. It is a per-browser list, so one person using a desktop and a phone appears twice and the row count exceeds the user count on the first screen; the description said neither.
- Documented what the shared metric names mean: user is a person, Visitor is a browser, revenue reads either property, and a rate called 전환율 is user-based while the session-based one is named as such.
- Fixed a fixture that made the biggest integration test fail depending on the hour it ran. Event timestamps were built as now() minus N days plus an hour offset, so after 15:00 UTC two offsets landed on the same Asia/Seoul date, the daily series lost a day and the anomaly baseline came up one sample short. Timestamps are anchored to site-local calendar dates now, and the test passes under UTC, Asia/Seoul and America/Los_Angeles.

## v0.29.0

- Audited every administrative setting for whether anything reads it, after finding last release that the query period limit was enforced in one handler out of twenty-nine. Three settings were accepted, validated, stored, and then read by nothing.
- The aggregate retention limit now deletes. The retention screen offers a period for the daily rollups and the sweep never consulted it, so a site that asked to keep one year of aggregates kept all of them forever. An empty value still means keep indefinitely, so only a site that set a number is affected.
- The site's session timeout now reaches the tracker. Sessions are decided in the browser, and the tracker used its own thirty minute default while the configured value went nowhere; the installed snippet now carries it as `data-session-timeout`. Because the decision is made in the browser, changing the setting requires updating the installed snippet, and the console says so rather than implying it takes effect on its own.
- The realtime retention field is labelled as not applied. Momento keeps no separate realtime store, so there is nothing for the value to trim; it is still accepted for API compatibility, and the screen says what it does instead of leaving a control that silently does nothing.
- Cardinality limits, PII detection mode, retention of raw events and sessions, blocked properties, query string stripping, allowed domains and contract mode were checked and are enforced.

## v0.28.0

- The site's maximum exact query period now applies to every analytical report. It was consulted by one handler — the query builder — while twenty-eight others read whatever range they were asked for, so an administrator who lowered the limit to protect the database still had every heavy report reading without one. The administration screen presented a limit that was not in force.
- A period the policy forbids is refused as `RANGE_EXCEEDS_POLICY` rather than folded into a malformed-range error, and the refusal names the current limit so a reader can pick a period that will work.
- The period control offers only what the policy allows: the limit travels to the console with the site. If even the shortest period is over the limit the control keeps it, so the reader sees the refusal and its reason instead of an empty control.
- Measured the wider periods added in v0.27.0 against two million events. They are not slower — the ninety day overview is faster than the thirty day one, because the dominant cost is whole-history work rather than the window. Nothing exceeded the budget, so the ranges shipped last release are safe.

## v0.27.0

- Nine analytical screens gained a period control. The range was written into the request and could not be changed, so asking what happened this week was impossible on the frustration screen and the retention grid was fixed at six months. Experience comparison, retention, adoption, frustration, search analytics, feature intelligence, workspace roll-up, AI analytics and ecommerce now choose their own period.
- That also completes the recovery added in v0.26.0. The advice for a query that runs out of time starts with narrowing the range, and the slowest screen in the product was one where the range could not be narrowed; the button now appears there because there is something for it to do.
- Each screen offers the periods that suit it rather than one list everywhere: retention over 90, 180 and 365 days because cohorts are measured in months, feature intelligence over 30, 60 and 90, the rest over 7, 30 and 90. Insights and data quality stay at seven days — they report the current state rather than a period.
- The period control stays visible while the query runs and while an error is shown, so the range can be changed without leaving the screen.
- Renamed the retention grid's "기간" field to "표시 주차": it selects how many weeks the grid shows, which is a different thing from the period being analysed, and having both on screen made the old label ambiguous.

## v0.26.0

- A failed query now offers the recovery instead of describing it. The server already answered a timeout with advice — narrow the range, use a segment, run it in Fast mode, have it delivered on a schedule — and the console printed that as text under a generic "요청을 완료하지 못했습니다", leaving the reader to find where any of those live. Each step is now a button that goes there.
- The advice is only offered where it can be taken. A screen with a fixed range does not get a "narrow the range" button, and neither does a reader already on the shortest one; a permission error gets no buttons at all, because nothing on that screen would fix it.
- Cancelled, failed and rejected queries are told apart. A cancelled query says that leaving the screen cancels it, a failed one keeps the server's message for reporting, and being over the segment comparison limit says why the limit exists.
- Waiting says what is happening. After eight seconds the loading state reports that the query is taking longer than usual, and after twenty that it is approaching the limit — while there is still time to act rather than after the failure.
- `APIError` no longer uses constructor parameter properties, which the test runner cannot parse, so error-handling logic can be covered by tests.

## v0.25.1

- Added a scale guard that CI runs on every push. Two severe defects shipped because every test ran against a few hundred rows, where a query that scans the site per person and one that reads the table in visitor order both finish instantly. Fifty thousand events seed in two seconds and make the first class unmissable: with the aggregate that shipped before v0.24.1 restored, every segment-carrying report answers 504 and the query builder runs for nearly eight minutes on that data.
- Measured what the guard does not catch rather than assuming it catches everything. The rebuild defect fixed in v0.25.0 was a plan choice, not a query shape: with the old statement restored the rebuild finishes in three seconds at fifty thousand events and five at a quarter of a million, because the table still fits in cache. That class needs the two million event harness, and the test file says so.
- Guarded the other half of that fix directly: a test asserts the rebuild refreshes the statistics of the tables it fills, since a later step joins them and a latency budget cannot see the difference at any size CI can afford.

## v0.25.0

- Fixed a rebuild query that did not finish. Deriving visitor identities joined raw events back to a per-visitor subquery, and the planner answered that by reading the whole table in visitor order through an index — millions of random heap fetches. On a two million event site it was still running after thirty-three minutes; three grouped scans and two hash joins produce the same rows in under two seconds. An integration test runs both forms against the same data and compares every link, timestamp included.
- That rebuild runs inside the privacy deletion request, in the same transaction as the delete. On a site of any size the request could not complete, so the deletion it was part of was rolled back: deleting a person's data was not merely slow, it did not finish. The same query backs the full rebuild job, the timezone change and the retention sweep, and it holds a transaction open while it runs — a run left blocked an unrelated statement for ten minutes.
- The rebuild refreshes the planner's statistics before it starts and after each step a later step reads. It empties a table, fills it with hundreds of thousands of rows, and the next step joins it while the planner still believes it holds three — which turned a join of two small tables into a nested loop that ran for five minutes. A database user that may not analyse a table still rebuilds, on whatever statistics exist.
- The load harness now rebuilds the daily rollups the way the aggregation worker does before measuring. Reporting latency against empty rollups measured a path a running deployment rarely takes.

## v0.24.3

- The funnel and retention comparisons run their cohorts together rather than one after another. Comparing three segments used to mean four full evaluations in sequence; the funnel comparison went from 9.1 to 7.3 seconds at the median on a two million event site.
- The load harness now reports the median of three runs with the fastest and slowest alongside it, and checks the budget against the median. A single timing is not evidence: the same probe varied by three seconds between runs on an idle machine, which was enough to make one endpoint look improved and another look regressed when neither had changed.
- Removed the unused request parameter from the funnel evaluator, which never read it.

## v0.24.2

- Added a load harness that seeds two million events and times every analytical endpoint through the real router, failing any report that exceeds a 15 second budget. Correctness tests run against a few hundred rows, where a query that scans the site per person still finishes; this answers the question they cannot.
- Visitor insights was returning a timeout instead of a report. Its visitor bucket query read each person's first-ever activity with a scalar subquery evaluated once per person, against a scan of the site's entire history — the same shape that made behavioural segments unusable. Grouping once and joining is the same answer in one pass: the endpoint went from exceeding the 25 second deadline to 9.6 seconds.
- Every first-seen scan now stops at the end of the period being measured. A row after it cannot move anybody's first event into the window, so reading the rest made these queries grow with the site's whole history rather than with the period.
- The overview no longer waits for the sum of its three reads, and its period aggregate selects the columns it uses rather than every column including both jsonb blobs: 11.9 to 8.1 seconds.
- The experience report runs its four base reads concurrently, and the baseline and per-segment cohorts concurrently rather than one after another: 17.7 to 10.8 seconds with a segment, 6.9 to 3.9 without.

## v0.24.1

- Behavioural segments now run at scale. Every `entity.*` field compiled to an aggregate evaluated once per candidate row, and because `analytics_events.entity_id` is derived from a join with the identity table it cannot be indexed, so each evaluation scanned the site. On a two million event site a thirty day query did not finish inside a minute — past the analytical deadline, which means these segments returned a timeout rather than an answer on any site with real history. The same condition now compiles to a semi-join against one grouped subquery: 2.3 seconds on the same data, and an integration test runs both forms against the same rows to show they select the same people.
- The behavioural aggregate is scoped by the request's site and environment instead of by the outer row. A resolver built without them refuses to compile the aggregate rather than silently measuring the wrong population.
- The Frustration report runs its four independent reads concurrently. Measured serially on the same two million event site they came to roughly 9.6 seconds; the endpoint now waits for the slowest rather than the sum.
- `RunParallel` is exported from the insight package rather than reimplemented, so the connection-pool ceiling stays in one place.

## v0.24.0

- The Frustration report now says whether a signal costs anything. For every signal it compares the people who hit it against the people who did not and returns a verdict — conversion loss, no difference, occurs alongside conversion, or withheld — with the gap in points and an estimate of the conversions that gap accounts for.
- Signals are ranked by estimated lost conversions rather than by the size of the gap or the number of events. A modest gap that most people hit can be worth more than a severe gap almost nobody hits, and the ranking is the part that tells a reader where to start.
- Judgement is withheld unless both sides have at least twenty people. A signal almost everyone hits is withheld too: the handful who avoided it cannot be a baseline.
- A signal that fires on the way to converting — a retried form on the last step of a purchase — is reported as occurring alongside conversion instead of as harm, so nobody is sent to fix it.
- The comparison states that it is an association, not a cause, on the response itself rather than leaving the reader to assume.
- `analyze_frustration` returns the same impact analysis and caveat, so an agent asking about friction gets the ranking rather than raw counts, and no longer carries its own copy of the signal list.

## v0.23.0

- Friction and search are now expressible as audiences. Five behavioural segment fields join the existing ones: `entity.frustration_signals`, `entity.frustration_sessions`, `entity.searches`, `entity.zero_result_searches` and `entity.search_clicks`. "Hit friction twice and never converted" and "searched and found nothing" are now segment definitions, which means they can go straight into the funnel, retention and experience comparisons that already accept segments.
- The Frustration and Search reports hand over the audience instead of naming it. Each offers ready-to-save definitions — people the product blocked, people repeatedly blocked, people whose search returned nothing, people who searched repeatedly and opened nothing — with the count that the report itself measured, so saving a segment cannot disagree with the number the reader just saw.
- The Frustration table links each signal to the people who hit it. `?q=` on the user explorer accepts a search from any report, so a signal leads to real visitors and their timelines rather than to a count.
- The signal list behind the friction fields lives in one place shared by the report, the audiences and the segment aggregates, so they cannot drift apart.
- The audience list is one component now, used by visitor insights and both new reports instead of three copies of the same block.

- Fixed a test that asked the reports for "today" in the runner's timezone while every analytical endpoint answers in the site's. The fixture site is on Asia/Seoul, so a UTC afternoon is already the next day there and an event ingested during the test fell outside the window it was queried with — the v0.22.0 signal test failed in CI for that reason and passed locally. Every integration test now derives its dates from the site calendar.

## v0.22.0

- The tracker now detects the frustration signals the Frustration report has always scored. Rage clicks (three clicks on one element inside a second), dead clicks (a clickable-looking element that changed nothing), rapid backs, form retries from a resubmit or a failed validation, errors within two seconds of a click, and interactions slower than 500ms are all reported without any instrumentation. Seven of the report's nine signals previously arrived only from hand-written code, so the page was empty for every deployment using the tracker as shipped.
- Site search is detected from the query string of the results page, so search counts, click-through and refinements appear without instrumentation. `analytics.trackSearch(query, resultCount)` covers applications that search without changing the URL, and `data-momento-search-results` lets a page publish how many results it rendered, which is what makes the zero-result rate trustworthy. `data-momento-search-position` records which result was opened.
- Search terms stay out of the payload unless the site asks for them with `data-collect-search-terms="true"`, matching how button text is treated. A collected term is normalised, truncated to 100 characters, and stripped of email addresses, phone numbers and resident registration numbers in the browser before the server's own PII policy sees it.
- The events the tracker emits are no longer treated as unregistered by a strict event contract. Turning on reject mode previously required transcribing every built-in event, and shipping a new automatic signal would have dropped whole batches for the sites that had. A site that does register one keeps its own schema and validation mode.
- The Frustration report explains each signal and what to check, and both it and Search Analytics now distinguish "nothing is wrong" from "nothing is measuring": an empty report says which setting or snippet version to look at, and a search table with no terms says the term collection is deliberately off.
- Per-page signal reporting is capped at twenty so a page stuck in a render loop cannot turn into thousands of events.
- `tracker.js` grew from 15.2KB to 23.0KB minified. The detection code ships whether or not the signals are enabled.

## v0.21.4

- Verified privacy deletion end to end against a real database. Deleting by SSO user removes every row across raw events, sessions, visitors, visitor sessions, identity links, identified users and both daily rollups, while another person's data on the same site is untouched. Visitor, period and property deletion keep what is outside their boundary, and property deletion strips the key rather than the event.
- Verified that an export request cannot be downloaded before it is approved, that retention honours the per-site policy in both directions, and that a full aggregate rebuild finishes with no failed job.
- Separated a malformed request body from an invalid value in the privacy decision endpoint, which previously answered "decision must be approve or reject" for a body that carried an extra field.
- Added `Worker.ApplyRetention` and `Maintenance.RunPending` so retention and the aggregate queue can be driven once, by a test or by an operator applying a policy change now.

## v0.21.3

- Fixed the scheduled report kinds `visitor_insight` and `anomaly`, which the API accepted and the database rejected. The check constraint had never learned the kinds added in v0.10 and v0.11, so neither delivery could be created at all: the anomaly alert introduced in v0.11 and the form built for it in v0.19 both targeted a value the database refused.
- Added a regression test that reads the live check constraints and fails when a value the service considers valid would be rejected, covering report kinds, channel types and delivery statuses.
- Added write-path integration coverage: anomaly alert state through new, unchanged, opted-in, recovered and reopened transitions; secret issue, reveal, rotate, reveal again and re-seal; and scheduled delivery producing success, skipped and failed outcomes with the sealed credential actually sent and never listed back.
- Verified that a behavioural segment compiles and evaluates against real data, matching nobody when nobody qualifies rather than silently matching everyone.

## v0.21.2

- Fixed the query cost policy screen, which answered 500 for a site with no stored policy while the query guard silently applied defaults for the same site. Both now read one definition of the defaults, and the response says whether the values are stored or default.
- Extended the integration suite to the two largest unverified surfaces: the collector and worker ingestion path, and every advertised MCP tool. The collector test asserts that a blocked property, a blocked user property and a URL query string never reach storage, and that a wrong tracking key is refused.
- Added coverage for the remaining reports and governance endpoints: path, catalog, lineage, query audit, aggregate jobs, annotations, environments, contracts, semantic metrics and their evaluation, goals, journeys and workspace journeys with analysis, adoption targets, flags, experiments, privacy requests, delivery channels and runs, retention, the tracking debugger, audit, settings, users, networks, encryption status, contract CI validation, and the CSV and NDJSON exports.

## v0.21.1

- Fixed anomaly detection, which had been failing since v0.11: the daily error series aliased a column as `day`, a keyword PostgreSQL rejects in that position, so the endpoint answered 500 and the `anomaly` scheduled report failed every run. The v0.14 rollup change avoided the same mistake for the other four metrics but still reached this query for errors.
- Added an integration suite that runs the analytical endpoints against a real PostgreSQL instance: visitor insights, anomalies, all six attribution models in both scopes, cohort and experience comparison, visitor trace and search, funnel comparison, diagnostics, goals and sixteen reports. It asserts the reports actually compute rather than only that the SQL parses.
- Added a PostgreSQL service to CI so hand-written SQL is executed on every push. The suite skips when `MOMENTO_TEST_POSTGRES_DSN` is unset, so local unit runs are unchanged.

## v0.21.0

- Replaced the delivery channel headers JSON field with name and value rows, finishing what the scheduled report form started: a channel usually needs one credential, and asking for a JSON document turned a two field task into a syntax exercise.
- Reported the input the collector would reject before the request is sent: a duplicated header name, a Host override, a line break, or a name with no value.
- Restructured chapter 3 of the user guide, which eight feature releases had left with a duplicated 2.4, sections nested four levels deep, and the three comparison features scattered across unrelated numbers. Sections now follow the order a reader needs and the document has a table of contents.
- Corrected the user guide version, which had been left at v0.8.0 while the rest of the documentation moved.

## v0.20.0

- Ran the eight independent reads behind the visitor insight report concurrently with a ceiling of four, so the page waits for the slowest few queries instead of the sum of all of them, while one request still cannot exhaust the twenty connection pool.
- Moved the derived arithmetic out of the queries: channel and device shares are computed once every read has returned, rather than being threaded through a query that needed the visitor total.
- Returned the first failure and cancelled the remaining reads, because a partial report presented as a complete one is worse than an error.
- Treated an already cancelled request as cancelled rather than as an empty successful report.

## v0.19.0

- Replaced the hand-written definition document in the scheduled report form with kind-aware inputs: choosing what to send now shows only the values that kind actually uses, and the definition is built from them.
- Gave the anomaly alert its own inputs, which are notification states and an always-send switch rather than an aggregation range, and left the range to the reports that measure a period.
- Added a one-line summary of what will be delivered and how often before the schedule is saved.
- Added deep links from the anomaly card and the visitor insight header into the schedule form with the kind preselected, so a finding turns into a recurring delivery without hunting for the right screen.
- Kept a raw JSON escape hatch for unusual definitions, and stopped writing keys a report kind ignores, which previously read as configuration that did something.

## v0.18.0

- Added cohort comparison to the experience report: Core Web Vitals p75 and error exposure per segment, because a site-wide p75 averages a fast desktop on the office network together with a phone over VPN and hides both.
- Separated "slower" from "no longer acceptable" by checking the published Core Web Vitals thresholds: a cohort that crosses the bar while the baseline stays inside it is reported as critical rather than as a warning.
- Reported only differences worth acting on: at least 30 percent slower, or at least five points more error exposure, and never from fewer than twenty measurements.
- Stated plainly when no cohort is materially worse, instead of leaving an empty panel.

## v0.17.0

- Added cross-service conversion credit: with the workspace scope, a visit on a sibling service in the same workspace can earn credit for a conversion on this one, which is how a notice on one internal system leads to a submission on another.
- Reported credit per originating service alongside the channel breakdown, marking the service where the conversion happened.
- Restricted cross-service credit to people the identity graph knows, because an anonymous visitor is deliberately site scoped and matching them across services would be a guess.
- Widened the scope only to services the reader can already open, using the same access rule as the site list.
- Replaced the attribution parameter list with a query struct so the scope, lookback, model and half life travel together.

## v0.16.0

- Added an attention band to the Overview landing screen that merges detected anomalies and metric goals forecast to miss into one severity-ranked list, each with its evidence, next action and a link to the detail screen.
- Ranked an anomaly above a goal at the same severity, because an anomaly is a change that just happened while a goal is a standing target.
- Left achieved, on-track and not-yet-judged goals out, along with normal and insufficient-history anomalies, so the list itself carries a signal; an empty list states plainly that nothing is wrong.
- Kept the landing screen fast by reading only the rollup-based anomaly report and the metric registry, never the heavy insight report.
- Surfaced the alert state on the landing screen, so a problem reads as newly detected or open for a number of days.

## v0.15.0

- Added segment comparison to retention: up to three segments produce size-weighted average retention curves beside the baseline, with the same cohort definition applied to both who enters a cohort and what counts as a return.
- Excluded cohorts that are not yet old enough to have reached a period from that period's denominator, so a cohort started last week no longer drags a week-four number toward zero.
- Weighted the pooled curve by cohort size rather than averaging rates, which stops a three person cohort from outvoting a thousand person one.
- Named the first-return gap and the period where a segment falls furthest behind, in day, week or month units to match the selected granularity.
- Withheld a verdict for cohorts under twenty people and labelled them as an insufficient sample.

## v0.14.0

- Bounded every interactive analytical read at 25 seconds and cancelled the running statement with it, so one very wide range can no longer hold a database connection until the browser gives up.
- Reported a timeout as a 504 with the reason and the alternatives (narrow the range, apply a segment, schedule the report) instead of an internal error, and separated a client disconnect and a server-side cancel from a genuine failure.
- Built the anomaly baseline from the daily rollups the worker already maintains, falling back to the event table only for a day that has not been aggregated yet; this removes an eight week event scan from every insights page load and makes the numbers match the Overview screen.
- Added the `sessions(site_id, environment, started_at)` index that attribution touch lookups and the landing page report depend on, and pg_trgm indexes for visitor search that degrade to a sequential scan when the extension cannot be created.
- Left the event table without a new index on purpose: a non-concurrent build there would block ingestion during the startup migration.

## v0.13.0

- Added segment comparison to the funnel: up to three segments run beside the baseline with identical steps, mode and conversion window, so a flat overall completion rate becomes a per-cohort comparison.
- Named the step where each cohort loses the most ground against the baseline, and left it empty rather than inventing one when a cohort never falls behind.
- Charted the comparison on completion rate instead of user counts, because putting a small department next to a large one hides the shape of the funnel.
- Withheld a verdict for cohorts with fewer than twenty entrants and labelled them as an insufficient sample instead of reporting noise as a finding.
- Preserved the single-cohort funnel response, so existing callers of `POST /api/v1/funnel` are unaffected; `series` and `comparison` appear only when `compare_segment_ids` is sent.

## v0.12.1

- Bumped the pinned Go toolchain and the builder image to 1.26.7, clearing six standard library advisories (net/http, encoding/xml, encoding/asn1, golang.org/x/net idna) that were fixed in 1.26.6.

## v0.12.0

- Added multi-touch attribution with linear, time-decay (configurable half life) and position-based 40/20/40 models, expressed as weights over one shared path numbering so single-touch and multi-touch models never diverge in definition.
- Made attribution credit fractional: a conversion reached through three visits now contributes a third to each channel instead of naming one winner, and every model's weights sum to exactly one per conversion.
- Added average path length, touched conversions and touch share so the difference between models is visible rather than implied.
- Added anomaly alert state: a detection is reported as new, ongoing for a stated number of days, or recovered, so an hourly schedule stops re-announcing the same drop and announces its recovery once.
- Restricted anomaly delivery to new and recovered transitions by default, with `notify_on` to opt into ongoing alerts and same-day duplicate suppression; reading the report never rewrites alert history because only the delivery path persists state.
- Preserved the v0.11.0 SDK, collector, tracking protocol and privacy contracts. Migration `012_anomaly_state.sql` only adds the alert state table.
- Changed `credited_conversions` and the attribution totals from integers to numbers so fractional credit is representable; single-touch models still return whole numbers.

## v0.11.0

- Rebuilt the visitor timeline as a person-level trace: every visitor ID the deterministic identity graph links to one SSO user is merged into a single chronology, grouped into sessions with entry and exit pages, channel, device, engagement and the gap between consecutive events.
- Added the moment an anonymous visit became a known person as an explicit marker, plus a per-device identity link list showing when each browser profile joined the person.
- Added visitor search by SSO user id, department, organization, visitor id fragment, page URL, event name or feature, with an activity summary per candidate and trace deep links from the session and visitor reports.
- Added cursor paging so a long history can be walked backwards instead of silently stopping at the newest events, cross-service activity for the same SSO user, Markdown export of the trace, and an audit record for every individual-level lookup.
- Added anomaly detection that compares the last complete day against the same weekday median of the previous eight weeks using a median absolute deviation, so weekday seasonality and one-off outages no longer produce false alarms; thin history is reported as unjudged rather than guessed.
- Added the `anomaly` scheduled report kind that delivers only when something is detected, with `skipped` recorded as a normal delivery outcome instead of a failure.
- Added behavioural segment fields (`entity.sessions`, `entity.events`, `entity.conversions`, `entity.days_since_last_seen`, `entity.days_since_first_seen`) and one-click segment creation from every actionable audience in Visitor Insights.
- Added conversion attribution over session-level touchpoints with first-touch, last-touch and last-non-direct models, assisted conversions, assist-only credit and explicit unattributed conversions.
- Added metric goal landing forecasts with elapsed period share, projected value, required daily pace and an on-track verdict; rate metrics are not extrapolated and forecasts are withheld below ten percent of the period.
- Added the `detect_anomalies` and `analyze_attribution` MCP tools, bringing the analytics MCP surface to 22 tools.
- Preserved the v0.10.0 SDK, collector, tracking protocol and privacy contracts. Migration `011_anomaly_alerting.sql` only widens the delivery outcome constraint.

## v0.10.0

- Added a Visitor Insights report that pairs every visitor metric with the previous equivalent period and states the conclusion first: ranked findings that each carry their evidence, a likely cause, and the next action.
- Added default channel grouping over source and medium, including the internal portal, notice and messenger channels an on-premise employee deployment needs, plus a distinct `Direct (사내망)` group for corporate-network visits without acquisition data.
- Added new-versus-returning lifecycle structure, visit frequency and recency distributions, landing page bounce and conversion analysis, and device conversion gap detection.
- Added actionable audiences with counts and recommended next steps: repeat visitors who never convert, first-time visitors who never return, users active only in the previous period, and users returning from dormancy.
- Added one-click takeaway of the whole report as Markdown through clipboard copy and file download, with per-table CSV export retained.
- Added the `visitor_insight` scheduled report kind so the same report is delivered to webhook, mail, Confluence, internal messaging and AI agent channels, and the `get_visitor_insights` MCP tool so an agent can pull it directly.
- Added a goal-aware comparison so metrics whose direction is ambiguous, such as the share of first-time visitors, are no longer coloured as progress or regression.
- Extracted the report into `internal/insight` so the console, MCP surface and scheduled delivery share one narrative, and covered the classification, thresholds and digest rendering with unit tests.
- Preserved the v0.9.0 database, SDK, collector, tracking protocol, REST/OpenAPI and privacy contracts; no migration and no new environment variable.

## v0.9.0

- Added `MOMENTO_ENCRYPTION_KEY` (with the shared `ENCRYPTION_KEY` alias) so personal API keys, site tracking keys, server API keys, OIDC client secrets, and delivery channel headers are stored with AES-256-GCM and survive a restart instead of being lost or re-entered.
- Added key re-display for sites and personal API keys with audit logging, replacing rotation as the only way to recover a lost key.
- Added `MOMENTO_ENCRYPTION_KEY_PREVIOUS` rotation support, an encryption status endpoint, and an administrator re-seal action that finishes a key rotation without a redeploy.
- Fixed collector requests being blocked by the measured application's Content-Security-Policy by shipping the exact `script-src`/`connect-src` policy, a meta tag, and a reverse proxy snippet in the console, the tracking-code API, and the documentation.
- Added SDK `data-endpoint` support for a first-party collector proxy and a CSP violation listener that names the required policy in the browser console.
- Made the console Content-Security-Policy configurable through the public URL origin and a new `additional_connect_origins` security setting, and stopped sending a document policy on collector responses.
- Added a server-side install diagnostics report and console tab covering site state, ingestion volume, CSP guidance, allowed domains, environment match, pipeline backlog, and key recoverability.
- Added console access to previously server-only capabilities: session report, raw event export, delivery run history, delivery channel and schedule deletion, event contract activation and CI validation, semantic metric evaluation, and workspace business journeys.
- Added regression tests for the encryption keyring, environment configuration, CSP construction and guidance, origin allowlist matching, and SDK endpoint resolution.
- Preserved the v0.8.0 database, SDK, collector, tracking protocol, REST/OpenAPI, and privacy contracts; the three required environment variables are unchanged and encryption stays optional.

## v0.8.0

- Fixed Path Analysis rendering failures when real journeys contained bidirectional or cyclic transitions by projecting origins and destinations into separate acyclic graph layers.
- Kept Sankey nodes and links under the same top-transition limit, preventing links from referencing omitted nodes, and added a contextual empty state plus movement summaries.
- Added an operational briefing to Administration with a readiness score, seven-day collection and quality metrics, pending workflow counts, and manual refresh.
- Added a severity-ordered action queue for collector failures, dead letters, failed aggregate jobs, pending privacy requests, data quality degradation, unrestricted origins, administrator redundancy, SSO, and inactive SDK collection.
- Added readiness checks for collection boundaries, URL privacy, value-based PII policy, administrator redundancy, and Enterprise SSO with direct remediation links.
- Added recent administrator activity to the control plane and shareable deep links for Analytics Engineering and Product Lab panels.
- Added a first-class PII value-detection policy editor with server-side validation for `detect`, `warn`, `mask`, and `reject`.
- Added browser-console regression tests for cyclic Path data and graph node/link consistency, and included them in local and CI verification.
- Preserved the v0.7.0 database, SDK, collector, tracking protocol, REST/OpenAPI, privacy, and three-environment-variable runtime contracts.

## v0.7.0

- Reorganized the console into role-aware, collapsible navigation groups for monitoring, web, product, exploration, experience, and AI analytics.
- Added a global `Ctrl/Cmd+K` command palette for pages, analytics functions, and permission-aware administration shortcuts.
- Added persistent breadcrumbs, site/environment context, responsive mobile navigation, and clearer active-location cues.
- Rebuilt Administration as a task-oriented control center with a summary home, grouped sticky navigation, mobile selector, and shareable `?section=` deep links.
- Split Analytics Engineering into Metric/Goal, Query Cost, Aggregate, Change Calendar, and Catalog/Lineage workspaces; split Product Lab into Feature Flag and Experiment workspaces.
- Upgraded shared data tables with search, pagination, result counts, responsive overflow, and UTF-8 CSV export.
- Replaced generic loading and empty states with contextual skeletons, retry guidance, and setup actions.
- Added explicit confirmation UX for full aggregate rebuilds and privacy request decisions, plus clearer required-field and mutation feedback.
- Refined the MUI theme, focus visibility, cards, dialogs, tooltips, reduced-motion behavior, and responsive spacing for an accessible enterprise console.
- Preserved all v0.6.0 API, database, tracking protocol, SDK, privacy, and three-environment-variable runtime contracts.

## v0.6.0

- Added Formula-capable Semantic Metrics with metric references, user/session/event property filters, minimum occurrence rules, owners, scopes, tags, and shared evaluation across REST, Explorer, Goals, and MCP.
- Added occurrence-time Session Property snapshots across SDK, Collector, Raw Events, materialized Sessions, PII filtering, Semantic Metric session scope, and deterministic Raw Event rebuilds.
- Added Metric Goals with target/comparator/period/environment/organization/department ownership and live achievement evaluation.
- Added deterministic Exact/Fast/Preview query modes, complexity scoring, sampling policy, cost rejection, execution metadata, and Query Audit history.
- Added Event Contract CI validation, Event Catalog usage health, Data Lineage from Event to Metric to Goal, and explicit data ownership metadata.
- Added value-based PII detection before the durable inbox with `detect`, `warn`, `mask`, and `reject` policies. Detector samples never retain matching secrets.
- Added Late Event detection and deduplicated automatic date-range aggregate rebuild jobs, plus administrator-requested date-range and full rebuilds.
- Added Cardinality health levels (`low`, `medium`, `high`, `extreme`) and Query Builder eligibility guidance.
- Added Workspace Roll-Up and cross-site Business Journeys using deterministic SSO identity while keeping anonymous Visitors site-scoped.
- Added Service Score, Feature Score, adoption/repeat/conversion/error signals, trend comparison, and Dead Feature candidates.
- Added first-class Search Analytics for Zero Result, CTR, refinement, exit and success; and privacy-preserving Frustration Analytics for rage/dead clicks, retries, errors, and slow interactions.
- Added Feature Flag and Experiment registries with Variant population, Semantic primary metrics, Lift, and two-proportion confidence estimates.
- Added Change Calendar annotations for deployment, release, incident, campaign, training, feature flag and organization changes.
- Added audited Privacy Request workflow for delete/export authorization with separate request and approval steps and complete NDJSON downloads.
- Expanded Analytics MCP from 13 to 19 tools with Workspace Roll-Up, Feature Score, Search, Frustration, Metric Goals, and Event Catalog access.
- Added dedicated React workspaces for Enterprise Analytics, Analytics Engineering, Product Lab, and Privacy Requests.
- Verified both clean PostgreSQL 17 installation and in-place v0.5.0 to v0.6.0 migration while retaining exactly three required runtime environment variables.

## v0.5.0

- Added first-class DEV/STG/PRD and custom environment isolation across the SDK, Collector, Raw Events, daily aggregates, core reports, Funnel, Path, Export, Query API and new analytics workspaces.
- Added immutable Event Contract versions with draft/active/deprecated lifecycle and environment-specific `allow`, `warn`, or `reject` enforcement.
- Added a safe AST-based Semantic Metric Registry with definition versioning, built-in metrics, REST evaluation, Query API support and MCP access.
- Added the Data Quality Center with Tracking Health Score, inbox lag, duplicate/late/rejected events, contract warnings, PII-block counts, missing dimensions, dead letters and daily cardinality guards.
- Added weekly/daily/monthly Cohort and Retention analysis with configurable cohort and return events.
- Added reusable 2-12 step Business Journeys with sequential matching, conversion windows, overall conversion and average elapsed time.
- Added Organization/Department Feature Adoption with eligible-user targets, repeat usage, active and dormant users.
- Added automatic SDK RUM for LCP, INP, CLS, FCP, TTFB, page load and resource errors plus Error Conversion Impact and Release Impact reports.
- Added offline rule-based Insight/Root Cause detection and an offline Korean/English natural-language analytics parser with no external data transfer.
- Added standardized AI/Model/Agent/MCP/Tool analytics for calls, users, success rate, latency, tokens, cost and fallback behavior.
- Added allowlisted Scheduled Reports and Segment actions for Webhook, Confluence, Mail gateway, internal messaging and AI Agent endpoints, with write-only header values and delivery audit history.
- Expanded Analytics MCP from 5 to 13 tools for Semantic Metrics, Retention, Adoption, Experience, AI operations, Data Quality and offline questions.
- Added SDK environment-scoped Visitor/Session/Offline storage and release context fields (`app_version`, `release_version`, `git_sha`, `deployment_id`).
- Preserved v0.4 browser identity continuity by migrating legacy production Visitor, Session, Consent and Offline Queue storage into site-scoped keys.
- Kept the runtime contract at exactly three required environment variables and retained PostgreSQL Raw Events as the immutable source of truth.

## v0.4.0

- Added a deterministic Visitor Identity Graph that links anonymous and authenticated Visitor IDs through pseudonymous `user_id` values without fingerprinting.
- Added canonical User profiles so historical anonymous events inherit the identified user's latest User-scope department, organization, and custom dimensions while Raw Events remain immutable.
- Applied canonical identity to Overview, Realtime, Events, Pages, internal usage, Query Builder, Segment event-existence rules, Funnel, Ecommerce, Session reports, and Analytics MCP.
- Added `visitors`, `identified_users`, `visitor_identities`, `visitor_sessions`, `daily_site_metrics`, `daily_site_visitors`, and `daily_site_sessions` PostgreSQL summaries with automatic v0.3 Raw Event backfill.
- Added an `analytics_events` read model with collision-safe `u:`/`v:` entity identifiers and canonical user properties.
- Added the privacy-controlled Identity Graph REST report, User Explorer graph UI, linked-Visitor navigation, and `query_identity_graph` MCP tool.
- Accelerated Site-local Overview trends with daily aggregates while retaining exact Raw Event fallback for partial-day ranges.
- Rebuilt daily aggregates atomically when a Site timezone changes.
- Expanded User ID privacy deletion to every linked anonymous/device Visitor and atomically rebuilt all affected derived data.

## v0.3.0

- Captured page, device, and first-touch acquisition context at event occurrence time so SPA route changes cannot rewrite queued event context.
- Made `consent-required` fail closed even when browser storage is unavailable, while preserving an in-memory consent grant and the original acquisition context.
- Changed automatic DOM text collection to opt-in, sanitized common PII patterns in browser error messages, and removed query strings and fragments from SDK URLs by default.
- Changed the server privacy baseline to strip URL query strings before the durable inbox write.
- Added user and session conversion counts/rates; retained `conversion_rate` as a compatibility alias for user conversion rate.
- Defined engaged sessions as threshold duration, a conversion, two page views, or sufficient active engagement, and materialized active milliseconds, heartbeat count, and interaction count.
- Added per-site IANA timezone and engagement-threshold settings with an administrator editor and immediate Session summary reconciliation.
- Applied site-local calendar boundaries to dashboard, reports, Query, Funnel, exports, privacy deletion, and MCP date ranges.
- Isolated Worker inbox jobs with PostgreSQL savepoints so a failed event cannot abort retry/dead-letter bookkeeping or block valid jobs in the same batch.
- Made privacy deletion atomically scrub Inbox/Dead Letter payloads, update Raw Events, and rebuild Session summaries.

## v0.2.0

- Added nested AND/OR Segment Registry with personal and shared ownership.
- Applied saved or inline segments to Query Builder and Funnel analysis.
- Added open/closed Funnel modes, per-step property conditions, and completion windows.
- Added saved Exploration definitions and Custom Dimension Registry.
- Added Ecommerce summary, product performance, and commerce funnel reports.
- Added privacy-controlled Visitor Timeline and materialized Session reports.
- Added per-site retention policies and migration-time Session backfill.
- Extended Analytics MCP with Ecommerce and Segment tools.

## v0.1.0

- Initial on-premise event analytics MVP.
- PostgreSQL durable inbox and Raw Event storage, JavaScript SDK, React console, Keycloak OIDC, RBAC, privacy, REST API, and MCP.
- Offline Docker image release workflow.
