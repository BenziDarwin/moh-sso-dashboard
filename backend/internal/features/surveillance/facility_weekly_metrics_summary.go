package surveillance

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	db "github.com/moh-sso-dashboard/internal/db/sqlc"
	"github.com/moh-sso-dashboard/internal/http/response"
)

// topReportingFacilities is how many facilities the dashboard ranks.
const topReportingFacilities = 10

// MetricsSummaryFilter narrows a week's summary to an area. Unset IDs do not filter.
type MetricsSummaryFilter struct {
	EpiWeekID                         uuid.UUID
	RegionID, DistrictID, SubCountyID uuid.NullUUID
}

// FacilityWeeklyMetricsSummaryResponse totals one week's disease facts for the
// dashboard: the map's per-area tooltips and the facility ranking, in place of
// every facility row of the week.
type FacilityWeeklyMetricsSummaryResponse struct {
	Districts     []AreaMetricsSummaryResponse   `json:"districts"`
	SubCounties   []AreaMetricsSummaryResponse   `json:"sub_counties"`
	TopFacilities []TopReportingFacilityResponse `json:"top_facilities"`
}

// AreaMetricsSummaryResponse is one district's or sub-county's reported cases
// (non-negative disease facts) and the number of facilities that reported them.
type AreaMetricsSummaryResponse struct {
	DistrictID    uuid.UUID  `json:"district_id"`
	DistrictName  string     `json:"district_name"`
	SubCountyID   *uuid.UUID `json:"sub_county_id,omitempty"`
	SubCountyName *string    `json:"sub_county_name,omitempty"`
	Cases         float64    `json:"cases"`
	Facilities    int64      `json:"facilities"`
}

// TopReportingFacilityResponse is a facility and its total reported disease cases.
type TopReportingFacilityResponse struct {
	FacilityID   uuid.UUID `json:"facility_id"`
	FacilityName string    `json:"facility_name"`
	DistrictName *string   `json:"district_name,omitempty"`
	Cases        float64   `json:"cases"`
}

func (r *postgresFacilityWeeklyMetricsRepository) SummarizeDiseaseMetricsByWeek(
	ctx context.Context,
	filter MetricsSummaryFilter,
	scope *HealthContextScope,
) ([]db.SummarizeFacilityWeeklyDiseaseMetricsByAreaRow, []db.ListTopReportingFacilitiesByWeekRow, error) {
	var allowed []uuid.UUID
	if scope != nil {
		var err error
		if allowed, err = scope.allowedIDs(ctx, "surveillance-facility", false); err != nil {
			return nil, nil, err
		}
	}
	areas, err := r.db.SummarizeFacilityWeeklyDiseaseMetricsByArea(ctx, db.SummarizeFacilityWeeklyDiseaseMetricsByAreaParams{
		EpiWeekID: filter.EpiWeekID, RegionID: filter.RegionID, DistrictID: filter.DistrictID, SubCountyID: filter.SubCountyID,
		Scoped: scope != nil, AllowedFacilityIds: allowed,
	})
	if err != nil {
		return nil, nil, err
	}
	top, err := r.db.ListTopReportingFacilitiesByWeek(ctx, db.ListTopReportingFacilitiesByWeekParams{
		EpiWeekID: filter.EpiWeekID, RegionID: filter.RegionID, DistrictID: filter.DistrictID, SubCountyID: filter.SubCountyID,
		Scoped: scope != nil, AllowedFacilityIds: allowed, MaxFacilities: topReportingFacilities,
	})
	if err != nil {
		return nil, nil, err
	}
	return areas, top, nil
}

// SummarizeWeek totals a week's disease facts by area; a nil scope is national.
func (s *FacilityWeeklyMetricsService) SummarizeWeek(
	ctx context.Context,
	filter MetricsSummaryFilter,
	scope *HealthContextScope,
) (FacilityWeeklyMetricsSummaryResponse, error) {
	if filter.EpiWeekID == uuid.Nil {
		return FacilityWeeklyMetricsSummaryResponse{}, fmt.Errorf("epi week id is required")
	}
	areas, top, err := s.facilityWeeklyMetricsRepo.SummarizeDiseaseMetricsByWeek(ctx, filter, scope)
	if err != nil {
		s.log.Error(ctx, "failed to summarize facility weekly metrics", "epi_week_id", filter.EpiWeekID, "error", err)
		return FacilityWeeklyMetricsSummaryResponse{}, err
	}
	return toFacilityWeeklyMetricsSummary(areas, top)
}

