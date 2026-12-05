import { useState } from "react";
import {
  ActivityIndicator,
  FlatList,
  Pressable,
  SafeAreaView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiError, createGuest, searchGuests } from "../src/api/client";

export default function GuestsScreen() {
  const queryClient = useQueryClient();
  const [query, setQuery] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [fullName, setFullName] = useState("");
  const [phone, setPhone] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const guestsQuery = useQuery({
    queryKey: ["guests", query],
    queryFn: () => searchGuests(query),
  });

  const createMutation = useMutation({
    mutationFn: createGuest,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["guests"] });
      setFullName("");
      setPhone("");
      setShowForm(false);
      setFormError(null);
    },
    onError: (err) => {
      setFormError(err instanceof ApiError ? err.message : "Failed to register guest.");
    },
  });

  const handleRegister = () => {
    setFormError(null);
    if (!fullName.trim() || phone.trim().length < 7) {
      setFormError("Full name and a valid phone number are required.");
      return;
    }
    createMutation.mutate({ full_name: fullName.trim(), phone: phone.trim() });
  };

  return (
    <SafeAreaView style={styles.container}>
      <View style={styles.topBar}>
        <TextInput
          style={styles.searchInput}
          placeholder="Search name, phone, or GST- ref…"
          placeholderTextColor="#6B7280"
          value={query}
          onChangeText={setQuery}
        />
        <Pressable style={styles.addBtn} onPress={() => setShowForm((v) => !v)}>
          <Text style={styles.addBtnText}>{showForm ? "Close" : "+ New"}</Text>
        </Pressable>
      </View>

      {showForm ? (
        <View style={styles.formCard}>
          <Text style={styles.formTitle}>Quick Register Guest</Text>
          {formError ? <Text style={styles.errorText}>{formError}</Text> : null}
          <TextInput
            style={styles.input}
            placeholder="Full Name"
            placeholderTextColor="#6B7280"
            value={fullName}
            onChangeText={setFullName}
          />
          <TextInput
            style={styles.input}
            placeholder="Phone Number"
            placeholderTextColor="#6B7280"
            keyboardType="phone-pad"
            value={phone}
            onChangeText={setPhone}
          />
          <Pressable
            style={styles.submitBtn}
            onPress={handleRegister}
            disabled={createMutation.isPending}
          >
            <Text style={styles.submitBtnText}>
              {createMutation.isPending ? "Saving…" : "Register Guest"}
            </Text>
          </Pressable>
        </View>
      ) : null}

      {guestsQuery.isLoading ? (
        <View style={styles.centered}>
          <ActivityIndicator size="large" color="#1B3A57" />
        </View>
      ) : guestsQuery.isError ? (
        <View style={styles.centered}>
          <Text style={styles.errorText}>
            {guestsQuery.error instanceof ApiError ? guestsQuery.error.message : "Failed to load guests."}
          </Text>
        </View>
      ) : (
        <FlatList
          data={guestsQuery.data ?? []}
          keyExtractor={(item) => item.id}
          contentContainerStyle={styles.listContent}
          ListEmptyComponent={<Text style={styles.emptyText}>No matching guests.</Text>}
          renderItem={({ item }) => (
            <View style={styles.guestCard}>
              <Text style={styles.guestName}>{item.full_name}</Text>
              <Text style={styles.guestMeta}>{item.guest_ref} · {item.phone}</Text>
              {item.id_doc_type ? (
                <Text style={styles.guestMeta}>
                  ID: {item.id_doc_type} ({item.id_doc_masked || "—"})
                </Text>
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
  topBar: { flexDirection: "row", gap: 8, padding: 12, backgroundColor: "#FFFFFF", borderBottomWidth: 1, borderBottomColor: "#E5E7EB" },
  searchInput: { flex: 1, borderWidth: 1, borderColor: "#D1D5DB", borderRadius: 8, paddingHorizontal: 12, paddingVertical: 8, fontSize: 14, color: "#111827" },
  addBtn: { backgroundColor: "#1B3A57", borderRadius: 8, paddingHorizontal: 14, justifyContent: "center" },
  addBtnText: { color: "#FFFFFF", fontWeight: "600", fontSize: 14 },
  formCard: { backgroundColor: "#FFFFFF", margin: 12, padding: 14, borderRadius: 10, borderWidth: 1, borderColor: "#D1D5DB", gap: 10 },
  formTitle: { fontSize: 15, fontWeight: "700", color: "#111827" },
  input: { borderWidth: 1, borderColor: "#D1D5DB", borderRadius: 8, paddingHorizontal: 12, paddingVertical: 8, fontSize: 14, color: "#111827" },
  submitBtn: { backgroundColor: "#2E6F65", borderRadius: 8, paddingVertical: 10, alignItems: "center" },
  submitBtnText: { color: "#FFFFFF", fontWeight: "600" },
  centered: { flex: 1, alignItems: "center", justifyContent: "center", padding: 20 },
  errorText: { color: "#B91C1C", fontSize: 13 },
  listContent: { padding: 12, gap: 10 },
  emptyText: { textAlign: "center", color: "#6B7280", marginTop: 24 },
  guestCard: { backgroundColor: "#FFFFFF", borderRadius: 10, padding: 14, borderWidth: 1, borderColor: "#E5E7EB" },
  guestName: { fontSize: 16, fontWeight: "700", color: "#111827" },
  guestMeta: { fontSize: 13, color: "#4B5563", marginTop: 2 },
});
