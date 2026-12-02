import React from "react";
import { StyleSheet, View } from "react-native";
import { radii, spacing, useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  format?: (value: number) => string;
  onChange: (value: number) => void;
  testID?: string;
};

/** Accessible numeric control (used instead of sliders for age range and distance). */
export function Stepper({ label, value, min, max, step = 1, format, onChange, testID }: StepperProps) {
  const { colors } = useTheme();
  const display = format ? format(value) : String(value);
  return (
    <View
      style={[styles.row, { backgroundColor: colors.surface, borderColor: colors.border }]}
      accessible
      accessibilityRole="adjustable"
      accessibilityLabel={label}
      accessibilityValue={{ min, max, now: value, text: display }}
      accessibilityActions={[{ name: "increment" }, { name: "decrement" }]}
      onAccessibilityAction={(e) => {
        if (e.nativeEvent.actionName === "increment") onChange(Math.min(max, value + step));
        if (e.nativeEvent.actionName === "decrement") onChange(Math.max(min, value - step));
      }}
      testID={testID}
    >
      <Text style={styles.label} tone="muted">
        {label}
      </Text>
      <IconButton
        icon="remove"
        label={`Diminuer ${label}`}
        size={36}
        background={colors.surfaceAlt}
        disabled={value <= min}
        onPress={() => onChange(Math.max(min, value - step))}
      />
      <Text weight="600" style={styles.value}>
        {display}
      </Text>
      <IconButton
        icon="add"
        label={`Augmenter ${label}`}
        size={36}
        background={colors.surfaceAlt}
        disabled={value >= max}
        onPress={() => onChange(Math.min(max, value + step))}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: spacing.xs, padding: spacing.xs, paddingLeft: spacing.md, borderRadius: radii.md, borderWidth: 1 },
  label: { flex: 1 },
  value: { minWidth: 64, textAlign: "center" }
});
