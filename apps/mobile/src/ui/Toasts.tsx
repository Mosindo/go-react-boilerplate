import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { dismissToast, useToasts } from "../state/toast";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export function ToastHost() {
  const toasts = useToasts();
  const insets = useSafeAreaInsets();
  const { colors, radii } = useTheme();
  if (toasts.length === 0) return null;
  return (
    <View pointerEvents="box-none" style={[styles.host, { top: insets.top + 8 }]}>
      {toasts.map((t) => (
        <Pressable
          key={t.id}
          accessibilityRole="alert"
          onPress={() => {
            t.onAction?.();
            dismissToast(t.id);
          }}
          style={[
            styles.toast,
            {
              borderRadius: radii.md,
              backgroundColor: colors.text,
              borderLeftColor: t.tone === "error" ? colors.danger : t.tone === "success" ? colors.primary : colors.textMuted
            }
          ]}
        >
          <Text variant="label" style={{ color: colors.background, flex: 1 }}>
            {t.message}
          </Text>
          {t.actionLabel ? (
            <Text variant="label" weight="700" style={{ color: colors.primarySoft }}>
              {t.actionLabel}
            </Text>
          ) : null}
        </Pressable>
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  host: { position: "absolute", left: 16, right: 16, gap: 8, zIndex: 1000 },
  toast: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
    paddingVertical: 14,
    paddingHorizontal: 16,
    borderLeftWidth: 4,
    elevation: 6
  }
});
