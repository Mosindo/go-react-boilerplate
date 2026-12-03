import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable, StyleSheet, Text } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";

type ToastKind = "info" | "success" | "error";
type ToastState = { id: number; message: string; kind: ToastKind } | null;

let state: ToastState = null;
let counter = 0;
const listeners = new Set<() => void>();

export function showToast(message: string, kind: ToastKind = "info") {
  counter += 1;
  state = { id: counter, message, kind };
  listeners.forEach((l) => l());
}

function hide(id: number) {
  if (state?.id === id) {
    state = null;
    listeners.forEach((l) => l());
  }
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** Single global toast rendered above every screen. */
export function ToastHost() {
  const toast = useSyncExternalStore(
    subscribe,
    () => state,
    () => state
  );
  const theme = useTheme();
  const insets = useSafeAreaInsets();
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    if (!toast) {
      return;
    }
    opacity.setValue(0);
    Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }).start();
    const timer = setTimeout(() => hide(toast.id), 3500);
    return () => clearTimeout(timer);
  }, [toast, opacity]);

  if (!toast) {
    return null;
  }
  const background =
    toast.kind === "error"
      ? theme.colors.danger
      : toast.kind === "success"
        ? theme.colors.success
        : theme.colors.surfaceRaised;
  const color = toast.kind === "info" ? theme.colors.text : "#FFFFFF";
  return (
    <Animated.View pointerEvents="box-none" style={[styles.wrap, { top: insets.top + 8, opacity }]}>
      <Pressable
        accessibilityRole="alert"
        accessibilityLiveRegion="polite"
        onPress={() => hide(toast.id)}
        style={[styles.toast, { backgroundColor: background, borderColor: theme.colors.border }]}
        testID="toast"
      >
        <Text style={[styles.text, { color }]}>{toast.message}</Text>
      </Pressable>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  wrap: { position: "absolute", left: 16, right: 16, alignItems: "center", zIndex: 1000 },
  toast: {
    maxWidth: 520,
    width: "100%",
    borderRadius: 16,
    paddingHorizontal: 16,
    paddingVertical: 12,
    borderWidth: StyleSheet.hairlineWidth,
    shadowColor: "#000",
    shadowOpacity: 0.25,
    shadowRadius: 16,
    shadowOffset: { width: 0, height: 8 },
    elevation: 8
  },
  text: { fontSize: 15, fontWeight: "600" }
});
