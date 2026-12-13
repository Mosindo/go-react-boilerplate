import React, { useSyncExternalStore } from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Button } from "./Button";
import { Text } from "./Text";

export type DialogAction = {
  label: string;
  value: string;
  variant?: "primary" | "secondary" | "danger" | "ghost";
};

type DialogRequest = {
  title: string;
  message?: string;
  actions: DialogAction[];
  resolve: (value: string | null) => void;
};

let request: DialogRequest | null = null;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

/** Shows a modal with the given actions and resolves with the chosen value (null if dismissed). */
export function openDialog(title: string, message: string | undefined, actions: DialogAction[]): Promise<string | null> {
  request?.resolve(null);
  return new Promise((resolve) => {
    request = { title, message, actions, resolve };
    emit();
  });
}

export async function confirm(title: string, message: string, confirmLabel: string, destructive = false): Promise<boolean> {
  const choice = await openDialog(title, message, [
    { label: "Annuler", value: "cancel", variant: "ghost" },
    { label: confirmLabel, value: "ok", variant: destructive ? "danger" : "primary" }
  ]);
  return choice === "ok";
}

function close(value: string | null) {
  const current = request;
  request = null;
  emit();
  current?.resolve(value);
}

export function DialogHost() {
  const current = useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => request,
    () => request
  );
  const { colors, radii, spacing } = useTheme();

  return (
    <Modal visible={!!current} transparent animationType="fade" onRequestClose={() => close(null)}>
      <Pressable style={[styles.backdrop, { backgroundColor: colors.overlay }]} onPress={() => close(null)} accessibilityLabel="Fermer">
        <Pressable
          style={[styles.dialog, { backgroundColor: colors.surfaceRaised, borderRadius: radii.xl, padding: spacing.xl }]}
          accessibilityViewIsModal
          onPress={() => undefined}
        >
          {current ? (
            <>
              <Text variant="heading">{current.title}</Text>
              {current.message ? <Text tone="muted">{current.message}</Text> : null}
              <View style={styles.actions}>
                {current.actions.map((action) => (
                  <Button
                    key={action.value}
                    label={action.label}
                    variant={action.variant ?? "secondary"}
                    onPress={() => close(action.value)}
                    fullWidth
                    testID={`dialog-${action.value}`}
                  />
                ))}
              </View>
            </>
          ) : null}
        </Pressable>
      </Pressable>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  dialog: { width: "100%", maxWidth: 400, gap: 12 },
  actions: { gap: 8, marginTop: 8 }
});
