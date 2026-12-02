import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { radii, spacing, useTheme } from "../theme";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  tone?: "default" | "highlight";
};

export function Chip({ label, selected = false, onPress, tone = "default" }: ChipProps) {
  const { colors } = useTheme();
  const highlight = tone === "highlight";
  const bg = selected ? colors.primary : highlight ? colors.primarySoft : colors.surfaceAlt;
  const fg = selected ? colors.onPrimary : highlight ? colors.primary : colors.text;
  return (
    <Pressable
      accessibilityRole={onPress ? "checkbox" : "text"}
      accessibilityState={onPress ? { checked: selected } : undefined}
      accessibilityLabel={label}
      disabled={!onPress}
      onPress={onPress}
      style={({ pressed }) => [styles.chip, { backgroundColor: bg, borderColor: selected ? colors.primary : colors.border }, pressed ? styles.pressed : null]}
    >
      <Text variant="label" weight="500" style={{ color: fg }}>
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: { paddingHorizontal: spacing.sm + 2, paddingVertical: 7, borderRadius: radii.pill, borderWidth: 1 },
  pressed: { opacity: 0.8 }
});
