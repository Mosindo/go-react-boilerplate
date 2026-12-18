import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { Text } from "./Text";
import { colors, radii, spacing } from "./tokens";

type ChipProps = {
  label: string;
  selected?: boolean;
  highlighted?: boolean;
  onPress?: () => void;
  disabled?: boolean;
  testID?: string;
};

export function Chip({ label, selected, highlighted, onPress, disabled, testID }: ChipProps) {
  const interactive = Boolean(onPress);
  return (
    <Pressable
      accessibilityRole={interactive ? "checkbox" : "text"}
      accessibilityState={interactive ? { checked: !!selected, disabled: !!disabled } : undefined}
      disabled={!interactive || disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.chip,
        selected ? styles.selected : null,
        highlighted ? styles.highlighted : null,
        pressed ? styles.pressed : null,
        disabled && !selected ? styles.disabled : null
      ]}
      testID={testID}
    >
      <Text style={{ color: selected ? colors.onPrimary : highlighted ? colors.accent : colors.text }} variant="caption">
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: {
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs + 2,
    borderRadius: radii.pill,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surfaceMuted
  },
  selected: {
    backgroundColor: colors.primary,
    borderColor: colors.primary
  },
  highlighted: {
    borderColor: colors.accent,
    backgroundColor: colors.accentSoft
  },
  pressed: {
    opacity: 0.8
  },
  disabled: {
    opacity: 0.45
  }
});
