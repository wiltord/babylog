package handlers

import (
	"net/http"
	"time"

	"babylog/backend/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Register(r *gin.Engine) {
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "babylog-api",
			"status":  "ok",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		api.POST("/dev/seed", h.seedDevData)

		api.GET("/children", h.listChildren)
		api.POST("/children", h.createChild)
		api.GET("/children/:childID/summary", h.dailySummary)

		api.GET("/children/:childID/feedings", h.listFeedings)
		api.POST("/children/:childID/feedings", h.createFeeding)

		api.GET("/children/:childID/pumping", h.listPumping)
		api.POST("/children/:childID/pumping", h.createPumping)

		api.GET("/children/:childID/medications", h.listMedication)
		api.POST("/children/:childID/medications", h.createMedication)

		api.GET("/children/:childID/activities", h.listActivities)
		api.POST("/children/:childID/activities", h.createActivity)

		api.GET("/children/:childID/milestones", h.listMilestones)
		api.POST("/children/:childID/milestones", h.createMilestone)

		api.GET("/children/:childID/measurements", h.listMeasurements)
		api.POST("/children/:childID/measurements", h.createMeasurement)
	}
}

func (h *Handler) seedDevData(c *gin.Context) {
	child, err := h.repo.SeedDevData(c.Request.Context())
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "seed_failed", err.Error())
		return
	}
	c.JSON(http.StatusCreated, child)
}

type createChildRequest struct {
	Name      string  `json:"name" binding:"required"`
	BirthDate string  `json:"birthDate" binding:"required"`
	Sex       *string `json:"sex"`
	Notes     *string `json:"notes"`
}

func (h *Handler) createChild(c *gin.Context) {
	var req createChildRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	if _, err := time.Parse("2006-01-02", req.BirthDate); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_birth_date", "birthDate must be YYYY-MM-DD")
		return
	}

	child, err := h.repo.CreateChild(c.Request.Context(), repository.CreateChildInput{
		Name:      req.Name,
		BirthDate: req.BirthDate,
		Sex:       req.Sex,
		Notes:     req.Notes,
	})
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "create_child_failed", err.Error())
		return
	}

	c.JSON(http.StatusCreated, child)
}

func (h *Handler) listChildren(c *gin.Context) {
	children, err := h.repo.ListChildren(c.Request.Context())
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "list_children_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, children)
}

func (h *Handler) dailySummary(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}

	dateParam := c.Query("date")
	if dateParam == "" {
		dateParam = time.Now().UTC().Format("2006-01-02")
	}
	day, err := time.Parse("2006-01-02", dateParam)
	if err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_date", "date must be YYYY-MM-DD")
		return
	}

	summary, err := h.repo.DailySummary(c.Request.Context(), childID, day)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "summary_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, summary)
}

type createFeedingRequest struct {
	FeedingType     string  `json:"feedingType" binding:"required"`
	AmountML        *float64 `json:"amountMl"`
	Side            *string `json:"side"`
	DurationMinutes *int    `json:"durationMinutes"`
	StartedAt       string  `json:"startedAt" binding:"required"`
	EndedAt         *string `json:"endedAt"`
	Notes           *string `json:"notes"`
}

