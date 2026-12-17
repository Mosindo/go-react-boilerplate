import React from "react";
import { View } from "react-native";
import type { Gender, Interest, Preferences, RelationshipGoal } from "../../api/types";
import { GENDERS, GOALS, genderLabels, goalLabels, interestedInLabels } from "../../lib/labels";
import { useTheme } from "../../theme/ThemeProvider";
import { Chip, LoadingState, Stepper, Text, TextField } from "../../ui";

export type AboutDraft = {
  firstName: string;
  gender: Gender | null;
  bio: string;
  jobTitle: string;
  height: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  interests: string[];
};

function Group({ title, children, hint }: { title: string; children: React.ReactNode; hint?: string }) {
  const { spacing } = useTheme();
  return (
    <View style={{ gap: spacing.xs }}>
      <Text variant="label" tone="muted">
        {title}
      </Text>
      {children}
      {hint ? (
        <Text variant="caption" tone="subtle">
          {hint}
        </Text>
      ) : null}
    </View>
  );
}

function Wrap({ children }: { children: React.ReactNode }) {
  return <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>{children}</View>;
}

export function GenderPicker({ value, onChange }: { value: Gender | null; onChange: (g: Gender) => void }) {
  return (
    <Group title="Je suis">
      <Wrap>
        {GENDERS.map((g) => (
          <Chip key={g} testID={`gender-${g}`} label={genderLabels[g]} selected={value === g} onPress={() => onChange(g)} />
        ))}
      </Wrap>
    </Group>
  );
}

export function AboutFields({ draft, onChange }: { draft: AboutDraft; onChange: (patch: Partial<AboutDraft>) => void }) {
  const { spacing } = useTheme();
  return (
    <View style={{ gap: spacing.lg }}>
      <TextField
        label="Ta bio"
        testID="profile-bio"
        value={draft.bio}
        onChangeText={(bio) => onChange({ bio })}
        multiline
        maxLength={500}
        counter
        placeholder="Ce qui te fait vibrer, ce que tu cherches, une anecdote…"
      />
      <TextField label="Métier (facultatif)" value={draft.jobTitle} onChangeText={(jobTitle) => onChange({ jobTitle })} maxLength={80} />
      <TextField
        label="Taille en cm (facultatif)"
        value={draft.height}
        onChangeText={(height) => onChange({ height: height.replace(/[^0-9]/g, "").slice(0, 3) })}
        keyboardType="number-pad"
        maxLength={3}
      />
      <TextField
        label="Ville affichée (facultatif)"
        value={draft.city}
        onChangeText={(city) => onChange({ city })}
        maxLength={80}
        hint="Seule une distance approximative est montrée aux autres."
      />
      <Group title="Ce que je cherche">
        <Wrap>
          {GOALS.map((g) => (
            <Chip key={g} label={goalLabels[g]} selected={draft.relationshipGoal === g} onPress={() => onChange({ relationshipGoal: g })} />
          ))}
        </Wrap>
      </Group>
    </View>
  );
}

export function InterestsPicker({ catalog, selected, onChange }: { catalog: Interest[] | undefined; selected: string[]; onChange: (slugs: string[]) => void }) {
  if (!catalog) {
    return <LoadingState />;
  }
  const toggle = (slug: string) => onChange(selected.includes(slug) ? selected.filter((s) => s !== slug) : [...selected, slug]);
  return (
    <Group title={`Centres d'intérêt (${selected.length}/10)`} hint="Ils aident à trouver des points communs.">
      <Wrap>
        {catalog.map((i) => (
          <Chip
            key={i.slug}
            testID={`interest-${i.slug}`}
            label={i.label}
            selected={selected.includes(i.slug)}
            disabled={!selected.includes(i.slug) && selected.length >= 10}
            onPress={() => toggle(i.slug)}
          />
        ))}
      </Wrap>
    </Group>
  );
}

export function PreferencesFields({ value, onChange }: { value: Preferences; onChange: (p: Preferences) => void }) {
  const { spacing } = useTheme();
  const toggle = (g: Gender) => {
    const next = value.interestedIn.includes(g) ? value.interestedIn.filter((x) => x !== g) : [...value.interestedIn, g];
    onChange({ ...value, interestedIn: next });
  };
  return (
    <View style={{ gap: spacing.lg }}>
      <Group title="Je souhaite rencontrer" hint={value.interestedIn.length === 0 ? "Choisis au moins une option." : undefined}>
        <Wrap>
          {GENDERS.map((g) => (
            <Chip key={g} testID={`interested-${g}`} label={interestedInLabels[g]} selected={value.interestedIn.includes(g)} onPress={() => toggle(g)} />
          ))}
        </Wrap>
      </Group>
      <View style={{ gap: spacing.xs }}>
        <Stepper label="Âge minimum" value={value.ageMin} min={18} max={value.ageMax} onChange={(ageMin) => onChange({ ...value, ageMin })} />
        <Stepper label="Âge maximum" value={value.ageMax} min={value.ageMin} max={99} onChange={(ageMax) => onChange({ ...value, ageMax })} />
        <Stepper
          label="Distance max."
          value={value.maxDistanceKm}
          min={5}
          max={300}
          step={5}
          format={(v) => `${v} km`}
          onChange={(maxDistanceKm) => onChange({ ...value, maxDistanceKm })}
        />
      </View>
    </View>
  );
}

export function draftToInput(draft: AboutDraft, birthdate: string) {
  const height = draft.height ? Number(draft.height) : null;
  return {
    firstName: draft.firstName.trim(),
    birthdate,
    gender: draft.gender ?? "woman",
    bio: draft.bio.trim(),
    jobTitle: draft.jobTitle.trim(),
    heightCm: height && height >= 120 && height <= 230 ? height : null,
    relationshipGoal: draft.relationshipGoal,
    city: draft.city.trim(),
    interests: draft.interests
  };
}
