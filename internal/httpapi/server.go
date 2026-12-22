package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/hkjang/Momento/internal/auth"
	"github.com/hkjang/Momento/internal/model"
	privacypolicy "github.com/hkjang/Momento/internal/privacy"
	"github.com/hkjang/Momento/internal/secret"
	"github.com/hkjang/Momento/internal/service"
	"github.com/hkjang/Momento/internal/version"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

type Server struct {
	DB              *pgxpool.Pool
	Auth            auth.Service
	Collector       service.CollectorService
	Secrets         *secret.Cipher
	Web             fs.FS
	Logger          *slog.Logger
	Limiter         *rateLimiter
	LoginLimiter    *rateLimiter
	securityMu      sync.RWMutex
	trustedProxies  []*net.IPNet
	connectOrigins  []string
	maxPayloadBytes int64
	// oauthProviders caches OIDC discovery per issuer for MCP token checks.
	oauthMu        sync.Mutex
	oauthProviders map[string]*oauthDiscovery
	// sharedReads joins identical analytical reads that are running at once.
	sharedReads flightGroup
}

func New(db *pgxpool.Pool, web fs.FS, logger *slog.Logger, secrets *secret.Cipher) *Server {
	server := &Server{DB: db, Auth: auth.Service{DB: db}, Collector: service.CollectorService{DB: db, Config: service.NewCollectorConfig()}, Secrets: secrets, Web: web, Logger: logger, Limiter: newRateLimiter(6000), LoginLimiter: newRateLimiter(10)}
	var limit int
	if db.QueryRow(context.Background(), `SELECT coalesce((value->>'collector_rate_limit_per_minute')::int,6000) FROM settings WHERE key='security'`).Scan(&limit) == nil {
		server.Limiter.SetLimit(limit)
	}
	server.reloadSecurity(context.Background())
	return server
}

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	// Nothing was compressed. The console is about 1.5MB of JavaScript and the
	// analytical answers are JSON of a few hundred kilobytes, all of it sent whole
	// down a corporate network to a browser that had been asking for gzip since
	// the first request. Level 5 is the balance point: the reports gzip to about a
	// tenth of their size, and the CPU cost is far below the time saved on the
	// wire. Only compressible types are touched, and a client that does not ask
	// for an encoding still gets the response uncompressed.
	r.Use(middleware.Compress(5))
	// A request id, so a refusal logged deep in a handler can be tied to the
	// request that produced it.
	r.Use(middleware.RequestID)
	r.Use(s.recoverer, s.requestLog, s.securityHeaders)
	r.Get("/health/live", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/health/ready", s.ready)
	r.Get("/api/v1/version", versionInfo)
	r.Get("/api/v1/auth/options", s.authOptions)
	r.Post("/api/v1/auth/login", s.login)
	r.Post("/api/v1/auth/logout", s.logout)
	r.Get("/api/v1/auth/oidc/login", s.oidcLogin)
	r.Get("/api/v1/auth/oidc/callback", s.oidcCallback)
	r.Options("/collect/v1/events", s.collectOptions)
	r.Post("/collect/v1/events", s.collect)

	r.Group(func(api chi.Router) {
		api.Use(s.requireAuth, s.forgetCollectorConfig)
		api.Get("/api/v1/me", s.me)
		api.Patch("/api/v1/me", s.sessionOnly(s.updateMe))
		api.Get("/api/v1/me/keys", s.sessionOnly(s.listMyKeys))
		api.Post("/api/v1/me/keys", s.sessionOnly(s.createMyKey))
		api.Delete("/api/v1/me/keys/{id}", s.sessionOnly(s.deleteMyKey))
		api.Post("/api/v1/me/keys/{id}/rotate", s.sessionOnly(s.rotateMyKey))
		api.Post("/api/v1/me/keys/{id}/reveal", s.sessionOnly(s.revealMyKey))
		api.Get("/api/v1/system/encryption", s.admin(s.encryptionStatus))
		api.Post("/api/v1/system/encryption/rekey", s.admin(s.sessionOnly(s.rekeySecrets)))
		api.Get("/api/v1/sites", s.listSites)
		api.Post("/api/v1/sites", s.admin(s.createSite))
		api.Patch("/api/v1/sites/{id}", s.admin(s.updateSite))
		api.Delete("/api/v1/sites/{id}", s.admin(s.deleteSite))
		api.Post("/api/v1/sites/{id}/rotate-key", s.admin(s.rotateSiteKey))
		api.Post("/api/v1/sites/{id}/rotate-server-key", s.admin(s.rotateServerKey))
		api.Post("/api/v1/sites/{id}/reveal-keys", s.admin(s.sessionOnly(s.revealSiteKeys)))
		api.Get("/api/v1/sites/{id}/tracking-code", s.trackingCode)
		api.Get("/api/v1/sites/{siteID}/install-diagnostics", s.installDiagnostics)
		api.Get("/api/v1/settings", s.admin(s.listSettings))
		api.Put("/api/v1/settings/{key}", s.orgAdmin(s.putSetting))
		api.Get("/api/v1/networks", s.admin(s.listNetworks))
		api.Post("/api/v1/networks", s.orgAdmin(s.createNetwork))
		api.Delete("/api/v1/networks/{id}", s.orgAdmin(s.deleteNetwork))
		api.Get("/api/v1/users", s.admin(s.listUsers))
		api.Post("/api/v1/users", s.orgAdmin(s.createUser))
		api.Patch("/api/v1/users/{id}", s.orgAdmin(s.updateUser))
		api.Get("/api/v1/audit", s.admin(s.listAudit))
		api.Get("/api/v1/tracking-debugger", s.admin(s.trackingDebugger))
		api.Post("/api/v1/privacy/delete", s.admin(s.deleteAnalyticsData))
		api.Get("/api/v1/event-definitions", s.listEventDefinitions)
		api.Post("/api/v1/event-definitions", s.admin(s.upsertEventDefinition))
		api.Get("/api/v1/dimensions", s.listDimensions)
		api.Post("/api/v1/dimensions", s.admin(s.saveDimension))
		api.Delete("/api/v1/dimensions/{id}", s.admin(s.deleteDimension))
		api.Get("/api/v1/segments", s.listSegments)
		api.Post("/api/v1/segments", s.sessionOnly(s.createSegment))
		api.Put("/api/v1/segments/{id}", s.sessionOnly(s.updateSegment))
		api.Delete("/api/v1/segments/{id}", s.sessionOnly(s.deleteSegment))
		api.Get("/api/v1/reports", s.listSavedReports)
		api.Post("/api/v1/reports", s.sessionOnly(s.createSavedReport))
		api.Put("/api/v1/reports/{id}", s.sessionOnly(s.updateSavedReport))
		api.Delete("/api/v1/reports/{id}", s.sessionOnly(s.deleteSavedReport))
		api.Get("/api/v1/sites/{siteID}/retention", s.admin(s.getRetentionPolicy))
		api.Put("/api/v1/sites/{siteID}/retention", s.admin(s.putRetentionPolicy))
		api.Get("/api/v1/sites/{siteID}/collection-control", s.admin(s.getCollectionControl))
		api.Put("/api/v1/sites/{siteID}/collection-control", s.admin(s.putCollectionControl))
		api.Get("/api/v1/sites/{siteID}/environments", s.listEnvironments)
		api.Put("/api/v1/sites/{siteID}/environments/{name}", s.admin(s.putEnvironment))
		api.Get("/api/v1/sites/{siteID}/event-contracts", s.listEventContracts)
		api.Post("/api/v1/sites/{siteID}/event-contracts", s.admin(s.createEventContract))
		api.Post("/api/v1/sites/{siteID}/event-contracts/{eventName}/{version}/activate", s.admin(s.activateEventContract))
		api.Get("/api/v1/sites/{siteID}/semantic-metrics", s.listSemanticMetrics)
		api.Post("/api/v1/sites/{siteID}/semantic-metrics", s.admin(s.saveSemanticMetric))
		api.Get("/api/v1/sites/{siteID}/semantic-metrics/{name}/query", s.querySemanticMetric)
		api.Get("/api/v1/sites/{siteID}/metric-goals", s.listMetricGoals)
		api.Post("/api/v1/sites/{siteID}/metric-goals", s.admin(s.saveMetricGoal))
		api.Get("/api/v1/sites/{siteID}/metric-goals/evaluate", s.evaluateMetricGoals)
		api.Get("/api/v1/sites/{siteID}/query-policy", s.admin(s.getQueryPolicy))
		api.Put("/api/v1/sites/{siteID}/query-policy", s.admin(s.putQueryPolicy))
		api.Get("/api/v1/sites/{siteID}/query-audit", s.admin(s.listQueryAudit))
		api.Get("/api/v1/sites/{siteID}/aggregate-jobs", s.admin(s.listAggregateJobs))
		api.Post("/api/v1/sites/{siteID}/aggregate-jobs", s.admin(s.createAggregateJob))
		api.Get("/api/v1/sites/{siteID}/annotations", s.listAnnotations)
		api.Post("/api/v1/sites/{siteID}/annotations", s.admin(s.saveAnnotation))
		api.Delete("/api/v1/sites/{siteID}/annotations/{id}", s.admin(s.deleteAnnotation))
		api.Post("/api/v1/sites/{siteID}/event-contracts/validate", s.validateEventContractCI)
		api.Get("/api/v1/sites/{siteID}/catalog", s.eventCatalog)
		api.Get("/api/v1/sites/{siteID}/lineage", s.dataLineage)
		api.Get("/api/v1/sites/{siteID}/privacy-requests", s.admin(s.listPrivacyRequests))
		api.Post("/api/v1/sites/{siteID}/privacy-requests", s.admin(s.createPrivacyRequest))
		api.Post("/api/v1/sites/{siteID}/privacy-requests/{id}/decision", s.admin(s.decidePrivacyRequest))
		api.Get("/api/v1/sites/{siteID}/privacy-requests/{id}/export", s.admin(s.exportPrivacyRequest))
		api.Get("/api/v1/sites/{siteID}/data-quality", s.dataQualityReport)
		api.Get("/api/v1/sites/{siteID}/cohort", s.shareIdenticalReads("cohort", s.cohortReport))
		api.Get("/api/v1/sites/{siteID}/journeys", s.listBusinessJourneys)
		api.Post("/api/v1/sites/{siteID}/journeys", s.sessionOnly(s.saveBusinessJourney))
		api.Delete("/api/v1/sites/{siteID}/journeys/{id}", s.sessionOnly(s.deleteBusinessJourney))
		api.Post("/api/v1/sites/{siteID}/journeys/analyze", s.analyzeBusinessJourney)
		api.Get("/api/v1/sites/{siteID}/adoption-targets", s.listAdoptionTargets)
		api.Post("/api/v1/sites/{siteID}/adoption-targets", s.admin(s.saveAdoptionTarget))
		api.Delete("/api/v1/sites/{siteID}/adoption-targets/{id}", s.admin(s.deleteAdoptionTarget))
		api.Get("/api/v1/sites/{siteID}/adoption", s.shareIdenticalReads("adoption", s.adoptionReport))
		api.Get("/api/v1/sites/{siteID}/workspace-rollup", s.shareIdenticalReads("workspace-rollup", s.workspaceRollup))
		api.Get("/api/v1/sites/{siteID}/workspace-journeys", s.listWorkspaceJourneys)
		api.Post("/api/v1/sites/{siteID}/workspace-journeys", s.sessionOnly(s.saveWorkspaceJourney))
		api.Post("/api/v1/sites/{siteID}/workspace-journeys/analyze", s.analyzeWorkspaceJourney)
		api.Get("/api/v1/sites/{siteID}/feature-intelligence", s.shareIdenticalReads("feature-intelligence", s.featureIntelligence))
		api.Get("/api/v1/sites/{siteID}/search-analytics", s.shareIdenticalReads("search-analytics", s.searchAnalytics))
		api.Get("/api/v1/sites/{siteID}/frustration", s.shareIdenticalReads("frustration", s.frustrationAnalytics))
		api.Get("/api/v1/sites/{siteID}/feature-flags", s.listFeatureFlags)
		api.Post("/api/v1/sites/{siteID}/feature-flags", s.admin(s.saveFeatureFlag))
		api.Get("/api/v1/sites/{siteID}/experiments", s.listExperiments)
		api.Post("/api/v1/sites/{siteID}/experiments", s.admin(s.saveExperiment))
		api.Get("/api/v1/sites/{siteID}/experiments/{id}/analysis", s.analyzeExperiment)
		api.Get("/api/v1/sites/{siteID}/experience", s.shareIdenticalReads("experience", s.experienceReport))
		api.Get("/api/v1/sites/{siteID}/ai-analytics", s.shareIdenticalReads("ai-analytics", s.aiAnalyticsReport))
		api.Get("/api/v1/sites/{siteID}/insights", s.shareIdenticalReads("insights", s.insightsReport))
		api.Get("/api/v1/sites/{siteID}/visitor-insights", s.shareIdenticalReads("visitor-insights", s.visitorInsights))
		api.Post("/api/v1/sites/{siteID}/natural-query", s.naturalLanguageAnalytics)
		api.Get("/api/v1/sites/{siteID}/delivery-channels", s.admin(s.listDeliveryChannels))
		api.Post("/api/v1/sites/{siteID}/delivery-channels", s.admin(s.saveDeliveryChannel))
		api.Delete("/api/v1/sites/{siteID}/delivery-channels/{id}", s.admin(s.deleteDeliveryChannel))
		api.Get("/api/v1/sites/{siteID}/scheduled-reports", s.admin(s.listScheduledReports))
		api.Post("/api/v1/sites/{siteID}/scheduled-reports", s.admin(s.saveScheduledReport))
		api.Delete("/api/v1/sites/{siteID}/scheduled-reports/{id}", s.admin(s.deleteScheduledReport))
		api.Post("/api/v1/sites/{siteID}/scheduled-reports/{id}/run", s.admin(s.runScheduledReport))
		api.Get("/api/v1/sites/{siteID}/delivery-runs", s.admin(s.listDeliveryRuns))
		api.Get("/api/v1/sites/{siteID}/overview", s.shareIdenticalReads("overview", s.overview))
		api.Get("/api/v1/sites/{siteID}/realtime", s.realtime)
		api.Get("/api/v1/sites/{siteID}/events", s.shareIdenticalReads("events", s.eventReport))
		api.Get("/api/v1/sites/{siteID}/pages", s.shareIdenticalReads("pages", s.pageReport))
		api.Get("/api/v1/sites/{siteID}/usage", s.usageReport)
		api.Get("/api/v1/sites/{siteID}/visitors", s.visitorReport)
		api.Get("/api/v1/sites/{siteID}/identities", s.identityReport)
		api.Get("/api/v1/sites/{siteID}/visitors/{visitorID}/timeline", s.visitorTimeline)
		api.Get("/api/v1/sites/{siteID}/visitor-search", s.visitorSearch)
		api.Get("/api/v1/sites/{siteID}/anomalies", s.shareIdenticalReads("anomalies", s.siteAnomalies))
		api.Get("/api/v1/sites/{siteID}/attribution", s.shareIdenticalReads("attribution", s.channelAttribution))
		api.Get("/api/v1/sites/{siteID}/sessions", s.sessionReport)
		api.Get("/api/v1/sites/{siteID}/ecommerce", s.shareIdenticalReads("ecommerce", s.ecommerceReport))
		api.Post("/api/v1/query", s.query)
		api.Post("/api/v1/funnel", s.funnel)
		api.Get("/api/v1/sites/{siteID}/path", s.shareIdenticalReads("path", s.pathReport))
		api.Get("/api/v1/sites/{siteID}/export", s.exportEvents)
	})
	// MCP has its own gate: the same keys and sessions as above, plus — only
	// here — a Keycloak access token. The metadata that tells an MCP client
	// where to sign in is public by design and answered as bare JSON.
	r.With(s.requireMCPAuth).Post("/mcp", s.mcp)
	r.Get("/.well-known/oauth-protected-resource", s.protectedResourceMetadata)
	r.Get("/.well-known/oauth-protected-resource/mcp", s.protectedResourceMetadata)
	if s.Web != nil {
		r.Handle("/*", s.spaHandler())
	}
	return r
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Auth.Authenticate(r)
		if err != nil {
			writeError(w, 401, "UNAUTHENTICATED", err.Error())
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), p)))
	})
}

