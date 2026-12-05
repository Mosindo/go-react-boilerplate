import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Modal, Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { colors, radii, shadow, spacing } from "../theme/tokens";
import { Button } from "./Button";
import { Text } from "./Text";

/**
 * Cross-platform toasts and confirmation dialogs (Alert.alert is a no-op on
 * the web build). Both are driven by tiny external stores so any module can
 * trigger them without prop drilling.
 */
type Toast = { id: number; message: string; tone: "default" | "error" | "success" };
type Confirm = {
  title: string;
  message?: string;
  confirmLabel: string;
  destructive?: boolean;
  resolve: (ok: boolean) => void;
};

type State = { toast: Toast | null; confirm: Confirm | null };
let state: State = { toast: null, confirm: null };
const listeners = new Set<() => void>();
let nextId = 1;

function set(partial: Partial<State>) {
  state = { ...state, ...partial };
  listeners.forEach((l) => l());
}

export function showToast(message: string, tone: Toast["tone"] = "default") {
  set({ toast: { id: nextId++, message, tone } });
}

export function confirmAction(options: Omit<Confirm, "resolve">): Promise<boolean> {
  return new Promise((resolve) => set({ confirm: { ...options, resolve } }));
}

function useFeedback(): State {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => state,
    () => state
  );
}

export function FeedbackHost() {
  const { toast, confirm } = useFeedback();
  const insets = useSafeAreaInsets();
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    if (!toast) {
      return;
    }
    Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }).start();
    const timer = setTimeout(() => {
      Animated.timing(opacity, { toValue: 0, duration: 180, useNativeDriver: true }).start(() => {
        if (state.toast?.id === toast.id) {
          set({ toast: null });
        }
      });
    }, 2800);
    return () => clearTimeout(timer);
  }, [toast, opacity]);

  const close = (ok: boolean) => {
    confirm?.resolve(ok);
    set({ confirm: null });
  };

  return (
    <>
      {toast ? (
        <Animated.View pointerEvents="box-none" style={[styles.toastWrap, { top: insets.top + spacing.sm, opacity }]}>
          <Pressable
            onPress={() => set({ toast: null })}
            accessibilityRole="alert"
            accessibilityLiveRegion="assertive"
            style={[
              styles.toast,
              toast.tone === "error" ? styles.toastError : toast.tone === "success" ? styles.toastSuccess : null
            ]}
            testID="toast"
          >
            <Text variant="label">{toast.message}</Text>
          </Pressable>
        </Animated.View>
      ) : null}
      <Modal visible={!!confirm} transparent animationType="fade" onRequestClose={() => close(false)}>
        <View style={styles.backdrop}>
          {confirm ? (
            <View style={styles.dialog} accessibilityViewIsModal>
              <Text variant="title">{confirm.title}</Text>
              {confirm.message ? <Text tone="muted">{confirm.message}</Text> : null}
              <View style={styles.actions}>
                <Button
                  label="Annuler"
                  variant="ghost"
                  onPress={() => close(false)}
                  style={styles.action}
                  testID="confirm-cancel"
                />
                <Button
                  label={confirm.confirmLabel}
                  variant={confirm.destructive ? "danger" : "primary"}
                  onPress={() => close(true)}
                  style={styles.action}
                  testID="confirm-accept"
                />
              </View>
            </View>
          ) : null}
        </View>
      </Modal>
    </>
  );
}

const styles = StyleSheet.create({
  toastWrap: { position: "absolute", left: spacing.md, right: spacing.md, alignItems: "center", zIndex: 1000 },
  toast: {
    maxWidth: 480,
    backgroundColor: colors.surfaceRaised,
    borderColor: colors.border,
    borderWidth: 1,
    borderRadius: radii.lg,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    ...shadow
  },
  toastError: { borderColor: colors.danger },
  toastSuccess: { borderColor: colors.success },
  backdrop: { flex: 1, backgroundColor: colors.overlay, justifyContent: "center", padding: spacing.xl },
  dialog: {
    alignSelf: "center",
    width: "100%",
    maxWidth: 420,
    backgroundColor: colors.surface,
    borderRadius: radii.xl,
    padding: spacing.xl,
    gap: spacing.md
  },
  actions: { flexDirection: "row", gap: spacing.sm, marginTop: spacing.xs },
  action: { flex: 1, paddingHorizontal: spacing.sm }
});
