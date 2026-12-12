import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export type ChipProps = {
  label: string;
  selected?: boolean;
  highlighted?: boolean;
  onPress?: () => void;
  disabled?: boolean;
  testID?: string;
};

export function Chip({ label, selected = false, highlighted = false, onPress, disabled, testID }: ChipProps) {
  const { colors, radii, spacing } = useTheme();
  const active = selected || highlighted;
  const content = (
    <Text variant="label" tone={selected ? "onAccent" : highlighted ? "accent" : "default"}>
      {highlighted && !selected ? `✦ ${label}` : label}
    </Text>
  );
  const chipStyle = {
    backgroundColor: selected ? colors.accent : highlighted ? colors.accentSoft : colors.surface,
    borderColor: active ? (selected ? colors.accent : colors.accentSoft) : colors.border,
    borderRadius: radii.pill,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs
  };

  if (!onPress) {
    return (
      <Pressable disabled style={[styles.base, chipStyle]} testID={testID} accessible accessibilityLabel={label}>
        {content}
      </Pressable>
    );
  }

  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked: selected, disabled: !!disabled }}
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.base, chipStyle, disabled && !selected ? styles.disabled : null, pressed ? styles.pressed : null]}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: { borderWidth: 1 },
  disabled: { opacity: 0.45 },
  pressed: { opacity: 0.8 }
});
