import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable, StyleSheet } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import { useStyles, useTheme } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { Text } from "./Text";

type Tone = "info" | "success" | "error";
type ToastItem = { id: number; message: string; tone: Tone; onPress?: () => void };

let current: ToastItem | null = null;
let seq = 0;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

/** Lightweight global feedback after an action (no dependency). */
export function showToast(message: string, tone: Tone = "info", onPress?: () => void) {
  seq += 1;
  current = { id: seq, message, tone, onPress };
  emit();
}

function dismiss(id: number) {
  if (current?.id === id) {
    current = null;
    emit();
  }
}

export function ToastHost() {
  const item = useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => current,
    () => current
  );
  const insets = useSafeAreaInsets();
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    if (!item) {
      return;
    }
    opacity.setValue(0);
    Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }).start();
    const timer = setTimeout(() => dismiss(item.id), 3500);
    return () => clearTimeout(timer);
  }, [item, opacity]);

  if (!item) {
    return null;
  }
  const icon = item.tone === "success" ? "checkmark-circle" : item.tone === "error" ? "alert-circle" : "notifications";
  const color =
    item.tone === "error" ? theme.colors.danger : item.tone === "success" ? theme.colors.success : theme.colors.primary;

  return (
    <Animated.View pointerEvents="box-none" style={[styles.wrap, { top: insets.top + 8, opacity }]}>
      <Pressable
        accessibilityLiveRegion="polite"
        accessibilityRole="alert"
        onPress={() => {
          item.onPress?.();
          dismiss(item.id);
        }}
        style={styles.toast}
        testID="toast"
      >
        <Ionicons color={color} name={icon} size={20} />
        <Text style={styles.message} variant="caption">
          {item.message}
        </Text>
      </Pressable>
    </Animated.View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    wrap: { position: "absolute", left: t.spacing.md, right: t.spacing.md, alignItems: "center", zIndex: 1000 },
    toast: {
      flexDirection: "row",
      alignItems: "center",
      gap: t.spacing.xs,
      maxWidth: 520,
      width: "100%",
      paddingHorizontal: t.spacing.md,
      paddingVertical: t.spacing.sm,
      borderRadius: t.radius.lg,
      backgroundColor: t.colors.surfaceRaised,
      borderWidth: 1,
      borderColor: t.colors.border,
      shadowColor: t.colors.shadow,
      shadowOpacity: 0.15,
      shadowRadius: 16,
      shadowOffset: { width: 0, height: 6 },
      elevation: 6
    },
    message: { flex: 1 }
  });
