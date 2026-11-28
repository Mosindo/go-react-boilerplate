import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { Text } from "./Text";
import { colors, radii, spacing, shadows } from "./theme";

type ToastKind = "info" | "success" | "error";
type ToastState = { id: number; message: string; kind: ToastKind } | null;

let current: ToastState = null;
let counter = 0;
const listeners = new Set<() => void>();
let timer: ReturnType<typeof setTimeout> | null = null;

function emit() {
  listeners.forEach((l) => l());
}

/** Shows a short, non-blocking feedback message. */
export function showToast(message: string, kind: ToastKind = "info") {
  counter += 1;
  current = { id: counter, message, kind };
  emit();
  if (timer) clearTimeout(timer);
  timer = setTimeout(
    () => {
      current = null;
      emit();
    },
    kind === "error" ? 5000 : 3000
  );
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function ToastHost() {
  const toast = useSyncExternalStore(
    subscribe,
    () => current,
    () => current
  );
  const insets = useSafeAreaInsets();
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    Animated.timing(opacity, { toValue: toast ? 1 : 0, duration: 180, useNativeDriver: true }).start();
  }, [opacity, toast]);

  if (!toast) return null;
  const accent = toast.kind === "error" ? colors.danger : toast.kind === "success" ? colors.success : colors.accent;
  return (
    <View pointerEvents="box-none" style={[styles.host, { top: insets.top + spacing.xs }]}>
      <Animated.View style={[styles.toast, { opacity, borderLeftColor: accent }]}>
        <Pressable
          accessibilityRole="alert"
          accessibilityLiveRegion="polite"
          onPress={() => {
            current = null;
            emit();
          }}
        >
          <Text testID="toast">{toast.message}</Text>
        </Pressable>
      </Animated.View>
    </View>
  );
}

const styles = StyleSheet.create({
  host: { position: "absolute", left: spacing.md, right: spacing.md, alignItems: "center", zIndex: 1000 },
  toast: {
    maxWidth: 520,
    width: "100%",
    backgroundColor: colors.surfaceStrong,
    borderRadius: radii.md,
    borderLeftWidth: 4,
    paddingVertical: spacing.sm,
    paddingHorizontal: spacing.md,
    ...shadows.soft
  }
});
