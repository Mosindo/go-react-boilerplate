import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type Props = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  format?: (value: number) => string;
  onChange: (value: number) => void;
  testID?: string;
};

/** Accessible numeric control (+/-) used instead of a slider. */
export function Stepper({ label, value, min, max, step = 1, format, onChange, testID }: Props) {
  const { colors, radii, spacing } = useTheme();
  const display = format ? format(value) : String(value);
  return (
    <View
      testID={testID}
      accessible
      accessibilityRole="adjustable"
      accessibilityLabel={label}
      accessibilityValue={{ text: display }}
      accessibilityActions={[{ name: "increment" }, { name: "decrement" }]}
      onAccessibilityAction={(e) => {
        if (e.nativeEvent.actionName === "increment") onChange(Math.min(max, value + step));
        if (e.nativeEvent.actionName === "decrement") onChange(Math.max(min, value - step));
      }}
      style={{
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "space-between",
        backgroundColor: colors.surface,
        borderRadius: radii.md,
        borderWidth: 1,
        borderColor: colors.border,
        paddingHorizontal: spacing.md,
        paddingVertical: spacing.xs
      }}
    >
      <Text variant="label" tone="muted" style={{ flex: 1 }}>
        {label}
      </Text>
      <IconButton
        icon="remove"
        label={`Diminuer ${label}`}
        size={40}
        background={colors.surfaceAlt}
        disabled={value <= min}
        onPress={() => onChange(Math.max(min, value - step))}
      />
      <Text variant="bodyStrong" style={{ minWidth: 72, textAlign: "center" }}>
        {display}
      </Text>
      <IconButton
        icon="add"
        label={`Augmenter ${label}`}
        size={40}
        background={colors.surfaceAlt}
        disabled={value >= max}
        onPress={() => onChange(Math.min(max, value + step))}
      />
    </View>
  );
}
