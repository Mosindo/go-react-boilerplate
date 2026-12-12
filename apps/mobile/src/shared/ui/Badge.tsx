import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export type BadgeProps = {
  label: string;
  tone?: "accent" | "neutral";
};

export function Badge({ label, tone = "accent" }: BadgeProps) {
  const { colors, radii } = useTheme();
  return (
    <View
      style={[
        styles.base,
        { backgroundColor: tone === "accent" ? colors.accent : colors.surfaceMuted, borderRadius: radii.pill }
      ]}
    >
      <Text variant="caption" tone={tone === "accent" ? "onAccent" : "muted"}>
        {label}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  base: { minWidth: 20, paddingHorizontal: 7, paddingVertical: 2, alignItems: "center", alignSelf: "flex-start" }
});
