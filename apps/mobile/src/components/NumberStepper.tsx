import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { IconButton, Text } from "../ui";

type Props = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  unit?: string;
  onChange: (value: number) => void;
  testID?: string;
};

export function NumberStepper({ label, value, min, max, step = 1, unit, onChange, testID }: Props) {
  const theme = useTheme();
  const clamp = (next: number) => Math.min(max, Math.max(min, next));
  return (
    <View
      accessibilityLabel={`${label} : ${value}${unit ? ` ${unit}` : ""}`}
      accessibilityRole="adjustable"
      accessibilityValue={{ min, max, now: value }}
      accessibilityActions={[{ name: "increment" }, { name: "decrement" }]}
      onAccessibilityAction={(event) => {
        if (event.nativeEvent.actionName === "increment") onChange(clamp(value + step));
        if (event.nativeEvent.actionName === "decrement") onChange(clamp(value - step));
      }}
      style={[styles.row, { backgroundColor: theme.colors.surface, borderColor: theme.colors.border, borderRadius: theme.radii.md }]}
      testID={testID}
    >
      <Text style={styles.label} variant="bodyStrong">
        {label}
      </Text>
      <IconButton
        background="surfaceMuted"
        disabled={value <= min}
        icon="remove"
        label={`Diminuer ${label}`}
        onPress={() => onChange(clamp(value - step))}
        size={18}
        testID={testID ? `${testID}-minus` : undefined}
      />
      <Text style={styles.value} variant="bodyStrong">
        {value}
        {unit ? ` ${unit}` : ""}
      </Text>
      <IconButton
        background="surfaceMuted"
        disabled={value >= max}
        icon="add"
        label={`Augmenter ${label}`}
        onPress={() => onChange(clamp(value + step))}
        size={18}
        testID={testID ? `${testID}-plus` : undefined}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 10, padding: 10, borderWidth: 1 },
  label: { flex: 1 },
  value: { minWidth: 64, textAlign: "center" }
});
