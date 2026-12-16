import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type Props = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  unit?: string;
  onChange: (value: number) => void;
};

/** Accessible numeric control (no slider dependency). */
export function Stepper({ label, value, min, max, step = 1, unit, onChange }: Props) {
  const { colors, radii, spacing } = useTheme();
  const clamp = (v: number) => Math.min(max, Math.max(min, v));
  return (
    <View
      accessibilityLabel={`${label} : ${value}${unit ? ` ${unit}` : ""}`}
      accessibilityRole="adjustable"
      accessibilityActions={[{ name: "increment" }, { name: "decrement" }]}
      onAccessibilityAction={(e) => onChange(clamp(value + (e.nativeEvent.actionName === "increment" ? step : -step)))}
      style={{
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "space-between",
        borderWidth: 1,
        borderColor: colors.border,
        borderRadius: radii.md,
        backgroundColor: colors.surface,
        paddingHorizontal: spacing.xs,
        paddingVertical: 4
      }}
    >
      <Text tone="muted" variant="label" style={{ paddingLeft: spacing.xs, flex: 1 }}>
        {label}
      </Text>
      <IconButton disabled={value <= min} icon="remove" label={`Diminuer ${label}`} onPress={() => onChange(clamp(value - step))} size={18} />
      <Text variant="heading" style={{ minWidth: 64, textAlign: "center" }}>
        {value}
        {unit ? ` ${unit}` : ""}
      </Text>
      <IconButton disabled={value >= max} icon="add" label={`Augmenter ${label}`} onPress={() => onChange(clamp(value + step))} size={18} />
    </View>
  );
}
