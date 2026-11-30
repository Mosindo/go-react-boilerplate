import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { Animated, Modal, Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme";
import { Button } from "./Button";
import { Text } from "./Text";

type ToastTone = "default" | "success" | "danger";
type Toast = { id: number; message: string; tone: ToastTone };
type ConfirmOptions = { title: string; message?: string; confirmLabel: string; destructive?: boolean };
type PendingConfirm = ConfirmOptions & { resolve: (ok: boolean) => void };
export type ChoiceOption<T extends string> = { label: string; value: T; destructive?: boolean };
type PendingChoice = { title: string; options: ChoiceOption<string>[]; resolve: (value: string | null) => void };

type FeedbackContextValue = {
  toast: (message: string, tone?: ToastTone) => void;
  confirm: (options: ConfirmOptions) => Promise<boolean>;
  choose: <T extends string>(title: string, options: ChoiceOption<T>[]) => Promise<T | null>;
};

const FeedbackContext = createContext<FeedbackContextValue | null>(null);

export function FeedbackProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [pending, setPending] = useState<PendingConfirm | null>(null);
  const [choice, setChoice] = useState<PendingChoice | null>(null);
  const nextId = useRef(1);

  const toast = useCallback((message: string, tone: ToastTone = "default") => {
    const id = nextId.current++;
    setToasts((list) => [...list.slice(-2), { id, message, tone }]);
    setTimeout(() => setToasts((list) => list.filter((t) => t.id !== id)), 3500);
  }, []);

  const confirm = useCallback((options: ConfirmOptions) => new Promise<boolean>((resolve) => setPending({ ...options, resolve })), []);

  const choose = useCallback(
    <T extends string>(title: string, options: ChoiceOption<T>[]) =>
      new Promise<T | null>((resolve) => setChoice({ title, options, resolve: (v) => resolve(v as T | null) })),
    []
  );

  const closeChoice = (value: string | null) => {
    choice?.resolve(value);
    setChoice(null);
  };

  const close = (ok: boolean) => {
    pending?.resolve(ok);
    setPending(null);
  };

  const value = useMemo(() => ({ toast, confirm, choose }), [toast, confirm, choose]);

  return (
    <FeedbackContext.Provider value={value}>
      {children}
      <ToastStack toasts={toasts} />
      <ConfirmDialog onClose={close} pending={pending} />
      <ActionSheet choice={choice} onClose={closeChoice} />
    </FeedbackContext.Provider>
  );
}

export function useFeedback(): FeedbackContextValue {
  const ctx = useContext(FeedbackContext);
  if (!ctx) {
    throw new Error("useFeedback must be used inside FeedbackProvider");
  }
  return ctx;
}

function ToastStack({ toasts }: { toasts: Toast[] }) {
  const insets = useSafeAreaInsets();
  return (
    <View pointerEvents="none" style={[styles.toastStack, { top: insets.top + 8 }]}>
      {toasts.map((t) => (
        <ToastItem key={t.id} toast={t} />
      ))}
    </View>
  );
}

function ToastItem({ toast }: { toast: Toast }) {
  const { colors, radii } = useTheme();
  const opacity = useRef(new Animated.Value(0)).current;
  useEffect(() => {
    Animated.timing(opacity, { toValue: 1, duration: 180, useNativeDriver: true }).start();
  }, [opacity]);
  const bg = { default: colors.text, success: colors.success, danger: colors.danger }[toast.tone];
  return (
    <Animated.View
      accessibilityLiveRegion="polite"
      accessibilityRole="alert"
      style={[styles.toast, { opacity, backgroundColor: bg, borderRadius: radii.md }]}
    >
      <Text style={{ color: colors.background }} variant="label">
        {toast.message}
      </Text>
    </Animated.View>
  );
}

function ConfirmDialog({ pending, onClose }: { pending: PendingConfirm | null; onClose: (ok: boolean) => void }) {
  const { colors, radii } = useTheme();
  return (
    <Modal animationType="fade" onRequestClose={() => onClose(false)} transparent visible={!!pending}>
      <Pressable accessibilityLabel="Fermer" onPress={() => onClose(false)} style={[styles.backdrop, { backgroundColor: colors.overlay }]}>
        <Pressable style={[styles.dialog, { backgroundColor: colors.surfaceRaised, borderRadius: radii.lg }]}>
          <Text variant="heading">{pending?.title}</Text>
          {pending?.message ? <Text tone="muted">{pending.message}</Text> : null}
          <View style={styles.actions}>
            <Button compact label="Annuler" onPress={() => onClose(false)} testID="confirm-cancel" variant="secondary" />
            <Button
              compact
              label={pending?.confirmLabel ?? "Confirmer"}
              onPress={() => onClose(true)}
              testID="confirm-accept"
              variant={pending?.destructive ? "danger" : "primary"}
            />
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
}

function ActionSheet({ choice, onClose }: { choice: PendingChoice | null; onClose: (value: string | null) => void }) {
  const { colors, radii } = useTheme();
  const insets = useSafeAreaInsets();
  return (
    <Modal animationType="slide" onRequestClose={() => onClose(null)} transparent visible={!!choice}>
      <Pressable
        accessibilityLabel="Fermer"
        onPress={() => onClose(null)}
        style={[styles.sheetBackdrop, { backgroundColor: colors.overlay }]}
      >
        <Pressable
          style={[
            styles.sheet,
            {
              backgroundColor: colors.surfaceRaised,
              borderTopLeftRadius: radii.xl,
              borderTopRightRadius: radii.xl,
              paddingBottom: insets.bottom + 16
            }
          ]}
        >
          <Text center tone="muted" variant="label">
            {choice?.title}
          </Text>
          {choice?.options.map((o) => (
            <Pressable
              accessibilityRole="button"
              key={o.value}
              onPress={() => onClose(o.value)}
              style={({ pressed }) => [
                styles.sheetOption,
                { backgroundColor: pressed ? colors.surfaceMuted : "transparent", borderRadius: radii.md }
              ]}
              testID={`choice-${o.value}`}
            >
              <Text center style={{ color: o.destructive ? colors.danger : colors.text }} variant="heading">
                {o.label}
              </Text>
            </Pressable>
          ))}
          <Pressable
            accessibilityRole="button"
            onPress={() => onClose(null)}
            style={({ pressed }) => [
              styles.sheetOption,
              { backgroundColor: pressed ? colors.surfaceMuted : "transparent", borderRadius: radii.md }
            ]}
          >
            <Text center tone="muted" variant="heading">
              Annuler
            </Text>
          </Pressable>
        </Pressable>
      </Pressable>
    </Modal>
  );
}

const styles = StyleSheet.create({
  sheetBackdrop: {
    flex: 1,
    justifyContent: "flex-end"
  },
  sheet: {
    paddingTop: 18,
    paddingHorizontal: 16,
    gap: 4,
    width: "100%",
    maxWidth: 560,
    alignSelf: "center"
  },
  sheetOption: {
    paddingVertical: 14
  },
  toastStack: {
    position: "absolute",
    left: 16,
    right: 16,
    alignItems: "center",
    gap: 8
  },
  toast: {
    paddingHorizontal: 18,
    paddingVertical: 12,
    maxWidth: 480
  },
  backdrop: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: 24
  },
  dialog: {
    width: "100%",
    maxWidth: 400,
    padding: 22,
    gap: 12
  },
  actions: {
    flexDirection: "row",
    justifyContent: "flex-end",
    gap: 10,
    marginTop: 8
  }
});
