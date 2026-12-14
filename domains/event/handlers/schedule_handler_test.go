package handlers_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/yugo412/schedule-core/app"
	"github.com/yugo412/schedule-core/config"
	"github.com/yugo412/schedule-core/domains/event"
	"github.com/yugo412/schedule-core/domains/event/models"
	"github.com/yugo412/schedule-core/integrations/meilisearch"
)

type fakeMeilisearch struct {
	path     string
	auth     string
	body     map[string]any
	status   int
	response any
}

func (f *fakeMeilisearch) handle(
	w http.ResponseWriter,
	r *http.Request,
) {
	f.path = r.URL.Path
	f.auth = r.Header.Get("Authorization")

	body, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(body, &f.body)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(f.status)

	_ = json.NewEncoder(w).Encode(f.response)
}

func newConfig() *config.Config {
	return &config.Config{
		MainUrl:           "https://schedules.run",
		RedirectBaseUrl:   "https://jadwallari.com",
		MeilisearchIndex:  "schedules",
		MeilisearchPrefix: "test_",
		ApiTimezone:       "Asia/Jakarta",
		ApiPerPage:        20,
		ApiMaxPerPage:     100,
		ApiCorsOrigins:    []string{"https://schedules.run"},
		ApiRateLimit:      1000,
	}
}

func newRouter(
	cfg *config.Config,
	client *meilisearch.Client,
) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	application := &app.App{
		Config:      cfg,
		Logger:      logger,
		Meilisearch: client,
	}

	router := chi.NewRouter()
	router.Route("/v1", event.APIRoutes(application))

	return router
}

func setup(
	t *testing.T,
	cfg *config.Config,
) (http.Handler, *fakeMeilisearch) {
	t.Helper()

	fake := &fakeMeilisearch{
		status:   http.StatusOK,
		response: defaultResponse(),
	}

	server := httptest.NewServer(http.HandlerFunc(fake.handle))
	t.Cleanup(server.Close)

	client := meilisearch.NewClient(server.URL, "secret")

	return newRouter(cfg, client), fake
}

func defaultResponse() map[string]any {
	return map[string]any{
		"hits": []any{
			map[string]any{
				"slug":             "wilis-run",
				"title":            "Wilis Run",
				"badge":            "verified",
				"types":            []string{"Race"},
				"distances":        []string{"5K", "10K"},
				"started_at":       "2026-05-01T00:00:00Z",
				"finished_at":      nil,
				"local_started_at": "1 Mei 2026",
				"date": map[string]string{
					"day":   "01",
					"month": "Mei",
					"year":  "2026",
				},
				"is_virtual":       false,
				"venue":            "Alun-alun",
				"city":             "Kabupaten Blitar",
				"region":           "Jawa Timur",
				"organizer":        []string{"Blitar Runner"},
				"has_registration": true,
				"_formatted": map[string]any{
					"title": "<mark>Wilis</mark> Run",
				},
			},
		},
		"estimatedTotalHits": 1,
		"facetDistribution": map[string]any{
			"region": map[string]any{"Jawa Timur": 1},
			"types":  map[string]any{"Race": 1},
		},
	}
}

func get(
	t *testing.T,
	router http.Handler,
	target string,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, target, nil)
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func filterValues(t *testing.T, body map[string]any) []string {
	t.Helper()

	raw, ok := body["filter"].([]any)
	if !ok {
		t.Fatalf("filter is not an array: %#v", body["filter"])
	}

	values := make([]string, 0, len(raw))
	for _, value := range raw {
		text, ok := value.(string)
		if !ok {
			t.Fatalf("filter value is not a string: %#v", value)
		}

		values = append(values, text)
	}

	return values
}

func decode(
	t *testing.T,
	body []byte,
) (models.SearchResult, map[string]any) {
	t.Helper()

	var result models.SearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("failed to decode result: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatalf("failed to decode raw result: %v", err)
	}

	return result, raw
}

