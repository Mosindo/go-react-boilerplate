import React from "react";
import { Pressable, StyleSheet, type StyleProp, type ViewStyle } from "react-native";
import { Text } from "./Text";
import { colors, radii, spacing } from "./tokens";

export type ChipProps = {
  label: string;
  selected?: boolean;
  highlighted?: boolean;
  onPress?: () => void;
  disabled?: boolean;
  style?: StyleProp<ViewStyle>;
  testID?: string;
};

/** Pill used for selectable options (gender, interests) and read-only tags. */
export function Chip({ disabled, highlighted, label, onPress, selected = false, style, testID }: ChipProps) {
  const content = (
    <Text tone={selected ? "inverse" : highlighted ? "primary" : "default"} variant="label" weight={selected || highlighted ? "bold" : "medium"}>
      {label}
    </Text>
  );
  if (!onPress) {
    return <Pressable disabled style={[styles.base, highlighted ? styles.highlighted : null, style]}>{content}</Pressable>;
  }
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked: selected, disabled }}
      disabled={disabled}
      hitSlop={4}
      onPress={onPress}
      style={({ pressed }) => [
        styles.base,
        selected ? styles.selected : null,
        disabled && !selected ? styles.disabled : null,
        pressed ? styles.pressed : null,
        style
      ]}
      testID={testID}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  base: {
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs + 2,
    borderRadius: radii.pill,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface
  },
  selected: {
    backgroundColor: colors.primary,
    borderColor: colors.primary
  },
  highlighted: {
    borderColor: colors.primaryBorder,
    backgroundColor: colors.primarySoft
  },
  disabled: {
    opacity: 0.45
  },
  pressed: {
    opacity: 0.8
  }
});
