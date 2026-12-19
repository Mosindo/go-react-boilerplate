import React, { useState } from "react";
import { Platform, StyleSheet, View } from "react-native";
import * as Location from "expo-location";
import { profileApi } from "../api/profile";
import { errorMessage } from "../api/errors";
import { keys } from "../hooks/queries";
import { useQueryClient } from "@tanstack/react-query";
import { radii, spacing, useTheme } from "../theme";
import { Button, Input, Text, showToast } from "../ui";

type Props = { hasLocation: boolean; city: string };

/**
 * Asks for the approximate position only when the user taps the button.
 * The server rounds coordinates to ~1 km and never shares them.
 */
export function LocationCard({ hasLocation, city }: Props) {
  const { colors } = useTheme();
  const client = useQueryClient();
  const [busy, setBusy] = useState(false);
  const [manualCity, setManualCity] = useState(city);

  const save = async (task: () => Promise<unknown>, success: string) => {
    setBusy(true);
    try {
      const profile = await task();
      client.setQueryData(keys.profile, profile);
      void client.invalidateQueries({ queryKey: keys.discovery });
      showToast(success, "success");
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setBusy(false);
    }
  };

  const locate = async () => {
    const permission = await Location.requestForegroundPermissionsAsync();
    if (!permission.granted) {
      showToast("Localisation refusée. Vous pouvez saisir votre ville à la place.", "error");
      return;
    }
    setBusy(true);
    try {
      const pos = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
      let detectedCity: string | undefined;
      if (Platform.OS !== "web") {
        try {
          const [place] = await Location.reverseGeocodeAsync(pos.coords);
          detectedCity = place?.city ?? place?.subregion ?? undefined;
        } catch {
          detectedCity = undefined;
        }
      }
      await save(
        () =>
          profileApi.setLocation(
            pos.coords.latitude,
            pos.coords.longitude,
            detectedCity ?? (manualCity.trim() || undefined)
          ),
        "Position approximative enregistrée"
      );
    } catch {
      showToast("Impossible d'obtenir votre position.", "error");
      setBusy(false);
    }
  };

  return (
    <View style={[styles.card, { backgroundColor: colors.surface, borderColor: colors.border }]}>
      <Text variant="label">{hasLocation ? "Position approximative activée" : "Position désactivée"}</Text>
      <Text variant="caption" tone="muted">
        Elle sert uniquement à calculer une distance arrondie. Votre position exacte n&apos;est jamais affichée.
      </Text>
      <Button
        label={hasLocation ? "Mettre à jour ma position" : "Utiliser ma position"}
        icon="navigate-outline"
        variant="secondary"
        size="md"
        loading={busy}
        onPress={locate}
      />
      {hasLocation ? (
        <Button
          label="Effacer ma position"
          variant="ghost"
          size="md"
          disabled={busy}
          onPress={() => save(profileApi.clearLocation, "Position effacée")}
        />
      ) : null}
      <Input
        label="Ville affichée (facultatif)"
        value={manualCity}
        onChangeText={setManualCity}
        maxLength={80}
        placeholder="Ex. Lyon"
        onEndEditing={() => {
          if (manualCity.trim() !== city) {
            void save(() => profileApi.update({ city: manualCity }), "Ville enregistrée");
          }
        }}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  card: { borderWidth: 1, borderRadius: radii.lg, padding: spacing.md, gap: spacing.sm }
});
