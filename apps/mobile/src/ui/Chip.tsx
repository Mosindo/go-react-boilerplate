import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  icon?: keyof typeof Ionicons.glyphMap;
  tone?: "default" | "highlight" | "onPhoto";
  disabled?: boolean;
  testID?: string;
};

export function Chip({ label, selected = false, onPress, icon, tone = "default", disabled, testID }: ChipProps) {
  const { colors, radii } = useTheme();
  const bg =
    tone === "onPhoto"
      ? "rgba(255,255,255,0.18)"
      : selected
        ? colors.primary
        : tone === "highlight"
          ? colors.accentSoft
          : colors.surfaceAlt;
  const fg = tone === "onPhoto" ? colors.onPhoto : selected ? colors.onPrimary : tone === "highlight" ? colors.accent : colors.text;
  const content = (
    <View style={[styles.chip, { backgroundColor: bg, borderRadius: radii.pill, opacity: disabled ? 0.5 : 1 }]}>
      {icon ? <Ionicons name={icon} size={14} color={fg} /> : null}
      {selected && onPress ? <Ionicons name="checkmark" size={14} color={fg} /> : null}
      <Text variant="label" weight="medium" style={{ color: fg }}>
        {label}
      </Text>
    </View>
  );
  if (!onPress) {
    return content;
  }
  return (
    <Pressable
      accessibilityRole="checkbox"
      aria-checked={selected}
      aria-disabled={!!disabled}
      accessibilityLabel={label}
      onPress={onPress}
      disabled={disabled}
      testID={testID}
      hitSlop={4}
    >
      {({ pressed }) => <View style={{ transform: [{ scale: pressed ? 0.96 : 1 }] }}>{content}</View>}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: { flexDirection: "row", alignItems: "center", gap: 6, paddingHorizontal: 14, paddingVertical: 8 }
});
