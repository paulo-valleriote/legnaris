package aggregates

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"legnaris/backend/internal/platform/ratelimit"
)

const (
	PathPrefix = "/internal/analytics/"

	TokenHeader = "X-Analytics-Token"

	contentTypeJSON = "application/json"

	defaultRateLimit  = 60
	defaultRateWindow = time.Minute
	defaultCacheTTL   = 60 * time.Second

	failedTokenLimit = 10
)

var errInvalidRequest = errors.New("invalid analytics aggregate request")

type Question string

const (
	QuestionActivation Question = "activation"
	QuestionAdoption   Question = "adoption"
	QuestionGeneration Question = "generation"
	QuestionQuota      Question = "quota"
	QuestionRetention  Question = "retention"
	QuestionCampaign   Question = "campaign"
)

type Window string

const (
	Window24h       Window = "24h"
	Window7d        Window = "7d"
	Window28d       Window = "28d"
	WindowRetention Window = "12mo"
)

type questionSpec struct {
	defaultWindow Window
	windows       []Window
	allowPlan     bool
	fixedWindow   bool
}

var questionSpecs = map[Question]questionSpec{
	QuestionActivation: {defaultWindow: Window24h, windows: []Window{Window24h, Window7d, Window28d}, allowPlan: true},
	QuestionAdoption:   {defaultWindow: Window7d, windows: []Window{Window7d, Window28d}, allowPlan: true},
	QuestionGeneration: {defaultWindow: Window7d, windows: []Window{Window7d, Window28d}},
	QuestionQuota:      {defaultWindow: Window7d, windows: []Window{Window7d, Window28d}, allowPlan: true},
	QuestionRetention:  {defaultWindow: WindowRetention, windows: []Window{WindowRetention, Window24h, Window7d, Window28d}, fixedWindow: true},
	QuestionCampaign:   {defaultWindow: Window7d, windows: []Window{Window7d, Window28d}},
}

type Request struct {
	Question Question
	Window   Window
	Plan     string
	Now      time.Time
}

func (r Request) cacheKey() string {
	return string(r.Question) + "|" + string(r.Window) + "|" + r.Plan
}

func (w Window) start(now time.Time) time.Time {
	switch w {
	case Window24h:
		return now.Add(-24 * time.Hour)
	case Window28d:
		return now.Add(-28 * 24 * time.Hour)
	case Window7d, WindowRetention:
		return now.Add(-7 * 24 * time.Hour)
	default:
		return now
	}
}

type Querier interface {
	Query(ctx context.Context, request Request) (any, error)
}

type Options struct {
	Token      string
	RateLimit  int
	RateWindow time.Duration
	CacheTTL   time.Duration
	Now        func() time.Time
}

type Handler struct {
	store    Querier
	token    string
	limiter  *ratelimit.Limiter
	failures *ratelimit.Limiter
	gate     sync.Mutex
	cache    *responseCache
	now      func() time.Time
}

func NewHandler(store Querier, options Options) *Handler {
	now := options.Now
	if now == nil {
		now = time.Now
	}
	rateLimit := options.RateLimit
	if rateLimit <= 0 {
		rateLimit = defaultRateLimit
	}
	rateWindow := options.RateWindow
	if rateWindow <= 0 {
		rateWindow = defaultRateWindow
	}
	cacheTTL := options.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = defaultCacheTTL
	}
	return &Handler{
		store:    store,
		token:    options.Token,
		limiter:  ratelimit.New(rateLimit, rateWindow, now),
		failures: ratelimit.New(failedTokenLimit, rateWindow, now),
		cache:    newResponseCache(cacheTTL),
		now:      now,
	}
}

