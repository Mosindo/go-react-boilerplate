import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  format?: (v: number) => string;
  onChange: (v: number) => void;
  testID?: string;
};

/** Accessible numeric control (used instead of sliders, which are hard to use precisely). */
export function Stepper({ label, value, min, max, step = 1, format, onChange, testID }: StepperProps) {
  const { colors, radii } = useTheme();
  const clamp = (v: number) => Math.min(max, Math.max(min, v));
  return (
    <View
      accessibilityActions={[{ name: "increment" }, { name: "decrement" }]}
      accessibilityLabel={label}
      accessibilityRole="adjustable"
      accessibilityValue={{ min, max, now: value, text: format ? format(value) : String(value) }}
      onAccessibilityAction={(e) => onChange(clamp(value + (e.nativeEvent.actionName === "increment" ? step : -step)))}
      style={[styles.row, { borderColor: colors.border, borderRadius: radii.md, backgroundColor: colors.surface }]}
      testID={testID}
    >
      <Text style={styles.label} tone="muted" variant="label">
        {label}
      </Text>
      <IconButton
        disabled={value <= min}
        icon="remove"
        label={`Diminuer ${label}`}
        onPress={() => onChange(clamp(value - step))}
        size={18}
      />
      <Text style={styles.value} variant="heading">
        {format ? format(value) : value}
      </Text>
      <IconButton disabled={value >= max} icon="add" label={`Augmenter ${label}`} onPress={() => onChange(clamp(value + step))} size={18} />
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    borderWidth: 1,
    paddingLeft: 16,
    paddingRight: 4,
    paddingVertical: 4
  },
  label: {
    flex: 1
  },
  value: {
    minWidth: 64,
    textAlign: "center"
  }
});
