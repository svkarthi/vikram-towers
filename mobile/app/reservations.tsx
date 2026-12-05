import { useState } from "react";
import {
  ActivityIndicator,
  FlatList,
  Pressable,
  SafeAreaView,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ApiError,
  checkInReservation,
  checkOutReservation,
  createReservation,
  listReservations,
  searchAvailability,
  searchGuests,
} from "../src/api/client";

function todayISO(offsetDays = 0): string {
  const d = new Date();
  d.setDate(d.getDate() + offsetDays);
  return d.toISOString().slice(0, 10);
}

export default function ReservationsScreen() {
  const queryClient = useQueryClient();
  const [showWalkIn, setShowWalkIn] = useState(false);
  const [checkIn, setCheckIn] = useState(todayISO(0));
  const [checkOut, setCheckOut] = useState(todayISO(1));
  const [selectedGuestId, setSelectedGuestId] = useState("");
  const [selectedRoomId, setSelectedRoomId] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const reservationsQuery = useQuery({
    queryKey: ["reservations"],
    queryFn: listReservations,
  });

  const guestsQuery = useQuery({
    queryKey: ["guests", "mobile-walkin"],
    queryFn: () => searchGuests(""),
    enabled: showWalkIn,
  });

  const availabilityQuery = useQuery({
    queryKey: ["availability", checkIn, checkOut],
    queryFn: () => searchAvailability(checkIn, checkOut),
    enabled: showWalkIn && checkOut > checkIn,
  });

  const createMutation = useMutation({
    mutationFn: createReservation,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["reservations"] });
      void queryClient.invalidateQueries({ queryKey: ["availability"] });
      setShowWalkIn(false);
      setSelectedRoomId("");
      setFormError(null);
    },
    onError: (err) => {
      setFormError(err instanceof ApiError ? err.message : "Failed to create walk-in booking.");
    },
  });

  const checkInMutation = useMutation({
    mutationFn: checkInReservation,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["reservations"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
    },
  });

  const checkOutMutation = useMutation({
    mutationFn: checkOutReservation,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["reservations"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
      void queryClient.invalidateQueries({ queryKey: ["housekeeping"] });
    },
  });

  const handleWalkIn = () => {
    setFormError(null);
    if (!selectedGuestId || !selectedRoomId || checkOut <= checkIn) {
      setFormError("Select valid dates, a guest, and an available room.");
      return;
    }
    createMutation.mutate({
      guest_id: selectedGuestId,
      check_in_date: checkIn,
      check_out_date: checkOut,
      room_ids: [selectedRoomId],
      adults: 2,
      children: 0,
      booking_source: "walk_in",
    });
  };

  return (
    <SafeAreaView style={styles.container}>
      <View style={styles.headerBar}>
        <Text style={styles.headerTitle}>Bookings</Text>
        <Pressable style={styles.primaryBtn} onPress={() => setShowWalkIn((v) => !v)}>
          <Text style={styles.primaryBtnText}>{showWalkIn ? "Close" : "+ Walk-In"}</Text>
        </Pressable>
      </View>

      {showWalkIn ? (
        <ScrollView style={styles.walkInCard} contentContainerStyle={styles.walkInContent}>
          <Text style={styles.sectionTitle}>Create Walk-In Reservation</Text>
          {formError ? <Text style={styles.errorText}>{formError}</Text> : null}

          <View style={styles.row}>
            <View style={styles.half}>
              <Text style={styles.label}>Check-in (YYYY-MM-DD)</Text>
              <TextInput style={styles.input} value={checkIn} onChangeText={setCheckIn} />
            </View>
            <View style={styles.half}>
              <Text style={styles.label}>Check-out (YYYY-MM-DD)</Text>
              <TextInput style={styles.input} value={checkOut} onChangeText={setCheckOut} />
            </View>
          </View>

          <Text style={styles.label}>Select Guest</Text>
          <View style={styles.pillWrap}>
            {(guestsQuery.data ?? []).slice(0, 8).map((g) => (
              <Pressable
                key={g.id}
                style={[styles.choicePill, selectedGuestId === g.id && styles.choicePillActive]}
                onPress={() => setSelectedGuestId(g.id)}
              >
                <Text style={[styles.choiceText, selectedGuestId === g.id && styles.choiceTextActive]}>
                  {g.full_name}
                </Text>
              </Pressable>
            ))}
          </View>

          <Text style={styles.label}>Select Available Room</Text>
          {availabilityQuery.isLoading ? (
            <ActivityIndicator size="small" color="#1B3A57" />
          ) : (
            <View style={styles.pillWrap}>
              {(availabilityQuery.data ?? []).map((rm) => (
                <Pressable
                  key={rm.id}
                  style={[styles.choicePill, selectedRoomId === rm.id && styles.choicePillActive]}
                  onPress={() => setSelectedRoomId(rm.id)}
                >
                  <Text style={[styles.choiceText, selectedRoomId === rm.id && styles.choiceTextActive]}>
                    Room {rm.room_number} ({rm.room_type_name})
                  </Text>
                </Pressable>
              ))}
            </View>
          )}

          <Pressable
            style={styles.confirmBtn}
            onPress={handleWalkIn}
            disabled={createMutation.isPending}
          >
            <Text style={styles.confirmBtnText}>
              {createMutation.isPending ? "Booking…" : "Confirm Walk-In Booking"}
            </Text>
          </Pressable>
        </ScrollView>
      ) : null}

      {reservationsQuery.isLoading ? (
        <View style={styles.centered}>
          <ActivityIndicator size="large" color="#1B3A57" />
        </View>
      ) : reservationsQuery.isError ? (
        <View style={styles.centered}>
          <Text style={styles.errorText}>
            {reservationsQuery.error instanceof ApiError
              ? reservationsQuery.error.message
              : "Failed to load reservations."}
          </Text>
        </View>
      ) : (
        <FlatList
          data={reservationsQuery.data ?? []}
          keyExtractor={(item) => item.id}
          contentContainerStyle={styles.listContent}
          ListEmptyComponent={<Text style={styles.emptyText}>No reservations found.</Text>}
          renderItem={({ item }) => (
            <View style={styles.resCard}>
              <View style={styles.resHeader}>
                <Text style={styles.confNo}>{item.confirmation_no}</Text>
                <Text style={styles.statusBadge}>{item.status}</Text>
              </View>
              <Text style={styles.guestName}>{item.guest_name} · {item.guest_phone}</Text>
              <Text style={styles.meta}>
                {item.check_in_date} → {item.check_out_date} ({item.nights}n) · Rooms:{" "}
                {item.rooms.map((r) => r.room_number).join(", ")}
              </Text>
              {(item.status === "confirmed" || item.status === "pending") ? (
                <Pressable
                  style={styles.confirmBtn}
                  disabled={checkInMutation.isPending}
                  onPress={() => checkInMutation.mutate(item.id)}
                >
                  <Text style={styles.confirmBtnText}>Check In</Text>
                </Pressable>
              ) : item.status === "checked_in" ? (
                <Pressable
                  style={styles.primaryBtn}
                  disabled={checkOutMutation.isPending}
                  onPress={() => checkOutMutation.mutate(item.id)}
                >
                  <Text style={styles.primaryBtnText}>Check Out</Text>
                </Pressable>
              ) : null}
            </View>
          )}
        />
      )}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: "#F5F7FA" },
  headerBar: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", padding: 14, backgroundColor: "#FFFFFF", borderBottomWidth: 1, borderBottomColor: "#E5E7EB" },
  headerTitle: { fontSize: 17, fontWeight: "700", color: "#111827" },
  primaryBtn: { backgroundColor: "#1B3A57", paddingHorizontal: 14, paddingVertical: 8, borderRadius: 8 },
  primaryBtnText: { color: "#FFFFFF", fontWeight: "600", fontSize: 13 },
  walkInCard: { maxHeight: 360, backgroundColor: "#FFFFFF", borderBottomWidth: 1, borderBottomColor: "#D1D5DB" },
  walkInContent: { padding: 14, gap: 10 },
  sectionTitle: { fontSize: 15, fontWeight: "700", color: "#111827" },
  row: { flexDirection: "row", gap: 10 },
  half: { flex: 1 },
  label: { fontSize: 12, fontWeight: "600", color: "#374151", marginBottom: 4 },
  input: { borderWidth: 1, borderColor: "#D1D5DB", borderRadius: 6, paddingHorizontal: 10, paddingVertical: 8, fontSize: 13, color: "#111827" },
  pillWrap: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  choicePill: { paddingHorizontal: 10, paddingVertical: 6, borderRadius: 999, backgroundColor: "#F3F4F6", borderWidth: 1, borderColor: "#D1D5DB" },
  choicePillActive: { backgroundColor: "#1B3A57", borderColor: "#1B3A57" },
  choiceText: { fontSize: 12, color: "#1F2937", fontWeight: "600" },
  choiceTextActive: { color: "#FFFFFF" },
  confirmBtn: { backgroundColor: "#2E6F65", borderRadius: 8, paddingVertical: 11, alignItems: "center", marginTop: 4 },
  confirmBtnText: { color: "#FFFFFF", fontWeight: "600" },
  centered: { flex: 1, alignItems: "center", justifyContent: "center", padding: 20 },
  errorText: { color: "#B91C1C", fontSize: 13 },
  listContent: { padding: 12, gap: 10 },
  emptyText: { textAlign: "center", color: "#6B7280", marginTop: 24 },
  resCard: { backgroundColor: "#FFFFFF", borderRadius: 10, padding: 14, borderWidth: 1, borderColor: "#E5E7EB" },
  resHeader: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", marginBottom: 4 },
  confNo: { fontSize: 15, fontWeight: "700", color: "#1B3A57" },
  statusBadge: { fontSize: 12, fontWeight: "700", color: "#1E3A8A", backgroundColor: "#E0E7FF", paddingHorizontal: 8, paddingVertical: 2, borderRadius: 6 },
  guestName: { fontSize: 14, fontWeight: "600", color: "#111827" },
  meta: { fontSize: 13, color: "#4B5563", marginTop: 2 },
});
