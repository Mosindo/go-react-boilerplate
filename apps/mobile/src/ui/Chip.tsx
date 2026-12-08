import React from "react";
import { Pressable, View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  highlighted?: boolean;
  onPress?: () => void;
  testID?: string;
};

export function Chip({ label, selected = false, highlighted = false, onPress, testID }: ChipProps) {
  const t = useTheme();
  const bg = selected ? t.colors.primary : highlighted ? t.colors.primarySoft : t.colors.surfaceMuted;
  const fg = selected ? t.colors.onPrimary : highlighted ? t.colors.primary : t.colors.text;
  const content = (
    <Text variant="label" style={{ color: fg, fontWeight: "500" }}>
      {label}
    </Text>
  );
  const style = {
    paddingHorizontal: 14,
    paddingVertical: 8,
    borderRadius: t.radii.pill,
    backgroundColor: bg,
    borderWidth: 1,
    borderColor: selected ? t.colors.primary : highlighted ? t.colors.primary : t.colors.border
  };
  if (!onPress) {
    return <View style={style}>{content}</View>;
  }
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked: selected }}
      accessibilityLabel={label}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [style, { opacity: pressed ? 0.8 : 1 }]}
    >
      {content}
    </Pressable>
  );
}

export function ChipGroup({ children }: { children: React.ReactNode }) {
  return <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>{children}</View>;
}
