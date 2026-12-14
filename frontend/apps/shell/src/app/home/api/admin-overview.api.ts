import { API } from "@moh-sso/config";
import { baseApi } from "@moh-sso/api";

/**
 * Lightweight summaries for the Admin Overview signal tiles.
 *
 * Users and clients reuse their list endpoints and cache tags. The auth-owned
 * sign-in summary reads the event names emitted by this host, including legacy
 * events, and returns the count and recent attempts from the same window.
 * These queries keep the overview independent of microfrontend bundles.
 */

type ApiEnvelope<T> = {
  success: boolean;
  data: T;
};

type EnabledRecord = {
  enabled?: boolean;
  isActive?: boolean;
};

export type EnabledSummary = {
  total: number;
  disabled: number;
};

export type FailedSignIn = {
  id: string;
  createdAt: string;
  username: string;
  clientId: string;
  ip: string;
};

export type FailedSignInsSummary = {
  count: number;
  from: string;
  to: string;
  items: FailedSignIn[];
};

// API types do not validate runtime payloads. Keep a malformed summary from
// crashing the dashboard or appearing as a confirmed zero failures.
function parseFailedSignInsSummary(value: unknown): FailedSignInsSummary | null {
  if (!value || typeof value !== "object") return null;
  const summary = value as Partial<FailedSignInsSummary>;
  if (
    !Number.isSafeInteger(summary.count) ||
    typeof summary.count !== "number" ||
    summary.count < 0 ||
    typeof summary.from !== "string" ||
    typeof summary.to !== "string" ||
    !Array.isArray(summary.items) ||
    summary.items.length > summary.count ||
    !summary.items.every((item: unknown) => {
      if (!item || typeof item !== "object") return false;
      const attempt = item as Partial<FailedSignIn>;
      return [attempt.id, attempt.createdAt, attempt.username, attempt.clientId, attempt.ip].every(
        (field) => typeof field === "string",
      );
    })
  )
    return null;
  return summary as FailedSignInsSummary;
}

const summarise = (records: EnabledRecord[] | null | undefined): EnabledSummary => {
  const list = Array.isArray(records) ? records : [];
  return {
    total: list.length,
    disabled: list.filter((record) => (record.enabled ?? record.isActive ?? true) === false).length,
  };
};

export const adminOverviewApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    getAdminOverviewUsers: builder.query<EnabledSummary, void>({
      query: () => ({ url: API.admin.users.list(), credentials: "include" }),
      transformResponse: (res: ApiEnvelope<EnabledRecord[]>) => summarise(res?.data),
      providesTags: [{ type: "User", id: "LIST" }],
    }),
    getAdminOverviewClients: builder.query<EnabledSummary, void>({
      query: () => ({ url: API.clients.list(), credentials: "include" }),
      transformResponse: (res: ApiEnvelope<EnabledRecord[]>) => summarise(res?.data),
      providesTags: [{ type: "Client", id: "LIST" }],
    }),
    getAdminOverviewFailedLogins: builder.query<
      FailedSignInsSummary | null,
      { from: string; to: string }
    >({
      query: ({ from, to }) => ({
        url: `${API.admin.base}/auth/failed-signins`,
        params: { from, to },
        credentials: "include",
      }),
      transformResponse: (res: ApiEnvelope<unknown> | null) => parseFailedSignInsSummary(res?.data),
      providesTags: ["Audit"],
    }),
  }),
});

export const {
  useGetAdminOverviewUsersQuery,
  useGetAdminOverviewClientsQuery,
  useGetAdminOverviewFailedLoginsQuery,
} = adminOverviewApi;
