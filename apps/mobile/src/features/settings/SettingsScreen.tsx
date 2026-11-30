import React, { useEffect, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { profileApi } from "../../api/endpoints";
import type { MyProfile } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import type { RootStackParamList } from "../../navigation/types";
import { Button, Card, ErrorState, Header, ListRow, Loading, Screen, Text, useFeedback } from "../../ui";
import { draftFromProfile, draftToInput, type ProfileDraft } from "../profile/draft";
import { shareApproximateLocation } from "../profile/media";
import { PreferencesFields, Section } from "../profile/ProfileFields";
import { useMyProfile } from "../profile/useMyProfile";

export function SettingsScreen({ navigation }: NativeStackScreenProps<RootStackParamList, "Settings">) {
  const profile = useMyProfile();
  const client = useQueryClient();
  const { signOut, user } = useAuth();
  const { toast, confirm } = useFeedback();
  const [draft, setDraft] = useState<ProfileDraft | null>(null);

  useEffect(() => {
    if (profile.data) setDraft(draftFromProfile(profile.data));
  }, [profile.data]);

  const save = useMutation({
    mutationFn: (d: ProfileDraft) => profileApi.save(draftToInput(d, profile.data?.birthdate ?? "")),
    onSuccess: (p) => {
      client.setQueryData<MyProfile>(queryKeys.profile, p);
      void client.invalidateQueries({ queryKey: queryKeys.discover });
      toast("Réglages enregistrés", "success");
    },
    onError: (err) => toast(errorMessage(err), "danger")
  });

  const location = useMutation({
    mutationFn: shareApproximateLocation,
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.profile });
      void client.invalidateQueries({ queryKey: queryKeys.discover });
      toast("Position approximative mise à jour", "success");
    },
    onError: (err) => toast(err instanceof Error && !("code" in err) ? err.message : errorMessage(err), "danger")
  });

  const clearLocation = useMutation({
    mutationFn: profileApi.clearLocation,
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.profile });
      toast("Position supprimée");
    }
  });

  if (profile.isPending || (!draft && !profile.isError)) return <Loading />;
  if (profile.isError || !draft) {
    return (
      <Screen>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />
      </Screen>
    );
  }

  const update = (patch: Partial<ProfileDraft>) => setDraft({ ...draft, ...patch });
  const toggle = (patch: Partial<ProfileDraft>) => {
    const next = { ...draft, ...patch };
    setDraft(next);
    save.mutate(next);
  };

  return (
    <Screen scroll testID="settings-screen">
      <Header back title="Réglages" />
      <View style={styles.sections}>
        <Section
          subtitle="Seuls les profils correspondant à vos critères — et dont vous correspondez aux leurs — vous sont proposés."
          title="Préférences de rencontre"
        >
          <PreferencesFields draft={draft} update={update} />
          <Button
            disabled={draft.interestedIn.length === 0}
            label="Enregistrer mes préférences"
            loading={save.isPending}
            onPress={() => save.mutate(draft)}
            testID="settings-save-preferences"
            variant="secondary"
          />
        </Section>

        <Section title="Confidentialité">
          <Card>
            <ListRow
              icon="eye-outline"
              subtitle="Désactivé : vous n'apparaissez plus dans la découverte. Vos matchs restent actifs."
              title="Profil visible"
              toggle={{ value: draft.discoverable, onChange: (discoverable) => toggle({ discoverable }) }}
            />
            <ListRow
              icon="location-outline"
              subtitle="Les autres voient « à X km », jamais votre position exacte."
              title="Afficher la distance"
              toggle={{ value: draft.showDistance, onChange: (showDistance) => toggle({ showDistance }) }}
            />
            <ListRow
              icon="navigate-outline"
              onPress={() => location.mutate()}
              subtitle={profile.data.hasLocation ? "Position approximative enregistrée (≈ 1 km)" : "Aucune position enregistrée"}
              title={location.isPending ? "Localisation…" : "Mettre à jour ma position"}
            />
            {profile.data.hasLocation ? (
              <ListRow icon="trash-outline" onPress={() => clearLocation.mutate()} title="Supprimer ma position" />
            ) : null}
            <ListRow icon="ban-outline" onPress={() => navigation.navigate("BlockedUsers")} title="Membres bloqués" />
          </Card>
        </Section>

        <Section title="Compte">
          <Card>
            <Text tone="muted" variant="caption">
              Connecté en tant que {user?.email}
            </Text>
            <ListRow
              icon="log-out-outline"
              onPress={async () => {
                if (await confirm({ title: "Se déconnecter ?", confirmLabel: "Se déconnecter" })) await signOut();
              }}
              testID="settings-logout"
              title="Se déconnecter"
            />
            <ListRow
              danger
              icon="trash-outline"
              onPress={() => navigation.navigate("DeleteAccount")}
              testID="settings-delete"
              title="Supprimer mon compte"
            />
          </Card>
        </Section>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  sections: {
    gap: 32,
    paddingTop: 8
  }
});
