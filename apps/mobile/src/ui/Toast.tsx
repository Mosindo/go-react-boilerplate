import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable, StyleSheet } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type ToastKind = "info" | "success" | "error";
type ToastState = { id: number; message: string; kind: ToastKind; onPress?: () => void } | null;

let state: ToastState = null;
let nextId = 1;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

/** Shows a short, non-blocking message at the top of the screen. */
export function showToast(message: string, kind: ToastKind = "info", onPress?: () => void) {
  state = { id: nextId++, message, kind, onPress };
  emit();
}

function dismiss(id: number) {
  if (state?.id === id) {
    state = null;
    emit();
  }
}

export function ToastHost() {
  const toast = useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => state,
    () => state
  );
  const { colors, radii, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    if (!toast) {
      return;
    }
    opacity.setValue(0);
    Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }).start();
    const timer = setTimeout(() => dismiss(toast.id), 3500);
    return () => clearTimeout(timer);
  }, [opacity, toast]);

  if (!toast) {
    return null;
  }
  const icon = toast.kind === "success" ? "checkmark-circle" : toast.kind === "error" ? "alert-circle" : "sparkles";
  const tint = toast.kind === "error" ? colors.danger : toast.kind === "success" ? colors.success : colors.primary;
  return (
    <Animated.View pointerEvents="box-none" style={[styles.wrap, { top: insets.top + spacing.xs, opacity, paddingHorizontal: spacing.md }]}>
      <Pressable
        accessibilityLiveRegion="polite"
        accessibilityRole="alert"
        onPress={() => {
          toast.onPress?.();
          dismiss(toast.id);
        }}
        style={{
          flexDirection: "row",
          alignItems: "center",
          gap: spacing.xs,
          backgroundColor: colors.elevated,
          borderColor: colors.border,
          borderWidth: 1,
          borderRadius: radii.md,
          paddingHorizontal: spacing.md,
          paddingVertical: spacing.sm,
          shadowColor: "#000",
          shadowOpacity: 0.15,
          shadowRadius: 18,
          shadowOffset: { width: 0, height: 8 },
          elevation: 6,
          maxWidth: 520,
          width: "100%",
          alignSelf: "center"
        }}
      >
        <Ionicons color={tint} name={icon} size={20} />
        <Text style={{ flex: 1 }} variant="label">
          {toast.message}
        </Text>
      </Pressable>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  wrap: { position: "absolute", left: 0, right: 0, zIndex: 1000 }
});
