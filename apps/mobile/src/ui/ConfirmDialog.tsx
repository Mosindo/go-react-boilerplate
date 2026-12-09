import React from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { radii, spacing, useTheme } from "../theme";
import { Button } from "./Button";
import { Text } from "./Text";

export type ConfirmDialogProps = {
  visible: boolean;
  title: string;
  message?: string;
  confirmLabel: string;
  destructive?: boolean;
  loading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
  children?: React.ReactNode;
};

/** Cross-platform confirmation (Alert.alert is not available on web). */
export function ConfirmDialog({
  visible,
  title,
  message,
  confirmLabel,
  destructive,
  loading,
  onConfirm,
  onCancel,
  children
}: ConfirmDialogProps) {
  const { colors } = useTheme();
  return (
    <Modal animationType="fade" onRequestClose={onCancel} transparent visible={visible}>
      <Pressable accessibilityLabel="Fermer" onPress={onCancel} style={[styles.backdrop, { backgroundColor: colors.overlay }]}>
        <Pressable accessibilityRole="none" style={[styles.card, { backgroundColor: colors.surface }]}>
          <Text variant="heading">{title}</Text>
          {message ? <Text tone="muted">{message}</Text> : null}
          {children}
          <View style={styles.actions}>
            <Button label="Annuler" onPress={onCancel} style={styles.action} variant="secondary" />
            <Button
              label={confirmLabel}
              loading={loading}
              onPress={onConfirm}
              style={styles.action}
              testID="confirm-dialog-confirm"
              variant={destructive ? "danger" : "primary"}
            />
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: spacing.lg },
  card: { width: "100%", maxWidth: 420, borderRadius: radii.lg, padding: spacing.lg, gap: spacing.sm },
  actions: { flexDirection: "row", gap: spacing.sm, marginTop: spacing.sm },
  action: { flex: 1 }
});
