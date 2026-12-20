import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

type Props = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  testID?: string;
  disabled?: boolean;
};

export function Chip({ label, selected = false, onPress, testID, disabled }: Props) {
  const theme = useTheme();
  const content = (
    <Text
      style={{ color: selected ? theme.colors.onAccent : theme.colors.text }}
      variant={selected ? "label" : "caption"}
    >
      {label}
    </Text>
  );
  const chipStyle = {
    backgroundColor: selected ? theme.colors.accent : theme.colors.surfaceMuted,
    borderColor: selected ? theme.colors.accent : theme.colors.border,
    borderRadius: theme.radii.pill
  };

  if (!onPress) {
    return <View style={[styles.chip, chipStyle]}>{content}</View>;
  }
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="checkbox"
      aria-checked={selected}
      aria-disabled={Boolean(disabled)}
      disabled={disabled}
      hitSlop={4}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.chip, chipStyle, { opacity: disabled ? 0.45 : pressed ? 0.75 : 1 }]}
    >
      {content}
    </Pressable>
  );
}

export function ChipGroup({ children }: { children: React.ReactNode }) {
  return <View style={styles.group}>{children}</View>;
}

const styles = StyleSheet.create({
  chip: {
    borderWidth: 1,
    paddingHorizontal: 14,
    paddingVertical: 8,
    minHeight: 36,
    justifyContent: "center"
  },
  group: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