// admin, orgAdmin and sessionOnly are the three gates between a program holding
// a credential and what only a person at the console may do. All three ask
// Principal.Programmatic, not the credential's name: two of them used to ask
// "is this an API key", which is a question an SSO token answers "no" to.
func (s *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.FromContext(r.Context())
		if p.Programmatic() || !auth.RoleAtLeast(p.Role, "workspace_admin") {
			writeError(w, 403, "FORBIDDEN", "administrator permission required")
			return
		}
		next(w, r)
	}
}

// orgAdmin guards the settings that belong to the whole deployment rather than to
// one workspace: instance settings, the network ranges that decide what counts as
// internal traffic, and the user accounts themselves. They sat behind admin, which
// means "at least workspace_admin", so the lowest administrative role could change
// the PII policy for every site, delete a network range that classifies every
// site's traffic, and create or promote a user — including itself — to super_admin.
func (s *Server) orgAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.FromContext(r.Context())
		if p.Programmatic() || !auth.RoleAtLeast(p.Role, "organization_admin") {
			writeError(w, 403, "FORBIDDEN", "organization administrator permission required")
			return
		}
		next(w, r)
	}
}

func (s *Server) sessionOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.FromContext(r.Context())
		if p.Programmatic() {
			writeError(w, 403, "SESSION_REQUIRED", "this operation requires an interactive session")
			return
		}
		next(w, r)
	}
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.DB.Ping(r.Context()); err != nil {
		writeError(w, 503, "DATABASE_UNAVAILABLE", err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if !strings.HasPrefix(r.URL.Path, "/collect/") {
			w.Header().Set("Content-Security-Policy", contentSecurityPolicy(s.consoleConnectOrigins()))
			// The console never needs a window it opened, or one that opened
			// it, to reach into it.
			w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		}
		// API answers carry people's activity, keys and settings. Without an
		// explicit directive a browser or an intermediate proxy may keep them
		// on disk after the session ends. A handler that wants to be cached
		// (the OAuth metadata) sets its own header and replaces this one.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		// Only over a connection the server itself, or a trusted proxy, says
		// is TLS: sent over plain HTTP the header would be ignored, and an
		// installation still on HTTP must not be pinned to HTTPS by accident.
		if s.requestSecure(r) {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// contentSecurityPolicy builds the console policy. The console only talks to its
// own origin, but an operator can allow extra collector or gateway origins when
// the console is published under a different host than the collector.
func contentSecurityPolicy(extraConnect []string) string {
	connect := append([]string{"'self'"}, extraConnect...)
	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'self'",
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data:",
		"font-src 'self' data:",
		"connect-src " + strings.Join(connect, " "),
		"object-src 'none'",
		"base-uri 'self'",
		"frame-ancestors 'none'",
		"form-action 'self'",
	}, "; ")
}

// normalizeConnectOrigin keeps only scheme://host[:port], because CSP source
// expressions must not carry a path, query or fragment.
func normalizeConnectOrigin(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if trimmed == "ws:" || trimmed == "wss:" || trimmed == "https:" {
		return trimmed
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return ""
	}
	switch parsed.Scheme {
	case "http", "https", "ws", "wss":
	default:
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}

func (s *Server) consoleConnectOrigins() []string {
	s.securityMu.RLock()
	defer s.securityMu.RUnlock()
	return s.connectOrigins
}
func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.Logger.Error("panic", "error", v)
				writeError(w, 500, "INTERNAL", "unexpected server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if r.URL.Path != "/health/live" {
			s.Logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))
		}
	})
}

