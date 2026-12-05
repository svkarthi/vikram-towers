import * as SecureStore from "expo-secure-store";
import type { components } from "./generated";

export type HealthData = components["schemas"]["HealthData"];
export type RoleName = components["schemas"]["RoleName"];
export type User = components["schemas"]["User"];
export type AuthData = components["schemas"]["AuthData"];
export type LoginRequest = components["schemas"]["LoginRequest"];
export type RoomOperationalStatus = components["schemas"]["RoomOperationalStatus"];
export type Room = components["schemas"]["Room"];
export type UpdateRoomStatusRequest = components["schemas"]["UpdateRoomStatusRequest"];
export type Guest = components["schemas"]["Guest"];
export type CreateGuestRequest = components["schemas"]["CreateGuestRequest"];
export type ReservationStatus = components["schemas"]["ReservationStatus"];
export type AvailableRoom = components["schemas"]["AvailableRoom"];
export type Reservation = components["schemas"]["Reservation"];
export type CreateReservationRequest = components["schemas"]["CreateReservationRequest"];
export type Stay = components["schemas"]["Stay"];
export type HousekeepingTaskStatus = components["schemas"]["HousekeepingTaskStatus"];
export type HousekeepingTask = components["schemas"]["HousekeepingTask"];
export type DashboardMetrics = components["schemas"]["DashboardMetrics"];
export type Invoice = components["schemas"]["Invoice"];
export type PaymentMethod = components["schemas"]["PaymentMethod"];
export type ApiErrorEnvelope = components["schemas"]["ErrorResponse"];

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

const API_BASE_URL = (
  process.env.EXPO_PUBLIC_API_BASE_URL || "http://10.0.2.2:8080/api/v1"
).replace(/\/$/, "");

const ACCESS_TOKEN_KEY = "vt_access_token";
const REFRESH_TOKEN_KEY = "vt_refresh_token";

export async function getStoredTokens(): Promise<{
  accessToken: string | null;
  refreshToken: string | null;
}> {
  const [accessToken, refreshToken] = await Promise.all([
    SecureStore.getItemAsync(ACCESS_TOKEN_KEY),
    SecureStore.getItemAsync(REFRESH_TOKEN_KEY),
  ]);
  return { accessToken, refreshToken };
}

export async function setStoredTokens(
  accessToken: string,
  refreshToken: string
): Promise<void> {
  await Promise.all([
    SecureStore.setItemAsync(ACCESS_TOKEN_KEY, accessToken),
    SecureStore.setItemAsync(REFRESH_TOKEN_KEY, refreshToken),
  ]);
}

export async function clearStoredTokens(): Promise<void> {
  await Promise.all([
    SecureStore.deleteItemAsync(ACCESS_TOKEN_KEY),
    SecureStore.deleteItemAsync(REFRESH_TOKEN_KEY),
  ]);
}

async function parseError(response: Response): Promise<ApiError> {
  try {
    const body = (await response.json()) as ApiErrorEnvelope;
    if (body?.error?.code && body?.error?.message) {
      return new ApiError(response.status, body.error.code, body.error.message);
    }
  } catch {
    // fallback below
  }
  return new ApiError(
    response.status,
    "HTTP_ERROR",
    `Request failed with status ${response.status}`
  );
}

async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
  authenticated = false,
  allowRefresh = true
): Promise<T> {
  const headers: Record<string, string> = {
    Accept: "application/json",
  };
  if (options.body) {
    headers["Content-Type"] = "application/json";
  }

  if (authenticated) {
    const { accessToken } = await getStoredTokens();
    if (accessToken) {
      headers.Authorization = `Bearer ${accessToken}`;
    }
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      ...options,
      headers,
    });
  } catch {
    throw new ApiError(
      0,
      "NETWORK_ERROR",
      "Unable to reach the Vikram Towers API. Check your network and retry."
    );
  }

  if (response.status === 401 && authenticated && allowRefresh) {
    const { refreshToken } = await getStoredTokens();
    if (refreshToken) {
      try {
        const refreshed = await refreshSession(refreshToken);
        await setStoredTokens(refreshed.access_token, refreshed.refresh_token);
        return apiRequest<T>(path, options, true, false);
      } catch {
        await clearStoredTokens();
      }
    }
  }

  if (!response.ok) {
    throw await parseError(response);
  }

  const envelope = (await response.json()) as { data: T };
  return envelope.data;
}

