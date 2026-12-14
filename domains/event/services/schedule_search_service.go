package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/yugo412/schedule-core/config"
	"github.com/yugo412/schedule-core/domains/event/models"
	"github.com/yugo412/schedule-core/integrations/meilisearch"
)

var ErrSearchUnavailable = errors.New("search is not configured")

type ScheduleSearchService struct {
	client *meilisearch.Client
	config *config.Config
}

func NewScheduleSearchService(
	client *meilisearch.Client,
	config *config.Config,
) *ScheduleSearchService {
	return &ScheduleSearchService{
		client: client,
		config: config,
	}
}

func (s *ScheduleSearchService) Search(
	ctx context.Context,
	filter models.SearchFilter,
) (*models.SearchResult, error) {
	if s.client == nil {
		return nil, ErrSearchUnavailable
	}

	response, err := s.client.Search(
		ctx,
		s.indexName(),
		s.searchParams(filter),
	)
	if err != nil {
		return nil, err
	}

	return s.result(filter, response), nil
}

func (s *ScheduleSearchService) indexName() string {
	return s.config.MeilisearchPrefix + s.config.MeilisearchIndex
}

func (s *ScheduleSearchService) searchParams(
	filter models.SearchFilter,
) meilisearch.SearchParams {
	params := meilisearch.SearchParams{
		Query:  filter.Query,
		Filter: s.meilisearchFilter(filter),
		Limit:  filter.PerPage,
		Offset: (filter.Page - 1) * filter.PerPage,
	}

	if filter.Query != "" {
		params.AttributesToHighlight = []string{
			"title",
			"venue",
			"city",
			"region",
			"types",
		}
		params.HighlightPreTag = "<mark>"
		params.HighlightPostTag = "</mark>"
	}

	if len(filter.Facets) > 0 {
		params.Facets = filter.Facets
	}

	switch filter.Sort {
	case "date_asc":
		params.Sort = []string{"started_at:asc"}
	case "date_desc":
		params.Sort = []string{"started_at:desc"}
	}

	return params
}

func (s *ScheduleSearchService) meilisearchFilter(
	filter models.SearchFilter,
) []string {
	parts := []string{
		fmt.Sprintf(
			`started_at >= "%s"`,
			filter.From.UTC().Format(time.RFC3339),
		),
	}

	if filter.To != nil {
		parts = append(parts, fmt.Sprintf(
			`started_at <= "%s"`,
			filter.To.UTC().Format(time.RFC3339),
		))
	}

	if value := orEquals("region", filter.Regions); value != "" {
		parts = append(parts, value)
	}

	if value := orEquals("city", filter.Cities); value != "" {
		parts = append(parts, value)
	}

	if value := orEquals("types", filter.Types); value != "" {
		parts = append(parts, value)
	}

	if value := orEquals("badge", filter.Badges); value != "" {
		parts = append(parts, value)
	}

	if filter.Virtual != nil {
		parts = append(parts, fmt.Sprintf("is_virtual = %t", *filter.Virtual))
	}

	if value := orEquals("distances", filter.Distances); value != "" {
		parts = append(parts, value)
	}

	return parts
}

func (s *ScheduleSearchService) result(
	filter models.SearchFilter,
	response *meilisearch.SearchResponse,
) *models.SearchResult {
	items := make([]models.ScheduleListItem, 0, len(response.Hits))

	for _, hit := range response.Hits {
		items = append(items, s.item(filter, hit))
	}

	total := response.EstimatedTotalHits
	totalPages := 0
	if total > 0 && filter.PerPage > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(filter.PerPage)))
	}

	result := &models.SearchResult{
		Data: items,
		Meta: models.SearchMeta{
			Total:      total,
			Page:       filter.Page,
			PerPage:    filter.PerPage,
			TotalPages: totalPages,
			HasMore: (filter.Page-1)*filter.PerPage+
				len(response.Hits) < total,
			Query: filter.Query,
			Sort:  filter.Sort,
		},
	}

	if len(filter.Facets) > 0 {
		result.Facets = response.FacetDistribution
	}

	return result
}

func (s *ScheduleSearchService) item(
	filter models.SearchFilter,
	hit meilisearch.Hit,
) models.ScheduleListItem {
	item := models.ScheduleListItem{
		URL:            s.canonicalURL(hit.Slug),
		Slug:           hit.Slug,
		Title:          hit.Title,
		Badge:          hit.Badge,
		StartedAt:      hit.StartedAt,
		FinishedAt:     hit.FinishedAt,
		LocalStartedAt: hit.LocalStartedAt,
		Date: models.Date{
			Day:   hit.Date.Day,
			Month: hit.Date.Month,
			Year:  hit.Date.Year,
		},
		IsVirtual: hit.IsVirtual,
		Venue:     stringOrNil(hit.Venue),
		City:      hit.City,
		Region:    hit.Region,
		Types:     nonNil(hit.Types),
		Distances: nonNil(hit.Distances),
	}

	if hit.HasRegistration && hit.Slug != "" {
		registrationURL :=
			strings.TrimRight(s.config.RedirectBaseUrl, "/") +
				"/official/" + hit.Slug
		item.RegistrationURL = &registrationURL
	}

	if filter.Query != "" && hit.Formatted != nil {
		item.Highlight = &models.Highlight{
			Title:  hit.Formatted.Title,
			Venue:  hit.Formatted.Venue,
			City:   hit.Formatted.City,
			Region: hit.Formatted.Region,
			Types:  hit.Formatted.Types,
		}
	}

	return item
}

func (s *ScheduleSearchService) canonicalURL(slug string) string {
	return strings.TrimRight(s.config.MainUrl, "/") + "/event/" + slug
}

func orEquals(attribute string, values []string) string {
	if len(values) == 0 {
		return ""
	}

	conditions := make([]string, 0, len(values))
	for _, value := range values {
		conditions = append(
			conditions,
			attribute+" = "+quoteFilterValue(value),
		)
	}

	if len(conditions) == 1 {
		return conditions[0]
	}

	return "(" + strings.Join(conditions, " OR ") + ")"
}

func quoteFilterValue(value string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
	)

	return `"` + replacer.Replace(value) + `"`
}

func stringOrNil(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return &value
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}
