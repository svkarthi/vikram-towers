import { SafeAreaView, ScrollView, StyleSheet, Text, View } from "react-native";

const SECTIONS = [
  {
    title: "1. Room Status Board",
    body: "Filter rooms by status (Available, Occupied, Dirty, Cleaning, Maintenance, Out of Service). Tap any room card to update its operational status.",
  },
  {
    title: "2. Housekeeping Tasks",
    body: "Checkout automatically creates a cleaning task. Tap Start Cleaning (marks room Cleaning), then Mark Clean (marks room Available for check-in), and optionally Mark Inspected.",
  },
  {
    title: "3. Guests & Walk-In Reservations",
    body: "Search or register guests under Guest Search & Register (ID numbers are masked automatically). Under Reservations & Walk-In, tap + Walk-In, select dates, guest, and an available room, then tap Check In or Check Out.",
  },
  {
    title: "4. Cash Payments & Bills",
    body: "Open Cash Payments & Bills to view open balances and record cash receipts. Partial payments are supported and payment history is immutable.",
  },
  {
    title: "5. Network & Security",
    body: "This app is online-first and never fakes offline writes. If the server cannot be reached, check your internet connection and tap Retry. Sign out when finishing your shift.",
  },
];

export default function HelpScreen() {
  return (
    <SafeAreaView style={styles.container}>
      <ScrollView contentContainerStyle={styles.content}>
        <Text style={styles.heading}>Staff Quick Guide</Text>
        <Text style={styles.subheading}>
          How to use Vikram Towers on Android for front-desk and housekeeping tasks.
        </Text>

        {SECTIONS.map((s) => (
          <View key={s.title} style={styles.card}>
            <Text style={styles.cardTitle}>{s.title}</Text>
            <Text style={styles.cardBody}>{s.body}</Text>
          </View>
        ))}
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: "#F5F7FA" },
  content: { padding: 16, gap: 12 },
  heading: { fontSize: 20, fontWeight: "700", color: "#111827" },
  subheading: { fontSize: 13, color: "#4B5563", marginBottom: 4 },
  card: { backgroundColor: "#FFFFFF", borderRadius: 10, padding: 14, borderWidth: 1, borderColor: "#E5E7EB" },
  cardTitle: { fontSize: 15, fontWeight: "700", color: "#1B3A57", marginBottom: 6 },
  cardBody: { fontSize: 13, color: "#374151", lineHeight: 19 },
});