export function fetchHealth(): Promise<HealthData> {
  return apiRequest<HealthData>("/health", { method: "GET" }, false);
}

export function login(req: LoginRequest): Promise<AuthData> {
  return apiRequest<AuthData>(
    "/auth/login",
    { method: "POST", body: JSON.stringify(req) },
    false
  );
}

export function refreshSession(refreshToken: string): Promise<AuthData> {
  return apiRequest<AuthData>(
    "/auth/refresh",
    { method: "POST", body: JSON.stringify({ refresh_token: refreshToken }) },
    false,
    false
  );
}

export function logout(refreshToken: string | null): Promise<{ status: string }> {
  return apiRequest<{ status: string }>(
    "/auth/logout",
    {
      method: "POST",
      body: JSON.stringify(refreshToken ? { refresh_token: refreshToken } : {}),
    },
    true,
    false
  );
}

export function getCurrentUser(): Promise<User> {
  return apiRequest<User>("/auth/me", { method: "GET" }, true);
}

export function listRooms(status?: RoomOperationalStatus): Promise<Room[]> {
  const qs = status ? `?status=${encodeURIComponent(status)}` : "";
  return apiRequest<Room[]>(`/rooms${qs}`, { method: "GET" }, true);
}

export function updateRoomStatus(
  id: string,
  req: UpdateRoomStatusRequest
): Promise<Room> {
  return apiRequest<Room>(
    `/rooms/${id}/status`,
    { method: "PATCH", body: JSON.stringify(req) },
    true
  );
}

export function searchGuests(q = ""): Promise<Guest[]> {
  const qs = q.trim() ? `?q=${encodeURIComponent(q.trim())}` : "";
  return apiRequest<Guest[]>(`/guests${qs}`, { method: "GET" }, true);
}

export function createGuest(req: CreateGuestRequest): Promise<Guest> {
  return apiRequest<Guest>(
    "/guests",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function searchAvailability(
  checkIn: string,
  checkOut: string
): Promise<AvailableRoom[]> {
  const params = new URLSearchParams({ check_in: checkIn, check_out: checkOut });
  return apiRequest<AvailableRoom[]>(`/availability?${params.toString()}`, { method: "GET" }, true);
}

export function listReservations(): Promise<Reservation[]> {
  return apiRequest<Reservation[]>("/reservations", { method: "GET" }, true);
}

export function createReservation(req: CreateReservationRequest): Promise<Reservation> {
  return apiRequest<Reservation>(
    "/reservations",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function checkInReservation(id: string): Promise<Stay> {
  return apiRequest<Stay>(
    `/reservations/${id}/check-in`,
    { method: "POST", body: JSON.stringify({}) },
    true
  );
}

export function checkOutReservation(id: string): Promise<Stay> {
  return apiRequest<Stay>(
    `/reservations/${id}/check-out`,
    { method: "POST", body: JSON.stringify({}) },
    true
  );
}

export function listHousekeepingTasks(): Promise<HousekeepingTask[]> {
  return apiRequest<HousekeepingTask[]>("/housekeeping/tasks", { method: "GET" }, true);
}

export function updateHousekeepingTask(
  id: string,
  status: HousekeepingTaskStatus,
  version: number
): Promise<HousekeepingTask> {
  return apiRequest<HousekeepingTask>(
    `/housekeeping/tasks/${id}`,
    { method: "PATCH", body: JSON.stringify({ status, version }) },
    true
  );
}

export function getDashboard(): Promise<DashboardMetrics> {
  return apiRequest<DashboardMetrics>("/dashboard", { method: "GET" }, true);
}

export function listInvoices(): Promise<Invoice[]> {
  return apiRequest<Invoice[]>("/invoices", { method: "GET" }, true);
}

export function recordCashPayment(
  invoiceId: string,
  amountPaise: number,
  notes = ""
): Promise<Invoice> {
  return apiRequest<Invoice>(
    `/invoices/${invoiceId}/payments`,
    {
      method: "POST",
      body: JSON.stringify({
        amount_paise: amountPaise,
        payment_method: "cash" satisfies PaymentMethod,
        notes,
      }),
    },
    true
  );
}
