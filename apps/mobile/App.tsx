import React from "react";
import { StatusBar } from "expo-status-bar";
import { StyleSheet, View } from "react-native";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ApiError } from "./src/api/client";
import { RootNavigator } from "./src/navigation/RootNavigator";
import { AuthProvider } from "./src/state/auth";
import { RealtimeProvider } from "./src/state/realtime";
import { ThemeProvider, useTheme } from "./src/theme/ThemeProvider";
import { ToastHost } from "./src/ui";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      // Do not hammer the API on 4xx (validation/permission) errors.
      retry: (count, error) => !(error instanceof ApiError && error.status < 500) && count < 2
    },
    mutations: { retry: 0 }
  }
});

function Shell() {
  const theme = useTheme();
  return (
    <View style={[styles.root, { backgroundColor: theme.colors.background }]}>
      <StatusBar style={theme.dark ? "light" : "dark"} />
      <RootNavigator />
      <ToastHost />
    </View>
  );
}

export default function App() {
  return (
    <SafeAreaProvider>
      <ThemeProvider>
        <QueryClientProvider client={queryClient}>
          <AuthProvider>
            <RealtimeProvider>
              <Shell />
            </RealtimeProvider>
          </AuthProvider>
        </QueryClientProvider>
      </ThemeProvider>
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({ root: { flex: 1 } });
