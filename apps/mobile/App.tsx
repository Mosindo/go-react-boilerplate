import { QueryClientProvider } from "@tanstack/react-query";
import { StatusBar } from "expo-status-bar";
import React from "react";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { RootNavigator } from "./src/navigation/RootNavigator";
import { AuthProvider, useAuth } from "./src/state/AuthProvider";
import { queryClient } from "./src/state/queryClient";
import { RealtimeProvider } from "./src/state/RealtimeProvider";
import { ThemeProvider, useTheme } from "./src/theme";
import { Button, ErrorState, LoadingState, Screen, ToastHost } from "./src/ui";

function Shell() {
  const { status, user, retryBoot, signOut } = useAuth();
  const { scheme } = useTheme();

  let content: React.ReactNode;
  if (status === "booting") {
    content = (
      <Screen>
        <LoadingState label="Lueur" />
      </Screen>
    );
  } else if (status === "offline") {
    content = (
      <Screen>
        <ErrorState title="Serveur injoignable" message="Impossible de restaurer votre session pour le moment." onAction={retryBoot} />
        <Button label="Se déconnecter" variant="ghost" onPress={() => void signOut()} />
      </Screen>
    );
  } else {
    content = <RootNavigator />;
  }

  return (
    <RealtimeProvider enabled={status === "signedIn" && Boolean(user?.onboardingComplete)} userId={user?.id ?? null}>
      <StatusBar style={scheme === "dark" ? "light" : "dark"} />
      {content}
      <ToastHost />
    </RealtimeProvider>
  );
}

export default function App() {
  return (
    <SafeAreaProvider>
      <ThemeProvider>
        <QueryClientProvider client={queryClient}>
          <AuthProvider>
            <Shell />
          </AuthProvider>
        </QueryClientProvider>
      </ThemeProvider>
    </SafeAreaProvider>
  );
}