func (h *Handler) createFeeding(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	var req createFeedingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	startedAt, err := time.Parse(time.RFC3339, req.StartedAt)
	if err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_started_at", "startedAt must be RFC3339")
		return
	}
	var endedAt *time.Time
	if req.EndedAt != nil {
		parsed, parseErr := time.Parse(time.RFC3339, *req.EndedAt)
		if parseErr != nil {
			respondErr(c, http.StatusBadRequest, "invalid_ended_at", "endedAt must be RFC3339")
			return
		}
		endedAt = &parsed
	}

	created, repoErr := h.repo.CreateFeeding(c.Request.Context(), repository.CreateFeedingInput{
		ChildID:         childID,
		FeedingType:     req.FeedingType,
		AmountML:        req.AmountML,
		Side:            req.Side,
		DurationMinutes: req.DurationMinutes,
		StartedAt:       startedAt,
		EndedAt:         endedAt,
		Notes:           req.Notes,
	})
	if repoErr != nil {
		respondErr(c, http.StatusInternalServerError, "create_feeding_failed", repoErr.Error())
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *Handler) listFeedings(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	items, err := h.repo.ListFeedings(c.Request.Context(), childID)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "list_feedings_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

type createPumpingRequest struct {
	AmountML        float64 `json:"amountMl" binding:"required"`
	Side            *string `json:"side"`
	DurationMinutes *int    `json:"durationMinutes"`
	StartedAt       string  `json:"startedAt" binding:"required"`
	EndedAt         *string `json:"endedAt"`
	Notes           *string `json:"notes"`
}

func (h *Handler) createPumping(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	var req createPumpingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	startedAt, err := time.Parse(time.RFC3339, req.StartedAt)
	if err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_started_at", "startedAt must be RFC3339")
		return
	}
	var endedAt *time.Time
	if req.EndedAt != nil {
		parsed, parseErr := time.Parse(time.RFC3339, *req.EndedAt)
		if parseErr != nil {
			respondErr(c, http.StatusBadRequest, "invalid_ended_at", "endedAt must be RFC3339")
			return
		}
		endedAt = &parsed
	}

	created, repoErr := h.repo.CreatePumping(c.Request.Context(), repository.CreatePumpingInput{
		ChildID:         childID,
		AmountML:        req.AmountML,
		Side:            req.Side,
		DurationMinutes: req.DurationMinutes,
		StartedAt:       startedAt,
		EndedAt:         endedAt,
		Notes:           req.Notes,
	})
	if repoErr != nil {
		respondErr(c, http.StatusInternalServerError, "create_pumping_failed", repoErr.Error())
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) listPumping(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	items, err := h.repo.ListPumping(c.Request.Context(), childID)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "list_pumping_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

type createMedicationRequest struct {
	Name           string  `json:"name" binding:"required"`
	Dosage         string  `json:"dosage" binding:"required"`
	Unit           *string `json:"unit"`
	AdministeredAt string  `json:"administeredAt" binding:"required"`
	Reason         *string `json:"reason"`
	Notes          *string `json:"notes"`
}

func (h *Handler) createMedication(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	var req createMedicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	administeredAt, err := time.Parse(time.RFC3339, req.AdministeredAt)
	if err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_administered_at", "administeredAt must be RFC3339")
		return
	}
	created, repoErr := h.repo.CreateMedication(c.Request.Context(), repository.CreateMedicationInput{
		ChildID:        childID,
		Name:           req.Name,
		Dosage:         req.Dosage,
		Unit:           req.Unit,
		AdministeredAt: administeredAt,
		Reason:         req.Reason,
		Notes:          req.Notes,
	})
	if repoErr != nil {
		respondErr(c, http.StatusInternalServerError, "create_medication_failed", repoErr.Error())
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) listMedication(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	items, err := h.repo.ListMedication(c.Request.Context(), childID)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "list_medication_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

type createActivityRequest struct {
	ActivityType string  `json:"activityType" binding:"required"`
	StartedAt    string  `json:"startedAt" binding:"required"`
	EndedAt      *string `json:"endedAt"`
	Intensity    *string `json:"intensity"`
	Notes        *string `json:"notes"`
}

func (h *Handler) createActivity(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	var req createActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	startedAt, err := time.Parse(time.RFC3339, req.StartedAt)
	if err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_started_at", "startedAt must be RFC3339")
		return
	}
	var endedAt *time.Time
	if req.EndedAt != nil {
		parsed, parseErr := time.Parse(time.RFC3339, *req.EndedAt)
		if parseErr != nil {
			respondErr(c, http.StatusBadRequest, "invalid_ended_at", "endedAt must be RFC3339")
			return
		}
		endedAt = &parsed
	}
	created, repoErr := h.repo.CreateActivity(c.Request.Context(), repository.CreateActivityInput{
		ChildID:      childID,
		ActivityType: req.ActivityType,
		StartedAt:    startedAt,
		EndedAt:      endedAt,
		Intensity:    req.Intensity,
		Notes:        req.Notes,
	})
	if repoErr != nil {
		respondErr(c, http.StatusInternalServerError, "create_activity_failed", repoErr.Error())
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) listActivities(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	items, err := h.repo.ListActivity(c.Request.Context(), childID)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "list_activities_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

type createMilestoneRequest struct {
	Title      string  `json:"title" binding:"required"`
	ObservedOn string  `json:"observedOn" binding:"required"`
	Category   *string `json:"category"`
	Notes      *string `json:"notes"`
}

func (h *Handler) createMilestone(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	var req createMilestoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if _, err := time.Parse("2006-01-02", req.ObservedOn); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_observed_on", "observedOn must be YYYY-MM-DD")
		return
	}
	created, repoErr := h.repo.CreateMilestone(c.Request.Context(), repository.CreateMilestoneInput{
		ChildID:    childID,
		Title:      req.Title,
		ObservedOn: req.ObservedOn,
		Category:   req.Category,
		Notes:      req.Notes,
	})
	if repoErr != nil {
		respondErr(c, http.StatusInternalServerError, "create_milestone_failed", repoErr.Error())
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) listMilestones(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	items, err := h.repo.ListMilestones(c.Request.Context(), childID)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "list_milestones_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

type createMeasurementRequest struct {
	MeasurementType string  `json:"measurementType" binding:"required"`
	Value           float64 `json:"value" binding:"required"`
	Unit            string  `json:"unit" binding:"required"`
	MeasuredAt      string  `json:"measuredAt" binding:"required"`
	Notes           *string `json:"notes"`
}

func (h *Handler) createMeasurement(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	var req createMeasurementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	measuredAt, err := time.Parse(time.RFC3339, req.MeasuredAt)
	if err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_measured_at", "measuredAt must be RFC3339")
		return
	}
	created, repoErr := h.repo.CreateMeasurement(c.Request.Context(), repository.CreateMeasurementInput{
		ChildID:         childID,
		MeasurementType: req.MeasurementType,
		Value:           req.Value,
		Unit:            req.Unit,
		MeasuredAt:      measuredAt,
		Notes:           req.Notes,
	})
	if repoErr != nil {
		respondErr(c, http.StatusInternalServerError, "create_measurement_failed", repoErr.Error())
		return
	}
	c.JSON(http.StatusCreated, created)
}

func (h *Handler) listMeasurements(c *gin.Context) {
	childID, ok := validateChildID(c)
	if !ok {
		return
	}
	items, err := h.repo.ListMeasurements(c.Request.Context(), childID)
	if err != nil {
		respondErr(c, http.StatusInternalServerError, "list_measurements_failed", err.Error())
		return
	}
	c.JSON(http.StatusOK, items)
}

func validateChildID(c *gin.Context) (string, bool) {
	childID := c.Param("childID")
	if _, err := uuid.Parse(childID); err != nil {
		respondErr(c, http.StatusBadRequest, "invalid_child_id", "childID must be a UUID")
		return "", false
	}
	return childID, true
}

func respondErr(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}
