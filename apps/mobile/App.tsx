import React, { useEffect } from "react";
import { StatusBar } from "expo-status-bar";
import { QueryClientProvider } from "@tanstack/react-query";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { queryClient } from "./src/api/queryClient";
import { RootNavigator } from "./src/navigation/RootNavigator";
import { RealtimeConnection } from "./src/realtime/RealtimeProvider";
import { sessionStore } from "./src/store/session";
import { ThemeProvider, useTheme } from "./src/theme";
import { ToastHost } from "./src/ui";

function ThemedStatusBar() {
  const theme = useTheme();
  return <StatusBar style={theme.dark ? "light" : "dark"} />;
}

export default function App() {
  useEffect(() => {
    void sessionStore.hydrate();
  }, []);

  return (
    <SafeAreaProvider>
      <ThemeProvider>
        <QueryClientProvider client={queryClient}>
          <ThemedStatusBar />
          <RootNavigator />
          <RealtimeConnection />
          <ToastHost />
        </QueryClientProvider>
      </ThemeProvider>
    </SafeAreaProvider>
  );
}
