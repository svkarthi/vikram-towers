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
  Tab,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tabs,
  TextField,
  Typography,
} from "@mui/material";
import AddIcon from "@mui/icons-material/Add";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ApiError,
  listHousekeepingTasks,
  listMaintenanceIssues,
  listRooms,
  reportMaintenanceIssue,
  resolveMaintenanceIssue,
  updateHousekeepingTask,
  type HousekeepingTask,
  type HousekeepingTaskStatus,
} from "../api/client";

export function HousekeepingPage() {
  const queryClient = useQueryClient();
  const [tab, setTab] = useState(0);
  const [issueDialogOpen, setIssueDialogOpen] = useState(false);

  const [roomId, setRoomId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [severity, setSeverity] = useState("medium");
  const [outOfService, setOutOfService] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  const tasksQuery = useQuery({
    queryKey: ["housekeeping", "tasks"],
    queryFn: listHousekeepingTasks,
  });

  const issuesQuery = useQuery({
    queryKey: ["housekeeping", "issues"],
    queryFn: listMaintenanceIssues,
  });

  const roomsQuery = useQuery({
    queryKey: ["rooms", "all"],
    queryFn: () => listRooms(),
    enabled: issueDialogOpen,
  });

  const updateTaskMutation = useMutation({
    mutationFn: ({ task, status }: { task: HousekeepingTask; status: HousekeepingTaskStatus }) =>
      updateHousekeepingTask(task.id, { status, version: task.version }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["housekeeping", "tasks"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
    },
  });

  const reportIssueMutation = useMutation({
    mutationFn: reportMaintenanceIssue,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["housekeeping", "issues"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
      setIssueDialogOpen(false);
      setRoomId("");
      setTitle("");
      setDescription("");
      setOutOfService(false);
      setFormError(null);
    },
    onError: (err) => {
      setFormError(err instanceof ApiError ? err.message : "Failed to report issue.");
    },
  });

  const resolveIssueMutation = useMutation({
    mutationFn: ({ id, version }: { id: string; version: number }) =>
      resolveMaintenanceIssue(id, version),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["housekeeping", "issues"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
    },
  });

  const handleReportIssue = (e: FormEvent) => {
    e.preventDefault();
    setFormError(null);
    if (!roomId || !title.trim()) {
      setFormError("Room and issue title are required.");
      return;
    }
    reportIssueMutation.mutate({
      room_id: roomId,
      title: title.trim(),
      description: description.trim(),
      severity,
      mark_out_of_service: outOfService,
    });
  };

  return (
    <Stack spacing={3}>
      <Stack direction={{ xs: "column", sm: "row" }} justifyContent="space-between" spacing={2}>
        <Box>
          <Typography variant="h6">Housekeeping & Maintenance</Typography>
          <Typography variant="body2" color="text.secondary">
            Checkout automatically creates turnover tasks. Completing a task marks the room available.
          </Typography>
        </Box>
        <Button variant="contained" startIcon={<AddIcon />} onClick={() => setIssueDialogOpen(true)}>
          Report Maintenance Issue
        </Button>
      </Stack>

      <Tabs value={tab} onChange={(_, v: number) => setTab(v)}>
        <Tab label={`Cleaning Tasks (${(tasksQuery.data ?? []).length})`} />
        <Tab label={`Maintenance Issues (${(issuesQuery.data ?? []).length})`} />
      </Tabs>

      {tab === 0 ? (
        <Card variant="outlined">
          {tasksQuery.isLoading ? (
            <Box sx={{ p: 4, display: "flex", justifyContent: "center" }}>
              <CircularProgress />
            </Box>
          ) : (
            <TableContainer>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableCell>Room</TableCell>
                    <TableCell>Type</TableCell>
                    <TableCell>Priority</TableCell>
                    <TableCell>Status</TableCell>
                    <TableCell>Notes</TableCell>
                    <TableCell align="right">Actions</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {(tasksQuery.data ?? []).length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={6} align="center">
                        No housekeeping tasks right now.
                      </TableCell>
                    </TableRow>
                  ) : (
                    (tasksQuery.data ?? []).map((task) => (
                      <TableRow key={task.id}>
                        <TableCell>Room {task.room_number}</TableCell>
                        <TableCell>{task.task_type}</TableCell>
                        <TableCell>
                          <Chip label={task.priority} size="small" variant="outlined" />
                        </TableCell>
                        <TableCell>
                          <Chip
                            label={task.status}
                            size="small"
                            color={
                              task.status === "inspected" || task.status === "completed"
                                ? "success"
                                : task.status === "in_progress"
                                  ? "info"
                                  : "warning"
                            }
                          />
                        </TableCell>
                        <TableCell>{task.notes || "—"}</TableCell>
                        <TableCell align="right">
                          <Stack direction="row" spacing={1} justifyContent="flex-end">
                            {task.status === "pending" && (
                              <Button
                                size="small"
                                variant="outlined"
                                onClick={() =>
                                  updateTaskMutation.mutate({ task, status: "in_progress" })
                                }
                              >
                                Start
                              </Button>
                            )}
                            {(task.status === "pending" || task.status === "in_progress") && (
                              <Button
                                size="small"
                                variant="contained"
                                color="success"
                                onClick={() =>
                                  updateTaskMutation.mutate({ task, status: "completed" })
                                }
                              >
                                Mark Clean
                              </Button>
                            )}
                            {task.status === "completed" && (
                              <Button
                                size="small"
                                variant="outlined"
                                color="primary"
                                onClick={() =>
                                  updateTaskMutation.mutate({ task, status: "inspected" })
                                }
                              >
                                Mark Inspected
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
      ) : (
        <Card variant="outlined">
          {issuesQuery.isLoading ? (
            <Box sx={{ p: 4, display: "flex", justifyContent: "center" }}>
              <CircularProgress />
            </Box>
          ) : (
            <TableContainer>
              <Table>
                <TableHead>
                  <TableRow>
                    <TableCell>Room</TableCell>
                    <TableCell>Issue</TableCell>
                    <TableCell>Severity</TableCell>
                    <TableCell>Status</TableCell>
                    <TableCell align="right">Action</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {(issuesQuery.data ?? []).length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={5} align="center">
                        No maintenance issues logged.
                      </TableCell>
                    </TableRow>
                  ) : (
                    (issuesQuery.data ?? []).map((iss) => (
                      <TableRow key={iss.id}>
                        <TableCell>Room {iss.room_number}</TableCell>
                        <TableCell>
                          <Typography variant="body2" fontWeight={600}>
                            {iss.title}
                          </Typography>
                          <Typography variant="caption" color="text.secondary">
                            {iss.description || "—"}
                          </Typography>
                        </TableCell>
                        <TableCell>
                          <Chip label={iss.severity} size="small" color={iss.severity === "critical" || iss.severity === "high" ? "error" : "warning"} />
                        </TableCell>
                        <TableCell>
                          <Chip label={iss.status} size="small" color={iss.status === "resolved" ? "success" : "default"} />
                        </TableCell>
                        <TableCell align="right">
                          {iss.status !== "resolved" && (
                            <Button
                              size="small"
                              variant="contained"
                              onClick={() =>
                                resolveIssueMutation.mutate({ id: iss.id, version: iss.version })
                              }
                            >
                              Resolve
                            </Button>
                          )}
                        </TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </Card>
      )}

      <Dialog open={issueDialogOpen} onClose={() => setIssueDialogOpen(false)} fullWidth maxWidth="xs">
        <Box component="form" onSubmit={handleReportIssue} noValidate>
          <DialogTitle>Report Maintenance Issue</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {formError && <Alert severity="error">{formError}</Alert>}
              <FormControl fullWidth required>
                <InputLabel id="issue-room">Room</InputLabel>
                <Select
                  labelId="issue-room"
                  label="Room"
                  value={roomId}
                  onChange={(e) => setRoomId(e.target.value)}
                >
                  {(roomsQuery.data ?? []).map((rm) => (
                    <MenuItem key={rm.id} value={rm.id}>
                      Room {rm.room_number} ({rm.operational_status})
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
              <TextField label="Issue Title" value={title} onChange={(e) => setTitle(e.target.value)} required fullWidth />
              <TextField label="Description" value={description} onChange={(e) => setDescription(e.target.value)} multiline rows={2} fullWidth />
              <FormControl fullWidth>
                <InputLabel id="issue-severity">Severity</InputLabel>
                <Select
                  labelId="issue-severity"
                  label="Severity"
                  value={severity}
                  onChange={(e) => setSeverity(e.target.value)}
                >
                  <MenuItem value="low">Low</MenuItem>
                  <MenuItem value="medium">Medium</MenuItem>
                  <MenuItem value="high">High</MenuItem>
                  <MenuItem value="critical">Critical</MenuItem>
                </Select>
              </FormControl>
              <FormControlLabel
                control={<Checkbox checked={outOfService} onChange={(e) => setOutOfService(e.target.checked)} />}
                label="Mark room Out of Service (blocks booking)"
              />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button onClick={() => setIssueDialogOpen(false)}>Cancel</Button>
            <Button type="submit" variant="contained" disabled={reportIssueMutation.isPending}>
              Report Issue
            </Button>
          </DialogActions>
        </Box>
      </Dialog>
    </Stack>
  );
}
