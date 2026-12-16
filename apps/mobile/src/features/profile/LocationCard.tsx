import React, { useState } from "react";
import { Platform, View } from "react-native";
import * as Location from "expo-location";
import { errorMessage } from "../../api/client";
import type { OwnProfile } from "../../api/types";
import { useTheme } from "../../theme";
import { Button, Text, TextField, showToast } from "../../ui";
import { useSaveLocation } from "./hooks";

/**
 * Location is requested only when the person taps the button (foreground,
 * low accuracy). The server snaps it to a ~1 km grid and only ever shows an
 * approximate distance to others.
 */
export function LocationCard({ profile, onSaved }: { profile: OwnProfile | undefined; onSaved?: () => void }) {
  const { spacing } = useTheme();
  const save = useSaveLocation();
  const [city, setCity] = useState(profile?.city ?? "");
  const [locating, setLocating] = useState(false);

  const useMyPosition = async () => {
    setLocating(true);
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (permission.status !== "granted") {
        showToast("Autorisation refusée : vous pouvez l'activer plus tard dans les réglages.", "error");
        return;
      }
      const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
      let detectedCity = city.trim();
      if (!detectedCity && Platform.OS !== "web") {
        try {
          const [place] = await Location.reverseGeocodeAsync(position.coords);
          detectedCity = place?.city ?? place?.subregion ?? "";
        } catch {
          // Reverse geocoding is optional.
        }
      }
      await save.mutateAsync({ latitude: position.coords.latitude, longitude: position.coords.longitude, city: detectedCity });
      setCity(detectedCity);
      showToast("Position mise à jour.", "success");
      onSaved?.();
    } catch (e) {
      showToast(errorMessage(e, "Impossible de récupérer votre position."), "error");
    } finally {
      setLocating(false);
    }
  };

  const saveCity = async () => {
    try {
      await save.mutateAsync({
        latitude: null,
        longitude: null,
        city: city.trim()
      });
      showToast(profile?.hasLocation ? "Position effacée." : "Ville enregistrée.", "success");
      onSaved?.();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <View style={{ gap: spacing.md }}>
      <Text tone="muted">
        {profile?.hasLocation
          ? `Position enregistrée${profile.city ? ` (${profile.city})` : ""}. Les autres membres voient seulement une distance approximative.`
          : "Partagez une position approximative pour découvrir des personnes près de chez vous. Votre position exacte n'est jamais affichée."}
      </Text>
      <Button icon="navigate-outline" label={profile?.hasLocation ? "Actualiser ma position" : "Utiliser ma position"} loading={locating} onPress={useMyPosition} />
      <TextField label="Ville affichée (facultatif)" maxLength={80} onChangeText={setCity} placeholder="Ex. Lyon" value={city} />
      <Button
        disabled={save.isPending}
        label={profile?.hasLocation ? "Effacer ma position, garder la ville" : "Enregistrer la ville sans position"}
        onPress={saveCity}
        variant="secondary"
      />
    </View>
  );
}
