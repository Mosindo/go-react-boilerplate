import React from "react";
import { StyleSheet, View } from "react-native";
import { colors, radii, spacing } from "../theme/tokens";
import { IconButton, Text } from "../ui";

type Props = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  onChange: (value: number) => void;
  testID?: string;
};

/** Accessible numeric stepper (a slider substitute with no extra dependency). */
export function Stepper({ label, value, min, max, step = 1, suffix, onChange, testID }: Props) {
  return (
    <View
      style={styles.row}
      accessibilityRole="adjustable"
      accessibilityLabel={label}
      accessibilityValue={{ min, max, now: value }}
    >
      <Text style={styles.label} tone="muted">
        {label}
      </Text>
      <View style={styles.controls}>
        <IconButton
          icon="remove"
          label={`Diminuer ${label}`}
          onPress={() => onChange(Math.max(min, value - step))}
          disabled={value <= min}
          background={colors.surfaceRaised}
          diameter={38}
          testID={testID ? `${testID}-minus` : undefined}
        />
        <Text variant="heading" style={styles.value} testID={testID ? `${testID}-value` : undefined}>
          {value}
          {suffix ? ` ${suffix}` : ""}
        </Text>
        <IconButton
          icon="add"
          label={`Augmenter ${label}`}
          onPress={() => onChange(Math.min(max, value + step))}
          disabled={value >= max}
          background={colors.surfaceRaised}
          diameter={38}
          testID={testID ? `${testID}-plus` : undefined}
        />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    backgroundColor: colors.surface,
    borderRadius: radii.md,
    borderWidth: 1,
    borderColor: colors.border,
    paddingLeft: spacing.md,
    paddingRight: spacing.xs,
    paddingVertical: spacing.xs
  },
  label: { flex: 1 },
  controls: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  value: { minWidth: 70, textAlign: "center" }
});
