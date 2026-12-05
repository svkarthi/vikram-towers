import { useState } from "react";
import {
  ActivityIndicator,
  FlatList,
  Pressable,
  SafeAreaView,
  ScrollView,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ApiError,
  listRooms,
  updateRoomStatus,
  type Room,
  type RoomOperationalStatus,
} from "../src/api/client";

const STATUSES: RoomOperationalStatus[] = [
  "available",
  "occupied",
  "dirty",
  "cleaning",
  "maintenance",
  "out_of_service",
];

const STATUS_LABELS: Record<RoomOperationalStatus, string> = {
  available: "Available",
  occupied: "Occupied",
  dirty: "Dirty",
  cleaning: "Cleaning",
  maintenance: "Maintenance",
  out_of_service: "Out of Service",
};

export default function RoomsScreen() {
  const queryClient = useQueryClient();
  const [filter, setFilter] = useState<RoomOperationalStatus | undefined>(undefined);
  const [selectedRoom, setSelectedRoom] = useState<Room | null>(null);

  const roomsQuery = useQuery({
    queryKey: ["rooms", filter ?? "all"],
    queryFn: () => listRooms(filter),
  });

  const statusMutation = useMutation({
    mutationFn: ({ room, next }: { room: Room; next: RoomOperationalStatus }) =>
      updateRoomStatus(room.id, {
        operational_status: next,
        version: room.version,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
      setSelectedRoom(null);
    },
  });

  return (
    <SafeAreaView style={styles.container}>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} style={styles.filterBar} contentContainerStyle={styles.filterContent}>
        <Pressable
          style={[styles.pill, !filter && styles.pillActive]}
          onPress={() => setFilter(undefined)}
        >
          <Text style={[styles.pillText, !filter && styles.pillTextActive]}>All</Text>
        </Pressable>
        {STATUSES.map((st) => (
          <Pressable
            key={st}
            style={[styles.pill, filter === st && styles.pillActive]}
            onPress={() => setFilter(st)}
          >
            <Text style={[styles.pillText, filter === st && styles.pillTextActive]}>
              {STATUS_LABELS[st]}
            </Text>
          </Pressable>
        ))}
      </ScrollView>

      {roomsQuery.isLoading ? (
        <View style={styles.centered}>
          <ActivityIndicator size="large" color="#1B3A57" />
        </View>
      ) : roomsQuery.isError ? (
        <View style={styles.centered}>
          <Text style={styles.errorText}>
            {roomsQuery.error instanceof ApiError ? roomsQuery.error.message : "Failed to load rooms."}
          </Text>
          <Pressable style={styles.retryBtn} onPress={() => void roomsQuery.refetch()}>
            <Text style={styles.retryText}>Retry</Text>
          </Pressable>
        </View>
      ) : (
        <FlatList
          data={roomsQuery.data ?? []}
          keyExtractor={(item) => item.id}
          contentContainerStyle={styles.listContent}
          ListEmptyComponent={<Text style={styles.emptyText}>No rooms found.</Text>}
          renderItem={({ item }) => (
            <Pressable style={styles.roomCard} onPress={() => setSelectedRoom(item)}>
              <View style={styles.roomHeader}>
                <Text style={styles.roomNumber}>Room {item.room_number}</Text>
                <View style={styles.badge}>
                  <Text style={styles.badgeText}>{STATUS_LABELS[item.operational_status]}</Text>
                </View>
              </View>
              <Text style={styles.roomMeta}>
                {item.room_type_name} {item.floor ? `· Floor ${item.floor}` : ""}
              </Text>
              <Text style={styles.roomMeta}>
                ₹{(item.base_tariff_paise / 100).toLocaleString("en-IN")} / night · Tap to update status
              </Text>
            </Pressable>
          )}
        />
      )}

      {selectedRoom ? (
        <View style={styles.sheet}>
          <Text style={styles.sheetTitle}>Update Room {selectedRoom.room_number}</Text>
          <View style={styles.sheetButtons}>
            {STATUSES.map((st) => (
              <Pressable
                key={st}
                style={[
                  styles.statusBtn,
                  selectedRoom.operational_status === st && styles.statusBtnCurrent,
                ]}
                disabled={statusMutation.isPending}
                onPress={() => statusMutation.mutate({ room: selectedRoom, next: st })}
              >
                <Text style={styles.statusBtnText}>{STATUS_LABELS[st]}</Text>
              </Pressable>
            ))}
          </View>
          <Pressable style={styles.cancelBtn} onPress={() => setSelectedRoom(null)}>
            <Text style={styles.cancelText}>Close</Text>
          </Pressable>
        </View>
      ) : null}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: "#F5F7FA" },
  filterBar: { maxHeight: 54, backgroundColor: "#FFFFFF", borderBottomWidth: 1, borderBottomColor: "#E5E7EB" },
  filterContent: { paddingHorizontal: 12, alignItems: "center", gap: 8 },
  pill: { paddingHorizontal: 12, paddingVertical: 6, borderRadius: 999, backgroundColor: "#E5E7EB" },
  pillActive: { backgroundColor: "#1B3A57" },
  pillText: { fontSize: 13, fontWeight: "600", color: "#374151" },
  pillTextActive: { color: "#FFFFFF" },
  centered: { flex: 1, alignItems: "center", justifyContent: "center", padding: 20 },
  errorText: { color: "#B91C1C", fontSize: 14, textAlign: "center", marginBottom: 12 },
  retryBtn: { backgroundColor: "#1B3A57", paddingHorizontal: 16, paddingVertical: 8, borderRadius: 6 },
  retryText: { color: "#FFFFFF", fontWeight: "600" },
  listContent: { padding: 16, gap: 12 },
  emptyText: { textAlign: "center", color: "#6B7280", marginTop: 24 },
  roomCard: { backgroundColor: "#FFFFFF", borderRadius: 10, padding: 16, borderWidth: 1, borderColor: "#E5E7EB" },
  roomHeader: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", marginBottom: 6 },
  roomNumber: { fontSize: 17, fontWeight: "700", color: "#111827" },
  badge: { backgroundColor: "#E0E7FF", borderRadius: 6, paddingHorizontal: 8, paddingVertical: 4 },
  badgeText: { fontSize: 12, fontWeight: "700", color: "#1E3A8A" },
  roomMeta: { fontSize: 13, color: "#4B5563", marginTop: 2 },
  sheet: { backgroundColor: "#FFFFFF", borderTopWidth: 1, borderTopColor: "#D1D5DB", padding: 16 },
  sheetTitle: { fontSize: 16, fontWeight: "700", color: "#111827", marginBottom: 10 },
  sheetButtons: { flexDirection: "row", flexWrap: "wrap", gap: 8, marginBottom: 12 },
  statusBtn: { paddingHorizontal: 12, paddingVertical: 8, borderRadius: 6, backgroundColor: "#F3F4F6", borderWidth: 1, borderColor: "#D1D5DB" },
  statusBtnCurrent: { borderColor: "#1B3A57", backgroundColor: "#DBEAFE" },
  statusBtnText: { fontSize: 13, fontWeight: "600", color: "#111827" },
  cancelBtn: { alignItems: "center", paddingVertical: 8 },
  cancelText: { color: "#4B5563", fontWeight: "600" },
});
