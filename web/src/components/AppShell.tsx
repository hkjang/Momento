import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import {
  Alert,
  AppBar,
  Avatar,
  Box,
  Breadcrumbs,
  Chip,
  Collapse,
  Dialog,
  DialogContent,
  DialogTitle,
  Divider,
  Drawer,
  FormControl,
  IconButton,
  List,
  ListItemButton,
  ListItemIcon,
  LinearProgress,
  ListItemText,
  Menu,
  MenuItem,
  Select,
  Stack,
  Toolbar,
  Tooltip,
  Typography,
  useMediaQuery,
  useTheme,
} from "@mui/material";
import AccountTreeOutlined from "@mui/icons-material/AccountTreeOutlined";
import AdsClickOutlined from "@mui/icons-material/AdsClickOutlined";
import ArticleOutlined from "@mui/icons-material/ArticleOutlined";
import BoltRounded from "@mui/icons-material/BoltRounded";
import BusinessRounded from "@mui/icons-material/BusinessRounded";
import CalendarMonthRounded from "@mui/icons-material/CalendarMonthRounded";
import ChevronRightRounded from "@mui/icons-material/ChevronRightRounded";
import DashboardRounded from "@mui/icons-material/DashboardRounded";
import ExpandMoreRounded from "@mui/icons-material/ExpandMoreRounded";
import ExploreRounded from "@mui/icons-material/ExploreRounded";
import FilterAltOutlined from "@mui/icons-material/FilterAltOutlined";
import HealthAndSafetyRounded from "@mui/icons-material/HealthAndSafetyRounded";
import InsightsRounded from "@mui/icons-material/InsightsRounded";
import KeyRounded from "@mui/icons-material/KeyRounded";
import LogoutRounded from "@mui/icons-material/LogoutRounded";
import ManageAccountsRounded from "@mui/icons-material/ManageAccountsRounded";
import MenuRounded from "@mui/icons-material/MenuRounded";
import MouseOutlined from "@mui/icons-material/MouseOutlined";
import InsightsOutlined from "@mui/icons-material/InsightsOutlined";
import PeopleAltOutlined from "@mui/icons-material/PeopleAltOutlined";
import ScheduleOutlined from "@mui/icons-material/ScheduleOutlined";
import PersonOutlineRounded from "@mui/icons-material/PersonOutlineRounded";
import PsychologyRounded from "@mui/icons-material/PsychologyRounded";
import SearchRounded from "@mui/icons-material/SearchRounded";
import StarBorderRounded from "@mui/icons-material/StarBorderRounded";
import StarRounded from "@mui/icons-material/StarRounded";
import MenuOpenRounded from "@mui/icons-material/MenuOpenRounded";
import KeyboardRounded from "@mui/icons-material/KeyboardRounded";
import CloudOffRounded from "@mui/icons-material/CloudOffRounded";
import SettingsOutlined from "@mui/icons-material/SettingsOutlined";
import TuneRounded from "@mui/icons-material/TuneRounded";
import VisibilityOutlined from "@mui/icons-material/VisibilityOutlined";
import { NavLink, useLocation, useNavigate } from "react-router-dom";
import { Logo } from "./Logo";
import { useAuth } from "../contexts/AuthContext";
import { collectionNotice } from "../pages/collectionControl";
import { useSite } from "../contexts/SiteContext";
import { useIsFetching } from "@tanstack/react-query";
import {
  buildStamp,
  consoleVersion,
  shortCommit,
  useRuntimeVersion,
} from "../version";
import { useDelayedBusy } from "./useDelayedBusy";
import {
  RECENT_STORAGE_KEY,
  moveActive,
  orderWithRecent,
  parseRecent,
  rememberRoute,
  routeFor,
} from "./commandPalette";
import { readPreference, usePreference, writePreference } from "./preference";
import {
  NAV_COLLAPSED_KEY,
  NAV_EXPANDED_KEY,
  NAV_FAVORITES_KEY,
  parseExpanded,
  parseFavorites,
  toggleFavorite,
} from "./navPrefs";
import {
  GO_TARGETS,
  isTypingTarget,
  readShortcut,
  type ShortcutState,
} from "./shortcuts";
import { useOnline } from "./useOnline";

const drawerWidth = 272;

type NavItem = {
  to: string;
  label: string;
  description: string;
  icon: ReactNode;
  keywords?: string;
  adminOnly?: boolean;
};

type NavGroup = {
  label: string;
  icon: ReactNode;
  items: NavItem[];
};

