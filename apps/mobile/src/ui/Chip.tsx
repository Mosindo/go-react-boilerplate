import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { radii, spacing, useTheme } from "../theme";
import { Text } from "./Text";

export type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  disabled?: boolean;
  testID?: string;
};

export function Chip({ label, selected = false, onPress, disabled, testID }: ChipProps) {
  const { colors } = useTheme();
  const interactive = Boolean(onPress);
  return (
    <Pressable
      accessibilityRole={interactive ? "checkbox" : "text"}
      accessibilityState={interactive ? { checked: selected, disabled: !!disabled } : undefined}
      disabled={!interactive || disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.chip,
        {
          backgroundColor: selected ? colors.primarySoft : colors.surface,
          borderColor: selected ? colors.primary : colors.border,
          opacity: disabled && !selected ? 0.45 : pressed ? 0.75 : 1
        }
      ]}
      testID={testID}
    >
      <Text style={{ color: selected ? colors.primary : colors.text }} variant="label">
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: {
    minHeight: 38,
    paddingHorizontal: spacing.md,
    borderRadius: radii.pill,
    borderWidth: 1.5,
    justifyContent: "center"
  }
});