func (h *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if h.token == "" {
		http.NotFound(writer, request)
		return
	}
	switch allowed, retryAfter := h.admit(request); {
	case retryAfter > 0:
		writeThrottled(writer, retryAfter)
		return
	case !allowed:
		http.NotFound(writer, request)
		return
	}
	if request.Method != http.MethodGet {
		writer.Header().Set("Allow", http.MethodGet)
		writeError(writer, http.StatusMethodNotAllowed)
		return
	}

	question, ok := questionFromPath(request.URL.Path)
	if !ok {
		http.NotFound(writer, request)
		return
	}

	now := h.now().UTC()
	parsed, err := parseRequest(question, request.URL.Query(), now)
	if err != nil {
		writeError(writer, http.StatusBadRequest)
		return
	}

	if allowed, retryAfter := h.limiter.Allow("aggregates", now); !allowed {
		writeThrottled(writer, retryAfter)
		return
	}

	if body, found := h.cache.get(parsed.cacheKey(), now); found {
		writeJSON(writer, http.StatusOK, body)
		return
	}

	result, err := h.store.Query(request.Context(), parsed)
	if err != nil {
		writeError(writer, http.StatusInternalServerError)
		return
	}
	body, err := json.Marshal(result)
	if err != nil {
		writeError(writer, http.StatusInternalServerError)
		return
	}
	h.cache.set(parsed.cacheKey(), body, now)
	writeJSON(writer, http.StatusOK, body)
}

func (h *Handler) admit(request *http.Request) (bool, time.Duration) {
	h.gate.Lock()
	defer h.gate.Unlock()

	source, now := sourceAddress(request), h.now()
	if exhausted, retryAfter := h.failures.Exhausted(source, now); exhausted {
		return false, retryAfter
	}
	if h.authorized(request) {
		return true, 0
	}
	h.failures.Allow(source, now)
	return false, 0
}

func (h *Handler) authorized(request *http.Request) bool {
	got := request.Header.Get(TokenHeader)
	return subtle.ConstantTimeCompare([]byte(got), []byte(h.token)) == 1
}

func sourceAddress(request *http.Request) string {
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil {
		return request.RemoteAddr
	}
	return host
}

func writeThrottled(writer http.ResponseWriter, retryAfter time.Duration) {
	writer.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds(retryAfter)))
	writeError(writer, http.StatusTooManyRequests)
}

func questionFromPath(path string) (Question, bool) {
	rest, found := strings.CutPrefix(path, PathPrefix)
	if !found || rest == "" || strings.Contains(rest, "/") {
		return "", false
	}
	question := Question(rest)
	if _, ok := questionSpecs[question]; !ok {
		return "", false
	}
	return question, true
}

func parseRequest(question Question, values url.Values, now time.Time) (Request, error) {
	spec, ok := questionSpecs[question]
	if !ok {
		return Request{}, errInvalidRequest
	}
	for key := range values {
		if key != "window" && key != fieldPlan {
			return Request{}, errInvalidRequest
		}
	}

	request := Request{Question: question, Window: spec.defaultWindow, Now: now}
	window, hasWindow, err := singleValue(values, "window")
	if err != nil {
		return Request{}, err
	}
	if hasWindow {
		candidate := Window(window)
		if !slices.Contains(spec.windows, candidate) {
			return Request{}, errInvalidRequest
		}
		if !spec.fixedWindow {
			request.Window = candidate
		}
	}

	plan, hasPlan, err := singleValue(values, "plan")
	if err != nil {
		return Request{}, err
	}
	if hasPlan {
		if !spec.allowPlan || (plan != "free" && plan != "paid") {
			return Request{}, errInvalidRequest
		}
		request.Plan = plan
	}
	return request, nil
}

func singleValue(values url.Values, key string) (string, bool, error) {
	raw, found := values[key]
	if !found {
		return "", false, nil
	}
	if len(raw) != 1 || raw[0] == "" {
		return "", false, errInvalidRequest
	}
	return raw[0], true, nil
}

func retryAfterSeconds(after time.Duration) int {
	seconds := int(after / time.Second)
	if after%time.Second != 0 {
		seconds++
	}
	if seconds < 1 {
		return 1
	}
	return seconds
}

func writeError(writer http.ResponseWriter, status int) {
	body := []byte(`{"error":"request failed"}`)
	if status == http.StatusBadRequest {
		body = []byte(`{"error":"invalid request"}`)
	}
	writeJSON(writer, status, body)
}

func writeJSON(writer http.ResponseWriter, status int, body []byte) {
	writer.Header().Set("Content-Type", contentTypeJSON)
	writer.WriteHeader(status)
	_, _ = writer.Write(body)
}
