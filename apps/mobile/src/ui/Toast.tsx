import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable, StyleSheet } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type ToastState = { id: number; message: string; tone: "default" | "error" | "success" } | null;

let current: ToastState = null;
let seq = 0;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

/** Shows a short, non-blocking feedback message. */
export function toast(message: string, tone: "default" | "error" | "success" = "default") {
  seq += 1;
  current = { id: seq, message, tone };
  emit();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function ToastHost() {
  const t = useTheme();
  const insets = useSafeAreaInsets();
  const state = useSyncExternalStore(subscribe, () => current);
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    if (!state) {
      return;
    }
    Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }).start();
    const timer = setTimeout(() => {
      Animated.timing(opacity, { toValue: 0, duration: 180, useNativeDriver: true }).start(() => {
        if (current?.id === state.id) {
          current = null;
          emit();
        }
      });
    }, 3200);
    return () => clearTimeout(timer);
  }, [opacity, state]);

  if (!state) {
    return null;
  }
  const bg = state.tone === "error" ? t.colors.danger : state.tone === "success" ? t.colors.success : t.colors.text;
  return (
    <Animated.View
      pointerEvents="box-none"
      style={[
        styles.wrap,
        { top: insets.top + 8, opacity, transform: [{ translateY: opacity.interpolate({ inputRange: [0, 1], outputRange: [-12, 0] }) }] }
      ]}
    >
      <Pressable
        accessibilityRole="alert"
        accessibilityLiveRegion="polite"
        onPress={() => {
          current = null;
          emit();
        }}
        style={[styles.toast, { backgroundColor: bg, borderRadius: t.radii.lg }, t.shadow]}
      >
        <Text variant="label" style={{ color: t.dark && state.tone === "default" ? t.colors.background : "#FFFFFF" }}>
          {state.message}
        </Text>
      </Pressable>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    position: "absolute",
    left: 16,
    right: 16,
    alignItems: "center",
    zIndex: 1000
  },
  toast: {
    paddingHorizontal: 18,
    paddingVertical: 12,
    maxWidth: 480
  }
});
