import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { AppText } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  testID?: string;
  disabled?: boolean;
};

export function Chip({ label, selected, onPress, testID, disabled }: ChipProps) {
  const t = useTheme();
  const interactive = Boolean(onPress);
  return (
    <Pressable
      accessibilityRole={interactive ? "checkbox" : "text"}
      accessibilityState={interactive ? { checked: !!selected, disabled: !!disabled } : undefined}
      disabled={!interactive || disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.chip,
        {
          borderRadius: t.radii.pill,
          backgroundColor: selected ? t.colors.primarySoft : t.colors.surfaceAlt,
          borderColor: selected ? t.colors.primary : t.colors.border,
          opacity: disabled && !selected ? 0.45 : pressed ? 0.8 : 1
        }
      ]}
      testID={testID}
    >
      <AppText style={{ color: selected ? t.colors.primary : t.colors.text }} variant="label">
        {label}
      </AppText>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: { paddingHorizontal: 14, paddingVertical: 8, borderWidth: 1 }
});
