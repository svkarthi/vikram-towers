import type { components } from "./generated";

export type HealthData = components["schemas"]["HealthData"];
export type HealthResponse = components["schemas"]["HealthResponse"];
export type RoleName = components["schemas"]["RoleName"];
export type User = components["schemas"]["User"];
export type AuthData = components["schemas"]["AuthData"];
export type LoginRequest = components["schemas"]["LoginRequest"];
export type CreateUserRequest = components["schemas"]["CreateUserRequest"];
export type UpdateUserRequest = components["schemas"]["UpdateUserRequest"];
export type RoomOperationalStatus = components["schemas"]["RoomOperationalStatus"];
export type RoomType = components["schemas"]["RoomType"];
export type CreateRoomTypeRequest = components["schemas"]["CreateRoomTypeRequest"];
export type Room = components["schemas"]["Room"];
export type CreateRoomRequest = components["schemas"]["CreateRoomRequest"];
export type UpdateRoomStatusRequest = components["schemas"]["UpdateRoomStatusRequest"];
export type Guest = components["schemas"]["Guest"];
export type CreateGuestRequest = components["schemas"]["CreateGuestRequest"];
export type UpdateGuestRequest = components["schemas"]["UpdateGuestRequest"];
export type ReservationStatus = components["schemas"]["ReservationStatus"];
export type BookingSource = components["schemas"]["BookingSource"];
export type AvailableRoom = components["schemas"]["AvailableRoom"];
export type Reservation = components["schemas"]["Reservation"];
export type CreateReservationRequest = components["schemas"]["CreateReservationRequest"];
export type CancelReservationRequest = components["schemas"]["CancelReservationRequest"];
export type Stay = components["schemas"]["Stay"];
export type HousekeepingTaskStatus = components["schemas"]["HousekeepingTaskStatus"];
export type HousekeepingTask = components["schemas"]["HousekeepingTask"];
export type CreateHousekeepingTaskRequest = components["schemas"]["CreateHousekeepingTaskRequest"];
export type UpdateHousekeepingTaskRequest = components["schemas"]["UpdateHousekeepingTaskRequest"];
export type MaintenanceIssue = components["schemas"]["MaintenanceIssue"];
export type CreateMaintenanceIssueRequest = components["schemas"]["CreateMaintenanceIssueRequest"];
export type PaymentMethod = components["schemas"]["PaymentMethod"];
export type InvoiceStatus = components["schemas"]["InvoiceStatus"];
export type HotelSettings = components["schemas"]["HotelSettings"];
export type UpdateHotelSettingsRequest = components["schemas"]["UpdateHotelSettingsRequest"];
export type Invoice = components["schemas"]["Invoice"];
export type AddInvoiceItemRequest = components["schemas"]["AddInvoiceItemRequest"];
export type RecordPaymentRequest = components["schemas"]["RecordPaymentRequest"];
export type RefundPaymentRequest = components["schemas"]["RefundPaymentRequest"];
export type DashboardMetrics = components["schemas"]["DashboardMetrics"];
export type OccupancyReport = components["schemas"]["OccupancyReport"];
export type RevenueReport = components["schemas"]["RevenueReport"];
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

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL?.replace(/\/$/, "") ||
  "http://localhost:8080/api/v1";

const STORAGE_ACCESS_KEY = "vt_access_token";
const STORAGE_REFRESH_KEY = "vt_refresh_token";

export function getStoredTokens(): {
  accessToken: string | null;
  refreshToken: string | null;
} {
  return {
    accessToken: sessionStorage.getItem(STORAGE_ACCESS_KEY),
    refreshToken: sessionStorage.getItem(STORAGE_REFRESH_KEY),
  };
}

export function setStoredTokens(accessToken: string, refreshToken: string) {
  sessionStorage.setItem(STORAGE_ACCESS_KEY, accessToken);
  sessionStorage.setItem(STORAGE_REFRESH_KEY, refreshToken);
}

