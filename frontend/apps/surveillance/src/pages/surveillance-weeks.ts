import { useMemo } from "react";

import { useListEpiWeeksQuery } from "../api";
import type { EpiWeek } from "../types";

const EMPTY_WEEKS: EpiWeek[] = [];

/** The browser's local date as YYYY-MM-DD, comparable with an epi week's end date. */
function localDate(now: Date): string {
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
}

/**
 * Weeks that have already ended, most recent first. A week still in progress,
 * or still to come, has nothing complete to report, so it is never offered.
 */
export function completedWeeks(weeks: readonly EpiWeek[], now = new Date()): EpiWeek[] {
  const today = localDate(now);
  return weeks
    .filter(
      (week) => typeof week.week_end_date === "string" && week.week_end_date.slice(0, 10) < today,
    )
    .sort((a, b) => b.epi_year - a.epi_year || b.epi_week - a.epi_week);
}

/**
 * The completed epi weeks of the current year. In the first days of January no
 * week of the new year has ended yet, so last year's weeks are offered instead.
 */
export function useCompletedEpiWeeks() {
  const year = new Date().getFullYear();
  const currentQuery = useListEpiWeeksQuery(year);
  const currentWeeks = useMemo(
    () => completedWeeks(Array.isArray(currentQuery.data) ? currentQuery.data : EMPTY_WEEKS),
    [currentQuery.data],
  );
  const usePrevious = currentQuery.isSuccess && currentWeeks.length === 0;
  const previousQuery = useListEpiWeeksQuery(year - 1, { skip: !usePrevious });
  const previousWeeks = useMemo(
    () => completedWeeks(Array.isArray(previousQuery.data) ? previousQuery.data : EMPTY_WEEKS),
    [previousQuery.data],
  );

  return {
    weeks: usePrevious ? previousWeeks : currentWeeks,
    isLoading: currentQuery.isLoading || (usePrevious && previousQuery.isLoading),
    queries: [currentQuery, previousQuery],
  };
}
