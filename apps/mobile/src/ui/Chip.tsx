import React from "react";
import { Pressable } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type Props = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  highlight?: boolean;
  disabled?: boolean;
};

export function Chip({ label, selected, onPress, highlight, disabled }: Props) {
  const { colors, radii } = useTheme();
  const active = selected || highlight;
  return (
    <Pressable
      accessibilityRole={onPress ? "checkbox" : "text"}
      accessibilityState={onPress ? { checked: !!selected, disabled } : undefined}
      disabled={!onPress || disabled}
      onPress={onPress}
      style={({ pressed }) => ({
        flexDirection: "row",
        alignItems: "center",
        gap: 6,
        paddingHorizontal: 14,
        paddingVertical: 8,
        borderRadius: radii.pill,
        borderWidth: 1.5,
        borderColor: active ? colors.primary : colors.border,
        backgroundColor: active ? colors.primarySoft : colors.surface,
        opacity: disabled && !selected ? 0.45 : pressed ? 0.8 : 1
      })}
    >
      {selected ? <Ionicons color={colors.primary} name="checkmark" size={14} /> : null}
      <Text tone={active ? "primary" : "default"} variant="label" style={{ fontWeight: active ? "700" : "500" }}>
        {label}
      </Text>
    </Pressable>
  );
}
