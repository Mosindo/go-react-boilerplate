import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { Text } from "./Text";
import { colors, radii, spacing } from "./theme";

type ChipProps = {
  label: string;
  selected?: boolean;
  highlighted?: boolean;
  onPress?: () => void;
  disabled?: boolean;
  testID?: string;
};

export function Chip({ label, selected = false, highlighted = false, onPress, disabled, testID }: ChipProps) {
  const interactive = Boolean(onPress);
  return (
    <Pressable
      accessibilityRole={interactive ? "checkbox" : "text"}
      accessibilityState={interactive ? { checked: selected, disabled: !!disabled } : undefined}
      accessibilityLabel={label}
      disabled={!interactive || disabled}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.base,
        selected ? styles.selected : null,
        highlighted && !selected ? styles.highlighted : null,
        pressed ? styles.pressed : null,
        disabled && !selected ? styles.disabled : null
      ]}
    >
      <Text variant="label" tone={selected ? "onPrimary" : highlighted ? "accent" : "default"}>
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    borderRadius: radii.pill,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs
  },
  selected: { backgroundColor: colors.primary, borderColor: colors.primary },
  highlighted: { borderColor: colors.accent, backgroundColor: colors.accentSoft },
  pressed: { opacity: 0.8 },
  disabled: { opacity: 0.45 }
});
