import React from "react";
import { StatusBar } from "expo-status-bar";
import { SafeAreaProvider } from "react-native-safe-area-context";
import { ToastProvider } from "./src/components";
import { RootNavigator } from "./src/navigation/RootNavigator";
import { SessionProvider } from "./src/session/SessionProvider";
import { ThemeProvider, useTheme } from "./src/theme/ThemeProvider";

function ThemedStatusBar() {
  const { dark } = useTheme();
  return <StatusBar style={dark ? "light" : "dark"} />;
}

export default function App() {
  return (
    <SafeAreaProvider>
      <ThemeProvider>
        <SessionProvider>
          <ToastProvider>
            <ThemedStatusBar />
            <RootNavigator />
          </ToastProvider>
        </SessionProvider>
      </ThemeProvider>
    </SafeAreaProvider>
  );
}
