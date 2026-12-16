import React, { useEffect, useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Preferences } from "../../api/types";
import type { RootScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Header, Loading, Screen, Stepper, Text, showToast } from "../../ui";
import { InterestedInField } from "./fields";
import { useOwnProfile, useSavePreferences } from "./hooks";

export function PreferencesScreen({ navigation }: RootScreenProps<"Preferences">) {
  const { spacing } = useTheme();
  const profile = useOwnProfile();
  const save = useSavePreferences();
  const [prefs, setPrefs] = useState<Preferences | null>(null);

  useEffect(() => {
    if (profile.data && !prefs) {
      setPrefs(profile.data.preferences);
    }
  }, [prefs, profile.data]);

  if (!prefs) {
    return <Loading />;
  }

  const submit = async () => {
    if (prefs.interestedIn.length === 0) {
      showToast("Choisissez qui vous souhaitez rencontrer.", "error");
      return;
    }
    try {
      await save.mutateAsync(prefs);
      showToast("Préférences enregistrées.", "success");
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen footer={<Button label="Enregistrer" loading={save.isPending} onPress={submit} />} scroll>
      <Header onBack={() => navigation.goBack()} title="Préférences de rencontre" />
      <View style={{ gap: spacing.lg, maxWidth: 640, width: "100%", alignSelf: "center" }}>
        <InterestedInField onChange={(interestedIn) => setPrefs({ ...prefs, interestedIn })} value={prefs.interestedIn} />
        <View style={{ gap: spacing.xs }}>
          <Text tone="muted" variant="label">
            Tranche d’âge
          </Text>
          <Stepper label="Âge minimum" max={prefs.ageMax} min={18} onChange={(ageMin) => setPrefs({ ...prefs, ageMin })} unit="ans" value={prefs.ageMin} />
          <Stepper label="Âge maximum" max={99} min={prefs.ageMin} onChange={(ageMax) => setPrefs({ ...prefs, ageMax })} unit="ans" value={prefs.ageMax} />
        </View>
        <View style={{ gap: spacing.xs }}>
          <Text tone="muted" variant="label">
            Distance maximale
          </Text>
          <Stepper label="Distance" max={500} min={1} onChange={(maxDistanceKm) => setPrefs({ ...prefs, maxDistanceKm })} step={prefs.maxDistanceKm >= 50 ? 10 : 5} unit="km" value={prefs.maxDistanceKm} />
          <Text tone="subtle" variant="caption">
            Les préférences sont réciproques : vous voyez les personnes qui correspondent à vos critères et dont vous correspondez aux leurs.
          </Text>
        </View>
      </View>
    </Screen>
  );
}
