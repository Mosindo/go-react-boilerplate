import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

export type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  unit?: string;
  onChange: (value: number) => void;
  testID?: string;
};

/** Accessible numeric control (no slider dependency): minus / value / plus. */
export function Stepper({ label, value, min, max, step = 1, unit, onChange, testID }: StepperProps) {
  const { spacing } = useTheme();
  const display = unit ? `${value} ${unit}` : String(value);
  return (
    <View style={[styles.row, { paddingVertical: spacing.xs }]} testID={testID} accessibilityLabel={`${label}: ${display}`}>
      <Text variant="label" style={styles.label}>
        {label}
      </Text>
      <IconButton
        glyph="−"
        size={36}
        accessibilityLabel={`Decrease ${label}`}
        disabled={value <= min}
        onPress={() => onChange(Math.max(min, value - step))}
      />
      <Text variant="heading" style={styles.value} align="center">
        {display}
      </Text>
      <IconButton
        glyph="+"
        size={36}
        accessibilityLabel={`Increase ${label}`}
        disabled={value >= max}
        onPress={() => onChange(Math.min(max, value + step))}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 12 },
  label: { flex: 1 },
  value: { minWidth: 72 }
});
