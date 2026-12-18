import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { Text } from "./Text";
import { colors, radii, spacing } from "./tokens";

type NoticeTone = "info" | "danger" | "success";

const toneStyle: Record<NoticeTone, { bg: string; fg: string; icon: React.ComponentProps<typeof Ionicons>["name"] }> = {
  info: { bg: colors.sageSoft, fg: colors.sage, icon: "information-circle-outline" },
  danger: { bg: colors.dangerSoft, fg: colors.danger, icon: "alert-circle-outline" },
  success: { bg: colors.successSoft, fg: colors.success, icon: "checkmark-circle-outline" }
};

export function Notice({ message, tone = "info" }: { message: string; tone?: NoticeTone }) {
  const t = toneStyle[tone];
  return (
    <View accessibilityLiveRegion="polite" accessibilityRole="alert" style={[styles.box, { backgroundColor: t.bg }]}>
      <Ionicons color={t.fg} name={t.icon} size={18} />
      <Text style={[styles.text, { color: t.fg }]} variant="caption">
        {message}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  box: {
    flexDirection: "row",
    alignItems: "flex-start",
    gap: spacing.sm,
    borderRadius: radii.md,
    padding: spacing.md
  },
  text: {
    flex: 1
  }
});
