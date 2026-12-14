package handlers_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/vinovest/sqlx"
	_ "modernc.org/sqlite"

	"github.com/yugo412/schedule-core/app"
	"github.com/yugo412/schedule-core/domains/event"
	"github.com/yugo412/schedule-core/domains/event/models"
)

func setupDetailDB(t *testing.T) *sqlx.DB {
	t.Helper()

	db, err := sqlx.Connect("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = db.Close()
	})

	schema := `
	CREATE TABLE schedules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		slug TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		categories TEXT NOT NULL,
		started_at TEXT NOT NULL,
		finished_at TEXT,
		registration_opened_at TEXT,
		is_virtual INTEGER NOT NULL DEFAULT 0,
		location TEXT,
		url TEXT,
		badge TEXT NOT NULL DEFAULT 'unverified',
		deleted_at TEXT
	);

	CREATE TABLE places (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		schedule_id INTEGER NOT NULL,
		district_id INTEGER NOT NULL,
		venue_id INTEGER,
		type TEXT NOT NULL DEFAULT 'start'
	);

	CREATE TABLE venues (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL
	);

	CREATE TABLE districts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		region_id INTEGER NOT NULL,
		name TEXT NOT NULL
	);

	CREATE TABLE regions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL
	);

	CREATE TABLE types (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL
	);

	CREATE TABLE schedule_type (
		schedule_id INTEGER NOT NULL,
		type_id INTEGER NOT NULL
	);

	CREATE TABLE packages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		schedule_id INTEGER NOT NULL,
		sort INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL,
		price NUMERIC NOT NULL DEFAULT 0,
		price_type TEXT NOT NULL DEFAULT 'normal',
		is_sold INTEGER NOT NULL DEFAULT 0,
		is_hidden INTEGER NOT NULL DEFAULT 0,
		url TEXT,
		started_at TEXT,
		ended_at TEXT,
		quota INTEGER NOT NULL DEFAULT 0
	);
	`

	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}

	fixtures := `
	INSERT INTO schedules (
		id, slug, title, description, categories, started_at,
		finished_at, registration_opened_at, is_virtual, location, url, badge
	) VALUES (
		1, 'wilis-run', 'Wilis Run', 'Deskripsi jadwal lari.',
		'["5K","10K"]', '2026-12-18 22:00:00', '2026-12-19 22:00:00',
		'2026-01-01 00:00:00', 0, NULL,
		'https://example.com/register', 'verified'
	);

	INSERT INTO schedules (
		id, slug, title, description, categories, started_at, is_virtual, badge
	) VALUES (
		2, 'tanpa-registrasi', 'Tanpa Registrasi', 'Tanpa link.',
		'["5K"]', '2026-12-18 22:00:00', 1, 'unverified'
	);

	INSERT INTO venues (id, name) VALUES (1, 'Candi Dadi');
	INSERT INTO regions (id, name) VALUES (1, 'Jawa Timur');
	INSERT INTO districts (id, region_id, name)
		VALUES (1, 1, 'Kabupaten Tulungagung');
	INSERT INTO places (id, schedule_id, district_id, venue_id, type)
		VALUES (1, 1, 1, 1, 'start');

	INSERT INTO types (id, title) VALUES (1, 'Race'), (2, 'Trail Run');
	INSERT INTO schedule_type (schedule_id, type_id) VALUES (1, 1), (1, 2);

	INSERT INTO packages (
		id, schedule_id, sort, title, price, price_type, is_sold,
		is_hidden, url, started_at, ended_at, quota
	) VALUES
		(1, 1, 2, '10K Umum', 350000, 'normal', 0, 0, NULL, NULL, NULL, 0),
		(2, 1, 1, '5K Umum', 250000, 'normal', 0, 0,
			'https://example.com/5k', '2026-01-01 00:00:00',
			'2026-02-01 00:00:00', 100),
		(3, 1, 1, 'Paket Hidden', 100, 'normal', 0, 1, NULL, NULL, NULL, 0);
	`

	if _, err := db.Exec(fixtures); err != nil {
		t.Fatal(err)
	}

	return db
}

func newDetailRouter(t *testing.T) http.Handler {
	t.Helper()

	db := setupDetailDB(t)
	cfg := newConfig()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	application := &app.App{
		Config: cfg,
		Logger: logger,
		DB:     db,
	}

	router := chi.NewRouter()
	router.Route("/v1", event.APIRoutes(application))

	return router
}

