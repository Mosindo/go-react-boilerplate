import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode
} from "react";
import { Animated, StyleSheet } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme";
import { Text } from "./Text";

type Tone = "info" | "success" | "error";
type ToastState = { id: number; message: string; tone: Tone } | null;

const ToastContext = createContext<(message: string, tone?: Tone) => void>(() => undefined);

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toast, setToast] = useState<ToastState>(null);
  const counter = useRef(0);
  const show = useCallback((message: string, tone: Tone = "info") => {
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
  const { colors, radii } = useTheme();
  const insets = useSafeAreaInsets();
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    const animation = Animated.sequence([
      Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }),
      Animated.delay(2600),
      Animated.timing(opacity, { toValue: 0, duration: 220, useNativeDriver: true })
    ]);
    animation.start(({ finished }) => finished && onDone());
    return () => animation.stop();
  }, [onDone, opacity]);

  const background = toast.tone === "error" ? colors.danger : toast.tone === "success" ? colors.success : colors.text;
  return (
    <Animated.View
      pointerEvents="none"
      accessibilityLiveRegion="polite"
      accessibilityRole="alert"
      style={[styles.toast, { opacity, top: insets.top + 12, backgroundColor: background, borderRadius: radii.lg }]}
    >
      <Text variant="label" weight="600" style={{ color: colors.background }} align="center">
        {toast.message}
      </Text>
    </Animated.View>
  );
}

export function useToast() {
  const show = useContext(ToastContext);
  return useMemo(() => ({ show }), [show]);
}

const styles = StyleSheet.create({
  toast: { position: "absolute", left: 20, right: 20, paddingVertical: 14, paddingHorizontal: 18, zIndex: 1000 }
});
