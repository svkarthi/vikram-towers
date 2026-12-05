import { useState, type FormEvent } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  InputLabel,
  MenuItem,
  OutlinedInput,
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
  type SelectChangeEvent,
} from "@mui/material";
import AddIcon from "@mui/icons-material/Add";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ApiError,
  createUser,
  listUsers,
  updateUser,
  type RoleName,
  type User,
} from "../api/client";

const ALL_ROLES: RoleName[] = [
  "administrator",
  "manager",
  "receptionist",
  "housekeeping",
];

export function StaffPage() {
  const queryClient = useQueryClient();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [email, setEmail] = useState("");
  const [fullName, setFullName] = useState("");
  const [password, setPassword] = useState("");
  const [roles, setRoles] = useState<RoleName[]>(["receptionist"]);
  const [formError, setFormError] = useState<string | null>(null);

  const usersQuery = useQuery({
    queryKey: ["staff", "users"],
    queryFn: listUsers,
  });

  const createMutation = useMutation({
    mutationFn: createUser,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["staff", "users"] });
      setDialogOpen(false);
      setEmail("");
      setFullName("");
      setPassword("");
      setRoles(["receptionist"]);
      setFormError(null);
    },
    onError: (err) => {
      setFormError(err instanceof ApiError ? err.message : "Failed to create staff account.");
    },
  });

  const toggleActiveMutation = useMutation({
    mutationFn: (target: User) =>
      updateUser(target.id, {
        full_name: target.full_name,
        is_active: !target.is_active,
        roles: target.roles,
        version: target.version,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["staff", "users"] });
    },
  });

  const handleRoleChange = (event: SelectChangeEvent<RoleName[]>) => {
    const value = event.target.value;
    setRoles(typeof value === "string" ? (value.split(",") as RoleName[]) : value);
  };

  const handleCreate = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setFormError(null);
    if (!email.trim() || !fullName.trim() || password.length < 10 || roles.length === 0) {
      setFormError("Provide a valid email, full name, at least one role, and a password of 10+ characters.");
      return;
    }
    createMutation.mutate({
      email: email.trim(),
      full_name: fullName.trim(),
      password,
      roles,
    });
  };

  return (
    <Stack spacing={3}>
      <Stack direction="row" justifyContent="space-between" alignItems="center">
        <Box>
          <Typography variant="h6">Staff Accounts & Roles</Typography>
          <Typography variant="body2" color="text.secondary">
            Manage authorized hotel staff and role-based access.
          </Typography>
        </Box>
        <Button
          variant="contained"
          startIcon={<AddIcon />}
          onClick={() => setDialogOpen(true)}
        >
          Add Staff
        </Button>
      </Stack>

      {usersQuery.isError && (
        <Alert severity="error">
          {usersQuery.error instanceof ApiError
            ? usersQuery.error.message
            : "Unable to load staff list."}
        </Alert>
      )}

      <Card variant="outlined">
        {usersQuery.isLoading ? (
          <Box sx={{ p: 4, display: "flex", justifyContent: "center" }}>
            <CircularProgress />
          </Box>
        ) : (
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Name</TableCell>
                  <TableCell>Email</TableCell>
                  <TableCell>Roles</TableCell>
                  <TableCell>Status</TableCell>
                  <TableCell align="right">Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {(usersQuery.data ?? []).map((u) => (
                  <TableRow key={u.id}>
                    <TableCell>{u.full_name}</TableCell>
                    <TableCell>{u.email}</TableCell>
                    <TableCell>
                      <Stack direction="row" spacing={0.5} flexWrap="wrap" useFlexGap>
                        {u.roles.map((r) => (
                          <Chip key={r} label={r} size="small" variant="outlined" />
                        ))}
                      </Stack>
                    </TableCell>
                    <TableCell>
                      <Chip
                        label={u.is_active ? "Active" : "Inactive"}
                        color={u.is_active ? "success" : "default"}
                        size="small"
                      />
                    </TableCell>
                    <TableCell align="right">
                      <Button
                        size="small"
                        color={u.is_active ? "warning" : "primary"}
                        disabled={toggleActiveMutation.isPending}
                        onClick={() => toggleActiveMutation.mutate(u)}
                      >
                        {u.is_active ? "Deactivate" : "Activate"}
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Card>

      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} fullWidth maxWidth="xs">
        <Box component="form" onSubmit={handleCreate} noValidate>
          <DialogTitle>Create Staff Account</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {formError && <Alert severity="error">{formError}</Alert>}
              <TextField
                label="Full Name"
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                required
                fullWidth
              />
              <TextField
                label="Email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                fullWidth
              />
              <TextField
                label="Initial Password (min 10 chars)"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                fullWidth
              />
              <FormControl fullWidth>
                <InputLabel id="staff-roles-label">Roles</InputLabel>
                <Select
                  labelId="staff-roles-label"
                  multiple
                  value={roles}
                  onChange={handleRoleChange}
                  input={<OutlinedInput label="Roles" />}
                >
                  {ALL_ROLES.map((role) => (
                    <MenuItem key={role} value={role}>
                      {role}
                    </MenuItem>
                  ))}
                </Select>
              </FormControl>
            </Stack>
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button onClick={() => setDialogOpen(false)}>Cancel</Button>
            <Button type="submit" variant="contained" disabled={createMutation.isPending}>
              {createMutation.isPending ? "Creating…" : "Create"}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>
    </Stack>
  );
}
