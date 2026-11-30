import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  icon?: keyof typeof Ionicons.glyphMap;
  highlight?: boolean;
  testID?: string;
};

export function Chip({ label, selected, onPress, icon, highlight, testID }: ChipProps) {
  const { colors, radii } = useTheme();
  const active = selected || highlight;
  const content = (
    <>
      {icon ? <Ionicons color={active ? colors.primary : colors.textMuted} name={icon} size={14} /> : null}
      <Text style={{ color: active ? colors.primary : colors.text }} variant="caption">
        {label}
      </Text>
    </>
  );
  const chipStyle = [
    styles.chip,
    {
      borderRadius: radii.pill,
      backgroundColor: active ? colors.primarySoft : colors.surface,
      borderColor: active ? colors.primary : colors.border
    }
  ];
  if (!onPress) {
    return <Pressable style={chipStyle}>{content}</Pressable>;
  }
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="checkbox"
      accessibilityState={{ checked: !!selected }}
      onPress={onPress}
      style={({ pressed }) => [chipStyle, pressed ? { opacity: 0.8 } : null]}
      testID={testID}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: {
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
    paddingHorizontal: 14,
    paddingVertical: 8,
    borderWidth: 1
  }
});
