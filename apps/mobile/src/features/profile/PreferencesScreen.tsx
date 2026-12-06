import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Gender, MyProfile } from "../../api/types";
import { keys, useMyProfile, useSaveProfile } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Chip, Header, LoadingState, Screen, Section, Text, showToast } from "../../ui";
import { MAX_AGE, MIN_AGE } from "../../utils/validation";
import { shareApproximateLocation } from "./location";
import { InterestedInPicker, Stepper } from "./ProfileFields";

type Props = NativeStackScreenProps<AppStackParamList, "Preferences">;

const DISTANCES = [5, 10, 25, 50, 100, 250, 500];

export function PreferencesScreen({ navigation }: Props) {
  const profile = useMyProfile().data?.profile;
  if (!profile) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  return <PreferencesForm profile={profile} onDone={() => navigation.goBack()} />;
}

function PreferencesForm({ profile, onDone }: { profile: MyProfile; onDone: () => void }) {
  const client = useQueryClient();
  const save = useSaveProfile();
  const [interestedIn, setInterestedIn] = useState<Gender[]>(profile.interestedIn);
  const [ageMin, setAgeMin] = useState(profile.ageMin);
  const [ageMax, setAgeMax] = useState(profile.ageMax);
  const [distance, setDistance] = useState(profile.maxDistanceKm);
  const [locating, setLocating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submit = async () => {
    if (interestedIn.length === 0) {
      setError("Choisissez au moins une option.");
      return;
    }
    try {
      await save.mutateAsync({
        firstName: profile.firstName,
        birthDate: profile.birthDate,
        gender: profile.gender,
        bio: profile.bio,
        jobTitle: profile.jobTitle,
        city: profile.city,
        lookingFor: profile.lookingFor,
        interests: profile.interests.map((i) => i.slug),
        interestedIn,
        ageMin,
        ageMax,
        maxDistanceKm: distance
      });
      showToast("Préférences enregistrées.", "success");
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  const updateLocation = async () => {
    setLocating(true);
    try {
      await shareApproximateLocation();
      await client.invalidateQueries({ queryKey: keys.myProfile });
      void client.invalidateQueries({ queryKey: keys.deck });
      showToast("Position mise à jour.", "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setLocating(false);
    }
  };

  const clearLocation = async () => {
    try {
      await profileApi.clearLocation();
      await client.invalidateQueries({ queryKey: keys.myProfile });
      void client.invalidateQueries({ queryKey: keys.deck });
      showToast("Position supprimée.", "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen scroll contentStyle={styles.content}>
      <View style={styles.headerWrap}>
        <Header title="Préférences" back />
      </View>
      <Text variant="heading">Je souhaite rencontrer</Text>
      <InterestedInPicker value={interestedIn} onChange={setInterestedIn} />

      <Text variant="heading">Âge</Text>
      <View>
        <Stepper label="Minimum" value={ageMin} min={MIN_AGE} max={ageMax} suffix=" ans" onChange={setAgeMin} />
        <Stepper label="Maximum" value={ageMax} min={ageMin} max={MAX_AGE} suffix=" ans" onChange={setAgeMax} />
      </View>

      <Text variant="heading">Distance maximale</Text>
      <View style={styles.chips}>
        {DISTANCES.map((d) => (
          <Chip key={d} label={`${d} km`} selected={distance === d} onPress={() => setDistance(d)} />
        ))}
      </View>

      <Section
        title="Position"
        footer="Position approximative (environ 1 km). Sans position, la distance n'est pas utilisée pour filtrer."
      >
        <View style={styles.locationBody}>
          <Text>{profile.hasLocation ? "📍 Position approximative enregistrée" : "Aucune position enregistrée"}</Text>
          <Button
            label={profile.hasLocation ? "Mettre à jour" : "Utiliser ma position"}
            variant="secondary"
            compact
            onPress={updateLocation}
            loading={locating}
          />
          {profile.hasLocation ? <Button label="Supprimer ma position" variant="ghost" compact onPress={clearLocation} /> : null}
        </View>
      </Section>

      {error ? <Text tone="danger">{error}</Text> : null}
      <Button testID="preferences-save" label="Enregistrer" onPress={submit} loading={save.isPending} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 640, width: "100%", alignSelf: "center" },
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  locationBody: { padding: spacing.md, gap: spacing.sm }
});
