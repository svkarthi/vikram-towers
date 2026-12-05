import { useState, type FormEvent } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  Checkbox,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  FormControlLabel,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import AddIcon from "@mui/icons-material/Add";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router-dom";
import {
  ApiError,
  cancelReservation,
  checkInReservation,
  checkOutReservation,
  createReservation,
  generateInvoiceForReservation,
  listReservations,
  searchAvailability,
  searchGuests,
  type BookingSource,
  type Reservation,
  type ReservationStatus,
} from "../api/client";

function todayISO(offsetDays = 0): string {
  const d = new Date();
  d.setDate(d.getDate() + offsetDays);
  return d.toISOString().slice(0, 10);
}

function formatINR(paise: number): string {
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency: "INR",
    maximumFractionDigits: 0,
  }).format(paise / 100);
}

const STATUS_COLOR: Record<
  ReservationStatus,
  "default" | "primary" | "success" | "warning" | "error" | "info"
> = {
  pending: "warning",
  confirmed: "info",
  checked_in: "success",
  checked_out: "default",
  cancelled: "error",
  no_show: "error",
};

export function ReservationsPage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [statusFilter, setStatusFilter] = useState<ReservationStatus | "">("");
  const [queryText, setQueryText] = useState("");
  const [createOpen, setCreateOpen] = useState(false);

  // New booking form state
  const [checkIn, setCheckIn] = useState(todayISO(0));
  const [checkOut, setCheckOut] = useState(todayISO(1));
  const [guestId, setGuestId] = useState("");
  const [selectedRoomIds, setSelectedRoomIds] = useState<string[]>([]);
  const [adults, setAdults] = useState("2");
  const [children, setChildren] = useState("0");
  const [source, setSource] = useState<BookingSource>("walk_in");
  const [notes, setNotes] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  // Cancel dialog state
  const [cancelTarget, setCancelTarget] = useState<Reservation | null>(null);
  const [cancelReason, setCancelReason] = useState("");
  const [cancelError, setCancelError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const reservationsQuery = useQuery({
    queryKey: ["reservations", statusFilter, queryText],
    queryFn: () => listReservations(statusFilter || undefined, queryText),
  });

  const guestsQuery = useQuery({
    queryKey: ["guests", "all-for-booking"],
    queryFn: () => searchGuests(""),
    enabled: createOpen,
  });

  const availabilityQuery = useQuery({
    queryKey: ["availability", checkIn, checkOut],
    queryFn: () => searchAvailability(checkIn, checkOut),
    enabled: createOpen && Boolean(checkIn && checkOut && checkOut > checkIn),
  });

  const createMutation = useMutation({
    mutationFn: createReservation,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["reservations"] });
      void queryClient.invalidateQueries({ queryKey: ["availability"] });
      setCreateOpen(false);
      setSelectedRoomIds([]);
      setNotes("");
      setFormError(null);
    },
    onError: (err) => {
      setFormError(err instanceof ApiError ? err.message : "Failed to create reservation.");
    },
  });

  const cancelMutation = useMutation({
    mutationFn: ({ id, reason, version }: { id: string; reason: string; version: number }) =>
      cancelReservation(id, { reason, version }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["reservations"] });
      void queryClient.invalidateQueries({ queryKey: ["availability"] });
      setCancelTarget(null);
      setCancelReason("");
      setCancelError(null);
    },
    onError: (err) => {
      setCancelError(err instanceof ApiError ? err.message : "Failed to cancel reservation.");
    },
  });

  const checkInMutation = useMutation({
    mutationFn: (id: string) => checkInReservation(id),
    onSuccess: () => {
      setActionError(null);
      void queryClient.invalidateQueries({ queryKey: ["reservations"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
    },
    onError: (err) => {
      setActionError(err instanceof ApiError ? err.message : "Check-in failed.");
    },
  });

  const checkOutMutation = useMutation({
    mutationFn: (id: string) => checkOutReservation(id),
    onSuccess: () => {
      setActionError(null);
      void queryClient.invalidateQueries({ queryKey: ["reservations"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
      void queryClient.invalidateQueries({ queryKey: ["housekeeping"] });
    },
    onError: (err) => {
      setActionError(err instanceof ApiError ? err.message : "Check-out failed.");
    },
  });

  const billMutation = useMutation({
    mutationFn: (reservationId: string) => generateInvoiceForReservation(reservationId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["invoices"] });
      navigate("/billing");
    },
    onError: (err) => {
      setActionError(err instanceof ApiError ? err.message : "Failed to generate invoice.");
    },
  });

  const toggleRoom = (roomId: string) => {
    setSelectedRoomIds((prev) =>
      prev.includes(roomId) ? prev.filter((id) => id !== roomId) : [...prev, roomId]
    );
  };

  const handleCreate = (e: FormEvent) => {
    e.preventDefault();
    setFormError(null);
    if (!guestId || selectedRoomIds.length === 0 || checkOut <= checkIn) {
      setFormError("Select a guest, valid check-in/check-out dates, and at least one available room.");
      return;
    }
    createMutation.mutate({
      guest_id: guestId,
      check_in_date: checkIn,
      check_out_date: checkOut,
      room_ids: selectedRoomIds,
      adults: Number(adults) || 1,
      children: Number(children) || 0,
      booking_source: source,
      notes: notes.trim(),
    });
  };

  const handleCancel = (e: FormEvent) => {
    e.preventDefault();
    setCancelError(null);
    if (!cancelTarget || !cancelReason.trim()) {
      setCancelError("Please provide a cancellation reason.");
      return;
    }
    cancelMutation.mutate({
      id: cancelTarget.id,
      reason: cancelReason.trim(),
      version: cancelTarget.version,
    });
  };

  return (
    <Stack spacing={3}>
      <Stack direction={{ xs: "column", sm: "row" }} justifyContent="space-between" spacing={2}>
        <Box>
          <Typography variant="h6">Reservations</Typography>
          <Typography variant="body2" color="text.secondary">
            Manage walk-in and advance bookings with live concurrency-safe room allocation.
          </Typography>
        </Box>
        <Button variant="contained" startIcon={<AddIcon />} onClick={() => setCreateOpen(true)}>
          New Reservation / Walk-In
        </Button>
      </Stack>

      <Stack direction={{ xs: "column", sm: "row" }} spacing={2}>
        <TextField
          size="small"
          placeholder="Search confirmation #, guest name, or phone"
          value={queryText}
          onChange={(e) => setQueryText(e.target.value)}
          sx={{ flexGrow: 1 }}
        />
        <FormControl size="small" sx={{ minWidth: 180 }}>
          <InputLabel id="res-status-filter">Status</InputLabel>
          <Select
            labelId="res-status-filter"
            label="Status"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value as ReservationStatus | "")}
          >
            <MenuItem value="">All Statuses</MenuItem>
            <MenuItem value="confirmed">Confirmed</MenuItem>
            <MenuItem value="checked_in">Checked In</MenuItem>
            <MenuItem value="checked_out">Checked Out</MenuItem>
            <MenuItem value="cancelled">Cancelled</MenuItem>
            <MenuItem value="no_show">No Show</MenuItem>
          </Select>
        </FormControl>
      </Stack>

      {actionError && <Alert severity="error" onClose={() => setActionError(null)}>{actionError}</Alert>}

      {reservationsQuery.isError && (
        <Alert severity="error">
          {reservationsQuery.error instanceof ApiError
            ? reservationsQuery.error.message
            : "Failed to load reservations."}
        </Alert>
      )}

      <Card variant="outlined">
        {reservationsQuery.isLoading ? (
          <Box sx={{ p: 4, display: "flex", justifyContent: "center" }}>
            <CircularProgress />
          </Box>
        ) : (
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Confirmation #</TableCell>
                  <TableCell>Guest</TableCell>
                  <TableCell>Stay Dates</TableCell>
                  <TableCell>Rooms</TableCell>
                  <TableCell>Subtotal</TableCell>
                  <TableCell>Status</TableCell>
                  <TableCell align="right">Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {(reservationsQuery.data ?? []).length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={7} align="center">
                      No reservations found.
                    </TableCell>
                  </TableRow>
                ) : (
                  (reservationsQuery.data ?? []).map((res) => (
                    <TableRow key={res.id}>
                      <TableCell>
                        <Typography variant="body2" fontWeight={600}>
                          {res.confirmation_no}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {res.booking_source}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <Typography variant="body2">{res.guest_name}</Typography>
                        <Typography variant="caption" color="text.secondary">
                          {res.guest_phone}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        {res.check_in_date} → {res.check_out_date} ({res.nights}n)
                      </TableCell>
                      <TableCell>
                        {res.rooms.map((rm) => rm.room_number).join(", ")}
                      </TableCell>
                      <TableCell>{formatINR(res.room_subtotal_paise)}</TableCell>
                      <TableCell>
                        <Chip
                          label={res.status}
                          color={STATUS_COLOR[res.status]}
                          size="small"
                        />
                      </TableCell>
                      <TableCell align="right">
                        <Stack direction="row" spacing={1} justifyContent="flex-end">
                          {(res.status === "pending" || res.status === "confirmed") && (
                            <>
                              <Button
                                size="small"
                                variant="contained"
                                color="success"
                                disabled={checkInMutation.isPending}
                                onClick={() => checkInMutation.mutate(res.id)}
                              >
                                Check In
                              </Button>
                              <Button
                                size="small"
                                color="error"
                                onClick={() => {
                                  setCancelTarget(res);
                                  setCancelReason("");
                                  setCancelError(null);
                                }}
                              >
                                Cancel
                              </Button>
                            </>
                          )}
                          {res.status === "checked_in" && (
                            <Button
                              size="small"
                              variant="contained"
                              color="primary"
                              disabled={checkOutMutation.isPending}
                              onClick={() => checkOutMutation.mutate(res.id)}
                            >
                              Check Out
                            </Button>
                          )}
                          {res.status !== "cancelled" && res.status !== "no_show" && (
                            <Button
                              size="small"
                              variant="outlined"
                              disabled={billMutation.isPending}
                              onClick={() => billMutation.mutate(res.id)}
                            >
                              Bill
                            </Button>
                          )}
                        </Stack>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Card>

      <Dialog open={createOpen} onClose={() => setCreateOpen(false)} fullWidth maxWidth="sm">
        <Box component="form" onSubmit={handleCreate} noValidate>
          <DialogTitle>New Reservation / Walk-In</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {formError && <Alert severity="error">{formError}</Alert>}
              <Stack direction="row" spacing={2}>
                <TextField
                  label="Check-in Date"
                  type="date"
                  value={checkIn}
                  onChange={(e) => {
                    setCheckIn(e.target.value);
                    setSelectedRoomIds([]);
                  }}
                  slotProps={{ inputLabel: { shrink: true } }}
                  fullWidth
                />
                <TextField
                  label="Check-out Date"
                  type="date"
                  value={checkOut}
                  onChange={(e) => {
                    setCheckOut(e.target.value);
                    setSelectedRoomIds([]);
                  }}
                  slotProps={{ inputLabel: { shrink: true } }}
                  fullWidth
                />
              </Stack>

              <FormControl fullWidth required>
                <InputLabel id="booking-guest">Guest</InputLabel>
                <Select
                  labelId="booking-guest"
                  label="Guest"
                  value={guestId}
                  onChange={(e) => setGuestId(e.target.value)}
                >
                  {(guestsQuery.data ?? []).map((g) => (
                    <MenuItem key={g.id} value={g.id}>
                      {g.full_name} ({g.phone})
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>

              <Box>
                <Typography variant="subtitle2" gutterBottom>
                  Available Rooms for {checkIn} → {checkOut}
                </Typography>
                {availabilityQuery.isLoading ? (
                  <CircularProgress size={20} />
                ) : (availabilityQuery.data ?? []).length === 0 ? (
                  <Alert severity="warning">No available rooms for the selected dates.</Alert>
                ) : (
                  <Stack spacing={0.5} sx={{ maxHeight: 180, overflowY: "auto", pl: 1 }}>
                    {(availabilityQuery.data ?? []).map((rm) => (
                      <FormControlLabel
                        key={rm.id}
                        control={
                          <Checkbox
                            checked={selectedRoomIds.includes(rm.id)}
                            onChange={() => toggleRoom(rm.id)}
                          />
                        }
                        label={`Room ${rm.room_number} — ${rm.room_type_name} (${formatINR(rm.base_tariff_paise)}/night)`}
                      />
                    ))}
                  </Stack>
                )}
              </Box>

              <Stack direction="row" spacing={2}>
                <TextField label="Adults" type="number" value={adults} onChange={(e) => setAdults(e.target.value)} fullWidth />
                <TextField label="Children" type="number" value={children} onChange={(e) => setChildren(e.target.value)} fullWidth />
                <FormControl fullWidth>
                  <InputLabel id="booking-source">Source</InputLabel>
                  <Select
                    labelId="booking-source"
                    label="Source"
                    value={source}
                    onChange={(e) => setSource(e.target.value as BookingSource)}
                  >
                    <MenuItem value="walk_in">Walk-In</MenuItem>
                    <MenuItem value="phone">Phone</MenuItem>
                    <MenuItem value="website">Website</MenuItem>
                    <MenuItem value="other">Other</MenuItem>
                  </Select>
                </FormControl>
              </Stack>

              <TextField
                label="Notes"
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                multiline
                rows={2}
                fullWidth
              />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button onClick={() => setCreateOpen(false)}>Close</Button>
            <Button type="submit" variant="contained" disabled={createMutation.isPending}>
              {createMutation.isPending ? "Booking…" : "Confirm Booking"}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      <Dialog open={Boolean(cancelTarget)} onClose={() => setCancelTarget(null)} fullWidth maxWidth="xs">
        <Box component="form" onSubmit={handleCancel} noValidate>
          <DialogTitle>Cancel Reservation {cancelTarget?.confirmation_no}</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {cancelError && <Alert severity="error">{cancelError}</Alert>}
              <Typography variant="body2" color="text.secondary">
                Cancelling will immediately release the allocated rooms for other bookings.
              </Typography>
              <TextField
                label="Cancellation Reason"
                value={cancelReason}
                onChange={(e) => setCancelReason(e.target.value)}
                required
                multiline
                rows={2}
                fullWidth
              />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button onClick={() => setCancelTarget(null)}>Keep Booking</Button>
            <Button type="submit" color="error" variant="contained" disabled={cancelMutation.isPending}>
              Confirm Cancellation
            </Button>
          </DialogActions>
        </Box>
      </Dialog>
    </Stack>
  );
}
