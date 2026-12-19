import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { radii, spacing, useTheme } from "../theme";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  highlighted?: boolean;
  onPress?: () => void;
  disabled?: boolean;
};

export function Chip({ label, selected, highlighted, onPress, disabled }: ChipProps) {
  const { colors } = useTheme();
  const bg = selected ? colors.primary : highlighted ? colors.accentSoft : colors.surfaceMuted;
  const fg = selected ? colors.onPrimary : highlighted ? colors.text : colors.text;
  const content = (
    <Text variant="label" style={{ color: fg, fontWeight: selected || highlighted ? "700" : "500" }}>
      {label}
    </Text>
  );
  if (!onPress) {
    return <View style={[styles.base, { backgroundColor: bg }]}>{content}</View>;
  }
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked: !!selected, disabled }}
      aria-checked={!!selected}
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.base,
        { backgroundColor: bg, opacity: disabled && !selected ? 0.45 : pressed ? 0.8 : 1 }
      ]}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    paddingHorizontal: spacing.sm + 2,
    paddingVertical: spacing.xs,
    borderRadius: radii.pill
  }
});
