import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Pressable } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type Props = {
  icon?: keyof typeof Ionicons.glyphMap;
  label: string;
  value?: string;
  onPress?: () => void;
  danger?: boolean;
  testID?: string;
};

export function ListRow({ icon, label, value, onPress, danger, testID }: Props) {
  const { colors, spacing } = useTheme();
  const tint = danger ? colors.danger : colors.text;
  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      accessibilityLabel={label}
      onPress={onPress}
      style={({ pressed }) => ({
        flexDirection: "row",
        alignItems: "center",
        gap: spacing.sm,
        paddingVertical: spacing.sm,
        minHeight: 48,
        opacity: pressed ? 0.6 : 1
      })}
    >
      {icon ? <Ionicons name={icon} size={21} color={danger ? colors.danger : colors.textMuted} /> : null}
      <Text variant="body" style={{ flex: 1, color: tint }}>
        {label}
      </Text>
      {value ? (
        <Text variant="caption" tone="muted">
          {value}
        </Text>
      ) : null}
      {onPress && !danger ? <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} /> : null}
    </Pressable>
  );
}
