import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { IconButton, Text } from "../ui";

type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  onChange: (value: number) => void;
  testID?: string;
};

export function Stepper({ label, value, min, max, step = 1, suffix = "", onChange, testID }: StepperProps) {
  const { colors, radii } = useTheme();
  return (
    <View style={[styles.row, { backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.md }]} testID={testID}>
      <Text weight="medium" style={styles.label}>
        {label}
      </Text>
      <IconButton
        icon="remove"
        label={`Diminuer ${label}`}
        size={36}
        variant="surface"
        disabled={value <= min}
        onPress={() => onChange(Math.max(min, value - step))}
      />
      <Text variant="heading" style={styles.value} accessibilityLabel={`${label} ${value}${suffix}`}>
        {value}
        {suffix}
      </Text>
      <IconButton
        icon="add"
        label={`Augmenter ${label}`}
        size={36}
        variant="surface"
        disabled={value >= max}
        onPress={() => onChange(Math.min(max, value + step))}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 10, paddingHorizontal: 14, paddingVertical: 10, borderWidth: 1 },
  label: { flex: 1 },
  value: { minWidth: 64, textAlign: "center" }
});
