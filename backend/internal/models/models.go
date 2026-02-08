package models

import "time"

type Child struct {
	ID         string    `json:"id"`
	CaregiverID *string  `json:"caregiverId,omitempty"`
	Name       string    `json:"name"`
	BirthDate  string    `json:"birthDate"`
	Sex        *string   `json:"sex,omitempty"`
	Notes      *string   `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

type Feeding struct {
	ID              string     `json:"id"`
	ChildID         string     `json:"childId"`
	FeedingType     string     `json:"feedingType"`
	AmountML        *float64   `json:"amountMl,omitempty"`
	Side            *string    `json:"side,omitempty"`
	DurationMinutes *int       `json:"durationMinutes,omitempty"`
	StartedAt       time.Time  `json:"startedAt"`
	EndedAt         *time.Time `json:"endedAt,omitempty"`
	Notes           *string    `json:"notes,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type PumpingSession struct {
	ID              string     `json:"id"`
	ChildID         string     `json:"childId"`
	AmountML        float64    `json:"amountMl"`
	Side            *string    `json:"side,omitempty"`
	DurationMinutes *int       `json:"durationMinutes,omitempty"`
	StartedAt       time.Time  `json:"startedAt"`
	EndedAt         *time.Time `json:"endedAt,omitempty"`
	Notes           *string    `json:"notes,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
}

type MedicationLog struct {
	ID             string    `json:"id"`
	ChildID        string    `json:"childId"`
	Name           string    `json:"name"`
	Dosage         string    `json:"dosage"`
	Unit           *string   `json:"unit,omitempty"`
	AdministeredAt time.Time `json:"administeredAt"`
	Reason         *string   `json:"reason,omitempty"`
	Notes          *string   `json:"notes,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}

type ActivityLog struct {
	ID           string     `json:"id"`
	ChildID      string     `json:"childId"`
	ActivityType string     `json:"activityType"`
	StartedAt    time.Time  `json:"startedAt"`
	EndedAt      *time.Time `json:"endedAt,omitempty"`
	Intensity    *string    `json:"intensity,omitempty"`
	Notes        *string    `json:"notes,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
}

type Milestone struct {
	ID         string    `json:"id"`
	ChildID    string    `json:"childId"`
	Title      string    `json:"title"`
	ObservedOn string    `json:"observedOn"`
	Category   *string   `json:"category,omitempty"`
	Notes      *string   `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

type MeasurementLog struct {
	ID              string    `json:"id"`
	ChildID         string    `json:"childId"`
	MeasurementType string    `json:"measurementType"`
	Value           float64   `json:"value"`
	Unit            string    `json:"unit"`
	MeasuredAt      time.Time `json:"measuredAt"`
	Notes           *string   `json:"notes,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
}
