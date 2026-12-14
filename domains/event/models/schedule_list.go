package models

import "time"

type SearchFilter struct {
	Query     string
	From      time.Time
	To        *time.Time
	Regions   []string
	Cities    []string
	Types     []string
	Badges    []string
	Virtual   *bool
	Distances []string
	Sort      string
	Page      int
	PerPage   int
	Facets    []string
}

type ScheduleListItem struct {
	URL             string     `json:"url"`
	RegistrationURL *string    `json:"registration_url"`
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	Highlight       *Highlight `json:"highlight,omitempty"`
	Badge           string     `json:"badge"`
	StartedAt       string     `json:"started_at"`
	FinishedAt      *string    `json:"finished_at"`
	LocalStartedAt  string     `json:"local_started_at"`
	Date            Date       `json:"date"`
	IsVirtual       bool       `json:"is_virtual"`
	Venue           *string    `json:"venue"`
	City            *string    `json:"city"`
	Region          *string    `json:"region"`
	Types           []string   `json:"types"`
	Distances       []string   `json:"distances"`
}

type Highlight struct {
	Title  string   `json:"title,omitempty"`
	Venue  string   `json:"venue,omitempty"`
	City   string   `json:"city,omitempty"`
	Region string   `json:"region,omitempty"`
	Types  []string `json:"types,omitempty"`
}

type Date struct {
	Day   string `json:"day"`
	Month string `json:"month"`
	Year  string `json:"year"`
}

type SearchMeta struct {
	Total      int    `json:"total"`
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
	TotalPages int    `json:"total_pages"`
	HasMore    bool   `json:"has_more"`
	Query      string `json:"query,omitempty"`
	Sort       string `json:"sort"`
}

type SearchResult struct {
	Data   []ScheduleListItem        `json:"data"`
	Meta   SearchMeta                `json:"meta"`
	Facets map[string]map[string]int `json:"facets,omitempty"`
}
