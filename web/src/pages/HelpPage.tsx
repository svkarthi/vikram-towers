import {
  Accordion,
  AccordionDetails,
  AccordionSummary,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
} from "@mui/material";
import ExpandMoreIcon from "@mui/icons-material/ExpandMore";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";

const STEPS = [
  {
    title: "1. First-Time Setup (Administrator)",
    content: [
      "Open Hotel Settings to configure your hotel name, address, phone, check-in/out times, receipt prefix, and tax rate (leave at 0% if no tax applies).",
      "Open Rooms -> click Room Type to define room categories (e.g. Standard Non-AC, Deluxe AC) and nightly tariffs in INR.",
      "Click Add Room to create each physical room number and floor.",
      "Open Staff & Roles to create individual logins for receptionists, managers, and housekeeping staff (minimum 10-character passwords).",
    ],
  },
  {
    title: "2. Registering Guests & Creating Reservations",
    content: [
      "Open Guests to search existing guests by name, phone, or GST- reference, or click Register Guest for a new guest. ID document numbers are masked automatically to the last 4 digits.",
      "Open Reservations -> click New Reservation / Walk-In, pick Check-In and Check-Out dates, choose the guest, and select one or more available rooms.",
      "Same-day check-out and check-in are supported: a guest checking out on Dec 7 does not block a new guest checking in on Dec 7.",
      "Double-booking the same room for overlapping dates is prevented automatically by the database.",
      "To cancel a booking, click Cancel and enter a reason — allocated rooms are released immediately.",
    ],
  },
  {
    title: "3. Check-In & Check-Out",
    content: [
      "Check-In: On Reservations, click Check In for any confirmed booking. The room must be operationally Available; check-in marks the room Occupied.",
      "Check-Out: Click Check Out on a checked-in stay. Check-out automatically marks the room Dirty and creates a high-priority Housekeeping cleaning task.",
    ],
  },
  {
    title: "4. Billing, Cash Payments & Printable Receipts",
    content: [
      "Click Bill on any reservation (or open Billing & Receipts from the sidebar) and click Open / Pay.",
      "Use Record Payment to log Cash payments (Cash is selected by default; UPI, Bank Transfer, Card external reference, and Other are also available).",
      "Partial payments (e.g. cash advance at check-in + remaining balance at check-out) and extra charges (Food, Extra Person, Service) are supported.",
      "Click Print Receipt to print or save a PDF receipt for the guest.",
      "Completed payments cannot be silently edited or deleted. Managers and Administrators can record immutable Refunds when needed.",
    ],
  },
  {
    title: "5. Housekeeping & Maintenance",
    content: [
      "Open Housekeeping -> Cleaning Tasks: click Start (room becomes Cleaning), then Mark Clean (room automatically becomes Available for front-desk check-in), and optionally Mark Inspected.",
      "Open Maintenance Issues -> click Report Maintenance Issue to log a repair. Checking 'Mark room Out of Service' blocks new bookings for that room until resolved.",
      "Click Resolve once repaired — the room moves to Dirty so housekeeping can clean it before returning it to Available.",
    ],
  },
  {
    title: "6. Reports & Cash Accountability (Managers & Administrators)",
    content: [
      "Open Reports and choose any From / To date range.",
      "Review Occupancy %, Billed Revenue (invoiced total), Net Collections (actual cash/other payments minus refunds), Outstanding Balances, and Collections by Payment Method.",
    ],
  },
];

export function HelpPage() {
  const navigate = useNavigate();
  const { hasAnyRole } = useAuth();

  return (
    <Stack spacing={3} sx={{ maxWidth: 920 }}>
      <Box>
        <Typography variant="h6">Help & Staff Guide</Typography>
        <Typography variant="body2" color="text.secondary">
          Quick reference for front-desk, housekeeping, billing, and administration workflows.
        </Typography>
      </Box>

      <Card variant="outlined">
        <CardContent>
          <Typography variant="subtitle1" fontWeight={600} gutterBottom>
            Quick Actions
          </Typography>
          <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
            <Button size="small" variant="outlined" onClick={() => navigate("/rooms")}>
              Room Board
            </Button>
            {hasAnyRole("administrator", "manager", "receptionist") && (
              <>
                <Button size="small" variant="outlined" onClick={() => navigate("/guests")}>
                  Register Guest
                </Button>
                <Button size="small" variant="outlined" onClick={() => navigate("/reservations")}>
                  New Reservation
                </Button>
                <Button size="small" variant="outlined" onClick={() => navigate("/billing")}>
                  Billing & Receipts
                </Button>
              </>
            )}
            <Button size="small" variant="outlined" onClick={() => navigate("/housekeeping")}>
              Housekeeping
            </Button>
            {hasAnyRole("administrator") && (
              <>
                <Button size="small" variant="outlined" onClick={() => navigate("/staff")}>
                  Staff & Roles
                </Button>
                <Button size="small" variant="outlined" onClick={() => navigate("/settings")}>
                  Hotel Settings
                </Button>
              </>
            )}
          </Stack>
        </CardContent>
      </Card>

      <Box>
        {STEPS.map((step, idx) => (
          <Accordion key={step.title} defaultExpanded={idx < 2} variant="outlined" disableGutters>
            <AccordionSummary expandIcon={<ExpandMoreIcon />}>
              <Typography fontWeight={600}>{step.title}</Typography>
            </AccordionSummary>
            <AccordionDetails>
              <Stack component="ul" spacing={1} sx={{ m: 0, pl: 2.5 }}>
                {step.content.map((line) => (
                  <Typography key={line} component="li" variant="body2">
                    {line}
                  </Typography>
                ))}
              </Stack>
            </AccordionDetails>
          </Accordion>
        ))}
      </Box>

      <Card variant="outlined">
        <CardContent>
          <Typography variant="subtitle1" fontWeight={600} gutterBottom>
            Staff Roles & Permissions
          </Typography>
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow>
                  <TableCell>Role</TableCell>
                  <TableCell>Allowed Operations</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                <TableRow>
                  <TableCell><Chip label="administrator" size="small" color="primary" /></TableCell>
                  <TableCell>Full access, Staff & Roles management, and Hotel Settings.</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell><Chip label="manager" size="small" color="secondary" /></TableCell>
                  <TableCell>Rooms, Room Types, Guests, Reservations, Discounts, Check-In/Out, Billing, Refunds, Housekeeping, and Reports.</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell><Chip label="receptionist" size="small" variant="outlined" /></TableCell>
                  <TableCell>Room status, Guests, Reservations, Check-In/Out, Invoices, and Recording Cash/Other Payments.</TableCell>
                </TableRow>
                <TableRow>
                  <TableCell><Chip label="housekeeping" size="small" variant="outlined" /></TableCell>
                  <TableCell>Dashboard, Room Status updates, Cleaning Tasks, and Maintenance Issues (no guest PII or financial reports).</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </TableContainer>
        </CardContent>
      </Card>
    </Stack>
  );
}
