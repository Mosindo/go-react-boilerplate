import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Pressable, StyleSheet } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme";
import { Icon } from "./Icon";
import { Text } from "./Text";

type ToastKind = "success" | "error" | "info";
type ToastState = { id: number; kind: ToastKind; message: string } | null;

let state: ToastState = null;
let seq = 0;
const listeners = new Set<() => void>();
let timer: ReturnType<typeof setTimeout> | null = null;

function emit() {
  listeners.forEach((l) => l());
}

export function showToast(message: string, kind: ToastKind = "info") {
  seq += 1;
  state = { id: seq, kind, message };
  emit();
  if (timer) clearTimeout(timer);
  timer = setTimeout(hideToast, kind === "error" ? 5000 : 3200);
}

export function hideToast() {
  state = null;
  emit();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** Global, non-blocking feedback banner rendered once at the app root. */
export function ToastHost() {
  const toast = useSyncExternalStore(
    subscribe,
    () => state,
    () => state
  );
  const insets = useSafeAreaInsets();
  const { colors, radii, shadow } = useTheme();
  const anim = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    Animated.timing(anim, { toValue: toast ? 1 : 0, duration: 180, useNativeDriver: true }).start();
  }, [anim, toast]);

  if (!toast) return null;
  const tone = {
    success: { bg: colors.successSoft, fg: colors.success, icon: "checkmark-circle" as const },
    error: { bg: colors.dangerSoft, fg: colors.danger, icon: "alert-circle" as const },
    info: { bg: colors.surfaceRaised, fg: colors.text, icon: "information-circle" as const }
  }[toast.kind];

  return (
    <Animated.View
      pointerEvents="box-none"
      style={[
        styles.wrap,
        {
          top: insets.top + 8,
          opacity: anim,
          transform: [{ translateY: anim.interpolate({ inputRange: [0, 1], outputRange: [-20, 0] }) }]
        }
      ]}
    >
      <Pressable
        accessibilityRole="alert"
        accessibilityLiveRegion="assertive"
        onPress={hideToast}
        style={[styles.toast, shadow.floating, { backgroundColor: tone.bg, borderRadius: radii.lg, borderColor: colors.border }]}
        testID="toast"
      >
        <Icon name={tone.icon} color={tone.fg} size={20} />
        <Text variant="label" style={[styles.text, { color: tone.fg }]}>
          {toast.message}
        </Text>
      </Pressable>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  wrap: { position: "absolute", left: 16, right: 16, alignItems: "center", zIndex: 1000 },
  toast: {
    flexDirection: "row",
    alignItems: "center",
    gap: 10,
    paddingHorizontal: 16,
    paddingVertical: 12,
    maxWidth: 520,
    width: "100%",
    borderWidth: StyleSheet.hairlineWidth
  },
  text: { flex: 1 }
});
