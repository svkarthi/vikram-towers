import {
  Alert,
  Box,
  Card,
  CardContent,
  CircularProgress,
  Grid2,
  Stack,
  Typography,
} from "@mui/material";
import { useQuery } from "@tanstack/react-query";
import { ApiError, getDashboard } from "../api/client";
import { useAuth } from "../auth/AuthContext";

function formatINR(paise: number, currency = "INR"): string {
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency,
    maximumFractionDigits: 0,
  }).format(paise / 100);
}

function MetricCard({
  label,
  value,
  subtext,
}: {
  label: string;
  value: string | number;
  subtext?: string;
}) {
  return (
    <Card variant="outlined" sx={{ height: "100%" }}>
      <CardContent>
        <Typography variant="body2" color="text.secondary">
          {label}
        </Typography>
        <Typography variant="h4" fontWeight={700} sx={{ mt: 0.5 }}>
          {value}
        </Typography>
        {subtext && (
          <Typography variant="caption" color="text.secondary">
            {subtext}
          </Typography>
        )}
      </CardContent>
    </Card>
  );
}

export function DashboardPage() {
  const { user } = useAuth();
  const dashboardQuery = useQuery({
    queryKey: ["dashboard"],
    queryFn: getDashboard,
    refetchInterval: 30_000,
  });

  const d = dashboardQuery.data;

  return (
    <Stack spacing={3}>
      <Box>
        <Typography variant="h6">Operations Overview</Typography>
        <Typography variant="body2" color="text.secondary">
          Signed in as {user?.full_name} ({user?.roles.join(", ")}). Live metrics calculated from PostgreSQL.
        </Typography>
      </Box>

      {dashboardQuery.isError && (
        <Alert severity="error">
          {dashboardQuery.error instanceof ApiError
            ? dashboardQuery.error.message
            : "Unable to load live dashboard metrics."}
        </Alert>
      )}

      {dashboardQuery.isLoading || !d ? (
        <Box sx={{ py: 6, display: "flex", justifyContent: "center" }}>
          <CircularProgress />
        </Box>
      ) : (
        <Grid2 container spacing={2}>
          <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
            <MetricCard
              label="Occupancy"
              value={`${d.occupancy_percent}%`}
              subtext={`${d.occupied_rooms} of ${d.total_rooms} active rooms occupied`}
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
            <MetricCard
              label="Available Rooms"
              value={d.available_rooms}
              subtext={`Maintenance/OOS: ${d.maintenance_rooms}`}
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
            <MetricCard
              label="Needs Cleaning"
              value={d.dirty_or_cleaning_rooms}
              subtext="Dirty or currently cleaning"
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 6, md: 3 }}>
            <MetricCard
              label="Today's Collections"
              value={formatINR(d.today_collection_paise, d.currency_code)}
              subtext={`Outstanding: ${formatINR(d.outstanding_balance_paise, d.currency_code)}`}
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 4 }}>
            <MetricCard
              label="Expected Arrivals Today"
              value={d.expected_arrivals_today}
              subtext="Confirmed / pending check-ins for today"
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 4 }}>
            <MetricCard
              label="Checked In Today"
              value={d.today_check_ins}
              subtext="Completed check-ins today"
            />
          </Grid2>
          <Grid2 size={{ xs: 12, sm: 4 }}>
            <MetricCard
              label="Checked Out Today"
              value={d.today_check_outs}
              subtext="Completed check-outs today"
            />
          </Grid2>
        </Grid2>
      )}
    </Stack>
  );
}
