import React from "react";
import { StatusBar } from "expo-status-bar";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { isApiError } from "./src/api/client";
import { RootNavigator } from "./src/navigation/RootNavigator";
import { SessionProvider } from "./src/session/SessionProvider";
import { ToastHost } from "./src/shared/ui";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      // Client errors (4xx) are final; only retry transient failures.
      retry: (failureCount, error) => !(isApiError(error) && error.status >= 400 && error.status < 500) && failureCount < 2
    },
    mutations: { retry: 0 }
  }
});

export default function App() {
  return (
    <SafeAreaProvider>
      <QueryClientProvider client={queryClient}>
        <SessionProvider>
          <StatusBar style="auto" />
          <RootNavigator />
          <ToastHost />
        </SessionProvider>
      </QueryClientProvider>
    </SafeAreaProvider>
  );
}
