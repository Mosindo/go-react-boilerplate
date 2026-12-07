import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { profileApi } from "../../api/endpoints";
import type { Gender, MyProfile, Preferences } from "../../api/types";
import { AgeRange, DistanceStepper, InterestedInPicker } from "../../components/Pickers";
import { errorMessage } from "../../lib/errors";
import { getCoarseLocation } from "../../lib/location";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient } from "../../state/AuthProvider";
import { keys, useMyProfile, usePreferences } from "../../state/queries";
import { showToast } from "../../state/toast";
import { Banner, Button, Card, Header, Loading, Screen, Text, ToggleRow } from "../../ui";

export function PreferencesScreen({ navigation }: RootScreenProps<"Preferences">) {
  const prefs = usePreferences();
  if (!prefs.data) {
    return (
      <Screen>
        <Header onBack={navigation.goBack} title="Préférences" />
        <Loading />
      </Screen>
    );
  }
  return <Form initial={prefs.data} onDone={navigation.goBack} />;
}

function Form({ initial, onDone }: { initial: Preferences; onDone: () => void }) {
  const profile = useMyProfile();
  const [interestedIn, setInterestedIn] = useState<Gender[]>(initial.interestedIn);
  const [ages, setAges] = useState({ min: initial.minAge, max: initial.maxAge });
  const [distance, setDistance] = useState(initial.maxDistanceKm);
  const [notifyMatches, setNotifyMatches] = useState(initial.notifyMatches);
  const [notifyMessages, setNotifyMessages] = useState(initial.notifyMessages);

  const save = useMutation({
    mutationFn: () =>
      profileApi.savePreferences({
        interestedIn,
        minAge: ages.min,
        maxAge: ages.max,
        maxDistanceKm: distance,
        notifyMatches,
        notifyMessages
      }),
    onSuccess: (p) => {
      queryClient.setQueryData(keys.preferences, p);
      showToast("Préférences enregistrées.", { tone: "success" });
      onDone();
    }
  });

  const location = useMutation({
    mutationFn: async (enable: boolean) => {
      if (!enable) {
        await profileApi.clearLocation();
        return "cleared" as const;
      }
      const loc = await getCoarseLocation();
      if (loc === "denied" || loc === "unavailable") return loc;
      await profileApi.setLocation(loc.latitude, loc.longitude);
      return "updated" as const;
    },
    onSuccess: (result) => {
      if (result === "denied") showToast("Autorisez la localisation dans les réglages du téléphone.", { tone: "error" });
      else if (result === "unavailable") showToast("Position indisponible pour le moment.", { tone: "error" });
      else {
        queryClient.setQueryData<MyProfile | null>(keys.profile, (p) => (p ? { ...p, hasLocation: result === "updated" } : p));
        showToast(result === "updated" ? "Position mise à jour (arrondie à ~1 km)." : "Position supprimée.", { tone: "success" });
      }
    },
    onError: (e) => showToast(errorMessage(e), { tone: "error" })
  });

  return (
    <Screen scroll>
      <Header onBack={onDone} title="Préférences" />
      <View style={styles.form}>
        {save.error ? <Banner message={errorMessage(save.error)} /> : null}
        <Text variant="heading">Je souhaite rencontrer</Text>
        <InterestedInPicker value={interestedIn} onChange={setInterestedIn} />
        <AgeRange min={ages.min} max={ages.max} onChange={(min, max) => setAges({ min, max })} />
        <DistanceStepper value={distance} onChange={setDistance} />

        <Text variant="heading">Localisation</Text>
        <Card style={{ gap: 10 }}>
          <Text tone="muted">
            {profile.data?.hasLocation
              ? "Votre position approximative (~1 km) est utilisée pour calculer les distances."
              : "Sans position, la distance n'est pas prise en compte et n'est pas affichée."}
          </Text>
          <Button
            label={profile.data?.hasLocation ? "Mettre à jour ma position" : "Activer la localisation"}
            icon="locate-outline"
            variant="secondary"
            size="md"
            loading={location.isPending}
            onPress={() => location.mutate(true)}
          />
          {profile.data?.hasLocation ? (
            <Button label="Supprimer ma position" variant="ghost" size="md" onPress={() => location.mutate(false)} />
          ) : null}
        </Card>

        <Text variant="heading">Notifications</Text>
        <Card>
          <ToggleRow label="Nouveaux matchs" value={notifyMatches} onChange={setNotifyMatches} />
          <ToggleRow label="Nouveaux messages" value={notifyMessages} onChange={setNotifyMessages} />
        </Card>

        <Button
          label="Enregistrer"
          loading={save.isPending}
          disabled={interestedIn.length === 0}
          onPress={() => save.mutate()}
          testID="preferences-save"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingTop: 8, maxWidth: 560, width: "100%", alignSelf: "center" }
});
