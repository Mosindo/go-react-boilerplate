import React, { type ReactNode } from "react";
import { KeyboardAvoidingView, Modal, Platform, Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

type DialogProps = {
  visible: boolean;
  title: string;
  message?: string;
  onClose: () => void;
  children?: ReactNode;
};

/** Bottom sheet style modal used for confirmations and short forms. */
export function Dialog({ visible, title, message, onClose, children }: DialogProps) {
  const { colors, radii, spacing } = useTheme();
  return (
    <Modal
      visible={visible}
      transparent
      animationType={Platform.OS === "web" ? "none" : "fade"}
      onRequestClose={onClose}
    >
      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        <Pressable
          style={[styles.backdrop, { backgroundColor: colors.overlay }]}
          onPress={onClose}
          accessibilityLabel="Fermer"
        />
        <View
          accessibilityViewIsModal
          style={[styles.sheet, { backgroundColor: colors.surface, borderRadius: radii.xl, padding: spacing.xl }]}
        >
          <Text variant="title">{title}</Text>
          {message ? <Text tone="muted">{message}</Text> : null}
          <View style={styles.body}>{children}</View>
        </View>
      </KeyboardAvoidingView>
    </Modal>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1, justifyContent: "flex-end" },
  backdrop: { ...StyleSheet.absoluteFillObject },
  sheet: { margin: 12, gap: 10, maxWidth: 560, width: "100%", alignSelf: "center" },
  body: { gap: 12, marginTop: 8 }
});