func (s *Server) spaHandler() http.Handler {
	files := http.FileServer(http.FS(s.Web))
	index, indexErr := fs.ReadFile(s.Web, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean != "." && clean != "" {
			if info, err := fs.Stat(s.Web, clean); err == nil && !info.IsDir() {
				setAssetCaching(w.Header(), clean)
				files.ServeHTTP(w, r)
				return
			}
		}
		if indexErr != nil {
			http.Error(w, "web console is unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(index))
	})
}

// forgetCollectorConfig makes the collector read its configuration again after
// anything that may have changed it. Which routes those are is not listed here:
// a route added later and left off would keep a revoked key working, and asking
// again after a write that changed nothing costs one query.
func (s *Server) forgetCollectorConfig(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			defer s.Collector.Config.Forget()
		}
		next.ServeHTTP(w, r)
	})
}

// setAssetCaching says how long a static file may be reused. With no directive a
// browser guesses from the file's age, which for a tracker in a freshly built
// image is close to nothing: every page view of every measured application asked
// for it again.
func setAssetCaching(header http.Header, name string) {
	switch {
	case name == "tracker.js":
		// The address never changes, so an upgrade has to be able to reach it.
		// For a day after the hour is up the copy at hand is used while a new
		// one is fetched behind it, and no page waits for that.
		header.Set("Cache-Control", "public, max-age=3600, stale-while-revalidate=86400")
		// It is loaded by other origins on purpose, including ones that isolate
		// themselves and refuse a script that does not say so.
		header.Set("Cross-Origin-Resource-Policy", "cross-origin")
	case strings.HasPrefix(name, "assets/"):
		// The build puts a hash of the content in the name.
		header.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
}

func (s *Server) collectOptions(w http.ResponseWriter, r *http.Request) {
	setCORS(w, r)
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Momento-Key")
	// Without this a browser remembers the answer for five seconds, so nearly
	// every delivery from a page still running an older tracker asked again.
	// Two hours is the longest a browser will honour.
	w.Header().Set("Access-Control-Max-Age", "7200")
	w.WriteHeader(http.StatusNoContent)
}
func setCORS(w http.ResponseWriter, r *http.Request) {
	if origin := r.Header.Get("Origin"); origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	}
}
func (s *Server) collect(w http.ResponseWriter, r *http.Request) {
	setCORS(w, r)
	var req model.CollectRequest
	if err := decodeJSON(r, &req, s.payloadLimit()); err != nil {
		writeError(w, 400, "INVALID_PAYLOAD", err.Error())
		return
	}
	if req.TrackingKey == "" {
		req.TrackingKey = r.Header.Get("X-Momento-Key")
	}
	ip := s.clientIP(r)
	if !s.Limiter.Allow(req.SiteID + "|" + ip) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "collector rate limit exceeded")
		return
	}
	if r.Header.Get("DNT") == "1" {
		// The reader asked not to be tracked. A policy this cannot read is not a
		// policy that says to ignore them: the shipped setting honours the
		// header, and a failed settings read used to be the one case that
		// collected the events anyway.
		policy, policyErr := privacypolicy.Load(r.Context(), s.DB)
		if policyErr != nil || policy.DoNotTrack {
			writeJSON(w, http.StatusAccepted, map[string]any{"accepted": 0, "reason": "CONSENT_DENIED"})
			return
		}
	}
	receipt, err := s.Collector.Receive(r.Context(), req, r.Header.Get("Origin"), ip, r.UserAgent())
	if errors.Is(err, service.ErrCollectorUnavailable) {
		// The reason names tables and hosts, and the reader is somebody else's
		// web page.
		s.Logger.Error("collector could not store events", "site", req.SiteID, "error", err)
		w.Header().Set("Retry-After", "5")
		writeError(w, http.StatusServiceUnavailable, "COLLECTOR_UNAVAILABLE", service.ErrCollectorUnavailable.Error())
		return
	}
	if errors.Is(err, service.ErrUnknownEnvironment) {
		writeError(w, http.StatusNotFound, "UNKNOWN_ENVIRONMENT", err.Error())
		return
	}
	if err != nil {
		code := "VALIDATION_ERROR"
		status := 400
		if err.Error() == "unknown site" {
			code = "UNKNOWN_SITE"
			status = 404
		}
		if strings.Contains(err.Error(), "origin") {
			code = "INVALID_DOMAIN"
			status = 403
		}
		if strings.Contains(strings.ToLower(err.Error()), "key") {
			code = "INVALID_KEY"
			status = 403
		}
		if strings.Contains(err.Error(), "schema validation") {
			code = "SCHEMA_ERROR"
			status = 422
		}
		if strings.Contains(err.Error(), "PII detected") {
			code = "PII_DETECTED"
			status = 422
		}
		writeError(w, status, code, err.Error())
		return
	}
	answer := map[string]any{"accepted": receipt.Accepted}
	if receipt.ID != 0 {
		answer["receipt_id"] = receipt.ID
	}
	if receipt.Reason != "" {
		answer["reason"] = receipt.Reason
	}
	if receipt.Control != nil {
		answer["control"] = receipt.Control
	}
	writeJSON(w, http.StatusAccepted, answer)
}
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
func (s *Server) reloadSecurity(ctx context.Context) {
	var raw []byte
	if s.DB.QueryRow(ctx, `SELECT value FROM settings WHERE key='security'`).Scan(&raw) != nil {
		return
	}
	var cfg struct {
		Trusted    []string `json:"trusted_proxy_cidrs"`
		Limit      int      `json:"collector_rate_limit_per_minute"`
		MaxPayload int64    `json:"max_payload_bytes"`
		Connect    []string `json:"additional_connect_origins"`
	}
	if json.Unmarshal(raw, &cfg) != nil {
		return
	}
	ranges := []*net.IPNet{}
	for _, value := range cfg.Trusted {
		_, network, err := net.ParseCIDR(value)
		if err == nil {
			ranges = append(ranges, network)
		}
	}
	origins := []string{}
	var publicURL string
	if s.DB.QueryRow(ctx, `SELECT coalesce(value->>'public_url','') FROM settings WHERE key='general'`).Scan(&publicURL) == nil {
		if origin := normalizeConnectOrigin(publicURL); origin != "" {
			origins = append(origins, origin)
		}
	}
	for _, value := range cfg.Connect {
		origin := normalizeConnectOrigin(value)
		if origin == "" || slices.Contains(origins, origin) {
			continue
		}
		origins = append(origins, origin)
	}
	s.securityMu.Lock()
	s.trustedProxies = ranges
	s.connectOrigins = origins
	if cfg.MaxPayload < 1024 || cfg.MaxPayload > 10<<20 {
		cfg.MaxPayload = 256 << 10
	}
	s.maxPayloadBytes = cfg.MaxPayload
	s.securityMu.Unlock()
	if cfg.Limit > 0 {
		s.Limiter.SetLimit(cfg.Limit)
	}
}
func (s *Server) payloadLimit() int64 {
	s.securityMu.RLock()
	defer s.securityMu.RUnlock()
	if s.maxPayloadBytes <= 0 {
		return 256 << 10
	}
	return s.maxPayloadBytes
}
func (s *Server) ipTrusted(ip net.IP) bool {
	s.securityMu.RLock()
	defer s.securityMu.RUnlock()
	for _, network := range s.trustedProxies {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}
func (s *Server) clientIP(r *http.Request) string {
	remote := net.ParseIP(clientIP(r))
	if remote == nil || !s.ipTrusted(remote) {
		return clientIP(r)
	}
	chain := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(chain) - 1; i >= 0; i-- {
		candidate := net.ParseIP(strings.TrimSpace(chain[i]))
		if candidate == nil {
			continue
		}
		if !s.ipTrusted(candidate) {
			return candidate.String()
		}
	}
	return remote.String()
}
func (s *Server) requestSecure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	remote := net.ParseIP(clientIP(r))
	if remote == nil || !s.ipTrusted(remote) {
		return false
	}
	forwarded := strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")
	return len(forwarded) > 0 && strings.EqualFold(strings.TrimSpace(forwarded[0]), "https")
}

