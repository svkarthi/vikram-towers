import { useEffect, useState, type FormEvent } from "react";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  CircularProgress,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiError, getHotelSettings, updateHotelSettings } from "../api/client";

export function SettingsPage() {
  const queryClient = useQueryClient();
  const settingsQuery = useQuery({
    queryKey: ["settings"],
    queryFn: getHotelSettings,
  });

  const [hotelName, setHotelName] = useState("");
  const [address, setAddress] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [timezone, setTimezone] = useState("Asia/Kolkata");
  const [currencyCode, setCurrencyCode] = useState("INR");
  const [checkInTime, setCheckInTime] = useState("12:00");
  const [checkOutTime, setCheckOutTime] = useState("11:00");
  const [invoicePrefix, setInvoicePrefix] = useState("VT");
  const [taxPercent, setTaxPercent] = useState("0");
  const [taxLabel, setTaxLabel] = useState("Tax");
  const [policy, setPolicy] = useState("");
  const [savedNotice, setSavedNotice] = useState<string | null>(null);
  const [errorText, setErrorText] = useState<string | null>(null);

  useEffect(() => {
    if (settingsQuery.data) {
      const s = settingsQuery.data;
      setHotelName(s.hotel_name);
      setAddress(s.address);
      setPhone(s.phone);
      setEmail(s.email);
      setTimezone(s.timezone);
      setCurrencyCode(s.currency_code);
      setCheckInTime(s.check_in_time);
      setCheckOutTime(s.check_out_time);
      setInvoicePrefix(s.invoice_prefix);
      setTaxPercent(String(s.tax_rate_bps / 100));
      setTaxLabel(s.tax_label);
      setPolicy(s.cancellation_policy);
    }
  }, [settingsQuery.data]);

  const saveMutation = useMutation({
    mutationFn: updateHotelSettings,
    onSuccess: () => {
      setErrorText(null);
      setSavedNotice("Hotel settings updated.");
      void queryClient.invalidateQueries({ queryKey: ["settings"] });
    },
    onError: (err) => {
      setSavedNotice(null);
      setErrorText(err instanceof ApiError ? err.message : "Failed to save settings.");
    },
  });

  const handleSave = (e: FormEvent) => {
    e.preventDefault();
    if (!settingsQuery.data) return;
    const taxRateBps = Math.round(Number(taxPercent) * 100);
    saveMutation.mutate({
      hotel_name: hotelName,
      address,
      phone,
      email,
      timezone,
      currency_code: currencyCode,
      check_in_time: checkInTime,
      check_out_time: checkOutTime,
      invoice_prefix: invoicePrefix,
      tax_rate_bps: Number.isFinite(taxRateBps) ? taxRateBps : 0,
      tax_label: taxLabel,
      cancellation_policy: policy,
      version: settingsQuery.data.version,
    });
  };

  if (settingsQuery.isLoading) {
    return (
      <Box sx={{ py: 6, display: "flex", justifyContent: "center" }}>
        <CircularProgress />
      </Box>
    );
  }

  return (
    <Card variant="outlined" sx={{ maxWidth: 680 }}>
      <CardContent>
        <Box component="form" onSubmit={handleSave} noValidate>
          <Stack spacing={2.5}>
            <Box>
              <Typography variant="h6">Hotel Settings</Typography>
              <Typography variant="body2" color="text.secondary">
                Configure property details, receipt header, check-in/out times, and tax rate (leave at 0% if no tax applies).
              </Typography>
            </Box>

            {savedNotice && <Alert severity="success">{savedNotice}</Alert>}
            {errorText && <Alert severity="error">{errorText}</Alert>}

            <TextField label="Hotel Name" value={hotelName} onChange={(e) => setHotelName(e.target.value)} required fullWidth />
            <TextField label="Address" value={address} onChange={(e) => setAddress(e.target.value)} multiline rows={2} fullWidth />
            <Stack direction={{ xs: "column", sm: "row" }} spacing={2}>
              <TextField label="Phone" value={phone} onChange={(e) => setPhone(e.target.value)} fullWidth />
              <TextField label="Email" value={email} onChange={(e) => setEmail(e.target.value)} fullWidth />
            </Stack>
            <Stack direction={{ xs: "column", sm: "row" }} spacing={2}>
              <TextField label="Check-in Time" value={checkInTime} onChange={(e) => setCheckInTime(e.target.value)} fullWidth />
              <TextField label="Check-out Time" value={checkOutTime} onChange={(e) => setCheckOutTime(e.target.value)} fullWidth />
              <TextField label="Invoice Prefix" value={invoicePrefix} onChange={(e) => setInvoicePrefix(e.target.value)} fullWidth />
            </Stack>
            <Stack direction={{ xs: "column", sm: "row" }} spacing={2}>
              <TextField label="Tax Label" value={taxLabel} onChange={(e) => setTaxLabel(e.target.value)} fullWidth />
              <TextField label="Tax Rate (%)" type="number" value={taxPercent} onChange={(e) => setTaxPercent(e.target.value)} fullWidth />
              <TextField label="Currency" value={currencyCode} onChange={(e) => setCurrencyCode(e.target.value)} fullWidth />
            </Stack>
            <TextField label="Time Zone" value={timezone} onChange={(e) => setTimezone(e.target.value)} fullWidth />
            <TextField label="Cancellation / No-Show Policy" value={policy} onChange={(e) => setPolicy(e.target.value)} multiline rows={3} fullWidth />

            <Box>
              <Button type="submit" variant="contained" disabled={saveMutation.isPending}>
                {saveMutation.isPending ? "Saving…" : "Save Settings"}
              </Button>
            </Box>
          </Stack>
        </Box>
      </CardContent>
    </Card>
  );
}