func TestListDefaults(t *testing.T) {
	router, fake := setup(t, newConfig())

	recorder := get(t, router, "/v1/schedules", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}

	if fake.path != "/indexes/test_schedules/search" {
		t.Errorf("unexpected path: %s", fake.path)
	}

	if fake.auth != "Bearer secret" {
		t.Errorf("unexpected authorization: %s", fake.auth)
	}

	if fake.body["limit"] != float64(20) {
		t.Errorf("unexpected limit: %#v", fake.body["limit"])
	}

	if fake.body["offset"] != float64(0) {
		t.Errorf("unexpected offset: %#v", fake.body["offset"])
	}

	if _, ok := fake.body["q"]; ok {
		t.Errorf("q should be omitted for a listing request")
	}

	sort, ok := fake.body["sort"].([]any)
	if !ok || len(sort) != 1 || sort[0] != "started_at:asc" {
		t.Errorf("unexpected sort: %#v", fake.body["sort"])
	}

	location, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(location)
	from := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		0,
		0,
		0,
		0,
		location,
	).UTC()

	filters := filterValues(t, fake.body)
	if filters[0] != fmt.Sprintf(`started_at >= %q`, from.Format(time.RFC3339)) {
		t.Errorf("unexpected from filter: %s", filters[0])
	}

	result, raw := decode(t, recorder.Body.Bytes())

	if len(result.Data) != 1 {
		t.Fatalf("expected one item, got %d", len(result.Data))
	}

	item := result.Data[0]
	if item.URL != "https://schedules.run/event/wilis-run" {
		t.Errorf("unexpected url: %s", item.URL)
	}

	if item.RegistrationURL == nil ||
		*item.RegistrationURL != "https://jadwallari.com/official/wilis-run" {
		t.Errorf("unexpected registration url: %#v", item.RegistrationURL)
	}

	if item.Highlight != nil {
		t.Errorf("highlight should be omitted without q")
	}

	if item.Venue == nil || *item.Venue != "Alun-alun" {
		t.Errorf("unexpected venue: %#v", item.Venue)
	}

	data, ok := raw["data"].([]any)
	if !ok || len(data) != 1 {
		t.Fatalf("unexpected data: %#v", raw["data"])
	}

	itemRaw, ok := data[0].(map[string]any)
	if !ok {
		t.Fatalf("unexpected item: %#v", data[0])
	}

	if _, ok := itemRaw["id"]; ok {
		t.Errorf("id must not be exposed")
	}

	if _, ok := raw["facets"]; ok {
		t.Errorf("facets should be omitted unless requested")
	}

	if result.Meta.Total != 1 ||
		result.Meta.Page != 1 ||
		result.Meta.PerPage != 20 ||
		result.Meta.TotalPages != 1 ||
		result.Meta.HasMore {
		t.Errorf("unexpected meta: %#v", result.Meta)
	}
}

func TestListSearchAndFilters(t *testing.T) {
	router, fake := setup(t, newConfig())

	query := url.Values{}
	query.Set("q", "wilis")
	query.Add("region", "Jawa Timur")
	query.Add("type", "Race")
	query.Add("badge", "verified")
	query.Set("virtual", "false")
	query.Set("distance", "21.1")
	query.Set("sort", "date_desc")
	query.Set("page", "2")
	query.Set("per_page", "10")
	query.Set("facets", "region,types")

	recorder := get(
		t,
		router,
		"/v1/schedules?"+query.Encode(),
		nil,
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}

	if fake.body["q"] != "wilis" {
		t.Errorf("unexpected q: %#v", fake.body["q"])
	}

	if fake.body["limit"] != float64(10) {
		t.Errorf("unexpected limit: %#v", fake.body["limit"])
	}

	if fake.body["offset"] != float64(10) {
		t.Errorf("unexpected offset: %#v", fake.body["offset"])
	}

	sort, ok := fake.body["sort"].([]any)
	if !ok || len(sort) != 1 || sort[0] != "started_at:desc" {
		t.Errorf("unexpected sort: %#v", fake.body["sort"])
	}

	facets, ok := fake.body["facets"].([]any)
	if !ok || len(facets) != 2 ||
		facets[0] != "region" || facets[1] != "types" {
		t.Errorf("unexpected facets: %#v", fake.body["facets"])
	}

	filters := strings.Join(filterValues(t, fake.body), " AND ")
	expectedFilters := []string{
		`region = "Jawa Timur"`,
		`types = "Race"`,
		`badge = "verified"`,
		`is_virtual = false`,
		`(distances = "21.1K" OR distances = "21K")`,
	}

	for _, expected := range expectedFilters {
		if !strings.Contains(filters, expected) {
			t.Errorf("missing filter %q in %q", expected, filters)
		}
	}

	result, _ := decode(t, recorder.Body.Bytes())
	item := result.Data[0]

	if item.Highlight == nil || item.Highlight.Title != "<mark>Wilis</mark> Run" {
		t.Errorf("unexpected highlight: %#v", item.Highlight)
	}

	if result.Meta.Page != 2 || result.Meta.PerPage != 10 {
		t.Errorf("unexpected meta: %#v", result.Meta)
	}

	if result.Facets["region"]["Jawa Timur"] != 1 {
		t.Errorf("unexpected facets: %#v", result.Facets)
	}
}

