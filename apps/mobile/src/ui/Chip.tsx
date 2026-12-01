import React from "react";
import { Pressable, StyleSheet } from "react-native";
import { useStyles, useTheme } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { Text } from "./Text";

type ChipProps = {
  label: string;
  selected?: boolean;
  onPress?: () => void;
  highlighted?: boolean;
  testID?: string;
};

export function Chip({ label, selected = false, onPress, highlighted = false, testID }: ChipProps) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const content = (
    <Text
      style={{ color: selected ? theme.colors.onPrimary : highlighted ? theme.colors.accent : theme.colors.text }}
      variant="caption"
    >
      {label}
    </Text>
  );
  if (!onPress) {
    return <Pressable style={[styles.base, highlighted ? styles.highlighted : null]}>{content}</Pressable>;
  }
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked: selected }}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.base, selected ? styles.selected : null, pressed ? styles.pressed : null]}
    >
      {content}
    </Pressable>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    base: {
      borderRadius: t.radius.pill,
      paddingHorizontal: t.spacing.sm + 2,
      paddingVertical: t.spacing.xs - 1,
      borderWidth: 1,
      borderColor: t.colors.border,
      backgroundColor: t.colors.surface
    },
    selected: { backgroundColor: t.colors.primary, borderColor: t.colors.primary },
    highlighted: { backgroundColor: t.colors.accentSoft, borderColor: t.colors.accentSoft },
    pressed: { opacity: 0.7 }
  });
