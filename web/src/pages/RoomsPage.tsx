import { useState, type FormEvent, type ReactElement } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  Grid2,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import AddIcon from "@mui/icons-material/Add";
import BlockIcon from "@mui/icons-material/Block";
import BuildIcon from "@mui/icons-material/Build";
import CheckCircleIcon from "@mui/icons-material/CheckCircle";
import CleaningServicesIcon from "@mui/icons-material/CleaningServices";
import HotelIcon from "@mui/icons-material/Hotel";
import WarningAmberIcon from "@mui/icons-material/WarningAmber";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ApiError,
  createRoom,
  createRoomType,
  listRooms,
  listRoomTypes,
  updateRoomStatus,
  type Room,
  type RoomOperationalStatus,
} from "../api/client";
import { useAuth } from "../auth/AuthContext";

const STATUS_META: Record<
  RoomOperationalStatus,
  {
    label: string;
    color: "success" | "primary" | "warning" | "info" | "error" | "default";
    icon: ReactElement;
  }
> = {
  available: { label: "Available", color: "success", icon: <CheckCircleIcon fontSize="small" /> },
  occupied: { label: "Occupied", color: "primary", icon: <HotelIcon fontSize="small" /> },
  dirty: { label: "Dirty", color: "warning", icon: <WarningAmberIcon fontSize="small" /> },
  cleaning: { label: "Cleaning", color: "info", icon: <CleaningServicesIcon fontSize="small" /> },
  maintenance: { label: "Maintenance", color: "error", icon: <BuildIcon fontSize="small" /> },
  out_of_service: { label: "Out of Service", color: "default", icon: <BlockIcon fontSize="small" /> },
};

const ALL_STATUSES: RoomOperationalStatus[] = [
  "available",
  "occupied",
  "dirty",
  "cleaning",
  "maintenance",
  "out_of_service",
];

function formatMoney(paise: number, currency: string): string {
  const amount = paise / 100;
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency: currency || "INR",
    maximumFractionDigits: 0,
  }).format(amount);
}

