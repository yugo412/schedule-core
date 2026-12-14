package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/yugo412/schedule-core/app"
	"github.com/yugo412/schedule-core/domains/event/models"
	"github.com/yugo412/schedule-core/domains/event/services"
	"github.com/yugo412/schedule-core/internal/api"
)

const (
	defaultSortDirection = "date_asc"
	relevanceSort        = "relevance"
	maximumQueryLength   = 100
)

var allowedBadges = map[string]bool{
	"unverified": true,
	"verified":   true,
	"suspected":  true,
	"scam":       true,
	"official":   true,
	"canceled":   true,
}

var allowedFacets = map[string]bool{
	"region":     true,
	"types":      true,
	"badge":      true,
	"is_virtual": true,
}

type ScheduleHandler struct {
	app           *app.App
	service       *services.ScheduleSearchService
	detailService *services.ScheduleDetailService
	location      *time.Location
}

func NewScheduleHandler(
	app *app.App,
	service *services.ScheduleSearchService,
	detailService *services.ScheduleDetailService,
) *ScheduleHandler {
	location, err := time.LoadLocation(app.Config.ApiTimezone)
	if err != nil {
		location = time.UTC
	}

	return &ScheduleHandler{
		app:           app,
		service:       service,
		detailService: detailService,
		location:      location,
	}
}

func (h *ScheduleHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := h.parseFilter(r)
	if err != nil {
		api.Error(
			w,
			http.StatusBadRequest,
			"invalid_parameter",
			err.Error(),
		)

		return
	}

	result, err := h.service.Search(r.Context(), filter)
	if err != nil {
		h.app.Logger.Error("failed to search schedules", "error", err)

		api.Error(
			w,
			http.StatusServiceUnavailable,
			"search_unavailable",
			"Search is temporarily unavailable",
		)

		return
	}

	w.Header().Set(
		"Cache-Control",
		"public, max-age=30, stale-while-revalidate=60",
	)

	api.JSON(w, http.StatusOK, result)
}

func (h *ScheduleHandler) Show(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))

	if slug == "" || len(slug) > 255 {
		api.Error(
			w,
			http.StatusBadRequest,
			"invalid_parameter",
			"slug is invalid",
		)

		return
	}

	if h.app.DB == nil || h.detailService == nil {
		api.Error(
			w,
			http.StatusServiceUnavailable,
			"detail_unavailable",
			"Schedule detail is temporarily unavailable",
		)

		return
	}

	detail, err := h.detailService.Detail(r.Context(), slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(
				w,
				http.StatusNotFound,
				"not_found",
				"Schedule not found",
			)

			return
		}

		h.app.Logger.Error(
			"failed to load schedule detail",
			"slug", slug,
			"error", err,
		)

		api.Error(
			w,
			http.StatusServiceUnavailable,
			"detail_unavailable",
			"Schedule detail is temporarily unavailable",
		)

		return
	}

	w.Header().Set(
		"Cache-Control",
		"public, max-age=30, stale-while-revalidate=60",
	)

	api.JSON(w, http.StatusOK, detail)
}

func (h *ScheduleHandler) parseFilter(
	r *http.Request,
) (models.SearchFilter, error) {
	query := r.URL.Query()

	keyword := strings.TrimSpace(query.Get("q"))
	if utf8.RuneCountInString(keyword) > maximumQueryLength {
		return models.SearchFilter{}, fmt.Errorf(
			"q must be at most %d characters",
			maximumQueryLength,
		)
	}

	from, err := h.from(query.Get("from"))
	if err != nil {
		return models.SearchFilter{}, err
	}

	to, err := h.to(query.Get("to"))
	if err != nil {
		return models.SearchFilter{}, err
	}

	if to != nil && to.Before(from) {
		return models.SearchFilter{}, fmt.Errorf(
			"to must be on or after from",
		)
	}

	badges, err := h.badges(query["badge"])
	if err != nil {
		return models.SearchFilter{}, err
	}

	virtual, err := h.virtual(query.Get("virtual"))
	if err != nil {
		return models.SearchFilter{}, err
	}

	distances, err := h.distances(query.Get("distance"))
	if err != nil {
		return models.SearchFilter{}, err
	}

	order, err := h.sort(query.Get("sort"), keyword)
	if err != nil {
		return models.SearchFilter{}, err
	}

	page, err := h.page(query.Get("page"))
	if err != nil {
		return models.SearchFilter{}, err
	}

	perPage, err := h.perPage(query.Get("per_page"))
	if err != nil {
		return models.SearchFilter{}, err
	}

	facets, err := h.facets(query.Get("facets"))
	if err != nil {
		return models.SearchFilter{}, err
	}

	return models.SearchFilter{
		Query:     keyword,
		From:      from,
		To:        to,
		Regions:   cleanValues(query["region"]),
		Cities:    cleanValues(query["city"]),
		Types:     cleanValues(query["type"]),
		Badges:    badges,
		Virtual:   virtual,
		Distances: distances,
		Sort:      order,
		Page:      page,
		PerPage:   perPage,
		Facets:    facets,
	}, nil
}