const navGroups: NavGroup[] = [
  {
    label: "모니터링",
    icon: <DashboardRounded />,
    items: [
      {
        to: "/",
        label: "개요",
        description: "핵심 KPI와 변화 추이",
        icon: <DashboardRounded />,
        keywords: "overview dashboard kpi",
      },
      {
        to: "/realtime",
        label: "실시간",
        description: "최근 30분 활성 사용자",
        icon: <BoltRounded />,
        keywords: "realtime active",
      },
      {
        to: "/visitor-insights",
        label: "방문자 인사이트",
        description: "전기간 대비 요약과 다음 행동",
        icon: <InsightsOutlined />,
        keywords:
          "visitor insight audience channel landing bounce 방문자 인사이트 채널 이탈",
      },
      {
        to: "/workspace",
        label: "전사 Roll-Up",
        description: "서비스별 Score와 전사 사용자",
        icon: <BusinessRounded />,
        keywords: "workspace service score",
      },
      {
        to: "/change-calendar",
        label: "변경 캘린더",
        description: "배포·장애·교육 Annotation",
        icon: <CalendarMonthRounded />,
        keywords: "release deployment incident",
      },
      {
        to: "/data-quality",
        label: "데이터 품질",
        description: "수집 계약·PII·Cardinality 상태",
        icon: <HealthAndSafetyRounded />,
        keywords: "quality schema pii",
      },
    ],
  },
  {
    label: "웹 분석",
    icon: <VisibilityOutlined />,
    items: [
      {
        to: "/acquisition",
        label: "유입",
        description: "소스·캠페인·Referrer",
        icon: <ExploreRounded />,
      },
      {
        to: "/pages",
        label: "페이지",
        description: "콘텐츠 조회와 전환",
        icon: <ArticleOutlined />,
      },
      {
        to: "/events",
        label: "이벤트",
        description: "행동 이벤트와 Parameter",
        icon: <MouseOutlined />,
      },
      {
        to: "/visitors",
        label: "사용자",
        description: "방문자와 식별 사용자",
        icon: <PeopleAltOutlined />,
      },
      {
        to: "/sessions",
        label: "세션",
        description: "세션별 참여·전환과 유입",
        icon: <ScheduleOutlined />,
      },
      {
        to: "/user-explorer",
        label: "User Explorer",
        description: "사용자별 Event Timeline",
        icon: <PersonOutlineRounded />,
      },
      {
        to: "/ecommerce",
        label: "Ecommerce",
        description: "매출·상품·구매 전환",
        icon: <AdsClickOutlined />,
      },
    ],
  },
  {
    label: "제품 분석",
    icon: <InsightsRounded />,
    items: [
      {
        to: "/usage",
        label: "사내 사용 현황",
        description: "조직·부서·망별 사용량",
        icon: <BusinessRounded />,
      },
      {
        to: "/adoption",
        label: "Feature Adoption",
        description: "조직별 기능 도입과 재사용",
        icon: <InsightsRounded />,
      },
      {
        to: "/features",
        label: "Feature Intelligence",
        description: "Feature Score와 Dead Feature",
        icon: <TuneRounded />,
      },
      {
        to: "/cohort",
        label: "Cohort · Retention",
        description: "최초 행동 이후 재방문",
        icon: <CalendarMonthRounded />,
      },
      {
        to: "/journey",
        label: "Business Journey",
        description: "업무 결과까지 이어지는 흐름",
        icon: <AccountTreeOutlined />,
      },
      {
        to: "/goals",
        label: "Metric Goals",
        description: "KPI 목표와 달성 상태",
        icon: <AdsClickOutlined />,
      },
    ],
  },
  {
    label: "탐색 · 실험",
    icon: <ExploreRounded />,
    items: [
      {
        to: "/explorer",
        label: "자유 분석",
        description: "Dimension과 Metric 조합",
        icon: <TuneRounded />,
      },
      {
        to: "/segments",
        label: "Segment",
        description: "중첩 조건 대상 정의",
        icon: <FilterAltOutlined />,
      },
      {
        to: "/funnel",
        label: "퍼널",
        description: "단계별 전환과 이탈",
        icon: <FilterAltOutlined />,
      },
      {
        to: "/path",
        label: "경로",
        description: "사용자의 주요 이동 흐름",
        icon: <AccountTreeOutlined />,
      },
      {
        to: "/experiments",
        label: "Experiment",
        description: "Variant Lift와 Confidence",
        icon: <AdsClickOutlined />,
      },
    ],
  },
  {
    label: "경험 · AI",
    icon: <PsychologyRounded />,
    items: [
      {
        to: "/experience",
        label: "Web Vitals · 오류",
        description: "성능과 오류의 전환 영향",
        icon: <HealthAndSafetyRounded />,
      },
      {
        to: "/search-analytics",
        label: "Search Analytics",
        description: "검색 성공과 Zero Result",
        icon: <SearchRounded />,
      },
      {
        to: "/frustration",
        label: "Frustration",
        description: "막힘·재시도·Rage Click",
        icon: <BoltRounded />,
      },
      {
        to: "/insights",
        label: "Insight · 자연어",
        description: "변화 탐지와 Root Cause",
        icon: <InsightsRounded />,
      },
      {
        to: "/ai-analytics",
        label: "AI · Agent · MCP",
        description: "모델·도구의 효과와 비용",
        icon: <PsychologyRounded />,
      },
    ],
  },
];

const adminCommands: NavItem[] = [
  {
    to: "/admin",
    label: "관리 센터",
    description: "운영 설정과 관리 작업의 시작점",
    icon: <SettingsOutlined />,
    adminOnly: true,
    keywords: "admin settings",
  },
  {
    to: "/admin?section=sites",
    label: "사이트 관리",
    description: "사이트·도메인·Tracking Key",
    icon: <BusinessRounded />,
    adminOnly: true,
  },
  {
    to: "/admin?section=settings",
    label: "SSO · 일반 설정",
    description: "Keycloak OIDC와 공통 설정",
    icon: <ManageAccountsRounded />,
    adminOnly: true,
  },
  {
    to: "/admin?section=privacy",
    label: "개인정보 정책",
    description: "PII·Consent·수집 정책",
    icon: <HealthAndSafetyRounded />,
    adminOnly: true,
  },
  {
    to: "/admin?section=networks",
    label: "네트워크 망",
    description: "CIDR별 사내망 이름",
    icon: <AccountTreeOutlined />,
    adminOnly: true,
  },
  {
    to: "/admin?section=users",
    label: "사용자 · 권한",
    description: "RBAC와 Workspace 권한",
    icon: <PeopleAltOutlined />,
    adminOnly: true,
  },
  {
    to: "/admin/governance",
    label: "Analytics Governance",
    description: "환경·Contract·Semantic Metric",
    icon: <TuneRounded />,
    adminOnly: true,
  },
  {
    to: "/admin/analytics-engineering",
    label: "Analytics Engineering",
    description: "Goal·Query Cost·Aggregate·Lineage",
    icon: <AccountTreeOutlined />,
    adminOnly: true,
  },
  {
    to: "/admin/product-lab",
    label: "Feature Flag · Lab",
    description: "Feature Flag와 Experiment 계약",
    icon: <AdsClickOutlined />,
    adminOnly: true,
  },
  {
    to: "/admin/privacy-requests",
    label: "Privacy Requests",
    description: "삭제·Export 승인 Workflow",
    icon: <HealthAndSafetyRounded />,
    adminOnly: true,
  },
  {
    to: "/admin/automation",
    label: "Report · Action",
    description: "Scheduled Report와 Webhook",
    icon: <BoltRounded />,
    adminOnly: true,
  },
];