func (s *Server) authOptions(w http.ResponseWriter, r *http.Request) {
	preventCaching(w)
	var raw []byte
	_ = s.DB.QueryRow(r.Context(), `SELECT value FROM settings WHERE key='oidc'`).Scan(&raw)
	var v map[string]any
	_ = json.Unmarshal(raw, &v)
	enabled, _ := v["enabled"].(bool)
	writeJSON(w, 200, map[string]any{"local": true, "oidc_enabled": enabled, "version": version.Current()})
}

func preventCaching(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
}

func versionInfo(w http.ResponseWriter, _ *http.Request) {
	preventCaching(w)
	writeJSON(w, http.StatusOK, version.Current())
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	// 이 파일에는 이름이 거의 같은 두 판독기가 있고, 둘은 서로 다른 질문에 답한다.
	// 패키지 함수 `clientIP(r)` 는 `r.RemoteAddr` 에서 호스트만 떼어 내는 원시
	// 판독기로, `s.clientIP`·`requestSecure` 가 자신의 첫 단계로 쓴다. 메서드
	// `s.clientIP(r)` 는 그 위에 신뢰 계약을 얹는다 — RemoteAddr 이 운영자가
	// `trusted_proxy_cidrs` 로 신뢰한 대역에서 온 경우에만 `X-Forwarded-For` 를
	// 오른쪽에서 왼쪽으로 걸어 실제 클라이언트를 찾고, 그렇지 않으면 헤더를 무시한다.
	//
	// 로그인은 메서드 쪽이어야 한다. 이 제품이 문서로 안내하는 배치가 리버스 프록시
	// 뒤(설치 안내의 nginx 블록이 `X-Forwarded-For` 를 붙인다)인데, 그 배치에서
	// 원시 판독기로 제한을 키잉하면 모든 로그인 시도가 **프록시 주소 하나**로 묶인다.
	// 분당 한도가 IP 별이 아니라 설치 전체의 합계가 되어, 한 사람(또는 한 공격자)의
	// 실패 몇 번이 전 직원의 로그인을 429 로 막고, 정작 개별 출처에 대한
	// brute-force 제한으로는 동작하지 않는다. 아래 두 감사 기록의 IP 도 같은 이유로
	// 프록시 주소만 남아, 로그인 실패 추적이라는 그 기록의 용도를 잃는다.
	//
	// 그래서 collector(`s.Limiter.Allow(req.SiteID + "|" + ip)`)와 같은 모양으로
	// 핸들러 첫 줄에서 **한 번만** 계산해 제한 키와 감사 기록이 같은 값을 쓰게 한다 —
	// 세 자리에서 따로 부르면 두 자리가 다시 어긋날 수 있다. 쿠키 Secure 판정
	// (`requestSecure`)과 collector 의 속도 제한이 이미 이 신뢰 계약 위에 서 있으므로,
	// 신뢰 대역을 지나치게 넓게 적는 설정 오류는 그 두 곳을 이미 무력화한다 —
	// 로그인만 다른 계약을 쓰고 있던 것이 결함이다.
	ip := s.clientIP(r)
	if !s.LoginLimiter.Allow(ip) {
		w.Header().Set("Retry-After", "60")
		writeError(w, 429, "RATE_LIMITED", "too many login attempts")
		return
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &in, 32<<10); err != nil {
		writeError(w, 400, "INVALID_PAYLOAD", err.Error())
		return
	}
	p, token, err := s.Auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		s.audit(r.Context(), nil, "login.failed", "session", strings.ToLower(in.Email), nil, ip)
		writeError(w, 401, "INVALID_CREDENTIALS", "email or password is incorrect")
		return
	}
	auth.SetSessionCookie(w, token, s.requestSecure(r))
	s.audit(r.Context(), &p, "login", "session", p.ID.String(), nil, ip)
	writeJSON(w, 200, p)
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	token := ""
	if c, err := r.Cookie("momento_session"); err == nil {
		token = c.Value
	}
	s.Auth.Logout(r.Context(), token)
	auth.ClearSessionCookie(w)
	w.WriteHeader(204)
}
func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.FromContext(r.Context())
	writeJSON(w, 200, p)
}

