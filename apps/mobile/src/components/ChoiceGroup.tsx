import React from "react";
import { StyleSheet, View } from "react-native";
import { spacing } from "../theme/tokens";
import { Chip, Text } from "../ui";

type Option<T extends string> = { value: T; label: string };

type Props<T extends string> = {
  label?: string;
  options: readonly Option<T>[];
  selected: readonly T[];
  onToggle: (value: T) => void;
  hint?: string;
  testIDPrefix?: string;
};

/** A wrap of selectable chips, used for single or multiple choice. */
export function ChoiceGroup<T extends string>({ label, options, selected, onToggle, hint, testIDPrefix }: Props<T>) {
  return (
    <View style={styles.wrap}>
      {label ? (
        <Text variant="label" tone="muted">
          {label}
        </Text>
      ) : null}
      <View style={styles.row}>
        {options.map((o) => (
          <Chip
            key={o.value}
            label={o.label}
            selected={selected.includes(o.value)}
            onPress={() => onToggle(o.value)}
            testID={testIDPrefix ? `${testIDPrefix}-${o.value}` : undefined}
          />
        ))}
      </View>
      {hint ? (
        <Text variant="caption" tone="subtle">
          {hint}
        </Text>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.xs },
  row: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
