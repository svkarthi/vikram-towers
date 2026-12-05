import { useEffect, useState } from "react";
import {
  ActivityIndicator,
  Pressable,
  SafeAreaView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from "react-native";
import { useQuery } from "@tanstack/react-query";
import { router } from "expo-router";
import { ApiError, fetchHealth } from "../src/api/client";
import { useAuth } from "../src/auth/AuthContext";

export default function LoginScreen() {
  const { user, isLoading, login } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [errorText, setErrorText] = useState<string | null>(null);

  const healthQuery = useQuery({
    queryKey: ["system", "health"],
    queryFn: fetchHealth,
    retry: false,
  });

  useEffect(() => {
    if (!isLoading && user) {
      router.replace("/home");
    }
  }, [isLoading, user]);

  const handleSignIn = async () => {
    setErrorText(null);
    if (!email.trim() || !password) {
      setErrorText("Please enter both email and password.");
      return;
    }

    setSubmitting(true);
    try {
      await login(email.trim(), password);
      router.replace("/home");
    } catch (err) {
      setErrorText(
        err instanceof ApiError
          ? err.message
          : "Unable to sign in. Check your network and try again."
      );
    } finally {
      setSubmitting(false);
    }
  };

  if (isLoading) {
    return (
      <SafeAreaView style={styles.centered}>
        <ActivityIndicator size="large" color="#1B3A57" />
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView style={styles.container}>
      <View style={styles.card}>
        <Text style={styles.title}>Vikram Towers</Text>
        <Text style={styles.subtitle}>Front Desk & Housekeeping</Text>

        <View style={styles.statusRow}>
          {healthQuery.isLoading ? (
            <View style={styles.statusInline}>
              <ActivityIndicator size="small" color="#1B3A57" />
              <Text style={styles.statusText}>Checking API connection…</Text>
            </View>
          ) : healthQuery.isSuccess ? (
            <Text style={styles.statusOk}>
              API Online ({healthQuery.data.version})
            </Text>
          ) : (
            <Text style={styles.statusError}>
              Unable to reach API. Check network.
            </Text>
          )}
          <Pressable
            onPress={() => void healthQuery.refetch()}
            style={styles.retryButton}
          >
            <Text style={styles.retryLabel}>Retry</Text>
          </Pressable>
        </View>

        {errorText ? (
          <View style={styles.errorBox}>
            <Text style={styles.errorText}>{errorText}</Text>
          </View>
        ) : null}

        <Text style={styles.label}>Staff Email</Text>
        <TextInput
          style={styles.input}
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          keyboardType="email-address"
          placeholder="staff@vikramtowers.local"
          placeholderTextColor="#6B7280"
          editable={!submitting}
        />

        <Text style={styles.label}>Password</Text>
        <TextInput
          style={styles.input}
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          placeholder="Enter password"
          placeholderTextColor="#6B7280"
          editable={!submitting}
        />

        <Pressable
          style={[styles.primaryButton, submitting && styles.buttonDisabled]}
          onPress={() => void handleSignIn()}
          disabled={submitting}
        >
          <Text style={styles.primaryButtonText}>
            {submitting ? "Signing In…" : "Sign In"}
          </Text>
        </Pressable>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  centered: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    backgroundColor: "#F5F7FA",
  },
  container: {
    flex: 1,
    backgroundColor: "#F5F7FA",
    justifyContent: "center",
    padding: 20,
  },
  card: {
    backgroundColor: "#FFFFFF",
    borderRadius: 10,
    padding: 24,
    borderWidth: 1,
    borderColor: "#E5E7EB",
  },
  title: {
    fontSize: 24,
    fontWeight: "700",
    color: "#111827",
  },
  subtitle: {
    fontSize: 14,
    color: "#4B5563",
    marginTop: 4,
    marginBottom: 16,
  },
  statusRow: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    backgroundColor: "#F9FAFB",
    borderWidth: 1,
    borderColor: "#E5E7EB",
    borderRadius: 8,
    padding: 12,
    marginBottom: 16,
  },
  statusInline: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8,
  },
  statusText: {
    fontSize: 13,
    color: "#374151",
  },
  statusOk: {
    fontSize: 13,
    fontWeight: "600",
    color: "#166534",
  },
  statusError: {
    fontSize: 13,
    fontWeight: "600",
    color: "#B91C1C",
    flexShrink: 1,
    paddingRight: 8,
  },
  retryButton: {
    paddingHorizontal: 10,
    paddingVertical: 6,
    borderRadius: 6,
    backgroundColor: "#E5E7EB",
  },
  retryLabel: {
    fontSize: 13,
    fontWeight: "600",
    color: "#1F2937",
  },
  errorBox: {
    backgroundColor: "#FEF2F2",
    borderColor: "#FECACA",
    borderWidth: 1,
    borderRadius: 8,
    padding: 12,
    marginBottom: 16,
  },
  errorText: {
    fontSize: 13,
    color: "#991B1B",
  },
  label: {
    fontSize: 13,
    fontWeight: "600",
    color: "#374151",
    marginBottom: 6,
  },
  input: {
    borderWidth: 1,
    borderColor: "#D1D5DB",
    borderRadius: 8,
    paddingHorizontal: 12,
    paddingVertical: 10,
    fontSize: 15,
    color: "#111827",
    marginBottom: 14,
  },
  primaryButton: {
    backgroundColor: "#1B3A57",
    borderRadius: 8,
    paddingVertical: 12,
    alignItems: "center",
    marginTop: 4,
  },
  buttonDisabled: {
    opacity: 0.65,
  },
  primaryButtonText: {
    color: "#FFFFFF",
    fontSize: 15,
    fontWeight: "600",
  },
});
