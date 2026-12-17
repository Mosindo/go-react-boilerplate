import { Ionicons } from "@expo/vector-icons";
import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type ToastKind = "success" | "error" | "info";
type ToastState = { id: number; kind: ToastKind; message: string } | null;

let current: ToastState = null;
let seq = 0;
const listeners = new Set<() => void>();
let hideTimer: ReturnType<typeof setTimeout> | null = null;

function emit() {
  listeners.forEach((l) => l());
}

/** Shows a short, non-blocking feedback message. */
export function toast(message: string, kind: ToastKind = "info") {
  current = { id: ++seq, kind, message };
  emit();
  if (hideTimer) clearTimeout(hideTimer);
  hideTimer = setTimeout(() => {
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
  const state = useSyncExternalStore(
    subscribe,
    () => current,
    () => current
  );
  const { colors, radii, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const anim = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    Animated.timing(anim, { toValue: state ? 1 : 0, duration: 180, useNativeDriver: true }).start();
  }, [anim, state]);

  if (!state) {
    return null;
  }
  const icon = state.kind === "success" ? "checkmark-circle" : state.kind === "error" ? "alert-circle" : "information-circle";
  const tint = state.kind === "success" ? colors.success : state.kind === "error" ? colors.danger : colors.primary;
  return (
    <Animated.View
      pointerEvents="box-none"
      style={{
        position: "absolute",
        left: spacing.md,
        right: spacing.md,
        top: insets.top + spacing.xs,
        opacity: anim,
        transform: [{ translateY: anim.interpolate({ inputRange: [0, 1], outputRange: [-20, 0] }) }]
      }}
    >
      <Pressable
        accessibilityRole="alert"
        accessibilityLiveRegion="polite"
        onPress={() => {
          current = null;
          emit();
        }}
        style={{
          flexDirection: "row",
          alignItems: "center",
          gap: spacing.sm,
          padding: spacing.md,
          borderRadius: radii.lg,
          backgroundColor: colors.elevated,
          borderWidth: 1,
          borderColor: colors.border,
          shadowColor: colors.shadow,
          shadowOpacity: 0.15,
          shadowRadius: 16,
          shadowOffset: { width: 0, height: 6 },
          elevation: 6
        }}
      >
        <Ionicons name={icon} size={22} color={tint} />
        <Text variant="label" style={{ flex: 1 }}>
          {state.message}
        </Text>
      </Pressable>
    </Animated.View>
  );
}
