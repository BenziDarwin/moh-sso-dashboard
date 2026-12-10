package surveillance

import (
	"database/sql"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"
)

// snapshotStatuses lists every computed status: national, region, district and sub-county.
func snapshotStatuses(t *testing.T, conn *sql.DB) []string {
	t.Helper()
	rows, err := conn.Query(`SELECT concat_ws('|', w.epi_year, w.epi_week, coalesce(r.name,'-'), coalesce(dist.name,'-'),
 coalesce(sc.name,'-'), coalesce(d.name, i.name), s.status, s.source_name)
FROM weekly_status s JOIN epi_weeks w ON w.id = s.epi_week_id
LEFT JOIN regions r ON r.id = s.region_id LEFT JOIN districts dist ON dist.id = s.district_id
LEFT JOIN sub_counties sc ON sc.id = s.sub_county_id
LEFT JOIN diseases d ON d.id = s.disease_id LEFT JOIN indicators i ON i.id = s.indicator_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// TestFlagImplementationsAgree feeds randomized facts that sit on every
// threshold edge through flags.sql and through the Go fallback, and requires
// identical statuses, so the two implementations cannot drift apart.
func TestFlagImplementationsAgree(t *testing.T) {
	conn := tableImportDatabase(t)
	mustExec(t, conn, `INSERT INTO regions(name) VALUES('Region B');
INSERT INTO districts(name,region_id) SELECT 'District B',id FROM regions WHERE name='Region A';
INSERT INTO districts(name,region_id) SELECT 'District C',id FROM regions WHERE name='Region B';
INSERT INTO sub_counties(name,district_id) SELECT s,d.id FROM districts d,
 (VALUES ('Area B','District A'),('Area C','District B'),('Area D','District C')) v(s,dn) WHERE d.name=v.dn;
-- Facilities with and without a sub-county, two sharing one.
INSERT INTO facilities(name,district_id,sub_county_id,region_id) SELECT f,d.id,sc.id,d.region_id FROM districts d
 JOIN (VALUES ('Facility B','District A','Area B'),('Facility C','District B','Area C'),('Facility D','District B','Area C'),
  ('Facility E','District C',NULL),('Facility F','District C','Area D')) v(f,dn,sn) ON d.name=v.dn
 LEFT JOIN sub_counties sc ON sc.district_id=d.id AND sc.name=v.sn;`)
	facilities := [][3]string{
		{"Facility A", "District A", "Region A"}, {"Facility B", "District A", "Region A"},
		{"Facility C", "District B", "Region A"}, {"Facility D", "District B", "Region A"},
		{"Facility E", "District C", "Region B"}, {"Facility F", "District C", "Region B"},
	}
	labels := []string{"Plague Cases", "Chikungunya Cases", "Acute Flaccid Paralysis Cases", "Yellow Fever Cases",
		"Dengue Fever Cases", "Guinea Worm Cases", "Leprosy Cases", "Trachoma Cases", "Influenza new subtype Cases",
		"Suspected Rabies Cases", "Anthrax Cases", "Cholera Cases", "Measles Cases", "Maternal Deaths",
		"Malaria Diagnosed Deaths", "Ebola Cases", "Fresh Still Birth Deaths", "Early Neonatal Deaths 0-7 days",
		"Macerated Still Births", "Viral Haemorrhagic Fever Cases", "Mpox Cases", "Polio Cases",
		"Meningococcal Meningitis Cases", "Shigella Cases"}
	edges := []string{"0", "0.01", "0.99", "1", "1.01", "1.5", "2", "4", "4.5", "5", "5.01", "9.99", "10", "10.01", "20", "20.01", "25"}
	tested := []string{"0", "100", "10000"}
	positives := []string{"0", "50", "300", "3004", "3005", "5004", "5005"}

	rng := rand.New(rand.NewSource(20261202))
	var rows []string
	id := 0
	add := func(f [3]string, label, value string, year, week int) {
		id++
		rows = append(rows, fmt.Sprintf("(%d,'%s','%s','%s',NULL,'%s',%s,%d,%d)", id, f[0], f[2], f[1], label, value, year, week))
	}
	for _, yw := range [][2]int{{2025, 52}, {2026, 1}, {2026, 2}, {2026, 3}} {
		for _, f := range facilities {
			for _, label := range labels {
				if rng.Intn(3) > 0 {
					add(f, label, edges[rng.Intn(len(edges))], yw[0], yw[1])
				}
			}
			// Test positivity: tests and positives each reported or not, on rounding edges.
			if rng.Intn(4) > 0 {
				add(f, "Cases Tested with RDT", tested[rng.Intn(len(tested))], yw[0], yw[1])
			}
			if rng.Intn(3) > 0 {
				add(f, "Cases Tested with Microscopy", tested[rng.Intn(len(tested))], yw[0], yw[1])
			}
			if rng.Intn(4) > 0 {
				add(f, "RDT Positive Cases", positives[rng.Intn(len(positives))], yw[0], yw[1])
			}
			if rng.Intn(3) > 0 {
				add(f, "Microscopy Positive Cases", positives[rng.Intn(len(positives))], yw[0], yw[1])
			}
		}
	}
	writeSource(t, conn, `INSERT INTO data VALUES `+strings.Join(rows, ","))

	viaSQL := runImport(t, conn)
	if viaSQL.StatusSQLError != nil || viaSQL.StatusWeeks != 4 {
		t.Fatalf("SQL run: %+v", viaSQL)
	}
	fromSQL := snapshotStatuses(t, conn)
	if len(fromSQL) < 100 {
		t.Fatalf("only %d statuses; the fixture should exercise far more", len(fromSQL))
	}

	// Recompute every week with the Go implementation.
	mustExec(t, conn, `DELETE FROM surveillance_status_computations`)
	forceStatusFallback(t)
	viaGo := runImport(t, conn)
	if viaGo.StatusSQLError == nil || viaGo.StatusWeeks != 4 {
		t.Fatalf("fallback run: %+v", viaGo)
	}
	fromGo := snapshotStatuses(t, conn)

	if strings.Join(fromSQL, "\n") != strings.Join(fromGo, "\n") {
		onlySQL, onlyGo := diff(fromSQL, fromGo), diff(fromGo, fromSQL)
		t.Fatalf("implementations disagree (%d statuses via SQL, %d via Go)\nonly SQL: %v\nonly Go: %v",
			len(fromSQL), len(fromGo), first(onlySQL, 10), first(onlyGo, 10))
	}
	t.Logf("%d statuses identical across both implementations", len(fromSQL))
}

func diff(a, b []string) []string {
	in := map[string]bool{}
	for _, s := range b {
		in[s] = true
	}
	var out []string
	for _, s := range a {
		if !in[s] {
			out = append(out, s)
		}
	}
	return out
}

func first(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
