import React from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { radii, spacing, useTheme } from "../theme";
import { Button } from "./Button";
import { Text } from "./Text";

type ConfirmDialogProps = {
  visible: boolean;
  title: string;
  message: string;
  confirmLabel: string;
  destructive?: boolean;
  loading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

/** Cross-platform confirmation (Alert.alert buttons are not available on web). */
export function ConfirmDialog({ visible, title, message, confirmLabel, destructive = false, loading = false, onConfirm, onCancel }: ConfirmDialogProps) {
  const { colors } = useTheme();
  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={onCancel}>
      <Pressable style={[styles.backdrop, { backgroundColor: colors.overlay }]} onPress={onCancel} accessibilityLabel="Fermer">
        <Pressable style={[styles.dialog, { backgroundColor: colors.surface }]} accessibilityRole="alert">
          <Text variant="heading">{title}</Text>
          <Text tone="muted">{message}</Text>
          <View style={styles.actions}>
            <Button label={confirmLabel} variant={destructive ? "danger" : "primary"} onPress={onConfirm} loading={loading} testID="confirm-accept" />
            <Button label="Annuler" variant="ghost" onPress={onCancel} disabled={loading} />
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, justifyContent: "center", padding: spacing.lg },
  dialog: { borderRadius: radii.lg, padding: spacing.lg, gap: spacing.sm, width: "100%", maxWidth: 420, alignSelf: "center" },
  actions: { gap: spacing.xs, marginTop: spacing.sm }
});
