import React from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme/ThemeProvider";
import { AppText } from "./Text";

export type SheetAction = {
  label: string;
  icon: keyof typeof Ionicons.glyphMap;
  onPress: () => void;
  destructive?: boolean;
  testID?: string;
};

export function ActionSheet({
  visible,
  onClose,
  actions,
  title
}: {
  visible: boolean;
  onClose: () => void;
  actions: SheetAction[];
  title?: string;
}) {
  const t = useTheme();
  const insets = useSafeAreaInsets();
  return (
    <Modal animationType="fade" onRequestClose={onClose} transparent visible={visible}>
      <Pressable
        accessibilityLabel="Fermer"
        onPress={onClose}
        style={[styles.backdrop, { backgroundColor: t.colors.scrim }]}
      >
        <View style={[styles.sheet, { backgroundColor: t.colors.surface, paddingBottom: insets.bottom + 12 }]}>
          {title ? (
            <AppText align="center" style={styles.title} tone="muted" variant="label">
              {title}
            </AppText>
          ) : null}
          {actions.map((a) => {
            const color = a.destructive ? t.colors.danger : t.colors.text;
            return (
              <Pressable
                accessibilityRole="button"
                key={a.label}
                onPress={() => {
                  onClose();
                  a.onPress();
                }}
                style={({ pressed }) => [
                  styles.action,
                  { backgroundColor: pressed ? t.colors.surfaceAlt : "transparent" }
                ]}
                testID={a.testID}
              >
                <Ionicons color={color} name={a.icon} size={20} />
                <AppText style={{ color }} variant="body">
                  {a.label}
                </AppText>
              </Pressable>
            );
          })}
        </View>
      </Pressable>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, justifyContent: "flex-end" },
  sheet: {
    borderTopLeftRadius: 24,
    borderTopRightRadius: 24,
    paddingTop: 12,
    width: "100%",
    maxWidth: 560,
    alignSelf: "center"
  },
  title: { paddingVertical: 8 },
  action: { flexDirection: "row", alignItems: "center", gap: 14, paddingHorizontal: 24, paddingVertical: 16 }
});