type oidcSetting struct {
	Enabled           bool     `json:"enabled"`
	IssuerURL         string   `json:"issuer_url"`
	ClientID          string   `json:"client_id"`
	ClientSecret      string   `json:"client_secret"`
	Scopes            []string `json:"scopes"`
	ClaimEmail        string   `json:"claim_email"`
	ClaimName         string   `json:"claim_name"`
	ClaimDepartment   string   `json:"claim_department"`
	ClaimOrganization string   `json:"claim_organization"`
}

func (s *Server) loadOIDC(ctx context.Context) (oidcSetting, error) {
	var raw []byte
	var cfg oidcSetting
	if err := s.DB.QueryRow(ctx, `SELECT value FROM settings WHERE key='oidc'`).Scan(&raw); err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, err
	}
	if !cfg.Enabled {
		return cfg, errors.New("OIDC is disabled")
	}
	plain, err := s.Secrets.Decrypt(cfg.ClientSecret)
	if err != nil {
		return cfg, fmt.Errorf("the stored OIDC client secret cannot be decrypted: %w", err)
	}
	cfg.ClientSecret = plain
	return cfg, nil
}
func externalURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}
func (s *Server) publicURL(ctx context.Context, r *http.Request) string {
	var configured string
	if s.DB.QueryRow(ctx, `SELECT coalesce(value->>'public_url','') FROM settings WHERE key='general'`).Scan(&configured) == nil && configured != "" {
		return strings.TrimSuffix(configured, "/")
	}
	return externalURL(r)
}
func randomURLSafe(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func (s *Server) oidcLogin(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.loadOIDC(r.Context())
	if err != nil {
		writeError(w, 400, "OIDC_DISABLED", err.Error())
		return
	}
	provider, err := oidc.NewProvider(r.Context(), cfg.IssuerURL)
	if err != nil {
		writeError(w, 502, "OIDC_DISCOVERY_FAILED", err.Error())
		return
	}
	state := randomURLSafe(32)
	verifier := oauth2.GenerateVerifier()
	sum := sha256.Sum256([]byte(state))
	_, err = s.DB.Exec(r.Context(), `INSERT INTO oidc_states(state_hash,verifier,return_to,expires_at) VALUES($1,$2,'/',now()+interval '10 minutes')`, base64.RawURLEncoding.EncodeToString(sum[:]), verifier)
	if err != nil {
		writeError(w, 500, "OIDC_STATE_FAILED", err.Error())
		return
	}
	oauthCfg := oauth2.Config{ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, Endpoint: provider.Endpoint(), RedirectURL: s.publicURL(r.Context(), r) + "/api/v1/auth/oidc/callback", Scopes: cfg.Scopes}
	http.Redirect(w, r, oauthCfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}
func claimString(claims map[string]any, key, fallback string) string {
	if key == "" {
		key = fallback
	}
	v, _ := claims[key].(string)
	return v
}
func (s *Server) oidcCallback(w http.ResponseWriter, r *http.Request) {
	if msg := r.URL.Query().Get("error"); msg != "" {
		writeError(w, 401, "OIDC_ERROR", msg)
		return
	}
	state := r.URL.Query().Get("state")
	sum := sha256.Sum256([]byte(state))
	var verifier string
	err := s.DB.QueryRow(r.Context(), `DELETE FROM oidc_states WHERE state_hash=$1 AND expires_at>now() RETURNING verifier`, base64.RawURLEncoding.EncodeToString(sum[:])).Scan(&verifier)
	if err != nil {
		writeError(w, 400, "OIDC_STATE_INVALID", "login state expired or invalid")
		return
	}
	cfg, err := s.loadOIDC(r.Context())
	if err != nil {
		writeError(w, 400, "OIDC_DISABLED", err.Error())
		return
	}
	provider, err := oidc.NewProvider(r.Context(), cfg.IssuerURL)
	if err != nil {
		writeError(w, 502, "OIDC_DISCOVERY_FAILED", err.Error())
		return
	}
	oauthCfg := oauth2.Config{ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, Endpoint: provider.Endpoint(), RedirectURL: s.publicURL(r.Context(), r) + "/api/v1/auth/oidc/callback", Scopes: cfg.Scopes}
	token, err := oauthCfg.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		writeError(w, 401, "OIDC_EXCHANGE_FAILED", err.Error())
		return
	}
	rawID, ok := token.Extra("id_token").(string)
	if !ok {
		writeError(w, 401, "OIDC_TOKEN_MISSING", "provider did not return an ID token")
		return
	}
	idToken, err := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}).Verify(r.Context(), rawID)
	if err != nil {
		writeError(w, 401, "OIDC_TOKEN_INVALID", err.Error())
		return
	}
	claims := map[string]any{}
	if err := idToken.Claims(&claims); err != nil {
		writeError(w, 401, "OIDC_CLAIMS_INVALID", err.Error())
		return
	}
	email := claimString(claims, cfg.ClaimEmail, "email")
	name := claimString(claims, cfg.ClaimName, "name")
	dept := claimString(claims, cfg.ClaimDepartment, "department")
	org := claimString(claims, cfg.ClaimOrganization, "organization")
	if email == "" {
		writeError(w, 401, "OIDC_EMAIL_MISSING", "configured email claim is empty")
		return
	}
	if name == "" {
		name = email
	}
	var userID uuid.UUID
	err = s.DB.QueryRow(r.Context(), `INSERT INTO users(email,display_name,department,organization_name,role,oidc_subject) VALUES(lower($1),$2,$3,$4,'viewer',$5) ON CONFLICT(email) DO UPDATE SET display_name=excluded.display_name,department=excluded.department,organization_name=excluded.organization_name,oidc_subject=excluded.oidc_subject,updated_at=now() RETURNING id`, email, name, dept, org, idToken.Subject).Scan(&userID)
	if err != nil {
		writeError(w, 500, "OIDC_USER_FAILED", err.Error())
		return
	}
	session, err := s.Auth.CreateSession(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "SESSION_FAILED", err.Error())
		return
	}
	auth.SetSessionCookie(w, session, s.requestSecure(r))
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *Server) audit(ctx context.Context, p *auth.Principal, action, resourceType, resourceID string, detail any, ip string) {
	var actor any
	if p != nil {
		actor = p.ID
	}
	if detail == nil {
		detail = map[string]any{}
	}
	body, _ := json.Marshal(detail)
	_, _ = s.DB.Exec(ctx, `INSERT INTO audit_logs(actor_id,action,resource_type,resource_id,detail,client_ip) VALUES($1,$2,$3,$4,$5,$6)`, actor, action, resourceType, resourceID, body, nullableString(ip))
}
func nullableString(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return v
}

// Compile-time assertions for dependencies whose concrete errors are intentionally hidden from clients.
var _ = fmt.Sprintf
var _ = pgx.ErrNoRows
