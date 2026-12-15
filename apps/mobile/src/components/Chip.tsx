import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type Props = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  testID?: string;
};

export function Chip({ label, selected, onPress, testID }: Props) {
  const { colors, radii } = useTheme();
  const content = (
    <Text variant="label" style={{ color: selected ? colors.onPrimary : colors.text }}>
      {label}
    </Text>
  );
  const style = [
    styles.chip,
    {
      borderRadius: radii.pill,
      backgroundColor: selected ? colors.primary : colors.surface,
      borderColor: selected ? colors.primary : colors.border
    }
  ];
  if (!onPress) {
    return <View style={style}>{content}</View>;
  }
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="checkbox"
      accessibilityState={{ checked: !!selected }}
      accessibilityLabel={label}
      testID={testID}
      style={({ pressed }) => [style, pressed ? { opacity: 0.8 } : null]}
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
    paddingHorizontal: 14,
    paddingVertical: 8,
    borderWidth: 1,
    marginRight: 8,
    marginBottom: 8
  },
  group: {
    flexDirection: "row",
    flexWrap: "wrap"
  }
});
