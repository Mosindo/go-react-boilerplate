import React, { useEffect, useRef, useSyncExternalStore } from "react";
import { Animated, Modal, Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { radii, shadow, spacing, useTheme } from "../theme";
import { Button } from "./Button";
import { Text } from "./Text";

/* ---------- Toasts ---------- */

type Toast = { id: number; message: string; tone: "info" | "error" | "success" };
let toasts: Toast[] = [];
let nextId = 1;
const toastListeners = new Set<() => void>();
const emitToasts = () => toastListeners.forEach((l) => l());

export function showToast(message: string, tone: Toast["tone"] = "info") {
  const toast = { id: nextId++, message, tone };
  toasts = [...toasts.slice(-2), toast];
  emitToasts();
  setTimeout(() => {
    toasts = toasts.filter((t) => t.id !== toast.id);
    emitToasts();
  }, 3200);
}

function useToasts() {
  return useSyncExternalStore(
    (l) => {
      toastListeners.add(l);
      return () => toastListeners.delete(l);
    },
    () => toasts
  );
}

function ToastItem({ toast }: { toast: Toast }) {
  const { colors } = useTheme();
  const opacity = useRef(new Animated.Value(0)).current;
  useEffect(() => {
    Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }).start();
  }, [opacity]);
  const bg = toast.tone === "error" ? colors.danger : toast.tone === "success" ? colors.success : colors.text;
  return (
    <Animated.View
      accessibilityLiveRegion="polite"
      accessibilityRole="alert"
      style={[styles.toast, shadow, { backgroundColor: bg, opacity }]}
    >
      <Text variant="label" style={{ color: colors.background }}>
        {toast.message}
      </Text>
    </Animated.View>
  );
}

/* ---------- Confirm dialog (works on native and web) ---------- */

type Dialog = {
  title: string;
  message?: string;
  confirmLabel: string;
  cancelLabel: string;
  destructive?: boolean;
  resolve: (ok: boolean) => void;
};
let dialog: Dialog | null = null;
const dialogListeners = new Set<() => void>();
const emitDialog = () => dialogListeners.forEach((l) => l());

export function confirm(options: {
  title: string;
  message?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  destructive?: boolean;
}): Promise<boolean> {
  return new Promise((resolve) => {
    dialog = {
      confirmLabel: "Confirmer",
      cancelLabel: "Annuler",
      ...options,
      resolve
    };
    emitDialog();
  });
}

function closeDialog(ok: boolean) {
  const current = dialog;
  dialog = null;
  emitDialog();
  current?.resolve(ok);
}

function useDialog() {
  return useSyncExternalStore(
    (l) => {
      dialogListeners.add(l);
      return () => dialogListeners.delete(l);
    },
    () => dialog
  );
}

export function FeedbackHost() {
  const items = useToasts();
  const current = useDialog();
  const insets = useSafeAreaInsets();
  const { colors } = useTheme();
  return (
    <>
      <View pointerEvents="none" style={[styles.toastStack, { top: insets.top + spacing.sm }]}>
        {items.map((t) => (
          <ToastItem key={t.id} toast={t} />
        ))}
      </View>
      <Modal transparent visible={!!current} animationType="fade" onRequestClose={() => closeDialog(false)}>
        <Pressable style={[styles.backdrop, { backgroundColor: colors.overlay }]} onPress={() => closeDialog(false)}>
          <Pressable style={[styles.dialog, { backgroundColor: colors.surfaceRaised }]} accessibilityViewIsModal>
            <Text variant="heading">{current?.title}</Text>
            {current?.message ? <Text tone="muted">{current.message}</Text> : null}
            <View style={styles.dialogActions}>
              <Button
                label={current?.cancelLabel ?? "Annuler"}
                variant="outline"
                size="md"
                style={styles.dialogButton}
                onPress={() => closeDialog(false)}
              />
              <Button
                label={current?.confirmLabel ?? "Confirmer"}
                variant={current?.destructive ? "danger" : "primary"}
                size="md"
                style={styles.dialogButton}
                onPress={() => closeDialog(true)}
              />
            </View>
          </Pressable>
        </Pressable>
      </Modal>
    </>
  );
}

const styles = StyleSheet.create({
  toastStack: { position: "absolute", left: spacing.lg, right: spacing.lg, alignItems: "center", gap: spacing.xs },
  toast: {
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm,
    borderRadius: radii.pill,
    maxWidth: 520
  },
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: spacing.xl },
  dialog: { width: "100%", maxWidth: 400, borderRadius: radii.lg, padding: spacing.xl, gap: spacing.sm },
  dialogActions: { flexDirection: "row", gap: spacing.sm, marginTop: spacing.sm },
  dialogButton: { flex: 1, paddingHorizontal: spacing.sm }
});
