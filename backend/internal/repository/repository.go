package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"babylog/backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

type CreateChildInput struct {
	Name      string
	BirthDate string
	Sex       *string
	Notes     *string
}

func (r *Repository) CreateChild(ctx context.Context, input CreateChildInput) (models.Child, error) {
	var child models.Child
	var caregiverID sql.NullString
	var sex sql.NullString
	var notes sql.NullString

	q := `INSERT INTO children (name, birth_date, sex, notes)
	      VALUES ($1, $2::date, $3, $4)
	      RETURNING id, caregiver_id, name, birth_date::text, sex, notes, created_at`
	if err := r.pool.QueryRow(ctx, q, input.Name, input.BirthDate, input.Sex, input.Notes).Scan(
		&child.ID,
		&caregiverID,
		&child.Name,
		&child.BirthDate,
		&sex,
		&notes,
		&child.CreatedAt,
	); err != nil {
		return models.Child{}, fmt.Errorf("create child: %w", err)
	}

	child.CaregiverID = nullStringPtr(caregiverID)
	child.Sex = nullStringPtr(sex)
	child.Notes = nullStringPtr(notes)
	return child, nil
}

func (r *Repository) ListChildren(ctx context.Context) ([]models.Child, error) {
	q := `SELECT id, caregiver_id, name, birth_date::text, sex, notes, created_at
	      FROM children ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list children: %w", err)
	}
	defer rows.Close()

	children := make([]models.Child, 0)
	for rows.Next() {
		var c models.Child
		var caregiverID sql.NullString
		var sex sql.NullString
		var notes sql.NullString
		if scanErr := rows.Scan(&c.ID, &caregiverID, &c.Name, &c.BirthDate, &sex, &notes, &c.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan child: %w", scanErr)
		}
		c.CaregiverID = nullStringPtr(caregiverID)
		c.Sex = nullStringPtr(sex)
		c.Notes = nullStringPtr(notes)
		children = append(children, c)
	}

	return children, rows.Err()
}

type CreateFeedingInput struct {
	ChildID         string
	FeedingType     string
	AmountML        *float64
	Side            *string
	DurationMinutes *int
	StartedAt       time.Time
	EndedAt         *time.Time
	Notes           *string
}

func (r *Repository) CreateFeeding(ctx context.Context, input CreateFeedingInput) (models.Feeding, error) {
	q := `INSERT INTO feedings (child_id, feeding_type, amount_ml, side, duration_minutes, started_at, ended_at, notes)
	      VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	      RETURNING id, child_id, feeding_type, amount_ml::double precision, side, duration_minutes, started_at, ended_at, notes, created_at`
	var m models.Feeding
	var amount sql.NullFloat64
	var side sql.NullString
	var duration sql.NullInt32
	var ended sql.NullTime
	var notes sql.NullString
	if err := r.pool.QueryRow(ctx, q, input.ChildID, input.FeedingType, input.AmountML, input.Side, input.DurationMinutes, input.StartedAt, input.EndedAt, input.Notes).Scan(
		&m.ID, &m.ChildID, &m.FeedingType, &amount, &side, &duration, &m.StartedAt, &ended, &notes, &m.CreatedAt,
	); err != nil {
		return models.Feeding{}, fmt.Errorf("create feeding: %w", err)
	}
	m.AmountML = nullFloatPtr(amount)
	m.Side = nullStringPtr(side)
	m.DurationMinutes = nullIntPtr(duration)
	m.EndedAt = nullTimePtr(ended)
	m.Notes = nullStringPtr(notes)
	return m, nil
}

func (r *Repository) ListFeedings(ctx context.Context, childID string) ([]models.Feeding, error) {
	q := `SELECT id, child_id, feeding_type, amount_ml::double precision, side, duration_minutes, started_at, ended_at, notes, created_at
	      FROM feedings WHERE child_id = $1 ORDER BY started_at DESC LIMIT 200`
	rows, err := r.pool.Query(ctx, q, childID)
	if err != nil {
		return nil, fmt.Errorf("list feedings: %w", err)
	}
	defer rows.Close()
	items := make([]models.Feeding, 0)
	for rows.Next() {
		var m models.Feeding
		var amount sql.NullFloat64
		var side sql.NullString
		var duration sql.NullInt32
		var ended sql.NullTime
		var notes sql.NullString
		if scanErr := rows.Scan(&m.ID, &m.ChildID, &m.FeedingType, &amount, &side, &duration, &m.StartedAt, &ended, &notes, &m.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan feeding: %w", scanErr)
		}
		m.AmountML = nullFloatPtr(amount)
		m.Side = nullStringPtr(side)
		m.DurationMinutes = nullIntPtr(duration)
		m.EndedAt = nullTimePtr(ended)
		m.Notes = nullStringPtr(notes)
		items = append(items, m)
	}
	return items, rows.Err()
}

type CreatePumpingInput struct {
	ChildID         string
	AmountML        float64
	Side            *string
	DurationMinutes *int
	StartedAt       time.Time
	EndedAt         *time.Time
	Notes           *string
}

func (r *Repository) CreatePumping(ctx context.Context, input CreatePumpingInput) (models.PumpingSession, error) {
	q := `INSERT INTO pumping_sessions (child_id, amount_ml, side, duration_minutes, started_at, ended_at, notes)
	      VALUES ($1, $2, $3, $4, $5, $6, $7)
	      RETURNING id, child_id, amount_ml::double precision, side, duration_minutes, started_at, ended_at, notes, created_at`
	var m models.PumpingSession
	var side sql.NullString
	var duration sql.NullInt32
	var ended sql.NullTime
	var notes sql.NullString
	if err := r.pool.QueryRow(ctx, q, input.ChildID, input.AmountML, input.Side, input.DurationMinutes, input.StartedAt, input.EndedAt, input.Notes).Scan(
		&m.ID, &m.ChildID, &m.AmountML, &side, &duration, &m.StartedAt, &ended, &notes, &m.CreatedAt,
	); err != nil {
		return models.PumpingSession{}, fmt.Errorf("create pumping: %w", err)
	}
	m.Side = nullStringPtr(side)
	m.DurationMinutes = nullIntPtr(duration)
	m.EndedAt = nullTimePtr(ended)
	m.Notes = nullStringPtr(notes)
	return m, nil
}

func (r *Repository) ListPumping(ctx context.Context, childID string) ([]models.PumpingSession, error) {
	q := `SELECT id, child_id, amount_ml::double precision, side, duration_minutes, started_at, ended_at, notes, created_at
	      FROM pumping_sessions WHERE child_id = $1 ORDER BY started_at DESC LIMIT 200`
	rows, err := r.pool.Query(ctx, q, childID)
	if err != nil {
		return nil, fmt.Errorf("list pumping: %w", err)
	}
	defer rows.Close()
	items := make([]models.PumpingSession, 0)
	for rows.Next() {
		var m models.PumpingSession
		var side sql.NullString
		var duration sql.NullInt32
		var ended sql.NullTime
		var notes sql.NullString
		if scanErr := rows.Scan(&m.ID, &m.ChildID, &m.AmountML, &side, &duration, &m.StartedAt, &ended, &notes, &m.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan pumping: %w", scanErr)
		}
		m.Side = nullStringPtr(side)
		m.DurationMinutes = nullIntPtr(duration)
		m.EndedAt = nullTimePtr(ended)
		m.Notes = nullStringPtr(notes)
		items = append(items, m)
	}
	return items, rows.Err()
}

type CreateMedicationInput struct {
	ChildID        string
	Name           string
	Dosage         string
	Unit           *string
	AdministeredAt time.Time
	Reason         *string
	Notes          *string
}

func (r *Repository) CreateMedication(ctx context.Context, input CreateMedicationInput) (models.MedicationLog, error) {
	q := `INSERT INTO medication_logs (child_id, name, dosage, unit, administered_at, reason, notes)
	      VALUES ($1, $2, $3, $4, $5, $6, $7)
	      RETURNING id, child_id, name, dosage, unit, administered_at, reason, notes, created_at`
	var m models.MedicationLog
	var unit sql.NullString
	var reason sql.NullString
	var notes sql.NullString
	if err := r.pool.QueryRow(ctx, q, input.ChildID, input.Name, input.Dosage, input.Unit, input.AdministeredAt, input.Reason, input.Notes).Scan(
		&m.ID, &m.ChildID, &m.Name, &m.Dosage, &unit, &m.AdministeredAt, &reason, &notes, &m.CreatedAt,
	); err != nil {
		return models.MedicationLog{}, fmt.Errorf("create medication: %w", err)
	}
	m.Unit = nullStringPtr(unit)
	m.Reason = nullStringPtr(reason)
	m.Notes = nullStringPtr(notes)
	return m, nil
}

func (r *Repository) ListMedication(ctx context.Context, childID string) ([]models.MedicationLog, error) {
	q := `SELECT id, child_id, name, dosage, unit, administered_at, reason, notes, created_at
	      FROM medication_logs WHERE child_id = $1 ORDER BY administered_at DESC LIMIT 200`
	rows, err := r.pool.Query(ctx, q, childID)
	if err != nil {
		return nil, fmt.Errorf("list medication: %w", err)
	}
	defer rows.Close()
	items := make([]models.MedicationLog, 0)
	for rows.Next() {
		var m models.MedicationLog
		var unit sql.NullString
		var reason sql.NullString
		var notes sql.NullString
		if scanErr := rows.Scan(&m.ID, &m.ChildID, &m.Name, &m.Dosage, &unit, &m.AdministeredAt, &reason, &notes, &m.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan medication: %w", scanErr)
		}
		m.Unit = nullStringPtr(unit)
		m.Reason = nullStringPtr(reason)
		m.Notes = nullStringPtr(notes)
		items = append(items, m)
	}
	return items, rows.Err()
}

type CreateActivityInput struct {
	ChildID      string
	ActivityType string
	StartedAt    time.Time
	EndedAt      *time.Time
	Intensity    *string
	Notes        *string
}

func (r *Repository) CreateActivity(ctx context.Context, input CreateActivityInput) (models.ActivityLog, error) {
	q := `INSERT INTO activity_logs (child_id, activity_type, started_at, ended_at, intensity, notes)
	      VALUES ($1, $2, $3, $4, $5, $6)
	      RETURNING id, child_id, activity_type, started_at, ended_at, intensity, notes, created_at`
	var m models.ActivityLog
	var ended sql.NullTime
	var intensity sql.NullString
	var notes sql.NullString
	if err := r.pool.QueryRow(ctx, q, input.ChildID, input.ActivityType, input.StartedAt, input.EndedAt, input.Intensity, input.Notes).Scan(
		&m.ID, &m.ChildID, &m.ActivityType, &m.StartedAt, &ended, &intensity, &notes, &m.CreatedAt,
	); err != nil {
		return models.ActivityLog{}, fmt.Errorf("create activity: %w", err)
	}
	m.EndedAt = nullTimePtr(ended)
	m.Intensity = nullStringPtr(intensity)
	m.Notes = nullStringPtr(notes)
	return m, nil
}

func (r *Repository) ListActivity(ctx context.Context, childID string) ([]models.ActivityLog, error) {
	q := `SELECT id, child_id, activity_type, started_at, ended_at, intensity, notes, created_at
	      FROM activity_logs WHERE child_id = $1 ORDER BY started_at DESC LIMIT 200`
	rows, err := r.pool.Query(ctx, q, childID)
	if err != nil {
		return nil, fmt.Errorf("list activities: %w", err)
	}
	defer rows.Close()
	items := make([]models.ActivityLog, 0)
	for rows.Next() {
		var m models.ActivityLog
		var ended sql.NullTime
		var intensity sql.NullString
		var notes sql.NullString
		if scanErr := rows.Scan(&m.ID, &m.ChildID, &m.ActivityType, &m.StartedAt, &ended, &intensity, &notes, &m.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan activity: %w", scanErr)
		}
		m.EndedAt = nullTimePtr(ended)
		m.Intensity = nullStringPtr(intensity)
		m.Notes = nullStringPtr(notes)
		items = append(items, m)
	}
	return items, rows.Err()
}

type CreateMilestoneInput struct {
	ChildID    string
	Title      string
	ObservedOn string
	Category   *string
	Notes      *string
}

func (r *Repository) CreateMilestone(ctx context.Context, input CreateMilestoneInput) (models.Milestone, error) {
	q := `INSERT INTO milestones (child_id, title, observed_on, category, notes)
	      VALUES ($1, $2, $3::date, $4, $5)
	      RETURNING id, child_id, title, observed_on::text, category, notes, created_at`
	var m models.Milestone
	var category sql.NullString
	var notes sql.NullString
	if err := r.pool.QueryRow(ctx, q, input.ChildID, input.Title, input.ObservedOn, input.Category, input.Notes).Scan(
		&m.ID, &m.ChildID, &m.Title, &m.ObservedOn, &category, &notes, &m.CreatedAt,
	); err != nil {
		return models.Milestone{}, fmt.Errorf("create milestone: %w", err)
	}
	m.Category = nullStringPtr(category)
	m.Notes = nullStringPtr(notes)
	return m, nil
}

func (r *Repository) ListMilestones(ctx context.Context, childID string) ([]models.Milestone, error) {
	q := `SELECT id, child_id, title, observed_on::text, category, notes, created_at
	      FROM milestones WHERE child_id = $1 ORDER BY observed_on DESC LIMIT 200`
	rows, err := r.pool.Query(ctx, q, childID)
	if err != nil {
		return nil, fmt.Errorf("list milestones: %w", err)
	}
	defer rows.Close()
	items := make([]models.Milestone, 0)
	for rows.Next() {
		var m models.Milestone
		var category sql.NullString
		var notes sql.NullString
		if scanErr := rows.Scan(&m.ID, &m.ChildID, &m.Title, &m.ObservedOn, &category, &notes, &m.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan milestone: %w", scanErr)
		}
		m.Category = nullStringPtr(category)
		m.Notes = nullStringPtr(notes)
		items = append(items, m)
	}
	return items, rows.Err()
}

type CreateMeasurementInput struct {
	ChildID         string
	MeasurementType string
	Value           float64
	Unit            string
	MeasuredAt      time.Time
	Notes           *string
}

func (r *Repository) CreateMeasurement(ctx context.Context, input CreateMeasurementInput) (models.MeasurementLog, error) {
	q := `INSERT INTO measurement_logs (child_id, measurement_type, value, unit, measured_at, notes)
	      VALUES ($1, $2, $3, $4, $5, $6)
	      RETURNING id, child_id, measurement_type, value::double precision, unit, measured_at, notes, created_at`
	var m models.MeasurementLog
	var notes sql.NullString
	if err := r.pool.QueryRow(ctx, q, input.ChildID, input.MeasurementType, input.Value, input.Unit, input.MeasuredAt, input.Notes).Scan(
		&m.ID, &m.ChildID, &m.MeasurementType, &m.Value, &m.Unit, &m.MeasuredAt, &notes, &m.CreatedAt,
	); err != nil {
		return models.MeasurementLog{}, fmt.Errorf("create measurement: %w", err)
	}
	m.Notes = nullStringPtr(notes)
	return m, nil
}

func (r *Repository) ListMeasurements(ctx context.Context, childID string) ([]models.MeasurementLog, error) {
	q := `SELECT id, child_id, measurement_type, value::double precision, unit, measured_at, notes, created_at
	      FROM measurement_logs WHERE child_id = $1 ORDER BY measured_at DESC LIMIT 200`
	rows, err := r.pool.Query(ctx, q, childID)
	if err != nil {
		return nil, fmt.Errorf("list measurements: %w", err)
	}
	defer rows.Close()
	items := make([]models.MeasurementLog, 0)
	for rows.Next() {
		var m models.MeasurementLog
		var notes sql.NullString
		if scanErr := rows.Scan(&m.ID, &m.ChildID, &m.MeasurementType, &m.Value, &m.Unit, &m.MeasuredAt, &notes, &m.CreatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan measurement: %w", scanErr)
		}
		m.Notes = nullStringPtr(notes)
		items = append(items, m)
	}
	return items, rows.Err()
}

type DailySummary struct {
	FeedingsCount    int     `json:"feedingsCount"`
	PumpingCount     int     `json:"pumpingCount"`
	MedicationCount  int     `json:"medicationCount"`
	ActivityCount    int     `json:"activityCount"`
	MilestoneCount   int     `json:"milestoneCount"`
	MeasurementCount int     `json:"measurementCount"`
	TotalFedML       float64 `json:"totalFedMl"`
	TotalPumpedML    float64 `json:"totalPumpedMl"`
}

func (r *Repository) DailySummary(ctx context.Context, childID string, day time.Time) (DailySummary, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)

	summary := DailySummary{}
	q := `SELECT
		(SELECT count(*) FROM feedings WHERE child_id = $1 AND started_at >= $2 AND started_at < $3),
		(SELECT count(*) FROM pumping_sessions WHERE child_id = $1 AND started_at >= $2 AND started_at < $3),
		(SELECT count(*) FROM medication_logs WHERE child_id = $1 AND administered_at >= $2 AND administered_at < $3),
		(SELECT count(*) FROM activity_logs WHERE child_id = $1 AND started_at >= $2 AND started_at < $3),
		(SELECT count(*) FROM milestones WHERE child_id = $1 AND observed_on = $2::date),
		(SELECT count(*) FROM measurement_logs WHERE child_id = $1 AND measured_at >= $2 AND measured_at < $3),
		COALESCE((SELECT sum(amount_ml)::double precision FROM feedings WHERE child_id = $1 AND started_at >= $2 AND started_at < $3), 0),
		COALESCE((SELECT sum(amount_ml)::double precision FROM pumping_sessions WHERE child_id = $1 AND started_at >= $2 AND started_at < $3), 0)`
	if err := r.pool.QueryRow(ctx, q, childID, start, end).Scan(
		&summary.FeedingsCount,
		&summary.PumpingCount,
		&summary.MedicationCount,
		&summary.ActivityCount,
		&summary.MilestoneCount,
		&summary.MeasurementCount,
		&summary.TotalFedML,
		&summary.TotalPumpedML,
	); err != nil {
		return DailySummary{}, fmt.Errorf("daily summary: %w", err)
	}

	return summary, nil
}

func (r *Repository) SeedDevData(ctx context.Context) (models.Child, error) {
	q := `WITH inserted AS (
	        INSERT INTO children (name, birth_date, sex, notes)
	        SELECT 'Baby Avery', CURRENT_DATE - INTERVAL '3 months', 'female', 'Demo profile for local development'
	        WHERE NOT EXISTS (SELECT 1 FROM children WHERE name = 'Baby Avery')
	        RETURNING id, caregiver_id, name, birth_date::text, sex, notes, created_at
	      )
	      SELECT id, caregiver_id, name, birth_date, sex, notes, created_at FROM inserted`
	var c models.Child
	var caregiverID sql.NullString
	var sex sql.NullString
	var notes sql.NullString
	err := r.pool.QueryRow(ctx, q).Scan(&c.ID, &caregiverID, &c.Name, &c.BirthDate, &sex, &notes, &c.CreatedAt)
	if err == nil {
		c.CaregiverID = nullStringPtr(caregiverID)
		c.Sex = nullStringPtr(sex)
		c.Notes = nullStringPtr(notes)
		return c, nil
	}

	// Fallback: return first child if seed insert did not return due conflict behavior.
	q = `SELECT id, caregiver_id, name, birth_date::text, sex, notes, created_at FROM children ORDER BY created_at ASC LIMIT 1`
	if fallbackErr := r.pool.QueryRow(ctx, q).Scan(&c.ID, &caregiverID, &c.Name, &c.BirthDate, &sex, &notes, &c.CreatedAt); fallbackErr != nil {
		return models.Child{}, fmt.Errorf("seed fallback child: %w", fallbackErr)
	}
	c.CaregiverID = nullStringPtr(caregiverID)
	c.Sex = nullStringPtr(sex)
	c.Notes = nullStringPtr(notes)
	return c, nil
}

func nullStringPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	value := v.String
	return &value
}

func nullFloatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	value := v.Float64
	return &value
}

func nullIntPtr(v sql.NullInt32) *int {
	if !v.Valid {
		return nil
	}
	value := int(v.Int32)
	return &value
}

func nullTimePtr(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	value := v.Time
	return &value
}