func TestListDateBoundaries(t *testing.T) {
	router, fake := setup(t, newConfig())

	recorder := get(
		t,
		router,
		"/v1/schedules?from=2026-05-01&to=2026-05-02",
		nil,
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}

	filters := filterValues(t, fake.body)
	joined := strings.Join(filters, " AND ")

	if !strings.Contains(
		joined,
		`started_at >= "2026-04-30T17:00:00Z"`,
	) {
		t.Errorf("unexpected from filter: %s", joined)
	}

	if !strings.Contains(
		joined,
		`started_at <= "2026-05-02T16:59:59Z"`,
	) {
		t.Errorf("unexpected to filter: %s", joined)
	}
}

func TestListValidation(t *testing.T) {
	router, _ := setup(t, newConfig())

	cases := []string{
		"from=bad",
		"to=bad",
		"to=2026-01-01&from=2026-02-01",
		"sort=bad",
		"badge=nope",
		"page=0",
		"per_page=0",
		"distance=-1",
		"distance=bad",
		"virtual=maybe",
		"facets=foo",
		"q=" + strings.Repeat("a", 101),
	}

	for _, testCase := range cases {
		recorder := get(
			t,
			router,
			"/v1/schedules?"+testCase,
			nil,
		)

		if recorder.Code != http.StatusBadRequest {
			t.Errorf(
				"%s: expected 400, got %d: %s",
				testCase,
				recorder.Code,
				recorder.Body,
			)

			continue
		}

		var body struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}

		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Errorf("%s: invalid error body: %v", testCase, err)
			continue
		}

		if body.Error.Code != "invalid_parameter" {
			t.Errorf(
				"%s: unexpected error code: %s",
				testCase,
				body.Error.Code,
			)
		}
	}
}

func TestListPerPageIsClamped(t *testing.T) {
	router, fake := setup(t, newConfig())

	recorder := get(
		t,
		router,
		"/v1/schedules?per_page=500",
		nil,
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}

	if fake.body["limit"] != float64(100) {
		t.Errorf("unexpected limit: %#v", fake.body["limit"])
	}
}

func TestListSearchUnavailable(t *testing.T) {
	cfg := newConfig()
	router := newRouter(cfg, nil)

	recorder := get(t, router, "/v1/schedules", nil)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", recorder.Code, recorder.Body)
	}
}

func TestListMeilisearchError(t *testing.T) {
	router, fake := setup(t, newConfig())
	fake.status = http.StatusInternalServerError
	fake.response = map[string]any{"message": "boom"}

	recorder := get(t, router, "/v1/schedules", nil)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", recorder.Code, recorder.Body)
	}
}

func TestCORS(t *testing.T) {
	router, _ := setup(t, newConfig())

	allowed := get(t, router, "/v1/schedules", map[string]string{
		"Origin": "https://schedules.run",
	})
	if allowed.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", allowed.Code)
	}

	if allowed.Header().Get("Access-Control-Allow-Origin") !=
		"https://schedules.run" {
		t.Errorf(
			"unexpected allow origin: %s",
			allowed.Header().Get("Access-Control-Allow-Origin"),
		)
	}

	disallowed := get(t, router, "/v1/schedules", map[string]string{
		"Origin": "https://example.com",
	})
	if disallowed.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("origin should not be allowed")
	}

	preflightRequest := httptest.NewRequest(
		http.MethodOptions,
		"/v1/schedules",
		nil,
	)
	preflightRequest.Header.Set("Origin", "https://schedules.run")

	preflight := httptest.NewRecorder()
	router.ServeHTTP(preflight, preflightRequest)

	if preflight.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", preflight.Code)
	}

	if preflight.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Errorf("missing allow methods header")
	}
}

func TestRateLimit(t *testing.T) {
	cfg := newConfig()
	cfg.ApiRateLimit = 1

	router, _ := setup(t, cfg)

	first := get(t, router, "/v1/schedules", nil)
	if first.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", first.Code)
	}

	second := get(t, router, "/v1/schedules", nil)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", second.Code)
	}

	if second.Header().Get("Retry-After") == "" {
		t.Errorf("missing retry-after header")
	}
}
