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
  Divider,
  FormControl,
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
import PrintIcon from "@mui/icons-material/Print";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  addInvoiceItem,
  ApiError,
  getHotelSettings,
  getInvoice,
  listInvoices,
  recordPayment,
  refundPayment,
  type PaymentMethod,
} from "../api/client";
import { useAuth } from "../auth/AuthContext";

function formatINR(paise: number, currency = "INR"): string {
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency,
    maximumFractionDigits: 2,
  }).format(paise / 100);
}

export function BillingPage() {
  const { hasAnyRole } = useAuth();
  const canRefund = hasAnyRole("administrator", "manager");
  const queryClient = useQueryClient();

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [payRupees, setPayRupees] = useState("");
  const [payMethod, setPayMethod] = useState<PaymentMethod>("cash");
  const [payRef, setPayRef] = useState("");
  const [payNotes, setPayNotes] = useState("");
  const [itemType, setItemType] = useState("food");
  const [itemDesc, setItemDesc] = useState("");
  const [itemRupees, setItemRupees] = useState("");
  const [actionError, setActionError] = useState<string | null>(null);

  const invoicesQuery = useQuery({
    queryKey: ["invoices"],
    queryFn: listInvoices,
  });

  const detailQuery = useQuery({
    queryKey: ["invoice", selectedId],
    queryFn: () => getInvoice(selectedId!),
    enabled: Boolean(selectedId),
  });

  const settingsQuery = useQuery({
    queryKey: ["settings"],
    queryFn: getHotelSettings,
  });

  const payMutation = useMutation({
    mutationFn: () =>
      recordPayment(selectedId!, {
        amount_paise: Math.round(Number(payRupees) * 100),
        payment_method: payMethod,
        external_reference: payRef.trim(),
        notes: payNotes.trim(),
      }),
    onSuccess: () => {
      setActionError(null);
      setPayRupees("");
      setPayRef("");
      setPayNotes("");
      void queryClient.invalidateQueries({ queryKey: ["invoices"] });
      void queryClient.invalidateQueries({ queryKey: ["invoice", selectedId] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    },
    onError: (err) => {
      setActionError(err instanceof ApiError ? err.message : "Failed to record payment.");
    },
  });

  const itemMutation = useMutation({
    mutationFn: () =>
      addInvoiceItem(selectedId!, {
        item_type: itemType,
        description: itemDesc.trim(),
        quantity: 1,
        unit_price_paise: Math.round(Number(itemRupees) * 100),
      }),
    onSuccess: () => {
      setActionError(null);
      setItemDesc("");
      setItemRupees("");
      void queryClient.invalidateQueries({ queryKey: ["invoices"] });
      void queryClient.invalidateQueries({ queryKey: ["invoice", selectedId] });
    },
    onError: (err) => {
      setActionError(err instanceof ApiError ? err.message : "Failed to add line item.");
    },
  });

  const refundMutation = useMutation({
    mutationFn: ({ paymentId, amountPaise }: { paymentId: string; amountPaise: number }) =>
      refundPayment(paymentId, { amount_paise: amountPaise, reason: "Staff-approved cash refund" }),
    onSuccess: () => {
      setActionError(null);
      void queryClient.invalidateQueries({ queryKey: ["invoices"] });
      void queryClient.invalidateQueries({ queryKey: ["invoice", selectedId] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    },
    onError: (err) => {
      setActionError(err instanceof ApiError ? err.message : "Refund failed.");
    },
  });

  const handlePay = (e: FormEvent) => {
    e.preventDefault();
    setActionError(null);
    const paise = Math.round(Number(payRupees) * 100);
    if (!Number.isFinite(paise) || paise <= 0) {
      setActionError("Enter a valid positive payment amount.");
      return;
    }
    payMutation.mutate();
  };

  const handleAddItem = (e: FormEvent) => {
    e.preventDefault();
    setActionError(null);
    const paise = Math.round(Number(itemRupees) * 100);
    if (!itemDesc.trim() || !Number.isFinite(paise) || paise < 0) {
      setActionError("Enter a charge description and valid amount.");
      return;
    }
    itemMutation.mutate();
  };

  const inv = detailQuery.data;

  return (
    <Stack spacing={3}>
      <Box>
        <Typography variant="h6">Billing, Cash Payments & Receipts</Typography>
        <Typography variant="body2" color="text.secondary">
          Generate invoices from the Reservations page, record cash/other payments, and print receipts.
        </Typography>
      </Box>

      <Card variant="outlined">
        {invoicesQuery.isLoading ? (
          <Box sx={{ p: 4, display: "flex", justifyContent: "center" }}>
            <CircularProgress />
          </Box>
        ) : (
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Invoice #</TableCell>
                  <TableCell>Guest</TableCell>
                  <TableCell>Total</TableCell>
                  <TableCell>Paid</TableCell>
                  <TableCell>Balance</TableCell>
                  <TableCell>Status</TableCell>
                  <TableCell align="right">Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {(invoicesQuery.data ?? []).length === 0 ? (
                  <TableRow>
                    <TableCell colSpan={7} align="center">
                      No invoices yet. Open Reservations and click "Bill" on any booking.
                    </TableCell>
                  </TableRow>
                ) : (
                  (invoicesQuery.data ?? []).map((row) => (
                    <TableRow key={row.id}>
                      <TableCell>
                        <Typography variant="body2" fontWeight={600}>
                          {row.invoice_number}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {row.confirmation_no}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        {row.guest_name}
                        <Typography variant="caption" color="text.secondary" display="block">
                          {row.guest_phone}
                        </Typography>
                      </TableCell>
                      <TableCell>{formatINR(row.total_paise, row.currency_code)}</TableCell>
                      <TableCell>{formatINR(row.amount_paid_paise, row.currency_code)}</TableCell>
                      <TableCell>{formatINR(row.balance_paise, row.currency_code)}</TableCell>
                      <TableCell>
                        <Chip
                          label={row.status}
                          size="small"
                          color={
                            row.status === "paid"
                              ? "success"
                              : row.status === "partially_paid"
                                ? "warning"
                                : "default"
                          }
                        />
                      </TableCell>
                      <TableCell align="right">
                        <Button
                          size="small"
                          variant="outlined"
                          onClick={() => {
                            setSelectedId(row.id);
                            setPayRupees(row.balance_paise > 0 ? String(row.balance_paise / 100) : "");
                            setActionError(null);
                          }}
                        >
                          Open / Pay
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </Card>

      <Dialog open={Boolean(selectedId)} onClose={() => setSelectedId(null)} fullWidth maxWidth="md">
        <DialogTitle>
          <Stack direction="row" justifyContent="space-between" alignItems="center">
            <Box>
              <Typography variant="h6">
                {settingsQuery.data?.hotel_name || "Vikram Towers"} — Receipt {inv?.invoice_number}
              </Typography>
              {settingsQuery.data?.address && (
                <Typography variant="caption" color="text.secondary">
                  {settingsQuery.data.address} {settingsQuery.data.phone ? `· ${settingsQuery.data.phone}` : ""}
                </Typography>
              )}
            </Box>
            <Button startIcon={<PrintIcon />} onClick={() => window.print()}>
              Print Receipt
            </Button>
          </Stack>
        </DialogTitle>
        <DialogContent dividers>
          {detailQuery.isLoading || !inv ? (
            <Box sx={{ p: 4, display: "flex", justifyContent: "center" }}>
              <CircularProgress />
            </Box>
          ) : (
            <Stack spacing={3}>
              {actionError && <Alert severity="error">{actionError}</Alert>}

              <Stack direction="row" justifyContent="space-between">
                <Box>
                  <Typography variant="subtitle2">Guest</Typography>
                  <Typography variant="body2">{inv.guest_name} ({inv.guest_phone})</Typography>
                  <Typography variant="caption" color="text.secondary">
                    Booking: {inv.confirmation_no}
                  </Typography>
                </Box>
                <Box textAlign="right">
                  <Typography variant="subtitle2">Balance Due</Typography>
                  <Typography variant="h5" color={inv.balance_paise > 0 ? "error.main" : "success.main"}>
                    {formatINR(inv.balance_paise, inv.currency_code)}
                  </Typography>
                </Box>
              </Stack>

              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Description</TableCell>
                    <TableCell>Type</TableCell>
                    <TableCell align="right">Amount</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {(inv.items ?? []).map((it) => (
                    <TableRow key={it.id}>
                      <TableCell>{it.description}</TableCell>
                      <TableCell>{it.item_type}</TableCell>
                      <TableCell align="right">{formatINR(it.amount_paise, inv.currency_code)}</TableCell>
                    </TableRow>
                  ))}
                  <TableRow>
                    <TableCell colSpan={2} align="right"><strong>Subtotal</strong></TableCell>
                    <TableCell align="right">{formatINR(inv.subtotal_paise, inv.currency_code)}</TableCell>
                  </TableRow>
                  {inv.discount_paise > 0 && (
                    <TableRow>
                      <TableCell colSpan={2} align="right">Discount</TableCell>
                      <TableCell align="right">-{formatINR(inv.discount_paise, inv.currency_code)}</TableCell>
                    </TableRow>
                  )}
                  {inv.tax_paise > 0 && (
                    <TableRow>
                      <TableCell colSpan={2} align="right">
                        {settingsQuery.data?.tax_label || "Tax"} ({(inv.tax_rate_bps / 100).toFixed(2)}%)
                      </TableCell>
                      <TableCell align="right">{formatINR(inv.tax_paise, inv.currency_code)}</TableCell>
                    </TableRow>
                  )}
                  <TableRow>
                    <TableCell colSpan={2} align="right"><strong>Total</strong></TableCell>
                    <TableCell align="right"><strong>{formatINR(inv.total_paise, inv.currency_code)}</strong></TableCell>
                  </TableRow>
                  <TableRow>
                    <TableCell colSpan={2} align="right">Paid</TableCell>
                    <TableCell align="right">{formatINR(inv.amount_paid_paise, inv.currency_code)}</TableCell>
                  </TableRow>
                </TableBody>
              </Table>

              {inv.balance_paise > 0 && (
                <Box component="form" onSubmit={handlePay}>
                  <Typography variant="subtitle2" gutterBottom>
                    Record Payment (Cash default)
                  </Typography>
                  <Stack direction={{ xs: "column", sm: "row" }} spacing={1.5}>
                    <TextField
                      size="small"
                      label="Amount (INR)"
                      type="number"
                      value={payRupees}
                      onChange={(e) => setPayRupees(e.target.value)}
                      required
                    />
                    <FormControl size="small" sx={{ minWidth: 140 }}>
                      <InputLabel id="pay-method">Method</InputLabel>
                      <Select
                        labelId="pay-method"
                        label="Method"
                        value={payMethod}
                        onChange={(e) => setPayMethod(e.target.value as PaymentMethod)}
                      >
                        <MenuItem value="cash">Cash</MenuItem>
                        <MenuItem value="upi">UPI</MenuItem>
                        <MenuItem value="bank_transfer">Bank Transfer</MenuItem>
                        <MenuItem value="card">Card (External Ref)</MenuItem>
                        <MenuItem value="other">Other</MenuItem>
                      </Select>
                    </FormControl>
                    <TextField
                      size="small"
                      label="Reference / Notes"
                      value={payRef}
                      onChange={(e) => setPayRef(e.target.value)}
                      sx={{ flexGrow: 1 }}
                    />
                    <Button type="submit" variant="contained" disabled={payMutation.isPending}>
                      Record
                    </Button>
                  </Stack>
                </Box>
              )}

              <Divider />

              <Box component="form" onSubmit={handleAddItem}>
                <Typography variant="subtitle2" gutterBottom>
                  Add Extra Charge (Food, Extra Bed, Service)
                </Typography>
                <Stack direction={{ xs: "column", sm: "row" }} spacing={1.5}>
                  <FormControl size="small" sx={{ minWidth: 140 }}>
                    <InputLabel id="item-type">Type</InputLabel>
                    <Select
                      labelId="item-type"
                      label="Type"
                      value={itemType}
                      onChange={(e) => setItemType(e.target.value)}
                    >
                      <MenuItem value="food">Food</MenuItem>
                      <MenuItem value="extra_person">Extra Person</MenuItem>
                      <MenuItem value="service">Service</MenuItem>
                      <MenuItem value="other">Other</MenuItem>
                    </Select>
                  </FormControl>
                  <TextField
                    size="small"
                    label="Description"
                    value={itemDesc}
                    onChange={(e) => setItemDesc(e.target.value)}
                    sx={{ flexGrow: 1 }}
                  />
                  <TextField
                    size="small"
                    label="Amount (INR)"
                    type="number"
                    value={itemRupees}
                    onChange={(e) => setItemRupees(e.target.value)}
                  />
                  <Button type="submit" variant="outlined" disabled={itemMutation.isPending}>
                    Add Charge
                  </Button>
                </Stack>
              </Box>

              {(inv.payments ?? []).length > 0 && (
                <Box>
                  <Typography variant="subtitle2" gutterBottom>
                    Payment Ledger (Immutable)
                  </Typography>
                  <Table size="small">
                    <TableHead>
                      <TableRow>
                        <TableCell>Date</TableCell>
                        <TableCell>Method</TableCell>
                        <TableCell>Reference</TableCell>
                        <TableCell align="right">Amount</TableCell>
                        {canRefund && <TableCell align="right">Refund</TableCell>}
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {(inv.payments ?? []).map((p) => (
                        <TableRow key={p.id}>
                          <TableCell>{new Date(p.received_at).toLocaleString()}</TableCell>
                          <TableCell>{p.payment_method}</TableCell>
                          <TableCell>{p.external_reference || "—"}</TableCell>
                          <TableCell align="right">{formatINR(p.amount_paise, p.currency_code)}</TableCell>
                          {canRefund && (
                            <TableCell align="right">
                              <Button
                                size="small"
                                color="error"
                                disabled={refundMutation.isPending}
                                onClick={() =>
                                  refundMutation.mutate({ paymentId: p.id, amountPaise: p.amount_paise })
                                }
                              >
                                Refund
                              </Button>
                            </TableCell>
                          )}
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </Box>
              )}
            </Stack>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setSelectedId(null)}>Close</Button>
        </DialogActions>
      </Dialog>
    </Stack>
  );
}
