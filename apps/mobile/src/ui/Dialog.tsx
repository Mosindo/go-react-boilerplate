import React from "react";
import { KeyboardAvoidingView, Modal, Platform, Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Button } from "./Button";
import { Text } from "./Text";

type Props = {
  visible: boolean;
  title: string;
  message?: string;
  onClose: () => void;
  children?: React.ReactNode;
  confirmLabel?: string;
  onConfirm?: () => void;
  confirmVariant?: "primary" | "danger";
  confirmLoading?: boolean;
  confirmDisabled?: boolean;
  cancelLabel?: string;
  testID?: string;
};

/** Cross-platform modal dialog (Alert.alert is a no-op on web). */
export function Dialog({
  visible,
  title,
  message,
  onClose,
  children,
  confirmLabel,
  onConfirm,
  confirmVariant = "primary",
  confirmLoading,
  confirmDisabled,
  cancelLabel = "Annuler",
  testID
}: Props) {
  const theme = useTheme();
  return (
    <Modal animationType="fade" onRequestClose={onClose} transparent visible={visible}>
      <KeyboardAvoidingView
        behavior={Platform.OS === "ios" ? "padding" : undefined}
        style={[styles.backdrop, { backgroundColor: theme.colors.overlay }]}
      >
        <Pressable accessibilityLabel="Fermer" onPress={onClose} style={StyleSheet.absoluteFill} />
        <View
          accessibilityViewIsModal
          style={[styles.card, { backgroundColor: theme.colors.surfaceRaised, borderRadius: theme.radii.xl }]}
          testID={testID}
        >
          <Text variant="heading">{title}</Text>
          {message ? <Text color="textMuted">{message}</Text> : null}
          {children}
          <View style={styles.actions}>
            {onConfirm && confirmLabel ? (
              <Button
                disabled={confirmDisabled}
                label={confirmLabel}
                loading={confirmLoading}
                onPress={onConfirm}
                testID={testID ? `${testID}-confirm` : undefined}
                variant={confirmVariant}
              />
            ) : null}
            <Button label={cancelLabel} onPress={onClose} variant="ghost" />
          </View>
        </View>
      </KeyboardAvoidingView>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, justifyContent: "center", padding: 20 },
  card: { padding: 22, gap: 14, maxWidth: 480, width: "100%", alignSelf: "center" },
  actions: { gap: 6, marginTop: 4 }
});
