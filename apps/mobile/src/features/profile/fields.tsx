import React, { useRef } from "react";
import { TextInput, View } from "react-native";
import type { Gender, Interest, RelationshipGoal } from "../../api/types";
import { genderLabels, genders, goalLabels, goals, meetLabels } from "../../lib/labels";
import { useTheme } from "../../theme";
import { Chip, Text, TextField } from "../../ui";

export const MAX_INTERESTS = 10;

function Group({ label, hint, children }: { label: string; hint?: string; children: React.ReactNode }) {
  const { spacing } = useTheme();
  return (
    <View style={{ gap: spacing.xs }}>
      <Text tone="muted" variant="label">
        {label}
      </Text>
      {hint ? (
        <Text tone="subtle" variant="caption">
          {hint}
        </Text>
      ) : null}
      <View accessibilityRole="radiogroup" style={{ flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }}>
        {children}
      </View>
    </View>
  );
}

export function GenderField({ value, onChange }: { value: Gender | null; onChange: (g: Gender) => void }) {
  return (
    <Group label="Je suis">
      {genders.map((g) => (
        <Chip key={g} label={genderLabels[g]} onPress={() => onChange(g)} selected={value === g} />
      ))}
    </Group>
  );
}

export function InterestedInField({ value, onChange }: { value: Gender[]; onChange: (g: Gender[]) => void }) {
  const toggle = (g: Gender) => onChange(value.includes(g) ? value.filter((v) => v !== g) : [...value, g]);
  return (
    <Group hint="Plusieurs choix possibles." label="Je souhaite rencontrer">
      {genders.map((g) => (
        <Chip key={g} label={meetLabels[g]} onPress={() => toggle(g)} selected={value.includes(g)} />
      ))}
    </Group>
  );
}

export function GoalField({ value, onChange }: { value: RelationshipGoal; onChange: (g: RelationshipGoal) => void }) {
  return (
    <Group label="Ce que je recherche">
      {goals.map((g) => (
        <Chip key={g} label={goalLabels[g]} onPress={() => onChange(g)} selected={value === g} />
      ))}
    </Group>
  );
}

export function InterestsField({ catalog, value, onChange }: { catalog: Interest[]; value: string[]; onChange: (v: string[]) => void }) {
  const full = value.length >= MAX_INTERESTS;
  const toggle = (slug: string) => onChange(value.includes(slug) ? value.filter((v) => v !== slug) : full ? value : [...value, slug]);
  return (
    <Group hint={`${value.length}/${MAX_INTERESTS} sélectionnés`} label="Centres d'intérêt">
      {catalog.map((interest) => (
        <Chip
          disabled={full && !value.includes(interest.slug)}
          key={interest.slug}
          label={interest.label}
          onPress={() => toggle(interest.slug)}
          selected={value.includes(interest.slug)}
        />
      ))}
    </Group>
  );
}

export type BirthdateParts = { day: string; month: string; year: string };

export function BirthdateField({ value, onChange, error, locked }: { value: BirthdateParts; onChange: (v: BirthdateParts) => void; error?: string | null; locked?: boolean }) {
  const { spacing } = useTheme();
  const monthRef = useRef<TextInput>(null);
  const yearRef = useRef<TextInput>(null);
  const digits = (s: string) => s.replace(/\D/g, "");
  return (
    <View style={{ gap: 6 }}>
      <View style={{ flexDirection: "row", gap: spacing.xs }}>
        <View style={{ flex: 1 }}>
          <TextField
            editable={!locked}
            inputMode="numeric"
            keyboardType="number-pad"
            label="Jour"
            maxLength={2}
            onChangeText={(t) => {
              onChange({ ...value, day: digits(t) });
              if (digits(t).length === 2) {
                monthRef.current?.focus();
              }
            }}
            placeholder="JJ"
            testID="birth-day"
            value={value.day}
          />
        </View>
        <View style={{ flex: 1 }}>
          <TextField
            editable={!locked}
            inputMode="numeric"
            keyboardType="number-pad"
            label="Mois"
            maxLength={2}
            onChangeText={(t) => {
              onChange({ ...value, month: digits(t) });
              if (digits(t).length === 2) {
                yearRef.current?.focus();
              }
            }}
            placeholder="MM"
            ref={monthRef}
            testID="birth-month"
            value={value.month}
          />
        </View>
        <View style={{ flex: 1.4 }}>
          <TextField
            editable={!locked}
            inputMode="numeric"
            keyboardType="number-pad"
            label="Année"
            maxLength={4}
            onChangeText={(t) => onChange({ ...value, year: digits(t) })}
            placeholder="AAAA"
            ref={yearRef}
            testID="birth-year"
            value={value.year}
          />
        </View>
      </View>
      {error ? (
        <Text tone="danger" variant="caption">
          {error}
        </Text>
      ) : (
        <Text tone="subtle" variant="caption">
          {locked ? "La date de naissance ne peut plus être modifiée." : "Seul votre âge sera visible. Elle ne pourra plus être modifiée ensuite."}
        </Text>
      )}
    </View>
  );
}

export function partsFromIso(iso: string | undefined): BirthdateParts {
  if (!iso) {
    return { day: "", month: "", year: "" };
  }
  const [year, month, day] = iso.split("-");
  return { day, month, year };
}
