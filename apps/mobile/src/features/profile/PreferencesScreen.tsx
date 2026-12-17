import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Preferences } from "../../api/types";
import { useMe, useSetMe } from "../../hooks/queries";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Card, Header, ListRow, Screen, Text, toast } from "../../ui";
import { PreferencesFields } from "./fields";
import { useLocationUpdate } from "./useLocation";

export function PreferencesScreen({ navigation }: AppScreenProps<"Preferences">) {
  const { spacing } = useTheme();
  const me = useMe();
  const setMe = useSetMe();
  const location = useLocationUpdate((next) => {
    setMe(next);
    toast("Position mise à jour.", "success");
  });
  const [prefs, setPrefs] = useState<Preferences>(me.data?.preferences ?? { interestedIn: ["woman", "man"], ageMin: 18, ageMax: 45, maxDistanceKm: 50 });
  const [busy, setBusy] = useState(false);

  const save = async () => {
    if (prefs.interestedIn.length === 0) {
      toast("Choisis au moins une option.", "error");
      return;
    }
    setBusy(true);
    try {
      setMe(await profileApi.updatePreferences(prefs));
      toast("Critères enregistrés.", "success");
      navigation.goBack();
    } catch (e) {
      toast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen scroll footer={<Button label="Enregistrer" loading={busy} onPress={save} />}>
      <Header title="Mes critères" onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.xl, paddingTop: spacing.sm }}>
        <PreferencesFields value={prefs} onChange={setPrefs} />
        <Card title="Localisation">
          <Text tone="muted">{me.data?.profile?.city ? `Actuellement : ${me.data.profile.city}` : "Position enregistrée."}</Text>
          <ListRow icon="navigate-outline" label={location.busy ? "Localisation…" : "Mettre à jour ma position"} onPress={() => void location.update()} />
        </Card>
      </View>
    </Screen>
  );
}
