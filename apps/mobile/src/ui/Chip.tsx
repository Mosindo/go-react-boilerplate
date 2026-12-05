import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { colors, radii, spacing } from "../theme/tokens";
import { Text } from "./Text";

type Props = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  testID?: string;
};

export function Chip({ label, selected, onPress, testID }: Props) {
  return (
    <Pressable
      accessibilityRole={onPress ? "checkbox" : "text"}
      accessibilityState={onPress ? { checked: !!selected } : undefined}
      accessibilityLabel={label}
      disabled={!onPress}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.chip, selected ? styles.selected : null, pressed ? styles.pressed : null]}
    >
      <Text variant="caption" tone={selected ? "accent" : "default"} style={styles.text}>
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  chip: {
    paddingHorizontal: spacing.sm,
    paddingVertical: 7,
    borderRadius: radii.pill,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface
  },
  selected: { borderColor: colors.accent, backgroundColor: colors.accentSoft },
  pressed: { opacity: 0.8 },
  text: { fontWeight: "600" }
});
