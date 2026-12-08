import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Chip, ChipGroup, Text } from "../ui";

type Props<T extends string> = {
  label: string;
  options: { value: T; label: string }[];
  selected: T[];
  onToggle: (value: T) => void;
  testIDPrefix?: string;
  hint?: string;
};

export function OptionGroup<T extends string>({ label, options, selected, onToggle, testIDPrefix, hint }: Props<T>) {
  const t = useTheme();
  return (
    <View style={{ gap: t.spacing.xs }}>
      <Text variant="label" tone="muted">
        {label}
      </Text>
      <ChipGroup>
        {options.map((o) => (
          <Chip
            key={o.value}
            label={o.label}
            selected={selected.includes(o.value)}
            onPress={() => onToggle(o.value)}
            testID={testIDPrefix ? `${testIDPrefix}-${o.value}` : undefined}
          />
        ))}
      </ChipGroup>
      {hint ? (
        <Text variant="caption" tone="subtle">
          {hint}
        </Text>
      ) : null}
    </View>
  );
}
