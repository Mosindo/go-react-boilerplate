import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export function Chip({
  label,
  selected,
  onPress,
  highlight,
  testID
}: {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  highlight?: boolean;
  testID?: string;
}) {
  const { colors, radii } = useTheme();
  const active = selected || highlight;
  return (
    <Pressable
      testID={testID}
      accessibilityRole={onPress ? "checkbox" : "text"}
      accessibilityState={onPress ? { checked: !!selected } : undefined}
      disabled={!onPress}
      onPress={onPress}
      style={({ pressed }) => [
        styles.chip,
        {
          borderRadius: radii.pill,
          backgroundColor: selected ? colors.primary : highlight ? colors.primarySoft : colors.surface,
          borderColor: active ? colors.primary : colors.border,
          opacity: pressed ? 0.8 : 1
        }
      ]}
    >
      <Text variant="label" style={{ color: selected ? colors.onPrimary : highlight ? colors.primary : colors.text }}>
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: { paddingHorizontal: 14, paddingVertical: 8, borderWidth: 1 }
});