const titles: Record<string, [string, string]> = {
  "/": ["개요", "서비스 사용 흐름을 한눈에 확인합니다."],
  "/realtime": ["실시간", "최근 30분의 활성 사용자와 이벤트입니다."],
  "/usage": ["사내 사용 현황", "조직·부서·서비스·기능·버튼·망별 사용량입니다."],
  "/acquisition": ["유입 분석", "소스와 캠페인이 만든 방문을 확인합니다."],
  "/pages": ["페이지", "콘텐츠별 조회와 전환 성과입니다."],
  "/events": ["이벤트", "수집된 행동과 주요 이벤트를 탐색합니다."],
  "/visitors": ["사용자", "익명 방문자와 식별 사용자의 활동입니다."],
  "/user-explorer": [
    "User Explorer",
    "Visitor 단위 Event Timeline을 확인합니다.",
  ],
  "/ecommerce": ["Ecommerce", "매출·거래·상품과 구매 전환을 분석합니다."],
  "/explorer": ["자유 분석", "Dimension과 Metric을 조합해 분석합니다."],
  "/segments": ["Segment", "중첩 AND/OR 조건으로 분석 대상을 정의합니다."],
  "/funnel": ["퍼널", "단계별 전환과 이탈을 분석합니다."],
  "/path": ["경로", "사용자가 이동한 주요 흐름입니다."],
  "/adoption": [
    "Feature Adoption",
    "조직·부서별 기능 도입률과 재사용을 분석합니다.",
  ],
  "/cohort": [
    "Cohort · Retention",
    "최초 행동 이후 사용자가 다시 돌아오는 비율입니다.",
  ],
  "/journey": [
    "Business Journey",
    "기능을 넘어 실제 업무 결과까지 이어지는 흐름입니다.",
  ],
  "/experience": [
    "Experience",
    "Web Vitals와 오류가 사용자 전환에 미친 영향입니다.",
  ],
  "/insights": [
    "Insight · Root Cause",
    "변화를 자동 감지하고 오프라인 자연어로 분석합니다.",
  ],
  "/ai-analytics": [
    "AI · Agent · MCP",
    "모델, Agent, MCP Tool의 효과·지연·비용을 분석합니다.",
  ],
  "/data-quality": [
    "Data Quality",
    "수집 계약, 지연, 중복, PII와 Cardinality 상태입니다.",
  ],
  "/workspace": [
    "Workspace Roll-Up",
    "전사 서비스의 실제 사용자와 Service Score를 비교합니다.",
  ],
  "/features": [
    "Feature Intelligence",
    "기능 도입·재사용·점수와 Dead Feature 후보를 분석합니다.",
  ],
  "/search-analytics": [
    "Search Analytics",
    "검색 성공, Zero Result, CTR과 재검색을 분석합니다.",
  ],
  "/frustration": [
    "Frustration Analytics",
    "Replay 없이 막힘과 오류 행동 신호를 분석합니다.",
  ],
  "/experiments": [
    "Experiment Analytics",
    "Variant별 Semantic Metric, Lift와 Confidence를 분석합니다.",
  ],
  "/goals": ["Metric Goals", "Semantic KPI의 목표와 달성 상태를 추적합니다."],
  "/change-calendar": [
    "Change Calendar",
    "배포·장애·교육·캠페인을 분석 시계열과 연결합니다.",
  ],
  "/admin/governance": [
    "Analytics Governance",
    "환경, 이벤트 계약, Semantic Metric과 Adoption 분모를 관리합니다.",
  ],
  "/admin/automation": [
    "Report · Action",
    "분석 결과를 사내 시스템과 Confluence로 전달합니다.",
  ],
  "/admin/analytics-engineering": [
    "Analytics Engineering",
    "Metric, Goal, Query Cost, 재집계, Catalog와 Lineage를 관리합니다.",
  ],
  "/admin/product-lab": [
    "Feature Flag · Experiment",
    "기능 Flag와 실험 계약을 관리합니다.",
  ],
  "/admin/privacy-requests": [
    "Privacy Requests",
    "개인정보 삭제·Export 요청의 승인 Workflow를 관리합니다.",
  ],
  "/admin": [
    "관리 센터",
    "Momento 운영과 데이터 거버넌스를 한곳에서 관리합니다.",
  ],
  "/profile": ["내 프로필", "개인 정보와 API 키를 관리합니다."],
};

function matchesPath(pathname: string, to: string) {
  const path = to.split("?")[0];
  return path === "/" ? pathname === "/" : pathname === path;
}

function NavItemLink({
  item,
  close,
  favorite,
  toggle,
}: {
  item: NavItem;
  close(): void;
  favorite: boolean;
  toggle(): void;
}) {
  return (
    <Box
      sx={{
        position: "relative",
        "&:hover .nav-star, & .nav-star:focus-visible": { opacity: 1 },
      }}
    >
      <ListItemButton
        component={NavLink}
        to={item.to}
        onClick={close}
        end={item.to === "/"}
        sx={{
          minHeight: 38,
          borderRadius: 1.8,
          mb: 0.2,
          pr: 4.5,
          color: "#929DB1",
          "&.active": {
            color: "#FFFFFF",
            bgcolor: "rgba(109,111,241,.22)",
            boxShadow: "inset 3px 0 #9294FF",
          },
          "&:hover": {
            bgcolor: "rgba(255,255,255,.06)",
            color: "white",
          },
        }}
      >
        <ListItemText
          primary={item.label}
          primaryTypographyProps={{
            fontSize: 13.5,
            fontWeight: 580,
            noWrap: true,
          }}
        />
      </ListItemButton>
      <IconButton
        className="nav-star"
        size="small"
        aria-label={favorite ? `${item.label} 즐겨찾기 해제` : `${item.label} 즐겨찾기`}
        aria-pressed={favorite}
        onClick={toggle}
        sx={{
          position: "absolute",
          right: 4,
          top: "50%",
          transform: "translateY(-50%)",
          color: favorite ? "#FFC857" : "#6F7B90",
          opacity: favorite ? 1 : 0,
          transition: "opacity .15s",
          "&:hover": { color: "#FFC857" },
        }}
      >
        {favorite ? (
          <StarRounded sx={{ fontSize: 17 }} />
        ) : (
          <StarBorderRounded sx={{ fontSize: 17 }} />
        )}
      </IconButton>
    </Box>
  );
}

