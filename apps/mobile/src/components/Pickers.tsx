import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { Gender, Interest } from "../api/types";
import { genderLabels, interestedInLabels } from "../lib/format";
import { MAX_INTERESTS } from "../lib/validation";
import { radii, spacing, useTheme } from "../theme";
import { Chip, IconButton, Text } from "../ui";

const genders: Gender[] = ["woman", "man", "nonbinary"];

function OptionRow({
  label,
  selected,
  onPress,
  multi
}: {
  label: string;
  selected: boolean;
  onPress: () => void;
  multi?: boolean;
}) {
  const { colors } = useTheme();
  return (
    <Pressable
      accessibilityRole={multi ? "checkbox" : "radio"}
      accessibilityState={{ checked: selected }}
      aria-checked={selected}
      accessibilityLabel={label}
      onPress={onPress}
      style={[
        styles.option,
        {
          borderColor: selected ? colors.primary : colors.border,
          backgroundColor: selected ? colors.primarySoft : colors.surface
        }
      ]}
    >
      <Text style={{ fontWeight: selected ? "700" : "500" }}>{label}</Text>
      <Ionicons
        name={selected ? (multi ? "checkbox" : "radio-button-on") : multi ? "square-outline" : "radio-button-off"}
        size={22}
        color={selected ? colors.primary : colors.textSubtle}
      />
    </Pressable>
  );
}

export function GenderPicker({ value, onChange }: { value: Gender | null; onChange: (g: Gender) => void }) {
  return (
    <View style={styles.list}>
      {genders.map((g) => (
        <OptionRow key={g} label={genderLabels[g]} selected={value === g} onPress={() => onChange(g)} />
      ))}
    </View>
  );
}

export function InterestedInPicker({ value, onChange }: { value: Gender[]; onChange: (g: Gender[]) => void }) {
  const toggle = (g: Gender) => onChange(value.includes(g) ? value.filter((v) => v !== g) : [...value, g]);
  return (
    <View style={styles.list}>
      {genders.map((g) => (
        <OptionRow key={g} multi label={interestedInLabels[g]} selected={value.includes(g)} onPress={() => toggle(g)} />
      ))}
    </View>
  );
}

export function InterestPicker({
  catalog,
  value,
  onChange
}: {
  catalog: Interest[];
  value: number[];
  onChange: (ids: number[]) => void;
}) {
  const full = value.length >= MAX_INTERESTS;
  return (
    <View style={styles.chips}>
      {catalog.map((i) => {
        const selected = value.includes(i.id);
        return (
          <Chip
            key={i.id}
            label={i.label}
            selected={selected}
            disabled={full && !selected}
            onPress={() => onChange(selected ? value.filter((v) => v !== i.id) : [...value, i.id])}
          />
        );
      })}
    </View>
  );
}

export function Stepper({
  label,
  value,
  min,
  max,
  step = 1,
  unit,
  onChange
}: {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  unit?: string;
  onChange: (v: number) => void;
}) {
  const { colors } = useTheme();
  return (
    <View style={[styles.stepper, { borderColor: colors.border, backgroundColor: colors.surface }]}>
      <Text style={styles.flex}>{label}</Text>
      <IconButton
        icon="remove"
        label={`Diminuer ${label}`}
        size={38}
        background={colors.surfaceMuted}
        disabled={value <= min}
        onPress={() => onChange(Math.max(min, value - step))}
      />
      <Text variant="heading" style={styles.value} accessibilityLiveRegion="polite">
        {value}
        {unit ? ` ${unit}` : ""}
      </Text>
      <IconButton
        icon="add"
        label={`Augmenter ${label}`}
        size={38}
        background={colors.surfaceMuted}
        disabled={value >= max}
        onPress={() => onChange(Math.min(max, value + step))}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  list: { gap: spacing.sm },
  option: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    borderWidth: 1.5,
    borderRadius: radii.md,
    paddingHorizontal: spacing.md,
    minHeight: 56
  },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  stepper: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    borderWidth: 1,
    borderRadius: radii.md,
    paddingHorizontal: spacing.md,
    minHeight: 60
  },
  value: { minWidth: 72, textAlign: "center" }
});