func TestShowReturnsScheduleDetail(t *testing.T) {
	router := newDetailRouter(t)

	recorder := get(t, router, "/v1/schedules/wilis-run", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}

	var detail models.ScheduleDetail
	if err := json.Unmarshal(recorder.Body.Bytes(), &detail); err != nil {
		t.Fatalf("failed to decode detail: %v", err)
	}

	if detail.URL != "https://schedules.run/event/wilis-run" {
		t.Errorf("unexpected url: %s", detail.URL)
	}

	if detail.RegistrationURL == nil ||
		*detail.RegistrationURL !=
			"https://jadwallari.com/official/wilis-run" {
		t.Errorf("unexpected registration url: %#v", detail.RegistrationURL)
	}

	if detail.Title != "Wilis Run" {
		t.Errorf("unexpected title: %s", detail.Title)
	}

	if detail.Description != "Deskripsi jadwal lari." {
		t.Errorf("unexpected description: %s", detail.Description)
	}

	if detail.StartedAt != "2026-12-18T22:00:00Z" {
		t.Errorf("unexpected started_at: %s", detail.StartedAt)
	}

	if detail.FinishedAt == nil ||
		*detail.FinishedAt != "2026-12-19T22:00:00Z" {
		t.Errorf("unexpected finished_at: %#v", detail.FinishedAt)
	}

	if detail.RegistrationOpenedAt == nil ||
		*detail.RegistrationOpenedAt != "2026-01-01T00:00:00Z" {
		t.Errorf(
			"unexpected registration_opened_at: %#v",
			detail.RegistrationOpenedAt,
		)
	}

	if detail.LocalStartedAt != "Sabtu, 19 Desember 2026" {
		t.Errorf("unexpected local_started_at: %s", detail.LocalStartedAt)
	}

	if detail.Date.Day != "19" ||
		detail.Date.Month != "Des" ||
		detail.Date.Year != "2026" {
		t.Errorf("unexpected date: %#v", detail.Date)
	}

	if detail.Venue == nil || *detail.Venue != "Candi Dadi" {
		t.Errorf("unexpected venue: %#v", detail.Venue)
	}

	if detail.City == nil || *detail.City != "Kabupaten Tulungagung" {
		t.Errorf("unexpected city: %#v", detail.City)
	}

	if detail.Region == nil || *detail.Region != "Jawa Timur" {
		t.Errorf("unexpected region: %#v", detail.Region)
	}

	if detail.Location == nil ||
		*detail.Location !=
			"Candi Dadi, Kabupaten Tulungagung, Jawa Timur" {
		t.Errorf("unexpected location: %#v", detail.Location)
	}

	if len(detail.Types) != 2 ||
		detail.Types[0] != "Race" ||
		detail.Types[1] != "Trail Run" {
		t.Errorf("unexpected types: %#v", detail.Types)
	}

	if len(detail.Distances) != 2 ||
		detail.Distances[0] != "5K" ||
		detail.Distances[1] != "10K" {
		t.Errorf("unexpected distances: %#v", detail.Distances)
	}

	if len(detail.Packages) != 2 {
		t.Fatalf(
			"expected two visible packages, got %d",
			len(detail.Packages),
		)
	}

	first := detail.Packages[0]
	if first.Title != "5K Umum" || first.Price != 250000 {
		t.Errorf("unexpected first package: %#v", first)
	}

	if first.URL == nil || *first.URL != "https://example.com/5k" {
		t.Errorf("unexpected package url: %#v", first.URL)
	}

	if first.StartedAt == nil ||
		*first.StartedAt != "2026-01-01T00:00:00Z" {
		t.Errorf("unexpected package started_at: %#v", first.StartedAt)
	}

	if first.EndedAt == nil ||
		*first.EndedAt != "2026-02-01T00:00:00Z" {
		t.Errorf("unexpected package ended_at: %#v", first.EndedAt)
	}

	if first.Quota != 100 {
		t.Errorf("unexpected package quota: %d", first.Quota)
	}

	if detail.Packages[1].Title != "10K Umum" ||
		detail.Packages[1].Price != 350000 {
		t.Errorf("unexpected second package: %#v", detail.Packages[1])
	}
}

func TestShowReturnsEmptyCollections(t *testing.T) {
	router := newDetailRouter(t)

	recorder := get(t, router, "/v1/schedules/tanpa-registrasi", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body)
	}

	var detail models.ScheduleDetail
	if err := json.Unmarshal(recorder.Body.Bytes(), &detail); err != nil {
		t.Fatalf("failed to decode detail: %v", err)
	}

	if detail.RegistrationURL != nil {
		t.Errorf(
			"expected no registration url, got %#v",
			detail.RegistrationURL,
		)
	}

	if !detail.IsVirtual {
		t.Errorf("expected a virtual schedule")
	}

	if detail.Location != nil {
		t.Errorf("expected no location, got %#v", detail.Location)
	}

	if len(detail.Types) != 0 {
		t.Errorf("unexpected types: %#v", detail.Types)
	}

	if len(detail.Packages) != 0 {
		t.Errorf("unexpected packages: %#v", detail.Packages)
	}
}

func TestShowReturnsNotFound(t *testing.T) {
	router := newDetailRouter(t)

	recorder := get(t, router, "/v1/schedules/not-found", nil)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", recorder.Code, recorder.Body)
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode error: %v", err)
	}

	if body.Error.Code != "not_found" {
		t.Errorf("unexpected error code: %s", body.Error.Code)
	}
}

func TestShowUnavailableWithoutDatabase(t *testing.T) {
	router := newRouter(newConfig(), nil)

	recorder := get(t, router, "/v1/schedules/wilis-run", nil)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", recorder.Code, recorder.Body)
	}
}
