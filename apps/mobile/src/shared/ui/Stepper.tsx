import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { Text } from "./Text";
import { colors, radii, spacing } from "./tokens";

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

/** Accessible numeric control with large touch targets (used for ages and distance). */
export function Stepper({ label, max, min, onChange, step = 1, testID, unit, value }: StepperProps) {
  const set = (next: number) => onChange(Math.max(min, Math.min(max, next)));
  return (
    <View accessibilityLabel={label} accessibilityValue={{ min, max, now: value }} style={styles.row} testID={testID}>
      <Text style={styles.label} tone="muted" variant="label" weight="semibold">
        {label}
      </Text>
      <View style={styles.controls}>
        <Pressable
          accessibilityLabel={`Diminuer ${label}`}
          accessibilityRole="button"
          disabled={value <= min}
          hitSlop={6}
          onPress={() => set(value - step)}
          style={[styles.button, value <= min ? styles.disabled : null]}
          testID={testID ? `${testID}-minus` : undefined}
        >
          <Ionicons color={colors.text} name="remove" size={18} />
        </Pressable>
        <Text style={styles.value} weight="bold">
          {value}
          {unit ? ` ${unit}` : ""}
        </Text>
        <Pressable
          accessibilityLabel={`Augmenter ${label}`}
          accessibilityRole="button"
          disabled={value >= max}
          hitSlop={6}
          onPress={() => set(value + step)}
          style={[styles.button, value >= max ? styles.disabled : null]}
          testID={testID ? `${testID}-plus` : undefined}
        >
          <Ionicons color={colors.text} name="add" size={18} />
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: spacing.md
  },
  label: {
    flex: 1
  },
  controls: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md
  },
  button: {
    width: 36,
    height: 36,
    borderRadius: radii.pill,
    borderWidth: 1,
    borderColor: colors.borderStrong,
    alignItems: "center",
    justifyContent: "center"
  },
  disabled: {
    opacity: 0.35
  },
  value: {
    minWidth: 64,
    textAlign: "center"
  }
});
