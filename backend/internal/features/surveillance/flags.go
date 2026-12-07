package surveillance

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/lib/pq"
)

// Go implementation of the weekly status rules in sql/flags.sql. The importer
// runs the SQL; this is the fallback when that statement fails, so a broken
// query or unexpected value never leaves the tiles and map without status.
// TestFlagImplementationsAgree keeps the two implementations identical.

// Severity 4..1 is Maroon, Red, Yellow, Green, as in flags.sql.
var severityStatus = [...]string{1: "GREEN", 2: "YELLOW", 3: "RED", 4: "MAROON"}

// cents is a NUMERIC(14,2) metric value as an exact count of hundredths.
type cents int64

func wholeCents(units int64) cents { return cents(units * 100) }

// parseCents reads PostgreSQL's text form of a NUMERIC(14,2), e.g. "12.50".
func parseCents(s string) (cents, error) {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, _ := strings.Cut(s, ".")
	if len(frac) > 2 {
		return 0, fmt.Errorf("metric value %q has more than two decimals", s)
	}
	frac += strings.Repeat("0", 2-len(frac))
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("metric value %q: %w", s, err)
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("metric value %q: %w", s, err)
	}
	v := cents(w*100 + f)
	if neg {
		v = -v
	}
	return v, nil
}

// factFlag is the flag one fact raises by its own subject's thresholds, or
// ok=false when it raises none. disease or indicator is the fact's subject name.
func factFlag(disease, indicator string, v cents) (subject string, severity int, ok bool) {
	pick := func(s int) (string, int, bool) {
		if s == 0 {
			return "", 0, false
		}
		return subject, s, true
	}
	switch disease {
	case "Plague", "Chikungunya", "Acute Flaccid Paralysis", "Yellow Fever",
		"Viral Haemorrhagic Fever", "Mpox", "Polio":
		subject = disease
		if v > 0 {
			return pick(4)
		}
	case "Dengue Fever", "Guinea Worm", "Leprosy", "Lymphatic Filariasis", "Onchocerciasis", "Schistosomiasis", "Trachoma":
		subject = disease
		if v > wholeCents(1) {
			return pick(3)
		}
	case "Influenza new subtype":
		subject = disease
		switch {
		case v > wholeCents(20):
			return pick(4)
		case v >= wholeCents(10):
			return pick(3)
		case v > wholeCents(1):
			return pick(2)
		case v == wholeCents(1):
			return pick(1)
		}
	case "Suspected Rabies":
		subject = disease
		switch {
		case v >= wholeCents(5):
			return pick(3)
		case v >= wholeCents(2) && v <= wholeCents(4):
			return pick(2)
		case v == wholeCents(1):
			return pick(1)
		}
	// Not in the scripts: IDSR-style thresholds until the surveillance team confirms them.
	case "Meningococcal Meningitis":
		subject = disease
		switch {
		case v >= wholeCents(5):
			return pick(4)
		case v >= wholeCents(2):
			return pick(3)
		case v >= wholeCents(1):
			return pick(2)
		}
	case "Shigella":
		subject = disease
		switch {
		case v >= wholeCents(5):
			return pick(3)
		case v >= wholeCents(2):
			return pick(2)
		case v >= wholeCents(1):
			return pick(1)
		}
	case "Anthrax":
		subject = disease
		if v >= wholeCents(1) {
			return pick(4)
		}
	case "Cholera":
		subject = disease
		if v >= wholeCents(10) {
			return pick(4)
		}
		return pick(3) // any reported cholera below 10, zero included
	case "Measles":
		subject = disease
		switch {
		case v > wholeCents(20):
			return pick(4)
		case v >= wholeCents(10):
			return pick(3)
		case v > wholeCents(5):
			return pick(2)
		}
		return pick(1)
	case "Malaria Diagnosed Deaths":
		subject = "Malaria"
		if v > 0 {
			return pick(4)
		}
	}
	if disease == "" && indicator == "Maternal Deaths" {
		subject = "Maternal Deaths"
		if v >= wholeCents(5) {
			return pick(4)
		}
		return pick(3)
	}
	return "", 0, false
}

