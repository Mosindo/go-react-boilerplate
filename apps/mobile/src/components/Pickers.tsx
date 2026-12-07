import React from "react";
import { StyleSheet, View } from "react-native";
import type { Gender, Interest, RelationshipGoal } from "../api/types";
import { genderLabels, goalLabels, interestedInLabels } from "../lib/format";
import { Chip, Stepper, Text } from "../ui";

const genders: Gender[] = ["woman", "man", "nonbinary"];
const goals: RelationshipGoal[] = ["long_term", "short_term", "friendship", "unsure"];

export function GenderPicker({ value, onChange }: { value: Gender | null; onChange: (g: Gender) => void }) {
  return (
    <View style={styles.wrap} accessibilityRole="radiogroup">
      {genders.map((g) => (
        <Chip key={g} testID={`gender-${g}`} label={genderLabels[g]} selected={value === g} onPress={() => onChange(g)} />
      ))}
    </View>
  );
}

export function InterestedInPicker({ value, onChange }: { value: Gender[]; onChange: (g: Gender[]) => void }) {
  const toggle = (g: Gender) => onChange(value.includes(g) ? value.filter((x) => x !== g) : [...value, g]);
  return (
    <View style={styles.wrap}>
      {genders.map((g) => (
        <Chip key={g} testID={`interested-${g}`} label={interestedInLabels[g]} selected={value.includes(g)} onPress={() => toggle(g)} />
      ))}
    </View>
  );
}

export function GoalPicker({ value, onChange }: { value: RelationshipGoal; onChange: (g: RelationshipGoal) => void }) {
  return (
    <View style={styles.wrap} accessibilityRole="radiogroup">
      {goals.map((g) => (
        <Chip key={g} label={goalLabels[g]} selected={value === g} onPress={() => onChange(g)} />
      ))}
    </View>
  );
}

export const MAX_INTERESTS = 10;

export function InterestPicker({ all, value, onChange }: { all: Interest[]; value: number[]; onChange: (ids: number[]) => void }) {
  const toggle = (id: number) => {
    if (value.includes(id)) onChange(value.filter((x) => x !== id));
    else if (value.length < MAX_INTERESTS) onChange([...value, id]);
  };
  return (
    <View style={styles.block}>
      <Text variant="caption" tone="muted">
        {value.length}/{MAX_INTERESTS} sélectionnés
      </Text>
      <View style={styles.wrap}>
        {all.map((i) => (
          <Chip key={i.id} testID={`interest-${i.slug}`} label={i.label} selected={value.includes(i.id)} onPress={() => toggle(i.id)} />
        ))}
      </View>
    </View>
  );
}

export function AgeRange({ min, max, onChange }: { min: number; max: number; onChange: (min: number, max: number) => void }) {
  return (
    <View style={styles.block}>
      <Stepper label="Âge minimum" value={min} min={18} max={max} onChange={(v) => onChange(v, max)} />
      <Stepper label="Âge maximum" value={max} min={min} max={99} onChange={(v) => onChange(min, v)} />
    </View>
  );
}

export function DistanceStepper({ value, onChange }: { value: number; onChange: (v: number) => void }) {
  const step = value < 20 ? 1 : value < 100 ? 5 : 25;
  return <Stepper label="Distance maximale" value={value} min={1} max={500} step={step} unit="km" onChange={onChange} />;
}

const styles = StyleSheet.create({
  wrap: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  block: { gap: 10 }
});
