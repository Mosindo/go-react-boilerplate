import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/dating";
import { GENDERS, type Gender, type MyProfile, type Preferences } from "../../api/types";
import { queryKeys } from "../../lib/queryClient";
import { Button, Card, Chip, FormField, Notice, Stepper, Text, ToggleRow, spacing } from "../../shared/ui";

const INTEREST_LABELS: Record<Gender, string> = {
  woman: "Des femmes",
  man: "Des hommes",
  nonbinary: "Des personnes non-binaires"
};

type PreferencesFormProps = {
  initial: Preferences;
  submitLabel: string;
  showPrivacy?: boolean;
  onSaved?: () => void;
};

export function PreferencesForm({ initial, onSaved, showPrivacy = false, submitLabel }: PreferencesFormProps) {
  const queryClient = useQueryClient();
  const [prefs, setPrefs] = useState<Preferences>(initial);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);

  const update = (patch: Partial<Preferences>) => {
    setSaved(false);
    setPrefs((current) => ({ ...current, ...patch }));
  };

  const toggleGender = (gender: Gender) => {
    const next = prefs.interestedIn.includes(gender)
      ? prefs.interestedIn.filter((g) => g !== gender)
      : [...prefs.interestedIn, gender];
    update({ interestedIn: next });
  };

  const save = async () => {
    if (prefs.interestedIn.length === 0) {
      setError("Choisissez au moins une préférence.");
      return;
    }
    setError(null);
    setSaving(true);
    try {
      const next = await profileApi.savePreferences(prefs);
      queryClient.setQueryData<MyProfile>(queryKeys.myProfile, (data) => (data ? { ...data, preferences: next } : data));
      queryClient.removeQueries({ queryKey: queryKeys.discovery });
      setSaved(true);
      onSaved?.();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <View style={styles.form}>
      <FormField label="Je souhaite rencontrer">
        <View style={styles.chips}>
          {GENDERS.map((g) => (
            <Chip key={g} label={INTEREST_LABELS[g]} onPress={() => toggleGender(g)} selected={prefs.interestedIn.includes(g)} testID={`pref-gender-${g}`} />
          ))}
        </View>
      </FormField>

      <Card style={styles.card}>
        <Stepper label="Âge minimum" max={prefs.maxAge} min={18} onChange={(minAge) => update({ minAge })} testID="pref-min-age" value={prefs.minAge} />
        <Stepper label="Âge maximum" max={99} min={prefs.minAge} onChange={(maxAge) => update({ maxAge })} testID="pref-max-age" value={prefs.maxAge} />
        <Stepper label="Distance maximum" max={500} min={5} onChange={(maxDistanceKm) => update({ maxDistanceKm })} step={5} testID="pref-distance" unit="km" value={prefs.maxDistanceKm} />
      </Card>

      {showPrivacy ? (
        <Card style={styles.card}>
          <Text variant="label" tone="muted" weight="bold">
            CONFIDENTIALITÉ
          </Text>
          <ToggleRow
            description="Désactivez pour faire une pause : votre profil n'apparaîtra plus dans la découverte. Vos matchs restent actifs."
            label="Apparaître dans la découverte"
            onChange={(discoverable) => update({ discoverable })}
            testID="pref-discoverable"
            value={prefs.discoverable}
          />
          <ToggleRow
            description="La distance affichée est toujours approximative. Votre position exacte n'est jamais partagée."
            label="Afficher ma distance"
            onChange={(showDistance) => update({ showDistance })}
            value={prefs.showDistance}
          />
          <ToggleRow
            description="Si désactivé, vos matchs ne voient pas quand vous avez lu leurs messages."
            label="Confirmations de lecture"
            onChange={(readReceipts) => update({ readReceipts })}
            value={prefs.readReceipts}
          />
        </Card>
      ) : null}

      {error ? <Notice title={error} tone="danger" /> : null}
      {saved && !onSaved ? <Notice title="Préférences enregistrées." tone="success" /> : null}
      <Button fullWidth label={submitLabel} loading={saving} onPress={save} size="lg" testID="preferences-submit" />
    </View>
  );
}

const styles = StyleSheet.create({
  form: {
    gap: spacing.lg
  },
  chips: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: spacing.sm
  },
  card: {
    gap: spacing.md
  }
});
