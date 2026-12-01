import React, { useState } from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { useStyles } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { Button } from "./Button";
import { Text } from "./Text";

type DialogProps = {
  visible: boolean;
  title: string;
  message?: string;
  children?: React.ReactNode;
  confirmLabel: string;
  cancelLabel?: string;
  destructive?: boolean;
  onConfirm: () => Promise<void> | void;
  onCancel: () => void;
  confirmDisabled?: boolean;
  testID?: string;
};

/**
 * Cross-platform confirmation dialog (Alert.alert is a no-op on web).
 */
export function Dialog({
  visible,
  title,
  message,
  children,
  confirmLabel,
  cancelLabel = "Annuler",
  destructive = false,
  onConfirm,
  onCancel,
  confirmDisabled = false,
  testID
}: DialogProps) {
  const styles = useStyles(makeStyles);
  const [busy, setBusy] = useState(false);

  const confirm = async () => {
    setBusy(true);
    try {
      await onConfirm();
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal animationType="fade" onRequestClose={onCancel} transparent visible={visible}>
      <Pressable accessibilityLabel="Fermer" onPress={onCancel} style={styles.backdrop}>
        <Pressable accessibilityViewIsModal onPress={() => undefined} style={styles.card} testID={testID}>
          <Text variant="heading">{title}</Text>
          {message ? <Text color="textMuted">{message}</Text> : null}
          {children}
          <View style={styles.actions}>
            <Button compact label={cancelLabel} onPress={onCancel} style={styles.action} variant="secondary" />
            <Button
              compact
              disabled={confirmDisabled}
              label={confirmLabel}
              loading={busy}
              onPress={confirm}
              style={styles.action}
              testID={testID ? `${testID}-confirm` : undefined}
              variant={destructive ? "danger" : "primary"}
            />
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    backdrop: {
      flex: 1,
      backgroundColor: t.colors.overlay,
      alignItems: "center",
      justifyContent: "center",
      padding: t.spacing.lg
    },
    card: {
      width: "100%",
      maxWidth: 420,
      backgroundColor: t.colors.surface,
      borderRadius: t.radius.lg,
      padding: t.spacing.lg,
      gap: t.spacing.sm
    },
    actions: { flexDirection: "row", gap: t.spacing.xs, marginTop: t.spacing.xs },
    action: { flex: 1 }
  });