function Navigation({ close }: { close(): void }) {
  const location = useLocation();
  // 펼쳐 둔 그룹은 기억한다(navPrefs.ts). 처음이면 첫 그룹과 지금 화면의 그룹만 펼친다.
  const [expanded, setExpanded] = useState<Record<string, boolean>>(() => ({
    ...Object.fromEntries(
      navGroups.map((group, index) => [
        group.label,
        index === 0 ||
          group.items.some((item) => matchesPath(location.pathname, item.to)),
      ]),
    ),
    ...parseExpanded(readPreference(NAV_EXPANDED_KEY)),
  }));
  const setGroup = (label: string, open: boolean) =>
    setExpanded((current) => {
      const next = { ...current, [label]: open };
      writePreference(NAV_EXPANDED_KEY, JSON.stringify(next));
      return next;
    });
  useEffect(() => {
    const active = navGroups.find((group) =>
      group.items.some((item) => matchesPath(location.pathname, item.to)),
    );
    if (active)
      setExpanded((current) => ({ ...current, [active.label]: true }));
  }, [location.pathname]);
  const allItems = navGroups.flatMap((group) => group.items);
  const [favoritesRaw, setFavoritesRaw] = usePreference(NAV_FAVORITES_KEY);
  const favorites = parseFavorites(
    favoritesRaw,
    allItems.map((item) => item.to),
  );
  const toggle = (to: string) =>
    setFavoritesRaw(JSON.stringify(toggleFavorite(favorites, to)));

  return (
    <Box sx={{ px: 1.25, mt: 0.5, flex: 1, overflowY: "auto" }}>
      {favorites.length > 0 && (
        <Box sx={{ mb: 1 }}>
          <Typography
            variant="caption"
            sx={{ px: 1.5, color: "#6F7B90", fontWeight: 700 }}
          >
            즐겨찾기
          </Typography>
          <List dense disablePadding sx={{ mt: 0.25 }}>
            {favorites.map((to) => {
              const item = allItems.find((candidate) => candidate.to === to)!;
              return (
                <NavItemLink
                  key={`favorite-${to}`}
                  item={item}
                  close={close}
                  favorite
                  toggle={() => toggle(to)}
                />
              );
            })}
          </List>
        </Box>
      )}
      {navGroups.map((group) => {
        const active = group.items.some((item) =>
          matchesPath(location.pathname, item.to),
        );
        const open = expanded[group.label];
        return (
          <Box key={group.label} sx={{ mb: 0.5 }}>
            <ListItemButton
              onClick={() => setGroup(group.label, !open)}
              aria-expanded={open}
              sx={{
                minHeight: 42,
                borderRadius: 2,
                color: active ? "#FFFFFF" : "#9CA7BB",
                bgcolor: active ? "rgba(255,255,255,.055)" : "transparent",
                "&:hover": {
                  bgcolor: "rgba(255,255,255,.065)",
                  color: "#FFFFFF",
                },
              }}
            >
              <ListItemIcon
                sx={{
                  color: "inherit",
                  minWidth: 36,
                  "& svg": { fontSize: 19 },
                }}
              >
                {group.icon}
              </ListItemIcon>
              <ListItemText
                primary={group.label}
                primaryTypographyProps={{ fontSize: 13.5, fontWeight: 700 }}
              />
              {open ? (
                <ExpandMoreRounded fontSize="small" />
              ) : (
                <ChevronRightRounded fontSize="small" />
              )}
            </ListItemButton>
            <Collapse in={open} timeout="auto" unmountOnExit>
              <List
                dense
                disablePadding
                sx={{
                  mt: 0.25,
                  ml: 1.15,
                  pl: 1.3,
                  borderLeft: "1px solid rgba(255,255,255,.08)",
                }}
              >
                {group.items.map((item) => (
                  <NavItemLink
                    key={item.to}
                    item={item}
                    close={close}
                    favorite={favorites.includes(item.to)}
                    toggle={() => toggle(item.to)}
                  />
                ))}
              </List>
            </Collapse>
          </Box>
        );
      })}
    </Box>
  );
}

function paletteRoutes(isAdmin: boolean) {
  return [
    ...navGroups.flatMap((group) =>
      group.items.map((item) => ({ ...item, group: group.label })),
    ),
    ...adminCommands
      .filter(() => isAdmin)
      .map((item) => ({ ...item, group: "관리" })),
  ];
}

function loadRecent(): string[] {
  try {
    return parseRecent(localStorage.getItem(RECENT_STORAGE_KEY));
  } catch {
    return [];
  }
}

