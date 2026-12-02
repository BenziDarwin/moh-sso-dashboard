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
