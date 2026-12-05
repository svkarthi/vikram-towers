import { useEffect } from "react";
import { Pressable, SafeAreaView, ScrollView, StyleSheet, Text, View } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { router } from "expo-router";
import { getDashboard } from "../src/api/client";
import { useAuth } from "../src/auth/AuthContext";

export default function HomeScreen() {
  const { user, isLoading, logout } = useAuth();

  const dashQuery = useQuery({
    queryKey: ["dashboard"],
    queryFn: getDashboard,
    enabled: Boolean(user),
  });

  useEffect(() => {
    if (!isLoading && !user) {
      router.replace("/");
    }
  }, [isLoading, user]);

  if (!user) {
    return null;
  }

  const canFrontDesk = user.roles.some((r) =>
    ["administrator", "manager", "receptionist"].includes(r)
  );

  const handleLogout = async () => {
    await logout();
    router.replace("/");
  };

  const d = dashQuery.data;

  return (
    <SafeAreaView style={styles.container}>
      <ScrollView contentContainerStyle={styles.scrollContent}>
        <View style={styles.card}>
          <Text style={styles.heading}>Welcome, {user.full_name}</Text>
          <Text style={styles.email}>{user.email}</Text>

          <View style={styles.rolesRow}>
            {user.roles.map((role) => (
              <View key={role} style={styles.roleBadge}>
                <Text style={styles.roleText}>{role}</Text>
              </View>
            ))}
          </View>

          {d ? (
            <View style={styles.statsGrid}>
              <View style={styles.statBox}>
                <Text style={styles.statVal}>{d.available_rooms}</Text>
                <Text style={styles.statLbl}>Available</Text>
              </View>
              <View style={styles.statBox}>
                <Text style={styles.statVal}>{d.occupied_rooms}</Text>
                <Text style={styles.statLbl}>Occupied</Text>
              </View>
              <View style={styles.statBox}>
                <Text style={styles.statVal}>{d.dirty_or_cleaning_rooms}</Text>
                <Text style={styles.statLbl}>Cleaning</Text>
              </View>
              <View style={styles.statBox}>
                <Text style={styles.statVal}>
                  ₹{(d.today_collection_paise / 100).toLocaleString("en-IN")}
                </Text>
                <Text style={styles.statLbl}>Today Cash</Text>
              </View>
            </View>
          ) : null}

          <View style={styles.actionsSection}>
            <Pressable style={styles.navButton} onPress={() => router.push("/rooms")}>
              <Text style={styles.navButtonTitle}>Room Status Board</Text>
              <Text style={styles.navButtonSubtitle}>
                View room statuses and update housekeeping state
              </Text>
            </Pressable>

            <Pressable style={styles.navButton} onPress={() => router.push("/housekeeping")}>
              <Text style={styles.navButtonTitle}>Housekeeping Tasks</Text>
              <Text style={styles.navButtonSubtitle}>
                Track turnover cleaning and mark rooms ready
              </Text>
            </Pressable>

            {canFrontDesk ? (
              <>
                <Pressable style={styles.navButton} onPress={() => router.push("/reservations")}>
                  <Text style={styles.navButtonTitle}>Reservations & Walk-In</Text>
                  <Text style={styles.navButtonSubtitle}>
                    Bookings, check-in, and check-out
                  </Text>
                </Pressable>

                <Pressable style={styles.navButton} onPress={() => router.push("/billing")}>
                  <Text style={styles.navButtonTitle}>Cash Payments & Bills</Text>
                  <Text style={styles.navButtonSubtitle}>
                    View open balances and record cash receipts
                  </Text>
                </Pressable>

                <Pressable style={styles.navButton} onPress={() => router.push("/guests")}>
                  <Text style={styles.navButtonTitle}>Guest Search & Register</Text>
                  <Text style={styles.navButtonSubtitle}>
                    Look up guests by name, phone, or reference
                  </Text>
                </Pressable>
              </>
            ) : null}

            <Pressable style={styles.navButton} onPress={() => router.push("/help")}>
              <Text style={styles.navButtonTitle}>Help & Staff Guide</Text>
              <Text style={styles.navButtonSubtitle}>
                Step-by-step instructions for daily hotel operations
              </Text>
            </Pressable>
          </View>

          <Pressable style={styles.signOutButton} onPress={() => void handleLogout()}>
            <Text style={styles.signOutText}>Sign Out</Text>
          </Pressable>
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: "#F5F7FA" },
  scrollContent: { padding: 20 },
  card: { backgroundColor: "#FFFFFF", borderRadius: 10, padding: 20, borderWidth: 1, borderColor: "#E5E7EB" },
  heading: { fontSize: 20, fontWeight: "700", color: "#111827" },
  email: { fontSize: 14, color: "#4B5563", marginTop: 4 },
  rolesRow: { flexDirection: "row", flexWrap: "wrap", gap: 8, marginTop: 12 },
  roleBadge: { backgroundColor: "#E0E7FF", borderRadius: 999, paddingHorizontal: 10, paddingVertical: 4 },
  roleText: { fontSize: 12, fontWeight: "600", color: "#1E3A8A" },
  statsGrid: { flexDirection: "row", flexWrap: "wrap", gap: 8, marginTop: 16 },
  statBox: { width: "48%", backgroundColor: "#F9FAFB", borderWidth: 1, borderColor: "#E5E7EB", borderRadius: 8, padding: 10 },
  statVal: { fontSize: 18, fontWeight: "700", color: "#1B3A57" },
  statLbl: { fontSize: 12, color: "#4B5563", marginTop: 2 },
  actionsSection: { marginTop: 18, marginBottom: 18, gap: 10 },
  navButton: { backgroundColor: "#F9FAFB", borderColor: "#D1D5DB", borderWidth: 1, borderRadius: 8, padding: 14 },
  navButtonTitle: { fontSize: 15, fontWeight: "600", color: "#1B3A57" },
  navButtonSubtitle: { fontSize: 12, color: "#4B5563", marginTop: 2 },
  signOutButton: { backgroundColor: "#B91C1C", borderRadius: 8, paddingVertical: 12, alignItems: "center" },
  signOutText: { color: "#FFFFFF", fontSize: 15, fontWeight: "600" },
});
