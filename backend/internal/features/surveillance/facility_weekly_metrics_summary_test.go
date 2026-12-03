package surveillance

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/google/uuid"

	db "github.com/moh-sso-dashboard/internal/db/sqlc"
)

func TestSummarizeDiseaseMetricsByWeek(t *testing.T) {
	conn := tableImportDatabase(t)
	mustExec(t, conn, `INSERT INTO regions(name) VALUES('Region B');
INSERT INTO districts(name,region_id) SELECT 'District C',id FROM regions WHERE name='Region B';
INSERT INTO facilities(name,district_id,region_id) SELECT 'Facility B',id,region_id FROM districts WHERE name='District A';
INSERT INTO facilities(name,district_id,region_id) SELECT 'Facility C',id,region_id FROM districts WHERE name='District C';`)
	row := func(facility, region, district, subject string, value float64) string {
		return fmt.Sprintf("(%d,'%s','%s','%s',NULL,'%s',%g,2026,1)", rand.Int31(), facility, region, district, subject, value)
	}
	writeSource(t, conn, `INSERT INTO data VALUES `+strings.Join([]string{
		row("Facility A", "Region A", "District A", "Measles Cases", 25),
		row("Facility A", "Region A", "District A", "Cholera Cases", 3),
		row("Facility A", "Region A", "District A", "Maternal Deaths", 6), // an indicator: not cases
		row("Facility B", "Region A", "District A", "Measles Cases", 4),
		row("Facility C", "Region B", "District C", "Measles Cases", 12),
	}, ","))
	runImport(t, conn)

	var week uuid.UUID
	if err := conn.QueryRow(`SELECT id FROM epi_weeks WHERE epi_year=2026 AND epi_week=1`).Scan(&week); err != nil {
		t.Fatal(err)
	}
	id := func(table, name string) uuid.NullUUID {
		var v uuid.UUID
		if err := conn.QueryRow(`SELECT id FROM `+table+` WHERE name=$1`, name).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return uuid.NullUUID{UUID: v, Valid: true}
	}
	repo := NewFacilityWeeklyMetricsRepository(db.NewStore(conn))
	summarize := func(filter MetricsSummaryFilter) string {
		t.Helper()
		filter.EpiWeekID = week
		areas, top, err := repo.SummarizeDiseaseMetricsByWeek(context.Background(), filter, nil)
		if err != nil {
			t.Fatal(err)
		}
		return describeSummary(t, areas, top)
	}

	// Districts count every facility; sub-counties only facilities placed in one.
	if got, want := summarize(MetricsSummaryFilter{}),
		"district District A 32 cases 2 facilities; district District C 12 cases 1 facilities; "+
			"sub-county District A/Area A 28 cases 1 facilities; "+
			"top Facility A 28, Facility C 12, Facility B 4"; got != want {
		t.Fatalf("national summary\n got: %s\nwant: %s", got, want)
	}
	if got, want := summarize(MetricsSummaryFilter{RegionID: id("regions", "Region B")}),
		"district District C 12 cases 1 facilities; top Facility C 12"; got != want {
		t.Fatalf("region summary\n got: %s\nwant: %s", got, want)
	}
	if got, want := summarize(MetricsSummaryFilter{SubCountyID: id("sub_counties", "Area A")}),
		"district District A 28 cases 1 facilities; sub-county District A/Area A 28 cases 1 facilities; top Facility A 28"; got != want {
		t.Fatalf("sub-county summary\n got: %s\nwant: %s", got, want)
	}

	// A health context limits the facts to its facilities.
	scoped := db.New(conn)
	areas, err := scoped.SummarizeFacilityWeeklyDiseaseMetricsByArea(context.Background(), db.SummarizeFacilityWeeklyDiseaseMetricsByAreaParams{
		EpiWeekID: week, Scoped: true, AllowedFacilityIds: []uuid.UUID{id("facilities", "Facility B").UUID},
	})
	if err != nil {
		t.Fatal(err)
	}
	top, err := scoped.ListTopReportingFacilitiesByWeek(context.Background(), db.ListTopReportingFacilitiesByWeekParams{
		EpiWeekID: week, Scoped: true, AllowedFacilityIds: []uuid.UUID{id("facilities", "Facility B").UUID}, MaxFacilities: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := describeSummary(t, areas, top), "district District A 4 cases 1 facilities; top Facility B 4"; got != want {
		t.Fatalf("scoped summary\n got: %s\nwant: %s", got, want)
	}
}

func describeSummary(t *testing.T, areas []db.SummarizeFacilityWeeklyDiseaseMetricsByAreaRow, top []db.ListTopReportingFacilitiesByWeekRow) string {
	t.Helper()
	summary, err := toFacilityWeeklyMetricsSummary(areas, top)
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, a := range summary.Districts {
		parts = append(parts, fmt.Sprintf("district %s %g cases %d facilities", a.DistrictName, a.Cases, a.Facilities))
	}
	for _, a := range summary.SubCounties {
		parts = append(parts, fmt.Sprintf("sub-county %s/%s %g cases %d facilities", a.DistrictName, *a.SubCountyName, a.Cases, a.Facilities))
	}
	var ranked []string
	for _, f := range summary.TopFacilities {
		ranked = append(ranked, fmt.Sprintf("%s %g", f.FacilityName, f.Cases))
	}
	return strings.Join(append(parts, "top "+strings.Join(ranked, ", ")), "; ")
}
