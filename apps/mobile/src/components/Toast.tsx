import React, { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";
import { Animated, Platform, StyleSheet } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type Tone = "neutral" | "success" | "danger";
type ToastState = { id: number; message: string; tone: Tone } | null;

const ToastContext = createContext<(message: string, tone?: Tone) => void>(() => undefined);

/** Lightweight feedback after an action ("Photo ajoutée", "Utilisateur bloqué"…). */
export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toast, setToast] = useState<ToastState>(null);
  const counter = useRef(0);
  const show = useCallback((message: string, tone: Tone = "neutral") => {
    counter.current += 1;
    setToast({ id: counter.current, message, tone });
  }, []);
  return (
    <ToastContext.Provider value={show}>
      {children}
      {toast ? <ToastView key={toast.id} toast={toast} onDone={() => setToast(null)} /> : null}
    </ToastContext.Provider>
  );
}

function ToastView({ toast, onDone }: { toast: NonNullable<ToastState>; onDone: () => void }) {
  const { colors, radii, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const anim = useRef(new Animated.Value(0)).current;
  // Keep the latest callback without restarting the animation on re-renders.
  const done = useRef(onDone);
  done.current = onDone;
  useEffect(() => {
    const useNativeDriver = Platform.OS !== "web";
    Animated.timing(anim, { toValue: 1, duration: 200, useNativeDriver }).start();
    const hide = setTimeout(() => {
      Animated.timing(anim, { toValue: 0, duration: 200, useNativeDriver }).start();
    }, 2600);
    // Dismissal is timer-driven so it never depends on an animation callback.
    const remove = setTimeout(() => done.current(), 2850);
    return () => {
      clearTimeout(hide);
      clearTimeout(remove);
    };
  }, [anim]);
  const bg = toast.tone === "danger" ? colors.danger : toast.tone === "success" ? colors.success : colors.text;
  return (
    <Animated.View
      pointerEvents="none"
      accessibilityLiveRegion="polite"
      accessibilityRole="alert"
      style={[
        styles.toast,
        {
          top: insets.top + spacing.sm,
          backgroundColor: bg,
          borderRadius: radii.md,
          opacity: anim,
          transform: [{ translateY: anim.interpolate({ inputRange: [0, 1], outputRange: [-20, 0] }) }]
        }
      ]}
    >
      <Text variant="label" style={{ color: colors.background }} align="center">
        {toast.message}
      </Text>
    </Animated.View>
  );
}

export function useToast() {
  return useContext(ToastContext);
}

const styles = StyleSheet.create({
  toast: {
    position: "absolute",
    left: 20,
    right: 20,
    paddingVertical: 12,
    paddingHorizontal: 16,
    alignSelf: "center",
    maxWidth: 480
  }
});
