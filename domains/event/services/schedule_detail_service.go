package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/yugo412/schedule-core/config"
	"github.com/yugo412/schedule-core/domains/event/models"
	"github.com/yugo412/schedule-core/domains/event/repositories"
)

var indonesianWeekdays = [...]string{
	"Minggu",
	"Senin",
	"Selasa",
	"Rabu",
	"Kamis",
	"Jumat",
	"Sabtu",
}

var indonesianMonths = [...]string{
	"Januari",
	"Februari",
	"Maret",
	"April",
	"Mei",
	"Juni",
	"Juli",
	"Agustus",
	"September",
	"Oktober",
	"November",
	"Desember",
}

var indonesianMonthShorts = [...]string{
	"Jan",
	"Feb",
	"Mar",
	"Apr",
	"Mei",
	"Jun",
	"Jul",
	"Agu",
	"Sep",
	"Okt",
	"Nov",
	"Des",
}

type ScheduleDetailService struct {
	repository *repositories.ScheduleRepository
	config     *config.Config
	location   *time.Location
}

func NewScheduleDetailService(
	repository *repositories.ScheduleRepository,
	config *config.Config,
) *ScheduleDetailService {
	location, err := time.LoadLocation(config.ApiTimezone)
	if err != nil {
		location = time.UTC
	}

	return &ScheduleDetailService{
		repository: repository,
		config:     config,
		location:   location,
	}
}

func (s *ScheduleDetailService) Detail(
	ctx context.Context,
	slug string,
) (*models.ScheduleDetail, error) {
	row, err := s.repository.FindDetailBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	types, err := s.repository.TypesByScheduleID(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	packages, err := s.repository.PackagesByScheduleID(ctx, row.ID)
	if err != nil {
		return nil, err
	}

	return s.toDetail(row, types, packages)
}

func (s *ScheduleDetailService) toDetail(
	row *models.ScheduleDetailRow,
	types []string,
	packages []models.SchedulePackageRow,
) (*models.ScheduleDetail, error) {
	startedAt, ok := parseDatabaseTime(row.StartedAt)
	if !ok {
		return nil, fmt.Errorf(
			"invalid started_at for schedule %s",
			row.Slug,
		)
	}

	distances := make([]string, 0)
	if err := json.Unmarshal(
		[]byte(row.Categories),
		&distances,
	); err != nil {
		distances = make([]string, 0)
	}

	local := startedAt.In(s.location)
	localStartedAt := fmt.Sprintf(
		"%s, %d %s %d",
		indonesianWeekdays[local.Weekday()],
		local.Day(),
		indonesianMonths[local.Month()-1],
		local.Year(),
	)
	date := models.Date{
		Day:   fmt.Sprintf("%02d", local.Day()),
		Month: indonesianMonthShorts[local.Month()-1],
		Year:  strconv.Itoa(local.Year()),
	}

	venue := nullableString(row.Venue)
	city := nullableString(row.City)
	region := nullableString(row.Region)

	detail := &models.ScheduleDetail{
		URL:                  s.canonicalURL(row.Slug),
		Slug:                 row.Slug,
		Title:                row.Title,
		Description:          row.Description,
		Badge:                row.Badge,
		StartedAt:            startedAt.UTC().Format(time.RFC3339),
		FinishedAt:           formatNullableTime(row.FinishedAt),
		RegistrationOpenedAt: formatNullableTime(row.RegistrationOpenedAt),
		LocalStartedAt:       localStartedAt,
		Date:                 date,
		IsVirtual:            row.IsVirtual != 0,
		Venue:                venue,
		City:                 city,
		Region:               region,
		Location:             composeLocation(venue, city, region),
		Types:                nonNil(types),
		Distances:            nonNil(distances),
		Packages:             s.packages(packages),
	}

	if row.URL.Valid && strings.TrimSpace(row.URL.String) != "" {
		registrationURL :=
			strings.TrimRight(s.config.RedirectBaseUrl, "/") +
				"/official/" + row.Slug
		detail.RegistrationURL = &registrationURL
	}

	return detail, nil
}

func (s *ScheduleDetailService) packages(
	rows []models.SchedulePackageRow,
) []models.SchedulePackage {
	packages := make([]models.SchedulePackage, 0, len(rows))

	for _, row := range rows {
		packages = append(packages, models.SchedulePackage{
			Title:     row.Title,
			Price:     row.Price,
			PriceType: row.PriceType,
			IsSold:    row.IsSold != 0,
			URL:       nullableString(row.URL),
			StartedAt: formatNullableTime(row.StartedAt),
			EndedAt:   formatNullableTime(row.EndedAt),
			Quota:     row.Quota,
		})
	}

	return packages
}

func (s *ScheduleDetailService) canonicalURL(slug string) string {
	return strings.TrimRight(s.config.MainUrl, "/") + "/event/" + slug
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}

	trimmed := strings.TrimSpace(value.String)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func formatNullableTime(value sql.NullString) *string {
	if !value.Valid || strings.TrimSpace(value.String) == "" {
		return nil
	}

	parsed, ok := parseDatabaseTime(value.String)
	if !ok {
		return nil
	}

	formatted := parsed.UTC().Format(time.RFC3339)

	return &formatted
}

func parseDatabaseTime(value string) (time.Time, bool) {
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04:05.999999",
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
	} {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, true
		}
	}

	return time.Time{}, false
}

func composeLocation(values ...*string) *string {
	parts := make([]string, 0, len(values))

	for _, value := range values {
		if value != nil {
			parts = append(parts, *value)
		}
	}

	if len(parts) == 0 {
		return nil
	}

	location := strings.Join(parts, ", ")

	return &location
}
