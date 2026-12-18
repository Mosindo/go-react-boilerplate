import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import * as Location from "expo-location";
import { useMutation } from "@tanstack/react-query";
import { clearLocation, saveLocation, savePrivacy } from "../../api/profile";
import { unblockUser } from "../../api/safety";
import type { MyProfile } from "../../api/types";
import { useBlocks, useMyProfile } from "../../hooks/queries";
import { queryClient, queryKeys } from "../../hooks/queryClient";
import { showToast } from "../../shared/feedback";
import { Button, Card, LoadingState, Screen, SwitchRow, Text, spacing } from "../../shared/ui";
import { resetDeck } from "../discover/deckStore";

export default function PrivacyScreen() {
  const { data: profile } = useMyProfile();
  const blocks = useBlocks();
  const [locating, setLocating] = useState(false);
  const onSaved = (saved: MyProfile) => {
    queryClient.setQueryData(queryKeys.myProfile, saved);
    resetDeck();
  };
  const onError = (err: Error) => showToast(err.message, "danger");
  const privacy = useMutation({ mutationFn: savePrivacy, onSuccess: onSaved, onError });
  const removeLocation = useMutation({
    mutationFn: clearLocation,
    onSuccess: (saved) => {
      onSaved(saved);
      showToast("Localisation supprimée.", "success");
    },
    onError
  });
  const unblock = useMutation({
    mutationFn: unblockUser,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: queryKeys.blocks }),
    onError
  });

  if (!profile) return <LoadingState />;

  async function updateLocation() {
    setLocating(true);
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (!permission.granted) {
        showToast("Autorisation de localisation refusée.", "info");
        return;
      }
      const pos = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
      onSaved(await saveLocation({ latitude: pos.coords.latitude, longitude: pos.coords.longitude }));
      showToast("Position approximative mise à jour.", "success");
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Localisation indisponible.", "danger");
    } finally {
      setLocating(false);
    }
  }

  return (
    <Screen edges={["left", "right"]} scroll testID="privacy-screen">
      <Card>
        <Text variant="heading">Visibilité</Text>
        <SwitchRow
          description="Désactivez pour faire une pause : vous n'apparaissez plus dans Découvrir, vos matchs restent."
          label="Apparaître dans Découvrir"
          onValueChange={(v) => privacy.mutate({ isVisible: v, showDistance: profile.showDistance })}
          testID="privacy-visible"
          value={profile.isVisible}
        />
        <SwitchRow
          description="Si désactivé, personne ne voit de distance pour vous (et vous non plus pour les autres)."
          label="Afficher la distance approximative"
          onValueChange={(v) => privacy.mutate({ isVisible: profile.isVisible, showDistance: v })}
          value={profile.showDistance}
        />
      </Card>
      <Card>
        <Text variant="heading">Localisation</Text>
        <Text tone="muted" variant="caption">
          {profile.hasLocation
            ? "Une position arrondie (~1 km) est enregistrée. Elle n'est jamais visible par les autres membres."
            : "Aucune position enregistrée : les distances ne sont pas calculées."}
        </Text>
        <Button
          compact
          icon="navigate-outline"
          label={profile.hasLocation ? "Mettre à jour ma position" : "Utiliser ma position"}
          loading={locating}
          onPress={updateLocation}
          variant="secondary"
        />
        {profile.hasLocation ? (
          <Button
            compact
            label="Supprimer ma position"
            loading={removeLocation.isPending}
            onPress={() => removeLocation.mutate()}
            variant="ghost"
          />
        ) : null}
      </Card>
      <Card>
        <Text variant="heading">Personnes bloquées</Text>
        {blocks.isLoading ? <LoadingState /> : null}
        {blocks.data?.length === 0 ? (
          <Text tone="muted" variant="caption">
            Vous n’avez bloqué personne.
          </Text>
        ) : null}
        {blocks.data?.map((b) => (
          <View key={b.userId} style={styles.blockRow}>
            <Text style={styles.flex}>{b.firstName || "Membre"}</Text>
            <Button
              compact
              label="Débloquer"
              loading={unblock.isPending && unblock.variables === b.userId}
              onPress={() => unblock.mutate(b.userId)}
              variant="ghost"
            />
          </View>
        ))}
      </Card>
      <Card>
        <Text variant="heading">Conseils de sécurité</Text>
        <Text tone="muted" variant="caption">
          • Ne partagez jamais d’argent ni de coordonnées bancaires.{"\n"}• Pour un premier rendez-vous, choisissez un lieu public
          et prévenez un proche.{"\n"}• Signalez tout comportement inapproprié : le membre est bloqué immédiatement.
        </Text>
      </Card>
    </Screen>
  );
}

const styles = StyleSheet.create({
  blockRow: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  flex: { flex: 1 }
});
