import React, { type ReactNode } from "react";
import { Modal, Platform, Pressable, StyleSheet, View } from "react-native";
import { Button } from "./Button";
import { Text } from "./Text";
import { colors, radii, spacing } from "./tokens";

export type SheetAction = {
  label: string;
  onPress: () => void;
  destructive?: boolean;
  testID?: string;
};

type SheetProps = {
  visible: boolean;
  onClose: () => void;
  title?: string;
  message?: string;
  actions?: SheetAction[];
  children?: ReactNode;
  cancelLabel?: string;
};

/**
 * Cross-platform bottom sheet for action menus and confirmations
 * (React Native's Alert has no equivalent on the web build).
 */
export function Sheet({ actions = [], cancelLabel = "Annuler", children, message, onClose, title, visible }: SheetProps) {
  return (
    <Modal animationType={Platform.OS === "web" ? "none" : "fade"} onRequestClose={onClose} transparent visible={visible}>
      <Pressable accessibilityLabel="Fermer" onPress={onClose} style={styles.backdrop}>
        <Pressable onPress={() => undefined} style={styles.sheet}>
          {title ? (
            <Text variant="heading" weight="bold">
              {title}
            </Text>
          ) : null}
          {message ? <Text tone="muted">{message}</Text> : null}
          {children}
          <View style={styles.actions}>
            {actions.map((action) => (
              <Button
                fullWidth
                key={action.label}
                label={action.label}
                onPress={() => {
                  onClose();
                  action.onPress();
                }}
                testID={action.testID}
                variant={action.destructive ? "destructive" : "secondary"}
              />
            ))}
            <Button fullWidth label={cancelLabel} onPress={onClose} variant="ghost" />
          </View>
        </Pressable>
      </Pressable>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: {
    flex: 1,
    backgroundColor: colors.overlay,
    justifyContent: "flex-end",
    alignItems: "center"
  },
  sheet: {
    width: "100%",
    maxWidth: 560,
    backgroundColor: colors.backgroundElevated,
    borderTopLeftRadius: radii.xl,
    borderTopRightRadius: radii.xl,
    borderWidth: 1,
    borderColor: colors.border,
    padding: spacing.xl,
    paddingBottom: spacing.xxl,
    gap: spacing.md
  },
  actions: {
    gap: spacing.sm,
    marginTop: spacing.sm
  }
});