// positivitySeverity flags malaria from facility test positivity: Red above
// 50%, Yellow above 30%. The rate is round(100*positives/tested, 1) with
// half-up rounding, as PostgreSQL rounds NUMERIC, computed exactly in integers.
func positivitySeverity(tested, positives cents) int {
	if tested <= 0 {
		return 0 // positives without tests give no rate
	}
	// tenths = round(1000*positives/tested), half up, for non-negative values.
	tenths := (2000*int64(positives) + int64(tested)) / (2 * int64(tested))
	switch {
	case tenths > 500:
		return 3
	case tenths > 300:
		return 2
	}
	return 0
}

// perinatalSeverity flags a facility-week's perinatal deaths like maternal deaths:
// Maroon from 5, Red for any other death.
func perinatalSeverity(deaths cents) int {
	switch {
	case deaths >= wholeCents(5):
		return 4
	case deaths > 0:
		return 3
	}
	return 0
}

func isPerinatalIndicator(indicator string) bool {
	switch indicator {
	case "Early Neonatal Deaths 0-7 days", "Fresh Still Birth Deaths", "Macerated Still Births":
		return true
	}
	return false
}

func isPositivityIndicator(indicator string) (tests, positives bool) {
	switch indicator {
	case "Cases Tested with RDT", "Cases Tested with Microscopy":
		return true, false
	case "RDT Positive Cases", "Microscopy Positive Cases":
		return false, true
	}
	return false, false
}

type statusKey struct {
	week, region, district, subCounty, subject string // location parts empty above their level
}

type facilityWeek struct{ week, facility string }

type positivityTotals struct {
	region, district, subCounty string
	tested, positives           cents
	hasTested, hasPositives     bool
}

type perinatalTotals struct {
	region, district, subCounty string
	deaths                      cents
}

// statusAggregator folds facts into the most severe flag per subject at each level.
type statusAggregator struct {
	worst      map[statusKey]int
	positivity map[facilityWeek]*positivityTotals
	perinatal  map[facilityWeek]*perinatalTotals
}

func newStatusAggregator() *statusAggregator {
	return &statusAggregator{
		worst:      map[statusKey]int{},
		positivity: map[facilityWeek]*positivityTotals{},
		perinatal:  map[facilityWeek]*perinatalTotals{},
	}
}

func (a *statusAggregator) raise(week, region, district, subCounty, subject string, severity int) {
	keys := []statusKey{
		{week: week, subject: subject},
		{week: week, region: region, subject: subject},
		{week: week, region: region, district: district, subject: subject},
	}
	if subCounty != "" {
		keys = append(keys, statusKey{week: week, region: region, district: district, subCounty: subCounty, subject: subject})
	}
	for _, k := range keys {
		if severity > a.worst[k] {
			a.worst[k] = severity
		}
	}
}

func (a *statusAggregator) add(week, facility, subCounty, district, region, disease, indicator string, v cents) {
	if subject, severity, ok := factFlag(disease, indicator, v); ok {
		a.raise(week, region, district, subCounty, subject, severity)
	}
	if isPerinatalIndicator(indicator) {
		k := facilityWeek{week, facility}
		p := a.perinatal[k]
		if p == nil {
			p = &perinatalTotals{region: region, district: district, subCounty: subCounty}
			a.perinatal[k] = p
		}
		p.deaths += v
	}
	if tests, positives := isPositivityIndicator(indicator); tests || positives {
		k := facilityWeek{week, facility}
		p := a.positivity[k]
		if p == nil {
			p = &positivityTotals{region: region, district: district, subCounty: subCounty}
			a.positivity[k] = p
		}
		if tests {
			p.tested += v
			p.hasTested = true
		} else {
			p.positives += v
			p.hasPositives = true
		}
	}
}

