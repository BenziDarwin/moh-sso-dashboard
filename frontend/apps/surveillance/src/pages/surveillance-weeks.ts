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
 * The weeks worth offering: those with reports. A finished week whose data has
 * not arrived would only show an empty dashboard. Without any reported week the
 * newest completed week is kept, so the page still has a week to show.
 */
export function reportedWeeks(weeks: readonly EpiWeek[]): EpiWeek[] {
  const reported = weeks.filter((week) => week.has_reports);
  return reported.length ? reported : weeks.slice(0, 1);
}

/** The week a page opens on: the newest of the offered weeks. */
export function defaultWeek(weeks: readonly EpiWeek[]): EpiWeek | undefined {
  return weeks[0];
}

/**
 * The completed epi weeks of the current year that have reports. Early in January no week of the
 * new year has ended, or none has reports yet, so last year's weeks are offered.
 */
export function useCompletedEpiWeeks() {
  const year = new Date().getFullYear();
  const currentQuery = useListEpiWeeksQuery(year);
  const currentWeeks = useMemo(
    () => completedWeeks(Array.isArray(currentQuery.data) ? currentQuery.data : EMPTY_WEEKS),
    [currentQuery.data],
  );
  const usePrevious = currentQuery.isSuccess && !currentWeeks.some((week) => week.has_reports);
  const previousQuery = useListEpiWeeksQuery(year - 1, { skip: !usePrevious });
  const previousWeeks = useMemo(
    () => completedWeeks(Array.isArray(previousQuery.data) ? previousQuery.data : EMPTY_WEEKS),
    [previousQuery.data],
  );

  // Last year's weeks are used only if it has reports or this year has no completed week.
  const weeks = reportedWeeks(
    usePrevious && (previousWeeks.some((week) => week.has_reports) || !currentWeeks.length)
      ? previousWeeks
      : currentWeeks,
  );

  return {
    weeks,
    defaultWeek: defaultWeek(weeks),
    isLoading: currentQuery.isLoading || (usePrevious && previousQuery.isLoading),
    queries: [currentQuery, previousQuery],
  };
}
