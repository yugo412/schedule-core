package models

import "database/sql"

type ScheduleDetail struct {
	URL                  string            `json:"url"`
	RegistrationURL      *string           `json:"registration_url"`
	Slug                 string            `json:"slug"`
	Title                string            `json:"title"`
	Description          string            `json:"description"`
	Badge                string            `json:"badge"`
	StartedAt            string            `json:"started_at"`
	FinishedAt           *string           `json:"finished_at"`
	RegistrationOpenedAt *string           `json:"registration_opened_at"`
	LocalStartedAt       string            `json:"local_started_at"`
	Date                 Date              `json:"date"`
	IsVirtual            bool              `json:"is_virtual"`
	Venue                *string           `json:"venue"`
	City                 *string           `json:"city"`
	Region               *string           `json:"region"`
	Location             *string           `json:"location"`
	Types                []string          `json:"types"`
	Distances            []string          `json:"distances"`
	Packages             []SchedulePackage `json:"packages"`
}

type SchedulePackage struct {
	Title     string  `json:"title"`
	Price     float64 `json:"price"`
	PriceType string  `json:"price_type"`
	IsSold    bool    `json:"is_sold"`
	URL       *string `json:"url"`
	StartedAt *string `json:"started_at"`
	EndedAt   *string `json:"ended_at"`
	Quota     int     `json:"quota"`
}

type ScheduleDetailRow struct {
	ID                   int            `db:"id"`
	Slug                 string         `db:"slug"`
	Title                string         `db:"title"`
	Description          string         `db:"description"`
	Categories           string         `db:"categories"`
	StartedAt            string         `db:"started_at"`
	FinishedAt           sql.NullString `db:"finished_at"`
	RegistrationOpenedAt sql.NullString `db:"registration_opened_at"`
	IsVirtual            int            `db:"is_virtual"`
	Location             sql.NullString `db:"location"`
	URL                  sql.NullString `db:"url"`
	Badge                string         `db:"badge"`
	Venue                sql.NullString `db:"venue"`
	City                 sql.NullString `db:"city"`
	Region               sql.NullString `db:"region"`
}

type SchedulePackageRow struct {
	Title     string         `db:"title"`
	Price     float64        `db:"price"`
	PriceType string         `db:"price_type"`
	IsSold    int            `db:"is_sold"`
	URL       sql.NullString `db:"url"`
	StartedAt sql.NullString `db:"started_at"`
	EndedAt   sql.NullString `db:"ended_at"`
	Quota     int            `db:"quota"`
}
