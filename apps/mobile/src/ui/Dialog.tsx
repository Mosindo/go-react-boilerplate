import React from "react";
import { Modal, Pressable, View } from "react-native";
import { useTheme } from "../theme";
import { Button } from "./Button";
import { Text } from "./Text";

type Props = {
  visible: boolean;
  title: string;
  message?: string;
  confirmLabel: string;
  cancelLabel?: string;
  destructive?: boolean;
  loading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
  children?: React.ReactNode;
};

/** Cross-platform confirmation dialog (Alert.alert is a no-op on web). */
export function Dialog({ visible, title, message, confirmLabel, cancelLabel = "Annuler", destructive, loading, onConfirm, onCancel, children }: Props) {
  const { colors, radii, spacing } = useTheme();
  return (
    <Modal animationType="fade" onRequestClose={onCancel} transparent visible={visible}>
      <Pressable accessibilityLabel="Fermer" onPress={onCancel} style={{ flex: 1, backgroundColor: colors.overlay, justifyContent: "center", padding: spacing.lg }}>
        <Pressable
          accessibilityViewIsModal
          onPress={() => undefined}
          style={{ backgroundColor: colors.elevated, borderRadius: radii.lg, padding: spacing.lg, gap: spacing.md, maxWidth: 440, width: "100%", alignSelf: "center" }}
        >
          <Text variant="heading">{title}</Text>
          {message ? <Text tone="muted">{message}</Text> : null}
          {children}
          <View style={{ gap: spacing.xs }}>
            <Button label={confirmLabel} loading={loading} onPress={onConfirm} variant={destructive ? "danger" : "primary"} />
            <Button disabled={loading} label={cancelLabel} onPress={onCancel} variant="ghost" />
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
}
