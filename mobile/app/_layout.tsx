import { Stack } from "expo-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StatusBar } from "expo-status-bar";
import { AuthProvider } from "../src/auth/AuthContext";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
      staleTime: 30_000,
    },
  },
});

export default function RootLayout() {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <StatusBar style="light" />
        <Stack
          screenOptions={{
            headerStyle: { backgroundColor: "#1B3A57" },
            headerTintColor: "#FFFFFF",
            headerTitleStyle: { fontWeight: "600" },
          }}
        >
          <Stack.Screen name="index" options={{ title: "Vikram Towers Sign In" }} />
          <Stack.Screen name="home" options={{ title: "Vikram Towers Staff", headerBackVisible: false }} />
          <Stack.Screen name="rooms" options={{ title: "Room Status" }} />
          <Stack.Screen name="guests" options={{ title: "Guest Search" }} />
          <Stack.Screen name="reservations" options={{ title: "Reservations & Walk-In" }} />
          <Stack.Screen name="housekeeping" options={{ title: "Housekeeping Tasks" }} />
          <Stack.Screen name="billing" options={{ title: "Cash Payments & Bills" }} />
          <Stack.Screen name="help" options={{ title: "Help & Staff Guide" }} />
        </Stack>
      </AuthProvider>
    </QueryClientProvider>
  );
}
