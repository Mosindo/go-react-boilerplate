import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  testID?: string;
};

export function Chip({ label, selected = false, onPress, testID }: ChipProps) {
  const { colors, radii } = useTheme();
  const content = (
    <Text
      variant="label"
      weight={selected ? "600" : "500"}
      style={{ color: selected ? colors.primaryText : colors.text }}
    >
      {label}
    </Text>
  );
  const style = [
    styles.chip,
    {
      borderRadius: radii.pill,
      backgroundColor: selected ? colors.primary : colors.surfaceMuted,
      borderColor: selected ? colors.primary : colors.border
    }
  ];
  if (!onPress) {
    return (
      <Pressable disabled style={style}>
        {content}
      </Pressable>
    );
  }
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked: selected }}
      accessibilityLabel={label}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [...style, pressed ? { opacity: 0.8 } : null]}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: { paddingHorizontal: 14, paddingVertical: 8, borderWidth: 1 }
});
