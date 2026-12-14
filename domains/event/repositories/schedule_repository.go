package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/vinovest/sqlx"
	"github.com/yugo412/schedule-core/domains/event/models"
)

type ScheduleRepository struct {
	Db *sqlx.DB
}

func NewScheduleRepository(db *sqlx.DB) *ScheduleRepository {
	return &ScheduleRepository{
		Db: db,
	}
}

func (r *ScheduleRepository) FindBySlug(ctx context.Context, slug string) (*models.Schedule, error) {
	var row struct {
		Url       sql.NullString `db:"url"`
		Title     string         `db:"title"`
		Slug      string         `db:"slug"`
		StartedAt sql.NullString `db:"started_at"`
	}

	query := `SELECT url, title, slug, started_at FROM schedules where slug = ? LIMIT 1`

	err := r.Db.GetContext(ctx, &row, query, slug)
	if err != nil {
		return nil, err
	}

	return &models.Schedule{
		Slug:      row.Slug,
		Url:       row.Url.String,
		Title:     row.Title,
		StartedAt: parseTime(row.StartedAt),
	}, nil
}

func (r *ScheduleRepository) FindDetailBySlug(
	ctx context.Context,
	slug string,
) (*models.ScheduleDetailRow, error) {
	var row models.ScheduleDetailRow

	query := `
		SELECT
			s.id,
			s.slug,
			s.title,
			s.description,
			s.categories,
			s.started_at,
			s.finished_at,
			s.registration_opened_at,
			s.is_virtual,
			s.location,
			s.url,
			s.badge,
			v.name AS venue,
			d.name AS city,
			r.name AS region
		FROM schedules s
		LEFT JOIN places p ON p.id = (
			SELECT MIN(p2.id)
			FROM places p2
			WHERE p2.schedule_id = s.id
			  AND p2.type = 'start'
		)
		LEFT JOIN venues v ON v.id = p.venue_id
		LEFT JOIN districts d ON d.id = p.district_id
		LEFT JOIN regions r ON r.id = d.region_id
		WHERE s.slug = ?
		  AND s.deleted_at IS NULL
		LIMIT 1
	`

	if err := r.Db.GetContext(ctx, &row, query, slug); err != nil {
		return nil, err
	}

	return &row, nil
}

func (r *ScheduleRepository) TypesByScheduleID(
	ctx context.Context,
	scheduleID int,
) ([]string, error) {
	titles := make([]string, 0)

	query := `
		SELECT t.title
		FROM schedule_type st
		INNER JOIN types t ON t.id = st.type_id
		WHERE st.schedule_id = ?
		ORDER BY t.title
	`

	if err := r.Db.SelectContext(ctx, &titles, query, scheduleID); err != nil {
		return nil, err
	}

	return titles, nil
}

func (r *ScheduleRepository) PackagesByScheduleID(
	ctx context.Context,
	scheduleID int,
) ([]models.SchedulePackageRow, error) {
	rows := make([]models.SchedulePackageRow, 0)

	query := `
		SELECT
			title,
			CAST(price AS REAL) AS price,
			price_type,
			is_sold,
			url,
			started_at,
			ended_at,
			quota
		FROM packages
		WHERE schedule_id = ?
		  AND is_hidden = 0
		ORDER BY is_sold ASC, sort ASC
	`

	if err := r.Db.SelectContext(ctx, &rows, query, scheduleID); err != nil {
		return nil, err
	}

	return rows, nil
}

// parseTime reads the UTC datetime that Laravel stores in the schedules table.
func parseTime(value sql.NullString) *time.Time {
	if !value.Valid || value.String == "" {
		return nil
	}

	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339} {
		parsed, err := time.Parse(layout, value.String)
		if err == nil {
			return &parsed
		}
	}

	return nil
}
