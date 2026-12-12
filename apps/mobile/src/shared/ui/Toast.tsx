import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable, StyleSheet } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export type ToastMessage = {
  id: number;
  title: string;
  body?: string;
  tone: "info" | "success" | "error";
  onPress?: () => void;
};

type Listener = () => void;
let current: ToastMessage | null = null;
let nextId = 1;
const listeners = new Set<Listener>();

function emit() {
  listeners.forEach((listener) => listener());
}

export function showToast(toast: Omit<ToastMessage, "id" | "tone"> & { tone?: ToastMessage["tone"] }) {
  current = { id: nextId++, tone: "info", ...toast };
  emit();
}

export function dismissToast() {
  current = null;
  emit();
}

function subscribe(listener: Listener) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

const getSnapshot = () => current;

/** Single global toast rendered above navigation (new match, new message, errors). */
export function ToastHost() {
  const toast = useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
  const { colors, radii, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const translate = useRef(new Animated.Value(-120)).current;

  useEffect(() => {
    if (!toast) {
      return;
    }
    translate.setValue(-120);
    Animated.spring(translate, { toValue: 0, useNativeDriver: true, friction: 8 }).start();
    const timeout = setTimeout(dismissToast, 4000);
    return () => clearTimeout(timeout);
  }, [toast, translate]);

  if (!toast) {
    return null;
  }

  const accent = toast.tone === "error" ? colors.danger : toast.tone === "success" ? colors.success : colors.accent;

  return (
    <Animated.View
      pointerEvents="box-none"
      style={[styles.wrap, { top: insets.top + spacing.xs, transform: [{ translateY: translate }] }]}
    >
      <Pressable
        accessibilityRole="alert"
        accessibilityLabel={toast.body ? `${toast.title}. ${toast.body}` : toast.title}
        onPress={() => {
          toast.onPress?.();
          dismissToast();
        }}
        style={[
          styles.toast,
          {
            backgroundColor: colors.surfaceRaised,
            borderRadius: radii.lg,
            borderLeftColor: accent,
            padding: spacing.md,
            shadowColor: colors.shadow
          }
        ]}
      >
        <Text variant="label">{toast.title}</Text>
        {toast.body ? (
          <Text variant="caption" tone="muted" numberOfLines={2} style={{ marginTop: 2 }}>
            {toast.body}
          </Text>
        ) : null}
      </Pressable>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  wrap: { position: "absolute", left: 16, right: 16, alignItems: "center" },
  toast: {
    width: "100%",
    maxWidth: 520,
    borderLeftWidth: 4,
    shadowOpacity: 0.18,
    shadowRadius: 18,
    shadowOffset: { width: 0, height: 8 },
    elevation: 6
  }
});
