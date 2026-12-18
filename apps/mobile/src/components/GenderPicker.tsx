import React from "react";
import { StyleSheet, View } from "react-native";
import type { Gender } from "../api/types";
import { Chip, Text, spacing } from "../shared/ui";

const ALL: Gender[] = ["woman", "man", "nonbinary"];

type SingleProps = {
  label: string;
  labels: Record<Gender, string>;
  value: Gender | null;
  onChange: (g: Gender) => void;
  testIDPrefix: string;
};

export function GenderSelect({ label, labels, value, onChange, testIDPrefix }: SingleProps) {
  return (
    <View style={styles.wrap}>
      <Text tone="muted" variant="label">
        {label}
      </Text>
      <View accessibilityRole="radiogroup" style={styles.row}>
        {ALL.map((g) => (
          <Chip key={g} label={labels[g]} onPress={() => onChange(g)} selected={value === g} testID={`${testIDPrefix}-${g}`} />
        ))}
      </View>
    </View>
  );
}

type MultiProps = {
  label: string;
  labels: Record<Gender, string>;
  value: Gender[];
  onChange: (g: Gender[]) => void;
  testIDPrefix: string;
};

export function GenderMultiSelect({ label, labels, value, onChange, testIDPrefix }: MultiProps) {
  const toggle = (g: Gender) => {
    if (value.includes(g)) {
      if (value.length > 1) onChange(value.filter((v) => v !== g));
    } else {
      onChange([...value, g]);
    }
  };
  return (
    <View style={styles.wrap}>
      <Text tone="muted" variant="label">
        {label}
      </Text>
      <View style={styles.row}>
        {ALL.map((g) => (
          <Chip
            key={g}
            label={labels[g]}
            onPress={() => toggle(g)}
            selected={value.includes(g)}
            testID={`${testIDPrefix}-${g}`}
          />
        ))}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.sm },
  row: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm }
});
