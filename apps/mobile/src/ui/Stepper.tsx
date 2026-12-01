import React from "react";
import { StyleSheet, View } from "react-native";
import { useStyles } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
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

/** Accessible numeric control (avoids a slider dependency). */
export function Stepper({ label, value, min, max, step = 1, format, onChange, testID }: StepperProps) {
  const styles = useStyles(makeStyles);
  return (
    <View accessibilityLabel={label} accessibilityValue={{ min, max, now: value }} style={styles.row} testID={testID}>
      <Text style={styles.label}>{label}</Text>
      <IconButton
        background="surfaceAlt"
        disabled={value <= min}
        icon="remove"
        label={`Diminuer ${label}`}
        onPress={() => onChange(Math.max(min, value - step))}
        size={18}
      />
      <Text style={styles.value} variant="label">
        {format ? format(value) : value}
      </Text>
      <IconButton
        background="surfaceAlt"
        disabled={value >= max}
        icon="add"
        label={`Augmenter ${label}`}
        onPress={() => onChange(Math.min(max, value + step))}
        size={18}
      />
    </View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    row: { flexDirection: "row", alignItems: "center", gap: t.spacing.xs, minHeight: 48 },
    label: { flex: 1 },
    value: { minWidth: 64, textAlign: "center" }
  });