function CommandPalette({
  open,
  close,
  isAdmin,
  recent,
}: {
  open: boolean;
  close(): void;
  isAdmin: boolean;
  recent: string[];
}) {
  const navigate = useNavigate();
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const listRef = useRef<HTMLDivElement>(null);
  const routes = useMemo(() => paletteRoutes(isAdmin), [isAdmin]);
  const filtered = useMemo(() => {
    const needle = query.trim().toLocaleLowerCase("ko-KR");
    if (!needle) return orderWithRecent(routes, recent, 10);
    return routes
      .filter((item) =>
        `${item.label} ${item.description} ${item.keywords || ""} ${item.group}`
          .toLocaleLowerCase("ko-KR")
          .includes(needle),
      )
      .slice(0, 12)
      .map((item) => ({ ...item, recent: false }));
  }, [query, recent, routes]);
  useEffect(() => {
    if (!open) setQuery("");
  }, [open]);
  // 검색어가 바뀌면 결과가 바뀌므로 선택은 첫 줄로 돌아간다.
  useEffect(() => setActive(0), [query, open]);
  const activeIndex = Math.min(active, Math.max(filtered.length - 1, 0));
  useEffect(() => {
    listRef.current
      ?.querySelector(`[data-index="${activeIndex}"]`)
      ?.scrollIntoView({ block: "nearest" });
  }, [activeIndex]);
  const select = (to: string) => {
    navigate(to);
    close();
  };
  return (
    <Dialog
      open={open}
      onClose={close}
      fullWidth
      maxWidth="sm"
      PaperProps={{
        sx: { position: "fixed", top: 72, m: 0, overflow: "hidden" },
      }}
    >
      <Box
        sx={{
          px: 2,
          py: 1.4,
          borderBottom: "1px solid",
          borderColor: "divider",
        }}
      >
        <FormControl fullWidth>
          <Box
            component="input"
            autoFocus
            value={query}
            onChange={(event) => setQuery(event.currentTarget.value)}
            onKeyDown={(event) => {
              if (event.key === "ArrowDown" || event.key === "ArrowUp") {
                event.preventDefault();
                setActive(
                  moveActive(
                    activeIndex,
                    event.key === "ArrowDown" ? 1 : -1,
                    filtered.length,
                  ),
                );
              } else if (event.key === "Enter" && filtered[activeIndex]) {
                event.preventDefault();
                select(filtered[activeIndex].to);
              }
            }}
            placeholder="메뉴, 기능, 설정 검색…"
            aria-label="Momento 메뉴 검색"
            role="combobox"
            aria-expanded={filtered.length > 0}
            aria-controls="command-palette-list"
            aria-activedescendant={
              filtered[activeIndex] ? `command-option-${activeIndex}` : undefined
            }
            sx={{
              border: 0,
              outline: 0,
              font: "inherit",
              fontSize: 17,
              width: "100%",
              py: 1,
              pl: 4.5,
              bgcolor: "transparent",
            }}
          />
          <SearchRounded
            sx={{
              position: "absolute",
              top: 9,
              left: 5,
              color: "text.secondary",
            }}
          />
        </FormControl>
      </Box>
      <DialogContent
        ref={listRef}
        id="command-palette-list"
        role="listbox"
        sx={{ p: 1, maxHeight: 520 }}
      >
        {!filtered.length && (
          <Box sx={{ py: 6, textAlign: "center" }}>
            <Typography fontWeight={700}>일치하는 메뉴가 없습니다</Typography>
            <Typography variant="body2" color="text.secondary" mt={0.5}>
              기능 이름이나 업무 목적을 입력해 보세요.
            </Typography>
          </Box>
        )}
        {filtered.map((item, index) => (
          <ListItemButton
            key={`${item.group}-${item.to}`}
            id={`command-option-${index}`}
            data-index={index}
            role="option"
            aria-selected={index === activeIndex}
            selected={index === activeIndex}
            onMouseMove={() => setActive(index)}
            onClick={() => select(item.to)}
            sx={{ borderRadius: 2, py: 1.1 }}
          >
            <ListItemIcon sx={{ minWidth: 42, color: "primary.main" }}>
              {item.icon}
            </ListItemIcon>
            <ListItemText
              primary={item.label}
              secondary={item.description}
              primaryTypographyProps={{ fontWeight: 680 }}
              secondaryTypographyProps={{ noWrap: true }}
            />
            <Chip
              size="small"
              label={item.recent ? `최근 · ${item.group}` : item.group}
              variant="outlined"
              color={item.recent ? "primary" : "default"}
              sx={{ ml: 1 }}
            />
          </ListItemButton>
        ))}
      </DialogContent>
      <Stack
        direction="row"
        gap={2}
        sx={{
          px: 2,
          py: 1,
          bgcolor: "#F8F9FC",
          borderTop: "1px solid",
          borderColor: "divider",
        }}
      >
        <Typography variant="caption" color="text.secondary">
          ↑↓ 선택
        </Typography>
        <Typography variant="caption" color="text.secondary">
          Enter 이동
        </Typography>
        <Typography variant="caption" color="text.secondary">
          Esc 닫기
        </Typography>
        <Typography variant="caption" color="text.secondary" ml="auto">
          Ctrl/Cmd + K
        </Typography>
      </Stack>
    </Dialog>
  );
}

function Kbd({ children }: { children: ReactNode }) {
  return (
    <Box
      component="kbd"
      sx={{
        px: 0.8,
        py: 0.2,
        minWidth: 22,
        display: "inline-block",
        textAlign: "center",
        border: "1px solid",
        borderColor: "divider",
        borderBottomWidth: 2,
        borderRadius: 1,
        fontFamily: "inherit",
        fontSize: 12,
        fontWeight: 700,
        bgcolor: "#F8F9FC",
      }}
    >
      {children}
    </Box>
  );
}

function ShortcutHelp({
  open,
  close,
  isAdmin,
}: {
  open: boolean;
  close(): void;
  isAdmin: boolean;
}) {
  const rows: [ReactNode, string][] = [
    [<><Kbd>Ctrl/⌘</Kbd> <Kbd>K</Kbd></>, "메뉴·기능 검색"],
    [<Kbd>/</Kbd>, "이 화면의 표 검색으로 이동 (없으면 메뉴 검색)"],
    [<Kbd>?</Kbd>, "이 도움말"],
    [<Kbd>Esc</Kbd>, "검색어 지우기 · 창 닫기"],
    ...GO_TARGETS.filter((item) => !item.adminOnly || isAdmin).map(
      (item): [ReactNode, string] => [
        <>
          <Kbd>g</Kbd> <Kbd>{item.key}</Kbd>
        </>,
        `${item.label}로 이동`,
      ],
    ),
  ];
  return (
    <Dialog open={open} onClose={close} maxWidth="xs" fullWidth>
      <DialogTitle>키보드 단축키</DialogTitle>
      <DialogContent>
        <Stack spacing={1}>
          {rows.map(([keys, label], index) => (
            <Stack
              key={index}
              direction="row"
              alignItems="center"
              justifyContent="space-between"
              gap={2}
            >
              <Typography variant="body2">{label}</Typography>
              <Box sx={{ whiteSpace: "nowrap" }}>{keys}</Box>
            </Stack>
          ))}
          <Typography variant="caption" color="text.secondary" pt={1}>
            입력 칸에 글자를 쓰는 중에는 단축키가 동작하지 않습니다.
          </Typography>
        </Stack>
      </DialogContent>
    </Dialog>
  );
}

