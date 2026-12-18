import React from "react";
import { StyleSheet, View } from "react-native";
import { IconButton } from "./Button";
import { Text } from "./Text";
import { colors, spacing } from "./tokens";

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

// Accessible numeric control used instead of sliders (works on every platform
// and with screen readers without an extra native dependency).
export function Stepper({ label, value, min, max, step = 1, format, onChange, testID }: StepperProps) {
  const display = format ? format(value) : String(value);
  return (
    <View
      accessibilityActions={[{ name: "increment" }, { name: "decrement" }]}
      accessibilityLabel={label}
      accessibilityRole="adjustable"
      accessibilityValue={{ text: display }}
      onAccessibilityAction={(e) => {
        if (e.nativeEvent.actionName === "increment") onChange(Math.min(max, value + step));
        if (e.nativeEvent.actionName === "decrement") onChange(Math.max(min, value - step));
      }}
      style={styles.row}
      testID={testID}
    >
      <Text style={styles.label} tone="muted" variant="label">
        {label}
      </Text>
      <IconButton
        accessibilityLabel={`Diminuer ${label}`}
        disabled={value <= min}
        icon="remove"
        onPress={() => onChange(Math.max(min, value - step))}
        size={18}
      />
      <Text style={styles.value} variant="heading">
        {display}
      </Text>
      <IconButton
        accessibilityLabel={`Augmenter ${label}`}
        disabled={value >= max}
        icon="add"
        onPress={() => onChange(Math.min(max, value + step))}
        size={18}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    paddingVertical: spacing.xs,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border
  },
  label: {
    flex: 1
  },
  value: {
    minWidth: 72,
    textAlign: "center"
  }
});
