import { useState, type FormEvent } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  InputAdornment,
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
import PersonAddIcon from "@mui/icons-material/PersonAdd";
import SearchIcon from "@mui/icons-material/Search";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiError, createGuest, searchGuests } from "../api/client";

export function GuestsPage() {
  const queryClient = useQueryClient();
  const [search, setSearch] = useState("");
  const [dialogOpen, setDialogOpen] = useState(false);

  const [fullName, setFullName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [nationality, setNationality] = useState("India");
  const [idDocType, setIdDocType] = useState("");
  const [idDocNumber, setIdDocNumber] = useState("");
  const [notes, setNotes] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const guestsQuery = useQuery({
    queryKey: ["guests", search],
    queryFn: () => searchGuests(search),
  });

  const createMutation = useMutation({
    mutationFn: createGuest,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["guests"] });
      setDialogOpen(false);
      setFullName("");
      setPhone("");
      setEmail("");
      setIdDocType("");
      setIdDocNumber("");
      setNotes("");
      setFormError(null);
    },
    onError: (err) => {
      setFormError(err instanceof ApiError ? err.message : "Failed to register guest.");
    },
  });

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    setFormError(null);
    if (!fullName.trim() || phone.trim().length < 7) {
      setFormError("Guest full name and a valid phone number are required.");
      return;
    }
    createMutation.mutate({
      full_name: fullName.trim(),
      phone: phone.trim(),
      email: email.trim(),
      nationality: nationality.trim(),
      id_doc_type: idDocType.trim(),
      id_doc_number: idDocNumber.trim(),
      notes: notes.trim(),
    });
  };

  return (
    <Stack spacing={3}>
      <Stack direction={{ xs: "column", sm: "row" }} justifyContent="space-between" spacing={2}>
        <Box>
          <Typography variant="h6">Guest Registry</Typography>
          <Typography variant="body2" color="text.secondary">
            Search guests by name, phone number, or guest reference. ID numbers are masked automatically.
          </Typography>
        </Box>
        <Button variant="contained" startIcon={<PersonAddIcon />} onClick={() => setDialogOpen(true)}>
          Register Guest
        </Button>
      </Stack>

      <TextField
        placeholder="Search by name, phone, or guest ref (e.g. GST-...)"
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        fullWidth
        slotProps={{
          input: {
            startAdornment: (
              <InputAdornment position="start">
                <SearchIcon />
              </InputAdornment>
            ),
          },
        }}
      />

      {guestsQuery.isError && (
        <Alert severity="error">
          {guestsQuery.error instanceof ApiError ? guestsQuery.error.message : "Unable to load guests."}
        </Alert>
      )}

      <Card variant="outlined">
        {guestsQuery.isLoading ? (
          <Box sx={{ p: 4, display: "flex", justifyContent: "center" }}>
            <CircularProgress />
          </Box>
        ) : (
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Reference</TableCell>
                  <TableCell>Name</TableCell>
                  <TableCell>Phone</TableCell>
                  <TableCell>Email</TableCell>
                  <TableCell>ID Document</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {(guestsQuery.data ?? []).length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={5} align="center">
                      No guests found.
                    </TableCell>
                  </TableRow>
                ) : (
                  (guestsQuery.data ?? []).map((g) => (
                    <TableRow key={g.id}>
                      <TableCell>{g.guest_ref}</TableCell>
                      <TableCell>{g.full_name}</TableCell>
                      <TableCell>{g.phone}</TableCell>
                      <TableCell>{g.email || "—"}</TableCell>
                      <TableCell>
                        {g.id_doc_type ? `${g.id_doc_type} (${g.id_doc_masked || "—"})` : "—"}
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Card>

      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} fullWidth maxWidth="xs">
        <Box component="form" onSubmit={handleSubmit} noValidate>
          <DialogTitle>Register Guest</DialogTitle>
          <DialogContent>
            <Stack spacing={2} sx={{ mt: 1 }}>
              {formError && <Alert severity="error">{formError}</Alert>}
              <TextField label="Full Name" value={fullName} onChange={(e) => setFullName(e.target.value)} required fullWidth />
              <TextField label="Phone" value={phone} onChange={(e) => setPhone(e.target.value)} required fullWidth />
              <TextField label="Email (optional)" type="email" value={email} onChange={(e) => setEmail(e.target.value)} fullWidth />
              <TextField label="Nationality" value={nationality} onChange={(e) => setNationality(e.target.value)} fullWidth />
              <Stack direction="row" spacing={2}>
                <TextField label="ID Type" placeholder="Aadhaar / Passport" value={idDocType} onChange={(e) => setIdDocType(e.target.value)} fullWidth />
                <TextField label="ID Number (masked)" value={idDocNumber} onChange={(e) => setIdDocNumber(e.target.value)} fullWidth />
              </Stack>
              <TextField label="Notes" value={notes} onChange={(e) => setNotes(e.target.value)} multiline rows={2} fullWidth />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ px: 3, pb: 2 }}>
            <Button onClick={() => setDialogOpen(false)}>Cancel</Button>
            <Button type="submit" variant="contained" disabled={createMutation.isPending}>
              Register
            </Button>
          </DialogActions>
        </Box>
      </Dialog>
    </Stack>
  );
}