export function RoomsPage() {
  const { hasAnyRole } = useAuth();
  const canManage = hasAnyRole("administrator", "manager");
  const queryClient = useQueryClient();

  const [statusFilter, setStatusFilter] = useState<RoomOperationalStatus | "">("");
  const [roomTypeDialogOpen, setRoomTypeDialogOpen] = useState(false);
  const [roomDialogOpen, setRoomDialogOpen] = useState(false);

  // Room Type form state
  const [rtName, setRtName] = useState("");
  const [rtDesc, setRtDesc] = useState("");
  const [rtAdults, setRtAdults] = useState("2");
  const [rtChildren, setRtChildren] = useState("1");
  const [rtTariffRupees, setRtTariffRupees] = useState("2500");
  const [rtError, setRtError] = useState<string | null>(null);

  // Room form state
  const [rmNumber, setRmNumber] = useState("");
  const [rmFloor, setRmFloor] = useState("");
  const [rmTypeId, setRmTypeId] = useState("");
  const [rmNotes, setRmNotes] = useState("");
  const [rmError, setRmError] = useState<string | null>(null);

  const roomTypesQuery = useQuery({
    queryKey: ["room-types"],
    queryFn: listRoomTypes,
  });

  const roomsQuery = useQuery({
    queryKey: ["rooms", statusFilter],
    queryFn: () => listRooms(statusFilter || undefined),
  });

  const createTypeMutation = useMutation({
    mutationFn: createRoomType,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["room-types"] });
      setRoomTypeDialogOpen(false);
      setRtName("");
      setRtDesc("");
      setRtError(null);
    },
    onError: (err) => {
      setRtError(err instanceof ApiError ? err.message : "Failed to create room type.");
    },
  });

  const createRoomMutation = useMutation({
    mutationFn: createRoom,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
      setRoomDialogOpen(false);
      setRmNumber("");
      setRmFloor("");
      setRmNotes("");
      setRmError(null);
    },
    onError: (err) => {
      setRmError(err instanceof ApiError ? err.message : "Failed to create room.");
    },
  });

  const statusMutation = useMutation({
    mutationFn: ({ room, status }: { room: Room; status: RoomOperationalStatus }) =>
      updateRoomStatus(room.id, {
        operational_status: status,
        version: room.version,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
    },
  });

  const handleCreateRoomType = (e: FormEvent) => {
    e.preventDefault();
    setRtError(null);
    const adults = Number(rtAdults);
    const children = Number(rtChildren);
    const paise = Math.round(Number(rtTariffRupees) * 100);
    if (!rtName.trim() || !Number.isFinite(paise) || paise < 0 || adults < 1) {
      setRtError("Enter a valid room type name, adult capacity, and tariff.");
      return;
    }
    createTypeMutation.mutate({
      name: rtName.trim(),
      description: rtDesc.trim(),
      max_adults: adults,
      max_children: children,
      base_tariff_paise: paise,
      currency_code: "INR",
    });
  };

  const handleCreateRoom = (e: FormEvent) => {
    e.preventDefault();
    setRmError(null);
    if (!rmNumber.trim() || !rmTypeId) {
      setRmError("Room number and room type are required.");
      return;
    }
    createRoomMutation.mutate({
      room_number: rmNumber.trim(),
      floor: rmFloor.trim(),
      room_type_id: rmTypeId,
      notes: rmNotes.trim(),
    });
  };

  return (
    <Stack spacing={3}>
      <Stack direction={{ xs: "column", sm: "row" }} justifyContent="space-between" spacing={2}>
        <Box>
          <Typography variant="h6">Room Status Board</Typography>
          <Typography variant="body2" color="text.secondary">
            Operational room status (separate from future reservation availability).
          </Typography>
        </Box>
        {canManage && (
          <Stack direction="row" spacing={1}>
            <Button variant="outlined" startIcon={<AddIcon />} onClick={() => setRoomTypeDialogOpen(true)}>
              Room Type
            </Button>
            <Button variant="contained" startIcon={<AddIcon />} onClick={() => setRoomDialogOpen(true)}>
              Add Room
            </Button>
          </Stack>
        )}
      </Stack>

      <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
        <Chip
          label="All"
          color={statusFilter === "" ? "primary" : "default"}
          variant={statusFilter === "" ? "filled" : "outlined"}
          onClick={() => setStatusFilter("")}
        />
        {ALL_STATUSES.map((st) => (
          <Chip
            key={st}
            icon={STATUS_META[st].icon}
            label={STATUS_META[st].label}
            color={statusFilter === st ? STATUS_META[st].color : "default"}
            variant={statusFilter === st ? "filled" : "outlined"}
            onClick={() => setStatusFilter(st)}
          />
        ))}
      </Stack>

      {roomsQuery.isError && (
        <Alert severity="error">
          {roomsQuery.error instanceof ApiError ? roomsQuery.error.message : "Failed to load rooms."}
        </Alert>
      )}

      {roomsQuery.isLoading ? (
        <Box sx={{ py: 6, display: "flex", justifyContent: "center" }}>
          <CircularProgress />
        </Box>
      ) : (roomsQuery.data ?? []).length === 0 ? (
        <Alert severity="info">
          No rooms match the current filter. {canManage ? "Add a room type and physical rooms to get started." : ""}
        </Alert>
      ) : (
        <Grid2 container spacing={2}>
          {(roomsQuery.data ?? []).map((room) => {
            const meta = STATUS_META[room.operational_status];
            return (
              <Grid2 key={room.id} size={{ xs: 12, sm: 6, md: 4, lg: 3 }}>
                <Card variant="outlined" sx={{ height: "100%" }}>
                  <CardContent>
                    <Stack spacing={1.5}>
                      <Stack direction="row" justifyContent="space-between" alignItems="center">
                        <Typography variant="h6">Room {room.room_number}</Typography>
                        <Chip
                          icon={meta.icon}
                          label={meta.label}
                          color={meta.color}
                          size="small"
                        />
                      </Stack>
                      <Typography variant="body2" color="text.secondary">
                        {room.room_type_name}
                        {room.floor ? ` · Floor ${room.floor}` : ""}
                      </Typography>
                      <Typography variant="body2" fontWeight={600}>
                        {formatMoney(room.base_tariff_paise, room.currency_code)} / night
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        Capacity: {room.max_adults} adults, {room.max_children} children
                      </Typography>
                      <FormControl size="small" fullWidth>
                        <InputLabel id={`status-${room.id}`}>Update Status</InputLabel>
                        <Select
                          labelId={`status-${room.id}`}
                          label="Update Status"
                          value={room.operational_status}
                          disabled={statusMutation.isPending}
                          onChange={(e) =>
                            statusMutation.mutate({
                              room,
                              status: e.target.value as RoomOperationalStatus,
                            })
                          }
                        >
                          {ALL_STATUSES.map((st) => (
                            <MenuItem key={st} value={st}>
                              {STATUS_META[st].label}
                            </MenuItem>
                          ))}
                        </Select>
                      </FormControl>
                    </Stack>
                  </CardContent>
                </Card>
              </Grid2>
            );
          })}
        </Grid2>
      )}

      <Dialog open={roomTypeDialogOpen} onClose={() => setRoomTypeDialogOpen(false)} fullWidth maxWidth="xs">
        <Box component="form" onSubmit={handleCreateRoomType} noValidate>
          <DialogTitle>Create Room Type</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {rtError && <Alert severity="error">{rtError}</Alert>}
              <TextField label="Name" value={rtName} onChange={(e) => setRtName(e.target.value)} required fullWidth />
              <TextField label="Description" value={rtDesc} onChange={(e) => setRtDesc(e.target.value)} fullWidth />
              <Stack direction="row" spacing={2}>
                <TextField label="Max Adults" type="number" value={rtAdults} onChange={(e) => setRtAdults(e.target.value)} fullWidth />
                <TextField label="Max Children" type="number" value={rtChildren} onChange={(e) => setRtChildren(e.target.value)} fullWidth />
              </Stack>
              <TextField label="Standard Tariff (INR)" type="number" value={rtTariffRupees} onChange={(e) => setRtTariffRupees(e.target.value)} required fullWidth />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button onClick={() => setRoomTypeDialogOpen(false)}>Cancel</Button>
            <Button type="submit" variant="contained" disabled={createTypeMutation.isPending}>Create</Button>
          </DialogActions>
        </Box>
      </Dialog>

      <Dialog open={roomDialogOpen} onClose={() => setRoomDialogOpen(false)} fullWidth maxWidth="xs">
        <Box component="form" onSubmit={handleCreateRoom} noValidate>
          <DialogTitle>Add Physical Room</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {rmError && <Alert severity="error">{rmError}</Alert>}
              <TextField label="Room Number" value={rmNumber} onChange={(e) => setRmNumber(e.target.value)} required fullWidth />
              <TextField label="Floor / Wing" value={rmFloor} onChange={(e) => setRmFloor(e.target.value)} fullWidth />
              <FormControl fullWidth required>
                <InputLabel id="room-type-select">Room Type</InputLabel>
                <Select
                  labelId="room-type-select"
                  label="Room Type"
                  value={rmTypeId}
                  onChange={(e) => setRmTypeId(e.target.value)}
                >
                  {(roomTypesQuery.data ?? []).map((rt) => (
                    <MenuItem key={rt.id} value={rt.id}>
                      {rt.name} ({formatMoney(rt.base_tariff_paise, rt.currency_code)})
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
              <TextField label="Notes" value={rmNotes} onChange={(e) => setRmNotes(e.target.value)} multiline rows={2} fullWidth />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button onClick={() => setRoomDialogOpen(false)}>Cancel</Button>
            <Button type="submit" variant="contained" disabled={createRoomMutation.isPending}>Add Room</Button>
          </DialogActions>
        </Box>
      </Dialog>
    </Stack>
  );
}
