package surveillance

import (
	"context"
	"fmt"
	"math/rand"
	"testing"

	"github.com/google/uuid"

	db "github.com/moh-sso-dashboard/internal/db/sqlc"
)

func TestListReportedEpiWeekIDsByYear(t *testing.T) {
	conn := tableImportDatabase(t)
	writeSource(t, conn, fmt.Sprintf(`INSERT INTO data VALUES
(%d,'Facility A','Region A','District A',NULL,'Measles Cases',4,2026,1),
(%d,'Facility A','Region A','District A',NULL,'Maternal Deaths',2,2026,2)`, rand.Int31(), rand.Int31()))
	runImport(t, conn)
	mustExec(t, conn, `INSERT INTO epi_weeks(epi_year,epi_week,week_start_date,week_end_date)
VALUES (2026,3,'2026-01-18','2026-01-24') ON CONFLICT DO NOTHING`)

	week := func(n int) uuid.UUID {
		var id uuid.UUID
		if err := conn.QueryRow(`SELECT id FROM epi_weeks WHERE epi_year=2026 AND epi_week=$1`, n).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	service := NewEpiWeekService(nil, NewEpiWeekRepository(db.NewStore(conn)))
	reported, err := service.ListReportedEpiWeekIDsByYear(context.Background(), 2026)
	if err != nil {
		t.Fatal(err)
	}
	// Week 2 has only an indicator fact and week 3 has none: neither has disease reports.
	if !reported[week(1)] || reported[week(2)] || reported[week(3)] || len(reported) != 1 {
		t.Fatalf("reported weeks = %v, want only week 1 (%s)", reported, week(1))
	}
}
