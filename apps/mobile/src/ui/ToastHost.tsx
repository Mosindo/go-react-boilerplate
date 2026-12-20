import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { dismissToast, useToasts } from "./feedbackStore";
import { Text } from "./Text";

export function ToastHost() {
  const toasts = useToasts();
  const theme = useTheme();
  const insets = useSafeAreaInsets();
  if (toasts.length === 0) {
    return null;
  }
  return (
    <View pointerEvents="box-none" style={[styles.host, { top: insets.top + 8 }]}>
      {toasts.map((toast) => {
        const tone =
          toast.kind === "error"
            ? { bg: theme.colors.dangerSoft, fg: theme.colors.danger, icon: "alert-circle" as const }
            : toast.kind === "success"
              ? { bg: theme.colors.successSoft, fg: theme.colors.success, icon: "checkmark-circle" as const }
              : { bg: theme.colors.surfaceRaised, fg: theme.colors.text, icon: "information-circle" as const };
        return (
          <Pressable
            accessibilityLabel={toast.message}
            accessibilityLiveRegion="polite"
            accessibilityRole="alert"
            key={toast.id}
            onPress={() => dismissToast(toast.id)}
            style={[
              styles.toast,
              theme.shadow,
              { backgroundColor: tone.bg, borderRadius: theme.radii.md, borderColor: theme.colors.border }
            ]}
          >
            <Ionicons color={tone.fg} name={tone.icon} size={20} />
            <Text style={[styles.message, { color: tone.fg }]} variant="label">
              {toast.message}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  host: { position: "absolute", left: 16, right: 16, gap: 8, zIndex: 1000 },
  toast: { flexDirection: "row", alignItems: "center", gap: 10, padding: 14, borderWidth: 1 },
  message: { flex: 1 }
});
