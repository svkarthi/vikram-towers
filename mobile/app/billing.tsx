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
import { ApiError, listInvoices, recordCashPayment, type Invoice } from "../src/api/client";

export default function BillingScreen() {
  const queryClient = useQueryClient();
  const [selected, setSelected] = useState<Invoice | null>(null);
  const [rupees, setRupees] = useState("");
  const [errMsg, setErrMsg] = useState<string | null>(null);

  const invoicesQuery = useQuery({
    queryKey: ["invoices"],
    queryFn: listInvoices,
  });

  const payMutation = useMutation({
    mutationFn: ({ id, paise }: { id: string; paise: number }) =>
      recordCashPayment(id, paise, "Mobile cash collection"),
    onSuccess: () => {
      setErrMsg(null);
      setSelected(null);
      setRupees("");
      void queryClient.invalidateQueries({ queryKey: ["invoices"] });
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    },
    onError: (err) => {
      setErrMsg(err instanceof ApiError ? err.message : "Failed to record cash payment.");
    },
  });

  const handleConfirm = () => {
    if (!selected) return;
    const paise = Math.round(Number(rupees) * 100);
    if (!Number.isFinite(paise) || paise <= 0) {
      setErrMsg("Enter a valid positive cash amount.");
      return;
    }
    payMutation.mutate({ id: selected.id, paise });
  };

  return (
    <SafeAreaView style={styles.container}>
      {invoicesQuery.isLoading ? (
        <View style={styles.centered}>
          <ActivityIndicator size="large" color="#1B3A57" />
        </View>
      ) : (
        <FlatList
          data={invoicesQuery.data ?? []}
          keyExtractor={(item) => item.id}
          contentContainerStyle={styles.listContent}
          ListEmptyComponent={<Text style={styles.emptyText}>No invoices found.</Text>}
          renderItem={({ item }) => (
            <View style={styles.card}>
              <View style={styles.row}>
                <Text style={styles.invNo}>{item.invoice_number}</Text>
                <Text style={styles.status}>{item.status}</Text>
              </View>
              <Text style={styles.guest}>{item.guest_name} · {item.guest_phone}</Text>
              <Text style={styles.meta}>
                Total: ₹{(item.total_paise / 100).toLocaleString("en-IN")} · Paid: ₹{(item.amount_paid_paise / 100).toLocaleString("en-IN")} · Balance: ₹{(item.balance_paise / 100).toLocaleString("en-IN")}
              </Text>
              {item.balance_paise > 0 ? (
                <Pressable
                  style={styles.payBtn}
                  onPress={() => {
                    setSelected(item);
                    setRupees(String(item.balance_paise / 100));
                    setErrMsg(null);
                  }}
                >
                  <Text style={styles.payBtnText}>Record Cash Payment</Text>
                </Pressable>
              ) : null}
            </View>
          )}
        />
      )}

      {selected ? (
        <View style={styles.sheet}>
          <Text style={styles.sheetTitle}>Cash Payment — {selected.invoice_number}</Text>
          {errMsg ? <Text style={styles.errText}>{errMsg}</Text> : null}
          <TextInput
            style={styles.input}
            keyboardType="numeric"
            value={rupees}
            onChangeText={setRupees}
            placeholder="Cash amount (INR)"
          />
          <View style={styles.sheetRow}>
            <Pressable style={styles.cancelBtn} onPress={() => setSelected(null)}>
              <Text style={styles.cancelText}>Cancel</Text>
            </Pressable>
            <Pressable
              style={styles.confirmBtn}
              disabled={payMutation.isPending}
              onPress={handleConfirm}
            >
              <Text style={styles.confirmText}>
                {payMutation.isPending ? "Saving…" : "Confirm Cash"}
              </Text>
            </Pressable>
          </View>
        </View>
      ) : null}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: "#F5F7FA" },
  centered: { flex: 1, alignItems: "center", justifyContent: "center" },
  listContent: { padding: 12, gap: 10 },
  emptyText: { textAlign: "center", color: "#6B7280", marginTop: 24 },
  card: { backgroundColor: "#FFFFFF", borderRadius: 10, padding: 14, borderWidth: 1, borderColor: "#E5E7EB" },
  row: { flexDirection: "row", justifyContent: "space-between", alignItems: "center", marginBottom: 4 },
  invNo: { fontSize: 15, fontWeight: "700", color: "#1B3A57" },
  status: { fontSize: 12, fontWeight: "700", color: "#1E3A8A", backgroundColor: "#E0E7FF", paddingHorizontal: 8, paddingVertical: 2, borderRadius: 6 },
  guest: { fontSize: 14, fontWeight: "600", color: "#111827" },
  meta: { fontSize: 13, color: "#4B5563", marginTop: 4 },
  payBtn: { marginTop: 10, backgroundColor: "#2E6F65", borderRadius: 6, paddingVertical: 8, alignItems: "center" },
  payBtnText: { color: "#FFFFFF", fontWeight: "600", fontSize: 13 },
  sheet: { backgroundColor: "#FFFFFF", borderTopWidth: 1, borderTopColor: "#D1D5DB", padding: 16, gap: 10 },
  sheetTitle: { fontSize: 15, fontWeight: "700", color: "#111827" },
  errText: { color: "#B91C1C", fontSize: 13 },
  input: { borderWidth: 1, borderColor: "#D1D5DB", borderRadius: 8, paddingHorizontal: 12, paddingVertical: 8, fontSize: 15 },
  sheetRow: { flexDirection: "row", gap: 10 },
  cancelBtn: { flex: 1, backgroundColor: "#E5E7EB", borderRadius: 8, paddingVertical: 10, alignItems: "center" },
  cancelText: { color: "#1F2937", fontWeight: "600" },
  confirmBtn: { flex: 1, backgroundColor: "#1B3A57", borderRadius: 8, paddingVertical: 10, alignItems: "center" },
  confirmText: { color: "#FFFFFF", fontWeight: "600" },
});
