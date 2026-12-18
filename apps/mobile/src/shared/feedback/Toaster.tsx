import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import { Text } from "../ui/Text";
import { colors, radii, shadows, spacing } from "../ui/tokens";
import { dismissToast, useToasts, type ToastTone } from "./store";

const toneStyle: Record<ToastTone, { fg: string; icon: React.ComponentProps<typeof Ionicons>["name"] }> = {
  info: { fg: colors.sage, icon: "information-circle" },
  success: { fg: colors.success, icon: "checkmark-circle" },
  danger: { fg: colors.danger, icon: "alert-circle" }
};

export function Toaster() {
  const toasts = useToasts();
  const insets = useSafeAreaInsets();
  if (toasts.length === 0) {
    return null;
  }
  return (
    <View pointerEvents="box-none" style={[styles.wrap, { top: insets.top + spacing.sm }]}>
      {toasts.map((toast) => {
        const t = toneStyle[toast.tone];
        return (
          <Pressable
            accessibilityHint="Touchez pour fermer"
            accessibilityLiveRegion="polite"
            accessibilityRole="alert"
            key={toast.id}
            onPress={() => dismissToast(toast.id)}
            style={styles.toast}
          >
            <Ionicons color={t.fg} name={t.icon} size={20} />
            <Text style={styles.text} variant="caption">
              {toast.message}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    position: "absolute",
    left: spacing.lg,
    right: spacing.lg,
    alignItems: "center",
    gap: spacing.sm,
    zIndex: 1000
  },
  toast: {
    width: "100%",
    maxWidth: 520,
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    backgroundColor: colors.surfaceSubtle,
    borderColor: colors.borderStrong,
    borderWidth: 1,
    borderRadius: radii.md,
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
    ...shadows.card
  },
  text: {
    flex: 1,
    color: colors.text
  }
});