export default function AppShell({ children }: { children: ReactNode }) {
  const theme = useTheme();
  const desktop = useMediaQuery(theme.breakpoints.up("lg"));
  const compactHeader = useMediaQuery(theme.breakpoints.down("md"));
  const [mobile, setMobile] = useState(false);
  const [profileAnchor, setProfileAnchor] = useState<HTMLElement | null>(null);
  const [commandOpen, setCommandOpen] = useState(false);
  const runtimeVersion = useRuntimeVersion();
  // Every screen reads through React Query, so one subscription covers all of them
  // and no page has to remember to report that it is loading.
  const busy = useDelayedBusy(useIsFetching() > 0);
  const { user, logout } = useAuth();
  const { sites, site, select, environments, environment, selectEnvironment } =
    useSite();
  const location = useLocation();
  const navigate = useNavigate();
  const isAdmin = !!user && !["analyst", "viewer"].includes(user.role);
  // 방금 보던 화면으로 돌아가는 것이 팔레트를 여는 가장 흔한 이유다. 메뉴에 있는
  // 화면에 들어올 때마다 기억해 두었다가 검색어 없이 열면 먼저 보인다.
  const [recentRoutes, setRecentRoutes] = useState(loadRecent);
  useEffect(() => {
    const to = routeFor(
      location.pathname,
      location.search,
      paletteRoutes(isAdmin).map((item) => item.to),
    );
    if (!to) return;
    setRecentRoutes((current) => {
      if (current[0] === to) return current;
      const next = rememberRoute(current, to);
      try {
        localStorage.setItem(RECENT_STORAGE_KEY, JSON.stringify(next));
      } catch {
        // 저장소를 막은 브라우저에서는 이 탭 안에서만 기억한다.
      }
      return next;
    });
  }, [isAdmin, location.pathname, location.search]);

  const deployedVersion = runtimeVersion.data?.version;
  const versionMismatch =
    !!deployedVersion && deployedVersion !== consoleVersion;
  useEffect(() => {
    const shortcut = (event: KeyboardEvent) => {
      if (
        (event.metaKey || event.ctrlKey) &&
        event.key.toLocaleLowerCase() === "k"
      ) {
        event.preventDefault();
        setCommandOpen((value) => !value);
      }
    };
    window.addEventListener("keydown", shortcut);
    return () => window.removeEventListener("keydown", shortcut);
  }, []);

  const title = titles[location.pathname] || ["Momento", ""];
  const activeGroup =
    navGroups.find((group) =>
      group.items.some((item) => matchesPath(location.pathname, item.to)),
    )?.label || (location.pathname.startsWith("/admin") ? "관리" : "Momento");

  // 브라우저 탭마다 「Momento」 만 보였으므로 탭 여러 개를 띄우면 구별할 수 없었다.
  const pageName = title[0];
  useEffect(() => {
    document.title = [pageName === "Momento" ? "" : pageName, site?.name, "Momento"]
      .filter(Boolean)
      .join(" · ");
  }, [pageName, site?.name]);
  // 화면을 옮겨도 이전 화면의 스크롤 위치에서 시작했다 — 긴 표 아래에서 메뉴를 누르면
  // 새 화면의 중간이 보였다.
  useEffect(() => {
    window.scrollTo({ top: 0 });
  }, [location.pathname]);

  // 데스크톱에서 사이드바를 접어 표와 차트에 폭을 내준다. 기억한다.
  const [collapsedRaw, setCollapsedRaw] = usePreference(NAV_COLLAPSED_KEY);
  const collapsed = desktop && collapsedRaw === "1";
  const online = useOnline();
  const notice = collectionNotice(site?.collection_control);
  const [helpOpen, setHelpOpen] = useState(false);
  const shortcutState = useRef<ShortcutState>({ pendingSince: null });
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey)
        return;
      if (isTypingTarget(event.target as HTMLElement | null)) return;
      // 열린 다이얼로그·메뉴는 자기 키를 가진다.
      if (document.querySelector('[role="dialog"], [role="menu"], [role="listbox"]'))
        return;
      const step = readShortcut(shortcutState.current, event.key, Date.now(), isAdmin);
      shortcutState.current = step.state;
      const action = step.action;
      if (action.kind === "go") {
        event.preventDefault();
        navigate(action.to);
      } else if (action.kind === "search") {
        event.preventDefault();
        const input = [
          ...document.querySelectorAll<HTMLInputElement>("[data-page-search]"),
        ].find((element) => element.offsetParent !== null);
        if (input) input.focus();
        else setCommandOpen(true);
      } else if (action.kind === "help") {
        event.preventDefault();
        setHelpOpen(true);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [isAdmin, navigate]);

  const drawer = (
    <Box
      sx={{
        height: "100%",
        bgcolor: "#111827",
        color: "white",
        display: "flex",
        flexDirection: "column",
      }}
    >
      <Box
        sx={{
          px: 2.75,
          height: 72,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
        }}
      >
        <Logo light />
        <Tooltip title="메뉴 검색 (Ctrl/Cmd + K)">
          <IconButton
            size="small"
            onClick={() => setCommandOpen(true)}
            sx={{ color: "#98A3B7", bgcolor: "rgba(255,255,255,.05)" }}
          >
            <SearchRounded fontSize="small" />
          </IconButton>
        </Tooltip>
      </Box>
      <Navigation close={() => setMobile(false)} />
      <Box sx={{ px: 1.25, pb: 1.5 }}>
        {isAdmin && (
          <ListItemButton
            component={NavLink}
            to="/admin"
            onClick={() => setMobile(false)}
            sx={{
              color: "#B7C0D0",
              borderRadius: 2,
              minHeight: 44,
              bgcolor: "rgba(255,255,255,.035)",
              "&.active": { color: "white", bgcolor: "rgba(109,111,241,.22)" },
              "&:hover": { color: "white", bgcolor: "rgba(255,255,255,.07)" },
            }}
          >
            <ListItemIcon sx={{ color: "inherit", minWidth: 38 }}>
              <SettingsOutlined />
            </ListItemIcon>
            <ListItemText
              primary="관리 센터"
              secondary="설정 · 거버넌스"
              primaryTypographyProps={{ fontSize: 13.5, fontWeight: 700 }}
              secondaryTypographyProps={{ fontSize: 10.5, color: "#6F7B90" }}
            />
            <Chip
              label="ADMIN"
              size="small"
              sx={{
                height: 19,
                fontSize: 9,
                color: "#BFC1FF",
                bgcolor: "rgba(109,111,241,.18)",
              }}
            />
          </ListItemButton>
        )}
        <Stack
          direction="row"
          alignItems="center"
          justifyContent="space-between"
          sx={{
            px: 1.5,
            pt: 1.3,
            mt: 1,
            borderTop: "1px solid rgba(255,255,255,.06)",
          }}
        >
          <Box>
            <Typography variant="caption" color="#6F7B90" fontWeight={700}>
              ON-PREMISE
            </Typography>
            <Typography variant="caption" color="#AEB7C7" display="block">
              PostgreSQL · Raw Data
            </Typography>
          </Box>
          <Box
            sx={{
              width: 7,
              height: 7,
              bgcolor: "#25C78B",
              borderRadius: "50%",
              boxShadow: "0 0 0 4px rgba(37,199,139,.1)",
            }}
          />
        </Stack>
      </Box>
    </Box>
  );

  return (
    <Box sx={{ minHeight: "100vh" }}>
      {/* 키보드 사용자가 사이드바의 링크 수십 개를 지나지 않고 본문으로 간다. */}
      <Box
        component="a"
        href="#main-content"
        sx={{
          position: "fixed",
          left: 12,
          top: -60,
          zIndex: 2000,
          px: 2,
          py: 1,
          borderRadius: 1.5,
          bgcolor: "primary.main",
          color: "white",
          fontWeight: 700,
          textDecoration: "none",
          "&:focus": { top: 12 },
        }}
      >
        본문으로 건너뛰기
      </Box>
      <ShortcutHelp open={helpOpen} close={() => setHelpOpen(false)} isAdmin={isAdmin} />
      <CommandPalette
        open={commandOpen}
        close={() => setCommandOpen(false)}
        isAdmin={isAdmin}
        recent={recentRoutes}
      />
      {desktop ? (
        !collapsed && (
        <Drawer
          variant="permanent"
          sx={{
            width: drawerWidth,
            "& .MuiDrawer-paper": { width: drawerWidth, border: 0 },
          }}
        >
          {drawer}
        </Drawer>
        )
      ) : (
        <Drawer
          open={mobile}
          onClose={() => setMobile(false)}
          sx={{ "& .MuiDrawer-paper": { width: drawerWidth } }}
        >
          {drawer}
        </Drawer>
      )}
      <Box
        className="app-content"
        sx={{ ml: { lg: collapsed ? 0 : `${drawerWidth}px` } }}
      >
        <AppBar
          position="sticky"
          color="inherit"
          elevation={0}
          sx={{
            borderBottom: "1px solid",
            borderColor: "divider",
            bgcolor: "rgba(255,255,255,.9)",
            backdropFilter: "blur(16px)",
          }}
        >
          {/* One place says whether the console is waiting on the service. It sits
              on the header's own border so nothing moves when it appears, and it
              waits a moment before appearing at all: a bar that blinks on every
              background refetch is noise, not feedback. */}
          {busy && (
            <LinearProgress
              aria-label="데이터를 불러오는 중"
              sx={{
                position: "absolute",
                bottom: -1,
                left: 0,
                right: 0,
                height: 2,
              }}
            />
          )}
          <Toolbar
            sx={{ minHeight: "68px!important", gap: { xs: 1, sm: 1.5 } }}
          >
            {desktop ? (
              <Tooltip title={collapsed ? "사이드바 펼치기" : "사이드바 접기"}>
                <IconButton
                  onClick={() => setCollapsedRaw(collapsed ? null : "1")}
                  aria-label={collapsed ? "사이드바 펼치기" : "사이드바 접기"}
                  aria-expanded={!collapsed}
                >
                  {collapsed ? <MenuRounded /> : <MenuOpenRounded />}
                </IconButton>
              </Tooltip>
            ) : (
              <IconButton
                onClick={() => setMobile(true)}
                aria-label="메뉴 열기"
              >
                <MenuRounded />
              </IconButton>
            )}
            <FormControl
              size="small"
              sx={{ minWidth: { xs: 132, sm: 220 }, maxWidth: 280 }}
            >
              <Select
                value={site?.site_id || ""}
                displayEmpty
                onChange={(event) => select(event.target.value)}
                renderValue={(value) =>
                  value ? (
                    <Stack
                      direction="row"
                      alignItems="center"
                      gap={1}
                      minWidth={0}
                    >
                      <Box
                        sx={{
                          width: 7,
                          height: 7,
                          flex: "0 0 auto",
                          bgcolor: "success.main",
                          borderRadius: "50%",
                        }}
                      />
                      <Typography variant="body2" fontWeight={680} noWrap>
                        {sites.find((item) => item.site_id === value)?.name}
                      </Typography>
                    </Stack>
                  ) : (
                    "사이트를 생성하세요"
                  )
                }
              >
                {sites.map((item) => (
                  <MenuItem key={item.id} value={item.site_id}>
                    <Stack minWidth={0}>
                      <Typography variant="body2" fontWeight={650} noWrap>
                        {item.name}
                      </Typography>
                      <Typography
                        variant="caption"
                        color="text.secondary"
                        className="mono"
                      >
                        {item.site_id}
                      </Typography>
                    </Stack>
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
            <FormControl size="small" sx={{ minWidth: { xs: 84, sm: 112 } }}>
              <Select
                value={environment}
                onChange={(event) => selectEnvironment(event.target.value)}
                renderValue={(value) => (
                  <Stack direction="row" gap={0.7} alignItems="center">
                    <Box
                      sx={{
                        width: 6,
                        height: 6,
                        borderRadius: "50%",
                        bgcolor:
                          value === "prd"
                            ? "success.main"
                            : value === "stg"
                              ? "warning.main"
                              : "info.main",
                      }}
                    />
                    <Typography variant="caption" fontWeight={800}>
                      {String(value).toUpperCase()}
                    </Typography>
                  </Stack>
                )}
              >
                {environments.map((item) => (
                  <MenuItem key={item.name} value={item.name}>
                    <Stack>
                      <Typography variant="body2" fontWeight={650}>
                        {item.name.toUpperCase()}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        {item.label}
                      </Typography>
                    </Stack>
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
            <Box sx={{ flex: 1 }} />
            <Tooltip title="단축키 (?)">
              <IconButton
                onClick={() => setHelpOpen(true)}
                aria-label="단축키 보기"
                sx={{ display: { xs: "none", sm: "inline-flex" } }}
              >
                <KeyboardRounded />
              </IconButton>
            </Tooltip>
            <Tooltip title="메뉴와 기능 검색 (Ctrl/Cmd + K)">
              <IconButton
                onClick={() => setCommandOpen(true)}
                aria-label="메뉴 검색"
              >
                <SearchRounded />
              </IconButton>
            </Tooltip>
            <Divider
              orientation="vertical"
              flexItem
              sx={{ my: 1.5, display: { xs: "none", sm: "block" } }}
            />
            <Stack
              direction="row"
              alignItems="center"
              gap={1.1}
              onClick={(event) => setProfileAnchor(event.currentTarget)}
              sx={{ cursor: "pointer", py: 0.5 }}
            >
              <Avatar
                sx={{
                  width: 34,
                  height: 34,
                  bgcolor: "#E8E8FF",
                  color: "#5052C9",
                  fontWeight: 750,
                  fontSize: 14,
                }}
              >
                {user?.display_name?.slice(0, 1).toUpperCase()}
              </Avatar>
              {!compactHeader && (
                <Box>
                  <Typography variant="body2" fontWeight={680} lineHeight={1.2}>
                    {user?.display_name}
                  </Typography>
                  <Typography variant="caption" color="text.secondary">
                    {user?.department || user?.role}
                  </Typography>
                </Box>
              )}
            </Stack>
            <Menu
              anchorEl={profileAnchor}
              open={!!profileAnchor}
              onClose={() => setProfileAnchor(null)}
              PaperProps={{ sx: { mt: 1, minWidth: 250 } }}
            >
              <Box sx={{ px: 2, py: 1.2 }}>
                <Typography fontWeight={700}>{user?.display_name}</Typography>
                <Typography variant="caption" color="text.secondary">
                  {user?.email}
                </Typography>
                <Chip
                  size="small"
                  label={user?.role.replaceAll("_", " ")}
                  sx={{ mt: 1, height: 22 }}
                />
              </Box>
              <Divider />
              <MenuItem
                onClick={() => {
                  setProfileAnchor(null);
                  navigate("/profile");
                }}
              >
                <PersonOutlineRounded fontSize="small" sx={{ mr: 1.5 }} />내
                프로필
              </MenuItem>
              <MenuItem
                onClick={() => {
                  setProfileAnchor(null);
                  navigate("/profile?tab=keys");
                }}
              >
                <KeyRounded fontSize="small" sx={{ mr: 1.5 }} />
                API 키
              </MenuItem>
              {isAdmin && (
                <MenuItem
                  onClick={() => {
                    setProfileAnchor(null);
                    navigate("/admin");
                  }}
                >
                  <SettingsOutlined fontSize="small" sx={{ mr: 1.5 }} />
                  관리 센터
                </MenuItem>
              )}
              <Divider />
              {/* The service version is what an operator reports when asking for
                  help, so it is stated outright rather than hidden in a tooltip:
                  the running version, the build behind it, and — only when they
                  actually differ — the console's own version. */}
              <Box sx={{ px: 2, py: 1.2 }}>
                <Stack
                  direction="row"
                  justifyContent="space-between"
                  alignItems="center"
                  gap={1}
                >
                  <Typography variant="caption" color="text.secondary">
                    서비스 버전
                  </Typography>
                  <Chip
                    size="small"
                    color={versionMismatch ? "warning" : "default"}
                    label={
                      deployedVersion
                        ? `v${deployedVersion}`
                        : runtimeVersion.isError
                          ? "확인 실패"
                          : "확인 중"
                    }
                    sx={{ height: 22, fontSize: 10 }}
                  />
                </Stack>
                <Typography
                  display="block"
                  variant="caption"
                  color="text.secondary"
                  fontSize={10}
                  mt={0.3}
                >
                  빌드 {shortCommit(runtimeVersion.data?.commit)}
                  {buildStamp(runtimeVersion.data)
                    ? ` · ${buildStamp(runtimeVersion.data)}`
                    : ""}
                </Typography>
                {versionMismatch && (
                  <Typography
                    display="block"
                    variant="caption"
                    color="warning.main"
                    fontSize={10}
                  >
                    콘솔 v{consoleVersion} · 새로고침이 필요합니다
                  </Typography>
                )}
              </Box>
              <MenuItem
                sx={{ color: "error.main" }}
                onClick={() => void logout()}
              >
                <LogoutRounded fontSize="small" sx={{ mr: 1.5 }} />
                로그아웃
              </MenuItem>
            </Menu>
          </Toolbar>
        </AppBar>
        <Box
          component="main"
          id="main-content"
          tabIndex={-1}
          sx={{ p: { xs: 2, md: 3.5 }, maxWidth: 1720, mx: "auto", outline: 0 }}
        >
          <Box sx={{ mb: 3 }}>
            <Breadcrumbs
              separator="/"
              sx={{
                mb: 0.8,
                "& .MuiBreadcrumbs-separator": { color: "#B0B7C3" },
              }}
            >
              <Typography variant="caption" color="text.secondary">
                Momento
              </Typography>
              <Typography variant="caption" color="text.secondary">
                {activeGroup}
              </Typography>
            </Breadcrumbs>
            <Stack
              direction={{ xs: "column", sm: "row" }}
              justifyContent="space-between"
              gap={1}
            >
              <Box>
                <Typography variant="h5">{title[0]}</Typography>
                <Typography color="text.secondary" variant="body2" mt={0.5}>
                  {title[1]}
                </Typography>
              </Box>
              <Chip
                label={`${site?.name || "사이트 미선택"} · ${environment.toUpperCase()}`}
                variant="outlined"
                sx={{
                  alignSelf: { xs: "flex-start", sm: "center" },
                  display: { xs: "none", md: "flex" },
                }}
              />
            </Stack>
          </Box>
          {!online && (
            <Alert severity="warning" icon={<CloudOffRounded />} sx={{ mb: 2 }}>
              네트워크 연결이 끊겼습니다. 연결되면 화면이 다시 불러옵니다 — 그 사이의
              오류 표시는 대부분 이 때문입니다.
            </Alert>
          )}
          {notice && (
            <Alert severity={notice.severity} sx={{ mb: 2, py: 0.25 }}>
              {notice.text}
            </Alert>
          )}
          {environment !== "prd" && (
            <Alert severity="info" sx={{ mb: 2, py: 0.25 }}>
              {`${environment.toUpperCase()} 환경의 데이터를 보고 있습니다. 운영(PRD) 수치와 다릅니다.`}
            </Alert>
          )}
          {children}
        </Box>
      </Box>
    </Box>
  );
}
