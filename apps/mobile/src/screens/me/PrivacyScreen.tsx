import React, { useState } from "react";
import { Platform, StyleSheet, Switch, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { useOwnProfile, useSetProfile } from "../../hooks/queries";
import { useTheme } from "../../theme";
import { Button, Card, LoadingState, Screen, Text, TopBar, showToast } from "../../ui";
import { getApproximateLocation } from "../../utils/location";

export default function PrivacyScreen() {
  const profile = useOwnProfile();
  const setProfile = useSetProfile();
  const { colors } = useTheme();
  const [busy, setBusy] = useState(false);

  if (!profile.data) {
    return (
      <Screen>
        <TopBar back title="Confidentialité" />
        <LoadingState />
      </Screen>
    );
  }
  const p = profile.data;

  const run = async (action: () => Promise<void>) => {
    setBusy(true);
    try {
      await action();
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  };

  const updateSettings = (isVisible: boolean, showDistance: boolean) =>
    run(async () => {
      setProfile(await profileApi.updateSettings(isVisible, showDistance));
    });

  const refreshLocation = () =>
    run(async () => {
      const result = await getApproximateLocation();
      if (result.kind === "ok") {
        setProfile(await profileApi.updateLocation(result.latitude, result.longitude, result.city));
        showToast("Position approximative mise à jour.", "success");
      } else {
        showToast(result.kind === "denied" ? "Localisation refusée dans les réglages." : "Position indisponible.", "error");
      }
    });

  const removeLocation = () =>
    run(async () => {
      setProfile(await profileApi.clearLocation());
      showToast("Position supprimée.", "success");
    });

  const toggleRow = (label: string, description: string, value: boolean, onChange: (v: boolean) => void, testID: string) => (
    <View style={styles.toggle}>
      <View style={styles.flex}>
        <Text weight="semibold">{label}</Text>
        <Text variant="label" tone="muted">
          {description}
        </Text>
      </View>
      <Switch
        value={value}
        onValueChange={onChange}
        disabled={busy}
        accessibilityLabel={label}
        trackColor={{ true: colors.primary, false: colors.borderStrong }}
        thumbColor={colors.surface}
        {...(Platform.OS === "web" ? { activeThumbColor: colors.surface } : null)}
        testID={testID}
      />
    </View>
  );

  return (
    <Screen scroll>
      <TopBar back title="Confidentialité" />
      <View style={styles.body}>
        <Card>
          {toggleRow(
            "Apparaître dans la découverte",
            "Désactivez pour faire une pause : plus de découverte ni de likes, mais vos matchs et conversations restent accessibles.",
            p.isVisible,
            (v) => updateSettings(v, p.showDistance),
            "privacy-visible"
          )}
          {toggleRow(
            "Afficher ma distance",
            "Les autres voient une distance arrondie, jamais votre position.",
            p.showDistance,
            (v) => updateSettings(p.isVisible, v),
            "privacy-distance"
          )}
        </Card>
        <Card>
          <Text weight="semibold">Position</Text>
          <Text variant="label" tone="muted">
            {p.hasLocation
              ? "Une position approximative (à environ 1 km près) est enregistrée. Elle sert uniquement à calculer les distances."
              : "Aucune position enregistrée : la distance n'est pas utilisée pour vous proposer des profils."}
          </Text>
          <Button
            label={p.hasLocation ? "Mettre à jour ma position" : "Utiliser ma position"}
            icon="location-outline"
            variant="secondary"
            onPress={refreshLocation}
            loading={busy}
          />
          {p.hasLocation ? <Button label="Supprimer ma position" variant="ghost" onPress={removeLocation} disabled={busy} /> : null}
        </Card>
        <Text variant="caption" tone="muted">
          Votre email et votre date de naissance ne sont jamais montrés. Les photos sont débarrassées de leurs métadonnées (dont la
          localisation) avant d’être enregistrées.
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: 16, paddingBottom: 16 },
  toggle: { flexDirection: "row", alignItems: "center", gap: 12 },
  flex: { flex: 1, gap: 2 }
});