func toFacilityWeeklyMetricsSummary(
	areas []db.SummarizeFacilityWeeklyDiseaseMetricsByAreaRow,
	top []db.ListTopReportingFacilitiesByWeekRow,
) (FacilityWeeklyMetricsSummaryResponse, error) {
	out := FacilityWeeklyMetricsSummaryResponse{
		Districts:     []AreaMetricsSummaryResponse{},
		SubCounties:   []AreaMetricsSummaryResponse{},
		TopFacilities: make([]TopReportingFacilityResponse, 0, len(top)),
	}
	for _, row := range areas {
		cases, err := strconv.ParseFloat(row.Cases, 64)
		if err != nil {
			return FacilityWeeklyMetricsSummaryResponse{}, fmt.Errorf("area cases %q: %w", row.Cases, err)
		}
		area := AreaMetricsSummaryResponse{
			DistrictID: row.DistrictID, DistrictName: row.DistrictName, Cases: cases, Facilities: row.Facilities,
		}
		if !row.IsSubCounty {
			out.Districts = append(out.Districts, area)
			continue
		}
		id, name := row.SubCountyID.UUID, row.SubCountyName.String
		area.SubCountyID, area.SubCountyName = &id, &name
		out.SubCounties = append(out.SubCounties, area)
	}
	for _, row := range top {
		cases, err := strconv.ParseFloat(row.Cases, 64)
		if err != nil {
			return FacilityWeeklyMetricsSummaryResponse{}, fmt.Errorf("facility cases %q: %w", row.Cases, err)
		}
		facility := TopReportingFacilityResponse{FacilityID: row.FacilityID, FacilityName: row.FacilityName, Cases: cases}
		if row.DistrictName.Valid {
			name := row.DistrictName.String
			facility.DistrictName = &name
		}
		out.TopFacilities = append(out.TopFacilities, facility)
	}
	return out, nil
}

// optionalUUIDQuery reads an optional UUID query parameter; ok is false after
// it has answered 400 for an invalid value.
func optionalUUIDQuery(c *gin.Context, name string) (uuid.NullUUID, bool) {
	raw := c.Query(name)
	if raw == "" {
		return uuid.NullUUID{}, true
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid "+name, "request failed")
		return uuid.NullUUID{}, false
	}
	return uuid.NullUUID{UUID: id, Valid: true}, true
}

// SummarizeFacilityWeeklyMetricsByWeek returns a week's reported cases per
// district and sub-county and its top reporting facilities, optionally within
// regionID, districtID or subCountyID, limited to the caller's health context.
func (h *Handler) SummarizeFacilityWeeklyMetricsByWeek(c *gin.Context) {
	epiWeekID, err := uuid.Parse(c.Param("epiWeekID"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, "invalid epiWeekID", "request failed")
		return
	}
	filter := MetricsSummaryFilter{EpiWeekID: epiWeekID}
	var ok bool
	if filter.RegionID, ok = optionalUUIDQuery(c, "regionID"); !ok {
		return
	}
	if filter.DistrictID, ok = optionalUUIDQuery(c, "districtID"); !ok {
		return
	}
	if filter.SubCountyID, ok = optionalUUIDQuery(c, "subCountyID"); !ok {
		return
	}
	var scope *HealthContextScope
	if s, scoped := h.healthContextScopeFromRequest(c); scoped {
		scope = &s
	}
	data, err := h.facilityWeeklyMetricsService.SummarizeWeek(c.Request.Context(), filter, scope)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "failed to summarize facility weekly metrics", "request failed")
		return
	}
	response.OK(c, http.StatusOK, data)
}