func (h *ScheduleHandler) from(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		now := time.Now().In(h.location)

		return time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			0,
			0,
			0,
			0,
			h.location,
		), nil
	}

	parsed, err := time.ParseInLocation("2006-01-02", value, h.location)
	if err != nil {
		return time.Time{}, fmt.Errorf("from must use YYYY-MM-DD")
	}

	return parsed, nil
}

func (h *ScheduleHandler) to(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parsed, err := time.ParseInLocation("2006-01-02", value, h.location)
	if err != nil {
		return nil, fmt.Errorf("to must use YYYY-MM-DD")
	}

	endOfDay := parsed.AddDate(0, 0, 1).Add(-time.Second)

	return &endOfDay, nil
}

func (h *ScheduleHandler) badges(values []string) ([]string, error) {
	badges := cleanValues(values)

	for _, badge := range badges {
		if !allowedBadges[badge] {
			return nil, fmt.Errorf("badge %q is not supported", badge)
		}
	}

	return badges, nil
}

func (h *ScheduleHandler) virtual(value string) (*bool, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, fmt.Errorf("virtual must be true or false")
	}

	return &parsed, nil
}

func (h *ScheduleHandler) distances(value string) ([]string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	kilometers, err := strconv.ParseFloat(value, 64)
	if err != nil || kilometers < 0 {
		return nil, fmt.Errorf(
			"distance must be a positive number of kilometers",
		)
	}

	return distanceLabels(kilometers), nil
}

func (h *ScheduleHandler) sort(
	value, keyword string,
) (string, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		if keyword != "" {
			return relevanceSort, nil
		}

		return defaultSortDirection, nil
	}

	switch value {
	case "date_asc", "date_desc", relevanceSort:
		return value, nil
	default:
		return "", fmt.Errorf(
			"sort must be date_asc, date_desc, or relevance",
		)
	}
}

func (h *ScheduleHandler) page(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 1, nil
	}

	page, err := strconv.Atoi(value)
	if err != nil || page < 1 {
		return 0, fmt.Errorf("page must be a positive integer")
	}

	return page, nil
}

func (h *ScheduleHandler) perPage(value string) (int, error) {
	value = strings.TrimSpace(value)

	perPage := h.app.Config.ApiPerPage
	if perPage < 1 {
		perPage = 20
	}

	if value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			return 0, fmt.Errorf(
				"per_page must be a positive integer",
			)
		}

		perPage = parsed
	}

	maxPerPage := h.app.Config.ApiMaxPerPage
	if maxPerPage > 0 && perPage > maxPerPage {
		perPage = maxPerPage
	}

	return perPage, nil
}

func (h *ScheduleHandler) facets(value string) ([]string, error) {
	facets := cleanValues(strings.Split(value, ","))

	for _, facet := range facets {
		if !allowedFacets[facet] {
			return nil, fmt.Errorf("facet %q is not supported", facet)
		}
	}

	return facets, nil
}

func distanceLabels(kilometers float64) []string {
	labels := make(map[string]bool, 2)

	for _, value := range []float64{kilometers, math.Round(kilometers)} {
		label := strconv.FormatFloat(value, 'f', 1, 64)
		label = strings.TrimRight(label, "0")
		label = strings.TrimRight(label, ".")

		labels[label+"K"] = true
	}

	values := make([]string, 0, len(labels))
	for label := range labels {
		values = append(values, label)
	}

	sort.Strings(values)

	return values
}

func cleanValues(values []string) []string {
	cleaned := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			cleaned = append(cleaned, value)
		}
	}

	return cleaned
}
