import React, { type ReactNode } from "react";
import { KeyboardAvoidingView, Modal, Platform, Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme";
import { Text } from "./Text";

type SheetProps = {
  visible: boolean;
  onClose: () => void;
  title?: string;
  children: ReactNode;
  testID?: string;
};

/** Bottom sheet built on Modal (no extra dependency). */
export function Sheet({ visible, onClose, title, children, testID }: SheetProps) {
  const { colors, radii, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  return (
    <Modal visible={visible} transparent animationType="slide" onRequestClose={onClose} statusBarTranslucent>
      <KeyboardAvoidingView style={styles.flex} behavior={Platform.OS === "ios" ? "padding" : undefined}>
        <Pressable style={[styles.backdrop, { backgroundColor: colors.overlay }]} onPress={onClose} accessibilityLabel="Fermer" />
        <View
          testID={testID}
          style={[
            styles.sheet,
            {
              backgroundColor: colors.background,
              borderTopLeftRadius: radii.xl,
              borderTopRightRadius: radii.xl,
              paddingBottom: insets.bottom + spacing.lg,
              paddingHorizontal: spacing.lg
            }
          ]}
        >
          <View style={[styles.grabber, { backgroundColor: colors.borderStrong }]} />
          {title ? (
            <Text variant="heading" style={{ marginBottom: spacing.md }} accessibilityRole="header">
              {title}
            </Text>
          ) : null}
          {children}
        </View>
      </KeyboardAvoidingView>
    </Modal>
  );
}

type ActionItem = { label: string; onPress: () => void; destructive?: boolean; testID?: string };

/**
 * List of actions in a bottom sheet. By default selecting an action closes
 * the sheet first; pass closeOnSelect={false} when an action opens a
 * follow-up step managed by the caller.
 */
export function ActionSheet({
  visible,
  onClose,
  title,
  actions,
  closeOnSelect = true
}: {
  visible: boolean;
  onClose: () => void;
  title?: string;
  actions: ActionItem[];
  closeOnSelect?: boolean;
}) {
  const { colors, radii } = useTheme();
  return (
    <Sheet visible={visible} onClose={onClose} title={title}>
      <View style={{ gap: 8 }}>
        {actions.map((a) => (
          <Pressable
            key={a.label}
            accessibilityRole="button"
            testID={a.testID}
            onPress={() => {
              if (closeOnSelect) onClose();
              a.onPress();
            }}
            style={({ pressed }) => [
              styles.action,
              { backgroundColor: pressed ? colors.surfaceMuted : colors.surface, borderRadius: radii.md, borderColor: colors.border }
            ]}
          >
            <Text variant="bodyStrong" tone={a.destructive ? "danger" : "default"}>
              {a.label}
            </Text>
          </Pressable>
        ))}
        <Pressable accessibilityRole="button" onPress={onClose} style={styles.cancel}>
          <Text variant="bodyStrong" tone="muted">
            Annuler
          </Text>
        </Pressable>
      </View>
    </Sheet>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1, justifyContent: "flex-end" },
  backdrop: { ...StyleSheet.absoluteFillObject },
  sheet: { paddingTop: 10, maxHeight: "90%", width: "100%", maxWidth: 640, alignSelf: "center" },
  grabber: { width: 40, height: 4, borderRadius: 2, alignSelf: "center", marginBottom: 14 },
  action: { paddingVertical: 15, paddingHorizontal: 16, borderWidth: StyleSheet.hairlineWidth },
  cancel: { alignItems: "center", paddingVertical: 14 }
});