export function clearStoredTokens() {
  sessionStorage.removeItem(STORAGE_ACCESS_KEY);
  sessionStorage.removeItem(STORAGE_REFRESH_KEY);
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
  const headers = new Headers(options.headers);
  headers.set("Accept", "application/json");
  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  if (authenticated) {
    const { accessToken } = getStoredTokens();
    if (accessToken) {
      headers.set("Authorization", `Bearer ${accessToken}`);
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
      "Unable to reach the Vikram Towers API. Check your connection and retry."
    );
  }

  if (response.status === 401 && authenticated && allowRefresh) {
    const { refreshToken } = getStoredTokens();
    if (refreshToken) {
      try {
        const refreshed = await refreshSession(refreshToken);
        setStoredTokens(refreshed.access_token, refreshed.refresh_token);
        return apiRequest<T>(path, options, true, false);
      } catch {
        clearStoredTokens();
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

export function listUsers(): Promise<User[]> {
  return apiRequest<User[]>("/users", { method: "GET" }, true);
}

export function createUser(req: CreateUserRequest): Promise<User> {
  return apiRequest<User>(
    "/users",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function updateUser(id: string, req: UpdateUserRequest): Promise<User> {
  return apiRequest<User>(
    `/users/${id}`,
    { method: "PATCH", body: JSON.stringify(req) },
    true
  );
}

export function listRoomTypes(): Promise<RoomType[]> {
  return apiRequest<RoomType[]>("/room-types", { method: "GET" }, true);
}

export function createRoomType(req: CreateRoomTypeRequest): Promise<RoomType> {
  return apiRequest<RoomType>(
    "/room-types",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function listRooms(status?: RoomOperationalStatus): Promise<Room[]> {
  const qs = status ? `?status=${encodeURIComponent(status)}` : "";
  return apiRequest<Room[]>(`/rooms${qs}`, { method: "GET" }, true);
}

export function createRoom(req: CreateRoomRequest): Promise<Room> {
  return apiRequest<Room>(
    "/rooms",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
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

export function updateGuest(id: string, req: UpdateGuestRequest): Promise<Guest> {
  return apiRequest<Guest>(
    `/guests/${id}`,
    { method: "PATCH", body: JSON.stringify(req) },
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

export function listReservations(status?: ReservationStatus, q = ""): Promise<Reservation[]> {
  const params = new URLSearchParams();
  if (status) params.set("status", status);
  if (q.trim()) params.set("q", q.trim());
  const qs = params.toString() ? `?${params.toString()}` : "";
  return apiRequest<Reservation[]>(`/reservations${qs}`, { method: "GET" }, true);
}

export function createReservation(req: CreateReservationRequest): Promise<Reservation> {
  return apiRequest<Reservation>(
    "/reservations",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function cancelReservation(
  id: string,
  req: CancelReservationRequest
): Promise<Reservation> {
  return apiRequest<Reservation>(
    `/reservations/${id}/cancel`,
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function checkInReservation(id: string, notes = ""): Promise<Stay> {
  return apiRequest<Stay>(
    `/reservations/${id}/check-in`,
    { method: "POST", body: JSON.stringify({ notes }) },
    true
  );
}

export function checkOutReservation(
  id: string,
  notes = "",
  settlementOverride = false
): Promise<Stay> {
  return apiRequest<Stay>(
    `/reservations/${id}/check-out`,
    {
      method: "POST",
      body: JSON.stringify({ notes, settlement_override: settlementOverride }),
    },
    true
  );
}

export function listHousekeepingTasks(): Promise<HousekeepingTask[]> {
  return apiRequest<HousekeepingTask[]>("/housekeeping/tasks", { method: "GET" }, true);
}

export function createHousekeepingTask(
  req: CreateHousekeepingTaskRequest
): Promise<HousekeepingTask> {
  return apiRequest<HousekeepingTask>(
    "/housekeeping/tasks",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function updateHousekeepingTask(
  id: string,
  req: UpdateHousekeepingTaskRequest
): Promise<HousekeepingTask> {
  return apiRequest<HousekeepingTask>(
    `/housekeeping/tasks/${id}`,
    { method: "PATCH", body: JSON.stringify(req) },
    true
  );
}

export function listMaintenanceIssues(): Promise<MaintenanceIssue[]> {
  return apiRequest<MaintenanceIssue[]>("/maintenance/issues", { method: "GET" }, true);
}

export function reportMaintenanceIssue(
  req: CreateMaintenanceIssueRequest
): Promise<MaintenanceIssue> {
  return apiRequest<MaintenanceIssue>(
    "/maintenance/issues",
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function resolveMaintenanceIssue(
  id: string,
  version: number
): Promise<MaintenanceIssue> {
  return apiRequest<MaintenanceIssue>(
    `/maintenance/issues/${id}/resolve`,
    { method: "POST", body: JSON.stringify({ version }) },
    true
  );
}

export function getDashboard(): Promise<DashboardMetrics> {
  return apiRequest<DashboardMetrics>("/dashboard", { method: "GET" }, true);
}

export function getHotelSettings(): Promise<HotelSettings> {
  return apiRequest<HotelSettings>("/settings", { method: "GET" }, true);
}

export function updateHotelSettings(
  req: UpdateHotelSettingsRequest
): Promise<HotelSettings> {
  return apiRequest<HotelSettings>(
    "/settings",
    { method: "PATCH", body: JSON.stringify(req) },
    true
  );
}

export function listInvoices(): Promise<Invoice[]> {
  return apiRequest<Invoice[]>("/invoices", { method: "GET" }, true);
}

export function getInvoice(id: string): Promise<Invoice> {
  return apiRequest<Invoice>(`/invoices/${id}`, { method: "GET" }, true);
}

export function generateInvoiceForReservation(
  reservationId: string
): Promise<Invoice> {
  return apiRequest<Invoice>(
    `/reservations/${reservationId}/invoice`,
    { method: "POST" },
    true
  );
}

export function addInvoiceItem(
  invoiceId: string,
  req: AddInvoiceItemRequest
): Promise<Invoice> {
  return apiRequest<Invoice>(
    `/invoices/${invoiceId}/items`,
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function recordPayment(
  invoiceId: string,
  req: RecordPaymentRequest
): Promise<Invoice> {
  return apiRequest<Invoice>(
    `/invoices/${invoiceId}/payments`,
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function refundPayment(
  paymentId: string,
  req: RefundPaymentRequest
): Promise<Invoice> {
  return apiRequest<Invoice>(
    `/payments/${paymentId}/refund`,
    { method: "POST", body: JSON.stringify(req) },
    true
  );
}

export function getOccupancyReport(
  from: string,
  to: string
): Promise<OccupancyReport> {
  const qs = new URLSearchParams({ from, to }).toString();
  return apiRequest<OccupancyReport>(`/reports/occupancy?${qs}`, { method: "GET" }, true);
}

export function getRevenueReport(
  from: string,
  to: string
): Promise<RevenueReport> {
  const qs = new URLSearchParams({ from, to }).toString();
  return apiRequest<RevenueReport>(`/reports/revenue?${qs}`, { method: "GET" }, true);
}
