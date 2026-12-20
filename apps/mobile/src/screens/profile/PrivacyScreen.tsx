import React from "react";
import { Switch, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { setVisibility } from "../../api/profile";
import { ScreenHeader } from "../../components/ScreenHeader";
import { queryKeys } from "../../hooks/queryClient";
import { useOwnProfile } from "../../hooks/queries";
import { useLocationActions } from "../../hooks/useLocationActions";
import type { MainScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Card, ListRow, Screen, Text, showToast } from "../../ui";

export default function PrivacyScreen({ navigation }: MainScreenProps<"Privacy">) {
  const theme = useTheme();
  const client = useQueryClient();
  const profile = useOwnProfile();
  const location = useLocationActions();
  const visible = profile.data?.isVisible ?? true;
  const hasLocation = profile.data?.hasLocation ?? false;

  const visibility = useMutation({
    mutationFn: (next: boolean) => setVisibility(next),
    onSuccess: (saved) => {
      client.setQueryData(queryKeys.ownProfile, saved);
      showToast(saved.isVisible ? "Votre profil est de nouveau visible" : "Profil mis en pause", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  return (
    <Screen scroll>
      <ScreenHeader title="Confidentialité" />
      <Card>
        <ListRow
          icon={visible ? "eye-outline" : "eye-off-outline"}
          label="Profil visible"
          right={
            <Switch
              accessibilityLabel="Profil visible dans la découverte"
              disabled={visibility.isPending || !profile.data}
              onValueChange={(next) => visibility.mutate(next)}
              testID="privacy-visibility"
              thumbColor={theme.colors.surface}
              trackColor={{ false: theme.colors.borderStrong, true: theme.colors.accent }}
              value={visible}
            />
          }
          value={visible ? "Vous apparaissez dans la découverte" : "En pause : personne ne vous découvre"}
        />
        <Text color="textMuted" variant="caption">
          En pause, vos matchs et conversations existants restent accessibles.
        </Text>
      </Card>
      <Card>
        <Text variant="bodyStrong">Localisation</Text>
        <Text color="textMuted">
          {hasLocation
            ? "Une position approximative (environ 1 km) est enregistrée. Les autres ne voient qu'une distance arrondie."
            : "Aucune position enregistrée : les distances ne sont pas affichées et le rayon n'est pas appliqué."}
        </Text>
        <View style={{ gap: 8 }}>
          <Button
            icon="locate-outline"
            label={hasLocation ? "Mettre à jour ma position" : "Partager ma position approximative"}
            loading={location.share.isPending}
            onPress={() => location.share.mutate()}
            variant="secondary"
          />
          {hasLocation ? (
            <Button
              icon="trash-outline"
              label="Supprimer ma position"
              loading={location.remove.isPending}
              onPress={() => location.remove.mutate()}
              variant="ghost"
            />
          ) : null}
        </View>
      </Card>
      <Card>
        <ListRow icon="ban-outline" label="Personnes bloquées" onPress={() => navigation.navigate("BlockedUsers")} testID="privacy-blocked" />
      </Card>
      <Card>
        <Text variant="bodyStrong">Vos données</Text>
        <Text color="textMuted">
          Vos photos sont servies via des liens signés et temporaires. Les métadonnées des photos (dont le GPS) sont
          supprimées à l&apos;envoi. Supprimer votre compte efface définitivement votre profil, vos photos, vos
          matchs et vos messages.
        </Text>
      </Card>
    </Screen>
  );
}
