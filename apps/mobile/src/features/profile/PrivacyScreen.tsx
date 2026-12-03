import React from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import { useMe } from "../../auth/AuthProvider";
import type { MainStackParamList } from "../../navigation/types";
import { AppText, Button, Header, LoadingState, Screen, Section, ToggleRow, showToast } from "../../ui";
import { useLocationUpdate } from "./useLocationUpdate";

type Props = NativeStackScreenProps<MainStackParamList, "Privacy">;

export default function PrivacyScreen({ navigation }: Props) {
  const me = useMe().data;
  const queryClient = useQueryClient();
  const location = useLocationUpdate();
  const update = useMutation({
    mutationFn: (v: { isDiscoverable: boolean; showDistance: boolean }) =>
      profileApi.updatePrivacy(v.isDiscoverable, v.showDistance),
    onSuccess: (next) => queryClient.setQueryData(queryKeys.me, next),
    onError: (e) => showToast(errorMessage(e), "error")
  });
  const profile = me?.profile;
  if (!profile) {
    return <LoadingState />;
  }
  const current = { isDiscoverable: profile.isDiscoverable, showDistance: profile.showDistance };
  return (
    <Screen edges={["top", "bottom"]} scroll>
      <Header onBack={navigation.goBack} title="Confidentialité" />
      <Section title="Visibilité">
        <ToggleRow
          description="Désactivez pour mettre votre profil en pause. Vos matchs et conversations restent accessibles."
          label="Apparaître dans la découverte"
          onChange={(v) => update.mutate({ ...current, isDiscoverable: v })}
          testID="toggle-discoverable"
          value={profile.isDiscoverable}
        />
        <ToggleRow
          description="Les autres membres voient une distance approximative, jamais votre position."
          label="Afficher la distance"
          onChange={(v) => update.mutate({ ...current, showDistance: v })}
          testID="toggle-distance"
          value={profile.showDistance}
        />
      </Section>
      <Section title="Localisation">
        <AppText style={{ padding: 16 }} tone="muted">
          {profile.hasLocation
            ? `Position enregistrée${profile.city ? ` (${profile.city})` : ""}, arrondie à environ 1 km.`
            : "Aucune position enregistrée : la distance n'est pas utilisée pour vos recherches."}
        </AppText>
      </Section>
      <Button
        icon="navigate"
        label="Mettre à jour ma position"
        loading={location.isPending}
        onPress={() => location.mutate()}
        variant="secondary"
      />
      <AppText tone="subtle" variant="caption">
        Votre e-mail, votre date de naissance et vos coordonnées ne sont jamais visibles par les autres membres. Vous
        pouvez supprimer votre compte et toutes vos données à tout moment depuis votre profil.
      </AppText>
    </Screen>
  );
}
