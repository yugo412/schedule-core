package meilisearch

type SearchParams struct {
	Query                 string   `json:"q,omitempty"`
	Filter                []string `json:"filter,omitempty"`
	Facets                []string `json:"facets,omitempty"`
	AttributesToHighlight []string `json:"attributesToHighlight,omitempty"`
	AttributesToRetrieve  []string `json:"attributesToRetrieve,omitempty"`
	HighlightPreTag       string   `json:"highlightPreTag,omitempty"`
	HighlightPostTag      string   `json:"highlightPostTag,omitempty"`
	Sort                  []string `json:"sort,omitempty"`
	Limit                 int      `json:"limit"`
	Offset                int      `json:"offset"`
}

type SearchResponse struct {
	Hits               []Hit                     `json:"hits"`
	EstimatedTotalHits int                       `json:"estimatedTotalHits"`
	FacetDistribution  map[string]map[string]int `json:"facetDistribution"`
	ProcessingTimeMs   int                       `json:"processingTimeMs"`
}

type Hit struct {
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	Badge           string     `json:"badge"`
	Types           []string   `json:"types"`
	Distances       []string   `json:"distances"`
	StartedAt       string     `json:"started_at"`
	FinishedAt      *string    `json:"finished_at"`
	LocalStartedAt  string     `json:"local_started_at"`
	Date            Date       `json:"date"`
	IsVirtual       bool       `json:"is_virtual"`
	Venue           string     `json:"venue"`
	City            *string    `json:"city"`
	Region          *string    `json:"region"`
	Organizer       []string   `json:"organizer"`
	HasRegistration bool       `json:"has_registration"`
	Formatted       *Formatted `json:"_formatted"`
}

type Date struct {
	Day   string `json:"day"`
	Month string `json:"month"`
	Year  string `json:"year"`
}

type Formatted struct {
	Title  string   `json:"title"`
	Venue  string   `json:"venue"`
	City   string   `json:"city"`
	Region string   `json:"region"`
	Types  []string `json:"types"`
}
