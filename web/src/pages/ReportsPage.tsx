import { useState } from "react";
import {
  Box,
  Card,
  CardContent,
  CircularProgress,
  Grid2,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import { useQuery } from "@tanstack/react-query";
import { getOccupancyReport, getRevenueReport } from "../api/client";

function isoDaysAgo(days: number): string {
  const d = new Date();
  d.setDate(d.getDate() - days);
  return d.toISOString().slice(0, 10);
}

function formatINR(paise: number, currency = "INR"): string {
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency,
    maximumFractionDigits: 2,
  }).format(paise / 100);
}

export function ReportsPage() {
  const [from, setFrom] = useState(isoDaysAgo(6));
  const [to, setTo] = useState(isoDaysAgo(0));

  const occQuery = useQuery({
    queryKey: ["reports", "occupancy", from, to],
    queryFn: () => getOccupancyReport(from, to),
  });

  const revQuery = useQuery({
    queryKey: ["reports", "revenue", from, to],
    queryFn: () => getRevenueReport(from, to),
  });

  return (
    <Stack spacing={3}>
      <Stack direction={{ xs: "column", sm: "row" }} justifyContent="space-between" spacing={2}>
        <Box>
          <Typography variant="h6">Occupancy & Collection Reports</Typography>
          <Typography variant="body2" color="text.secondary">
            Clearly separates billed revenue from actual cash/other collections and outstanding balances.
          </Typography>
        </Box>
        <Stack direction="row" spacing={1.5}>
          <TextField
            size="small"
            label="From"
            type="date"
            value={from}
            onChange={(e) => setFrom(e.target.value)}
            slotProps={{ inputLabel: { shrink: true } }}
          />
          <TextField
            size="small"
            label="To"
            type="date"
            value={to}
            onChange={(e) => setTo(e.target.value)}
            slotProps={{ inputLabel: { shrink: true } }}
          />
        </Stack>
      </Stack>

      {occQuery.isLoading || revQuery.isLoading ? (
        <Box sx={{ py: 6, display: "flex", justifyContent: "center" }}>
          <CircularProgress />
        </Box>
      ) : (
        <>
          <Grid2 container spacing={2}>
            <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
              <Card variant="outlined">
                <CardContent>
                  <Typography variant="body2" color="text.secondary">Period Occupancy</Typography>
                  <Typography variant="h4" fontWeight={700}>
                    {occQuery.data?.occupancy_percent ?? 0}%
                  </Typography>
                  <Typography variant="caption" color="text.secondary">
                    {occQuery.data?.room_nights_booked ?? 0} / {occQuery.data?.room_nights_available ?? 0} room-nights
                  </Typography>
                </CardContent>
              </Card>
            </Grid2>
            <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
              <Card variant="outlined">
                <CardContent>
                  <Typography variant="body2" color="text.secondary">Billed Revenue</Typography>
                  <Typography variant="h4" fontWeight={700}>
                    {formatINR(revQuery.data?.billed_total_paise ?? 0)}
                  </Typography>
                  <Typography variant="caption" color="text.secondary">
                    Invoiced total (incl. tax/discounts)
                  </Typography>
                </CardContent>
              </Card>
            </Grid2>
            <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
              <Card variant="outlined">
                <CardContent>
                  <Typography variant="body2" color="text.secondary">Net Collections</Typography>
                  <Typography variant="h4" fontWeight={700} color="success.main">
                    {formatINR(revQuery.data?.net_collections_paise ?? 0)}
                  </Typography>
                  <Typography variant="caption" color="text.secondary">
                    Refunds: {formatINR(revQuery.data?.refunds_paise ?? 0)}
                  </Typography>
                </CardContent>
              </Card>
            </Grid2>
            <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
              <Card variant="outlined">
                <CardContent>
                  <Typography variant="body2" color="text.secondary">Outstanding Balance</Typography>
                  <Typography variant="h4" fontWeight={700} color="warning.main">
                    {formatINR(revQuery.data?.outstanding_balance_paise ?? 0)}
                  </Typography>
                  <Typography variant="caption" color="text.secondary">
                    Across all open invoices
                  </Typography>
                </CardContent>
              </Card>
            </Grid2>
          </Grid2>

          <Card variant="outlined">
            <CardContent>
              <Typography variant="subtitle1" fontWeight={600} gutterBottom>
                Collections by Payment Method
              </Typography>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Method</TableCell>
                    <TableCell align="right">Transactions</TableCell>
                    <TableCell align="right">Amount Collected</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {(revQuery.data?.by_payment_method ?? []).length === 0 ? (
                    <TableRow>
                      <TableCell colSpan={3} align="center">
                        No payments recorded in this date range.
                      </TableCell>
                    </TableRow>
                  ) : (
                    (revQuery.data?.by_payment_method ?? []).map((pm) => (
                      <TableRow key={pm.payment_method}>
                        <TableCell sx={{ textTransform: "capitalize" }}>{pm.payment_method}</TableCell>
                        <TableCell align="right">{pm.count}</TableCell>
                        <TableCell align="right">{formatINR(pm.amount_paise)}</TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </>
      )}
    </Stack>
  );
}
