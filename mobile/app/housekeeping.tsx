import {
  ActivityIndicator,
  FlatList,
  Pressable,
  SafeAreaView,
  StyleSheet,
  Text,
  View,
} from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ApiError,
  listHousekeepingTasks,
  updateHousekeepingTask,
  type HousekeepingTask,
  type HousekeepingTaskStatus,
} from "../src/api/client";

export default function HousekeepingScreen() {
  const queryClient = useQueryClient();

  const tasksQuery = useQuery({
    queryKey: ["housekeeping", "tasks"],
    queryFn: listHousekeepingTasks,
  });

  const updateMutation = useMutation({
    mutationFn: ({
      task,
      status,
    }: {
      task: HousekeepingTask;
      status: HousekeepingTaskStatus;
    }) => updateHousekeepingTask(task.id, status, task.version),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["housekeeping"] });
      void queryClient.invalidateQueries({ queryKey: ["rooms"] });
    },
  });

  return (
    <SafeAreaView style={styles.container}>
      {tasksQuery.isLoading ? (
        <View style={styles.centered}>
          <ActivityIndicator size="large" color="#1B3A57" />
        </View>
      ) : tasksQuery.isError ? (
        <View style={styles.centered}>
          <Text style={styles.errorText}>
            {tasksQuery.error instanceof ApiError
              ? tasksQuery.error.message
              : "Failed to load housekeeping tasks."}
          </Text>
        </View>
      ) : (
        <FlatList
          data={tasksQuery.data ?? []}
          keyExtractor={(item) => item.id}
          contentContainerStyle={styles.listContent}
          ListEmptyComponent={
            <Text style={styles.emptyText}>No housekeeping tasks pending.</Text>
          }
          renderItem={({ item }) => (
            <View style={styles.card}>
              <View style={styles.row}>
                <Text style={styles.roomTitle}>Room {item.room_number}</Text>
                <Text style={styles.badge}>{item.status}</Text>
              </View>
              <Text style={styles.meta}>
                {item.task_type} · Priority: {item.priority}
              </Text>
              {item.notes ? <Text style={styles.meta}>{item.notes}</Text> : null}

              <View style={styles.btnRow}>
                {item.status === "pending" ? (
                  <Pressable
                    style={styles.secondaryBtn}
                    onPress={() =>
                      updateMutation.mutate({ task: item, status: "in_progress" })
                    }
                  >
                    <Text style={styles.secondaryText}>Start Cleaning</Text>
                  </Pressable>
                ) : null}
                {(item.status === "pending" || item.status === "in_progress") ? (
                  <Pressable
                    style={styles.primaryBtn}
                    onPress={() =>
                      updateMutation.mutate({ task: item, status: "completed" })
                    }
                  >
                    <Text style={styles.primaryText}>Mark Clean</Text>
                  </Pressable>
                ) : null}
                {item.status === "completed" ? (
                  <Pressable
                    style={styles.secondaryBtn}
                    onPress={() =>
                      updateMutation.mutate({ task: item, status: "inspected" })
                    }
                  >
                    <Text style={styles.secondaryText}>Mark Inspected</Text>
                  </Pressable>
                ) : null}
              </View>
            </View>
          )}
        />
      )}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: "#F5F7FA" },
  centered: { flex: 1, alignItems: "center", justifyContent: "center", padding: 20 },
  errorText: { color: "#B91C1C", fontSize: 13 },
  listContent: { padding: 12, gap: 10 },
  emptyText: { textAlign: "center", color: "#6B7280", marginTop: 24 },
  card: { backgroundColor: "#FFFFFF", borderRadius: 10, padding: 14, borderWidth: 1, borderColor: "#E5E7EB" },
  row: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", marginBottom: 4 },
  roomTitle: { fontSize: 16, fontWeight: "700", color: "#111827" },
  badge: { fontSize: 12, fontWeight: "700", color: "#1E3A8A", backgroundColor: "#E0E7FF", paddingHorizontal: 8, paddingVertical: 2, borderRadius: 6 },
  meta: { fontSize: 13, color: "#4B5563", marginTop: 2 },
  btnRow: { flexDirection: "row", gap: 8, marginTop: 10 },
  primaryBtn: { backgroundColor: "#2E6F65", paddingHorizontal: 12, paddingVertical: 8, borderRadius: 6 },
  primaryText: { color: "#FFFFFF", fontWeight: "600", fontSize: 13 },
  secondaryBtn: { backgroundColor: "#E5E7EB", paddingHorizontal: 12, paddingVertical: 8, borderRadius: 6 },
  secondaryText: { color: "#1F2937", fontWeight: "600", fontSize: 13 },
});
