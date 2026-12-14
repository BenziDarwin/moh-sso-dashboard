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
    getAdminOverviewFailedLogins: builder.query<FailedSignInsSummary, { from: string; to: string }>(
      {
        query: ({ from, to }) => ({
          url: `${API.admin.base}/auth/failed-signins`,
          params: { from, to },
          credentials: "include",
        }),
        transformResponse: (res: ApiEnvelope<FailedSignInsSummary>) => res.data,
        providesTags: ["Audit"],
      },
    ),
  }),
});

export const {
  useGetAdminOverviewUsersQuery,
  useGetAdminOverviewClientsQuery,
  useGetAdminOverviewFailedLoginsQuery,
} = adminOverviewApi;
