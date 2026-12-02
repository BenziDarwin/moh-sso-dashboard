/*
 * Shell copy of a @moh-sso/ui helper that is newer than the @moh-sso/ui
 * release pinned for production. The shell is built against the pinned
 * release (see scripts/check-npm-shell.mjs), so it cannot import new
 * exports until the next shared package release is pinned. Once it is,
 * import from "@moh-sso/ui" instead and delete this folder.
 */
export function formatDateTime(value?: string | number | null): string {
  if (!value) return "—";

  const timestamp = typeof value === "number" && value < 10_000_000_000 ? value * 1000 : value;

  const date = new Date(timestamp);

  if (Number.isNaN(date.getTime())) return "—";

  return new Intl.DateTimeFormat(undefined, {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

const WHOLE_VALUE_LABELS: Record<string, string> = {
  in_app: "In-app",
};

const ACRONYMS = new Set(["api", "http", "https", "id", "ip", "oidc", "saml", "sms", "sso", "url"]);

/**
 * Turns a stored code such as `PENDING`, `in_app` or `new_tab` into a
 * readable label ("Pending", "In-app", "New tab"). Acronyms stay upper
 * case ("sms" → "SMS"). Empty values become "—".
 */
export function formatCodeLabel(value?: string | null): string {
  const raw = value?.trim();
  if (!raw) return "—";

  const known = WHOLE_VALUE_LABELS[raw.toLowerCase()];
  if (known) return known;

  const words = raw
    .split(/[_\-\s]+/)
    .filter(Boolean)
    .map((word) => (ACRONYMS.has(word.toLowerCase()) ? word.toUpperCase() : word.toLowerCase()));

  const label = words.join(" ");
  return label.charAt(0).toUpperCase() + label.slice(1);
}
