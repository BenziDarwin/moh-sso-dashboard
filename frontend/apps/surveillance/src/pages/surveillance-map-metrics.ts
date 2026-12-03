import type { FacilityWeeklyMetricsSummary } from "../types";
import { districtKey } from "./surveillance-geography";

export type AreaMetrics = { cases: number; facilities: number };

export const subcountyMetricKey = (district: string, subcounty: string) =>
  `${districtKey(district)}:${subcounty.trim().toLowerCase()}`;

/**
 * The week's totals keyed as the map's boundaries are: districts by name, and
 * sub-counties by district and sub-county name. The backend has already summed
 * the facts (see the facility-weekly-metrics summary endpoint).
 */
export function buildMapMetrics(summary?: FacilityWeeklyMetricsSummary) {
  const districts = new Map<string, AreaMetrics>();
  const subcounties = new Map<string, AreaMetrics>();
  for (const area of summary?.districts ?? []) {
    const key = districtKey(area.district_name);
    if (key) districts.set(key, { cases: area.cases, facilities: area.facilities });
  }
  for (const area of summary?.sub_counties ?? []) {
    if (!area.sub_county_name?.trim()) continue;
    subcounties.set(subcountyMetricKey(area.district_name, area.sub_county_name), {
      cases: area.cases,
      facilities: area.facilities,
    });
  }
  return { districts, subcounties };
}
