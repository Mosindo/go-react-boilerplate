import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Icon, type IconName } from "./Icon";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  icon?: IconName;
  highlight?: boolean;
  disabled?: boolean;
  testID?: string;
};

export function Chip({ label, selected = false, onPress, icon, highlight, disabled, testID }: ChipProps) {
  const { colors, radii } = useTheme();
  const bg = selected ? colors.accent : highlight ? colors.goldSoft : colors.surface;
  const fg = selected ? colors.textOnAccent : colors.text;
  const border = selected ? colors.accent : highlight ? colors.gold : colors.border;
  const content = (
    <View style={[styles.chip, { backgroundColor: bg, borderColor: border, borderRadius: radii.pill }]}>
      {icon ? <Icon name={icon} size={15} color={fg} /> : null}
      <Text variant="label" style={{ color: fg }}>
        {label}
      </Text>
    </View>
  );
  if (!onPress) return content;
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked: selected, disabled }}
      accessibilityLabel={label}
      disabled={disabled}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => ({ opacity: disabled ? 0.45 : pressed ? 0.8 : 1 })}
    >
      {content}
    </Pressable>
  );
}

export function ChipRow({ children }: { children: React.ReactNode }) {
  return <View style={styles.row}>{children}</View>;
}

const styles = StyleSheet.create({
  chip: {
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
    paddingHorizontal: 14,
    paddingVertical: 9,
    borderWidth: 1
  },
  row: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
