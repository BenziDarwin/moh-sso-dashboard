import { EXTENSION_API_VERSION, type ExtensionDefinition } from "@moh-sso/microfrontend";

/**
 * Report Scheduler's extensions. This entry holds metadata only: the portal
 * registers these without loading the app, and `load` fetches a widget's code
 * when a slot shows it to someone allowed to see it.
 */
export const extensions: ExtensionDefinition[] = [
  {
    id: "report-scheduler.scheduled-reports-summary",
    module: "@moh-sso/report-scheduler",
    apiVersion: EXTENSION_API_VERSION,
    title: "Scheduled reports",
    // The same access as the Report Scheduler screen and its schedules API.
    requirements: {
      requiredPermissions: ["report_scheduler:read"],
      requiredSystems: ["data-statistics"],
    },
    defaultSettings: { limit: 5, enabledOnly: true },
    validateSettings: (settings) => {
      const problems: string[] = [];
      const { limit, enabledOnly } = settings;
      if (typeof limit !== "number" || !Number.isInteger(limit) || limit < 1 || limit > 20) {
        problems.push("limit must be a whole number from 1 to 20");
      }
      if (typeof enabledOnly !== "boolean") problems.push("enabledOnly must be true or false");
      return problems;
    },
    defaultSlots: [{ slot: "admin.home.widgets", order: 10 }],
    load: () => import("./extensions/scheduled-reports-summary").then((module) => module.parcel),
  },
];
