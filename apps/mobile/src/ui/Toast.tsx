import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { radii, spacing, useTheme } from "../theme";
import { Text } from "./Text";

type ToastKind = "info" | "success" | "error";
type ToastState = { id: number; message: string; kind: ToastKind } | null;

let current: ToastState = null;
let seq = 0;
const listeners = new Set<() => void>();
let timer: ReturnType<typeof setTimeout> | undefined;

function emit() {
  listeners.forEach((l) => l());
}

/** Shows a short, non-blocking feedback message (after an action, or on a request error). */
export function showToast(message: string, kind: ToastKind = "info") {
  seq += 1;
  current = { id: seq, message, kind };
  emit();
  if (timer) clearTimeout(timer);
  timer = setTimeout(() => {
    current = null;
    emit();
  }, 3500);
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function ToastHost() {
  const toast = useSyncExternalStore(
    subscribe,
    () => current,
    () => current
  );
  const { colors } = useTheme();
  const insets = useSafeAreaInsets();
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    Animated.timing(opacity, { toValue: toast ? 1 : 0, duration: 180, useNativeDriver: true }).start();
  }, [opacity, toast]);

  if (!toast) return null;
  const bg = toast.kind === "error" ? colors.danger : toast.kind === "success" ? colors.success : colors.text;
  return (
    <View pointerEvents="none" style={[styles.host, { top: insets.top + spacing.xs }]}>
      <Animated.View accessibilityLiveRegion="polite" accessibilityRole="alert" style={[styles.toast, { backgroundColor: bg, opacity }]}>
        <Text weight="500" style={{ color: colors.background }}>
          {toast.message}
        </Text>
      </Animated.View>
    </View>
  );
}

const styles = StyleSheet.create({
  host: { position: "absolute", left: spacing.md, right: spacing.md, alignItems: "center", zIndex: 1000 },
  toast: { maxWidth: 520, paddingHorizontal: spacing.md, paddingVertical: spacing.sm, borderRadius: radii.md }
});