// finish adds the positivity flags, where a rate needs both tests and
// positives, and the perinatal flags.
func (a *statusAggregator) finish() map[statusKey]int {
	for k, p := range a.perinatal {
		if s := perinatalSeverity(p.deaths); s > 0 {
			a.raise(k.week, p.region, p.district, p.subCounty, "Perinatal Deaths", s)
		}
	}
	for k, p := range a.positivity {
		if !p.hasTested || !p.hasPositives {
			continue
		}
		if s := positivitySeverity(p.tested, p.positives); s > 0 {
			a.raise(k.week, p.region, p.district, p.subCounty, "Malaria", s)
		}
	}
	return a.worst
}

// computeStatusesGo does what flags.sql does for the weeks in target_weeks.
func computeStatusesGo(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT m.epi_week_id::text, m.facility_id::text, coalesce(sc.id::text, ''),
       dist.id::text, dist.region_id::text, coalesce(d.name, ''), coalesce(i.name, ''), m.metric_value::text
FROM facility_weekly_metrics m
JOIN target_weeks t ON t.id = m.epi_week_id
JOIN facilities f ON f.id = m.facility_id
JOIN districts dist ON dist.id = f.district_id
LEFT JOIN sub_counties sc ON sc.id = f.sub_county_id AND sc.district_id = dist.id
LEFT JOIN diseases d ON d.id = m.disease_id
LEFT JOIN indicators i ON i.id = m.indicator_id`)
	if err != nil {
		return err
	}
	agg := newStatusAggregator()
	for rows.Next() {
		var week, facility, subCounty, district, region, disease, indicator, value string
		if err := rows.Scan(&week, &facility, &subCounty, &district, &region, &disease, &indicator, &value); err != nil {
			rows.Close()
			return err
		}
		v, err := parseCents(value)
		if err != nil {
			rows.Close()
			return err
		}
		agg.add(week, facility, subCounty, district, region, disease, indicator, v)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	worst := agg.finish()

	n := len(worst)
	weeks, subjects, statuses := make([]string, 0, n), make([]string, 0, n), make([]string, 0, n)
	regions, districts, subCounties := make([]sql.NullString, 0, n), make([]sql.NullString, 0, n), make([]sql.NullString, 0, n)
	for k, s := range worst {
		weeks = append(weeks, k.week)
		regions = append(regions, sql.NullString{String: k.region, Valid: k.region != ""})
		districts = append(districts, sql.NullString{String: k.district, Valid: k.district != ""})
		subCounties = append(subCounties, sql.NullString{String: k.subCounty, Valid: k.subCounty != ""})
		subjects = append(subjects, k.subject)
		statuses = append(statuses, severityStatus[s])
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO diseases(name)
SELECT DISTINCT s FROM unnest($1::text[]) s
WHERE NOT EXISTS (SELECT 1 FROM indicators i WHERE i.name = s)
ON CONFLICT (name) DO NOTHING`, pq.Array(subjects)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM weekly_status s USING target_weeks t
WHERE s.epi_week_id = t.id`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO weekly_status(region_id, district_id, sub_county_id, disease_id, indicator_id, epi_week_id, status, source_name)
SELECT r.region::uuid, r.district::uuid, r.sub_county::uuid, d.id, i.id, r.week::uuid, r.status::risk_level, $7
FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[]) AS r(week, region, district, sub_county, subject, status)
LEFT JOIN indicators i ON i.name = r.subject
LEFT JOIN diseases d ON i.id IS NULL AND d.name = r.subject`,
		pq.Array(weeks), pq.Array(regions), pq.Array(districts), pq.Array(subCounties), pq.Array(subjects), pq.Array(statuses),
		"computed:flags:v"+strconv.Itoa(FlagRulesVersion)); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO surveillance_status_computations(epi_week_id, rules_version, computed_at)
SELECT id, $1, now() FROM target_weeks
ON CONFLICT (epi_week_id) DO UPDATE SET rules_version = EXCLUDED.rules_version, computed_at = EXCLUDED.computed_at`, FlagRulesVersion)
	return err
}
