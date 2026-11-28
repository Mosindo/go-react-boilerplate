import React from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { Text, colors, layout, radii, spacing } from "../ui";

export type SheetAction = {
  label: string;
  onPress: () => void;
  destructive?: boolean;
  testID?: string;
};

type ActionSheetProps = {
  visible: boolean;
  title?: string;
  message?: string;
  actions: SheetAction[];
  onClose: () => void;
};

/** Cross-platform bottom sheet for menus and confirmations. */
export function ActionSheet({ visible, title, message, actions, onClose }: ActionSheetProps) {
  const insets = useSafeAreaInsets();
  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={onClose}>
      <Pressable style={styles.backdrop} onPress={onClose} accessibilityLabel="Fermer" accessibilityRole="button">
        <Pressable style={[styles.sheet, { paddingBottom: insets.bottom + spacing.md }]} onPress={() => undefined}>
          {title ? (
            <Text variant="heading" align="center">
              {title}
            </Text>
          ) : null}
          {message ? (
            <Text tone="muted" align="center">
              {message}
            </Text>
          ) : null}
          <View style={styles.actions}>
            {actions.map((action) => (
              <Pressable
                key={action.label}
                accessibilityRole="button"
                testID={action.testID}
                onPress={() => {
                  onClose();
                  action.onPress();
                }}
                style={({ pressed }) => [styles.action, pressed ? styles.pressed : null]}
              >
                <Text variant="bodyStrong" tone={action.destructive ? "danger" : "default"} align="center">
                  {action.label}
                </Text>
              </Pressable>
            ))}
            <Pressable
              accessibilityRole="button"
              onPress={onClose}
              style={({ pressed }) => [styles.action, styles.cancel, pressed ? styles.pressed : null]}
            >
              <Text variant="bodyStrong" tone="muted" align="center">
                Annuler
              </Text>
            </Pressable>
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, backgroundColor: colors.scrim, justifyContent: "flex-end" },
  sheet: {
    backgroundColor: colors.backgroundElevated,
    borderTopLeftRadius: radii.xl,
    borderTopRightRadius: radii.xl,
    padding: spacing.lg,
    gap: spacing.sm,
    width: "100%",
    maxWidth: layout.maxContentWidth,
    alignSelf: "center"
  },
  actions: { gap: spacing.xs, marginTop: spacing.sm },
  action: { paddingVertical: spacing.md, borderRadius: radii.md, backgroundColor: colors.surface },
  cancel: { backgroundColor: "transparent" },
  pressed: { opacity: 0.7 }
});
