import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";
import { Button } from "./Button";
import { Text } from "./Text";

export type SheetOption = {
  label: string;
  icon: keyof typeof Ionicons.glyphMap;
  onPress: () => void;
  danger?: boolean;
  testID?: string;
};

/** Bottom action sheet that behaves the same on iOS, Android and web. */
export function Sheet({
  visible,
  title,
  options,
  onClose
}: {
  visible: boolean;
  title?: string;
  options: SheetOption[];
  onClose: () => void;
}) {
  const { colors, radii } = useTheme();
  const insets = useSafeAreaInsets();
  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={onClose}>
      <Pressable style={[styles.backdrop, { backgroundColor: colors.overlay }]} onPress={onClose} accessibilityLabel="Fermer" />
      <View
        style={[
          styles.sheet,
          {
            backgroundColor: colors.surface,
            borderTopLeftRadius: radii.lg,
            borderTopRightRadius: radii.lg,
            paddingBottom: insets.bottom + 12
          }
        ]}
      >
        <View style={[styles.grabber, { backgroundColor: colors.border }]} />
        {title ? (
          <Text variant="label" tone="muted" center style={styles.title}>
            {title}
          </Text>
        ) : null}
        {options.map((o) => (
          <Pressable
            key={o.label}
            testID={o.testID}
            accessibilityRole="button"
            onPress={() => {
              onClose();
              o.onPress();
            }}
            style={({ pressed }) => [styles.option, { opacity: pressed ? 0.6 : 1 }]}
          >
            <Ionicons name={o.icon} size={22} color={o.danger ? colors.danger : colors.text} />
            <Text style={o.danger ? { color: colors.danger } : undefined}>{o.label}</Text>
          </Pressable>
        ))}
        <Button label="Annuler" variant="secondary" size="md" onPress={onClose} style={styles.cancel} />
      </View>
    </Modal>
  );
}

export function ConfirmDialog({
  visible,
  title,
  body,
  confirmLabel,
  danger,
  loading,
  onConfirm,
  onCancel
}: {
  visible: boolean;
  title: string;
  body?: string;
  confirmLabel: string;
  danger?: boolean;
  loading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  const { colors, radii } = useTheme();
  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={onCancel}>
      <View style={[styles.center, { backgroundColor: colors.overlay }]}>
        <View accessibilityRole="alert" style={[styles.dialog, { backgroundColor: colors.surface, borderRadius: radii.lg }]}>
          <Text variant="heading">{title}</Text>
          {body ? <Text tone="muted">{body}</Text> : null}
          <View style={styles.actions}>
            <Button label="Annuler" variant="secondary" size="md" onPress={onCancel} style={styles.flex} />
            <Button
              label={confirmLabel}
              variant={danger ? "danger" : "primary"}
              size="md"
              loading={loading}
              onPress={onConfirm}
              style={styles.flex}
              testID="confirm-button"
            />
          </View>
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { ...StyleSheet.absoluteFillObject },
  sheet: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    paddingHorizontal: 20,
    paddingTop: 10,
    maxWidth: 640,
    alignSelf: "center",
    width: "100%"
  },
  grabber: { width: 40, height: 4, borderRadius: 2, alignSelf: "center", marginBottom: 10 },
  title: { marginBottom: 6 },
  option: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 15 },
  cancel: { marginTop: 8 },
  center: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  dialog: { width: "100%", maxWidth: 400, padding: 22, gap: 12 },
  actions: { flexDirection: "row", gap: 10, marginTop: 8 },
  flex: { flex: 1 }
});
