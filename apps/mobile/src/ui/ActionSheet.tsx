import React from "react";
import { Modal, Pressable } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export type SheetAction = {
  label: string;
  onPress: () => void;
  destructive?: boolean;
  testID?: string;
};

type Props = {
  visible: boolean;
  title?: string;
  message?: string;
  actions: SheetAction[];
  onClose: () => void;
};

/** Cross-platform bottom sheet for choices and confirmations (iOS, Android, web). */
export function ActionSheet({ visible, title, message, actions, onClose }: Props) {
  const t = useTheme();
  const insets = useSafeAreaInsets();
  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={onClose}>
      <Pressable
        accessibilityLabel="Close"
        onPress={onClose}
        style={{ flex: 1, backgroundColor: t.colors.overlay, justifyContent: "flex-end" }}
      >
        <Pressable
          onPress={() => undefined}
          style={{
            backgroundColor: t.colors.surface,
            borderTopLeftRadius: t.radii.xl,
            borderTopRightRadius: t.radii.xl,
            paddingTop: t.spacing.lg,
            paddingBottom: insets.bottom + t.spacing.md,
            paddingHorizontal: t.spacing.lg,
            gap: t.spacing.xs,
            width: "100%",
            maxWidth: 640,
            alignSelf: "center"
          }}
        >
          {title ? <Text variant="heading">{title}</Text> : null}
          {message ? (
            <Text tone="muted" style={{ marginBottom: t.spacing.xs }}>
              {message}
            </Text>
          ) : null}
          {actions.map((a) => (
            <Pressable
              key={a.label}
              accessibilityRole="button"
              testID={a.testID}
              onPress={() => {
                onClose();
                a.onPress();
              }}
              style={({ pressed }) => ({
                minHeight: 52,
                justifyContent: "center",
                paddingHorizontal: t.spacing.md,
                borderRadius: t.radii.md,
                backgroundColor: pressed ? t.colors.surfaceMuted : "transparent"
              })}
            >
              <Text variant="label" style={{ fontSize: 16, color: a.destructive ? t.colors.danger : t.colors.text }}>
                {a.label}
              </Text>
            </Pressable>
          ))}
          <Pressable
            accessibilityRole="button"
            onPress={onClose}
            style={({ pressed }) => ({
              minHeight: 52,
              justifyContent: "center",
              alignItems: "center",
              borderRadius: t.radii.pill,
              marginTop: t.spacing.xs,
              backgroundColor: pressed ? t.colors.border : t.colors.surfaceMuted
            })}
          >
            <Text variant="label" style={{ fontSize: 16 }}>
              Cancel
            </Text>
          </Pressable>
        </Pressable>
      </Pressable>
    </Modal>
  );
}
