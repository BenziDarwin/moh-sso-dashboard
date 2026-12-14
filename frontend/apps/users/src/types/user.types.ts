export interface User {
  id: string;
  username: string;
  email?: string;
  firstName?: string;
  lastName?: string;
  enabled: boolean;
  emailVerified: boolean;
  isAdmin: boolean;
  isActive?: boolean;
  realmRoles: string[];
  clientRoles: Record<string, string[]>;
  lastLoginAt?: string | null;
  createdAt?: string;
  updatedAt?: string;
}

export interface CreateUserPayload {
  username: string;
  email: string;
  firstName?: string;
  lastName?: string;
  enabled?: boolean;
  emailVerified?: boolean;
  realmRoles?: string[];
  clientRoles?: Record<string, string[]>;
}

/** A Keycloak sign-in session: one browser, across the applications it opened. */
export interface UserSession {
  id: string;
  ipAddress: string;
  start: number;
  lastAccess: number;
  /** Client UUID to client ID. */
  clients: Record<string, string>;
}
