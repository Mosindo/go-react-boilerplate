import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { savePreferences } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { Preferences } from "../../api/types";
import { PreferencesFields } from "../../features/profile/PreferencesFields";
import { useMyProfile, useProfileMutation } from "../../features/profile/hooks";
import { shareApproximateLocation } from "../../features/profile/location";
import type { AppScreenProps } from "../../navigation/types";
import { Button, Card, LoadingState, Row, Screen, SectionTitle, useToast } from "../../ui";

export default function PreferencesScreen({ navigation }: AppScreenProps<"Preferences">) {
  const query = useMyProfile();
  const toast = useToast();
  const queryClient = useQueryClient();
  const [prefs, setPrefs] = useState<Preferences | null>(null);
  const [locating, setLocating] = useState(false);
  const mutation = useProfileMutation(savePreferences);

  const current = prefs ?? query.data?.preferences ?? null;
  if (!current) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }

  const save = async () => {
    try {
      await mutation.mutateAsync(current);
      toast.show("Critères enregistrés.", "success");
      navigation.goBack();
    } catch (error) {
      toast.show(errorMessage(error), "error");
    }
  };

  const relocate = async () => {
    setLocating(true);
    try {
      const updated = await shareApproximateLocation();
      queryClient.setQueryData(queryKeys.myProfile, updated);
      void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
      toast.show("Position mise à jour.", "success");
    } catch (error) {
      toast.show(
        error instanceof Error && error.name === "LocationPermissionError" ? error.message : errorMessage(error),
        "error"
      );
    } finally {
      setLocating(false);
    }
  };

  return (
    <Screen
      scroll
      edges={["left", "right", "bottom"]}
      contentStyle={styles.content}
      footer={
        <Button
          label="Enregistrer"
          onPress={() => void save()}
          loading={mutation.isPending}
          style={styles.footer}
          testID="save-preferences"
        />
      }
    >
      <SectionTitle>Qui je recherche</SectionTitle>
      <PreferencesFields value={current} onChange={setPrefs} />
      <SectionTitle>Position</SectionTitle>
      <Card>
        <Row
          icon="navigate-outline"
          label={locating ? "Localisation…" : "Mettre à jour ma position"}
          description={`${query.data?.profile?.city || "Ville inconnue"} · arrondie à ~1 km, jamais affichée précisément`}
          onPress={locating ? undefined : () => void relocate()}
        />
      </Card>
      <View style={styles.spacer} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  footer: { margin: 16 },
  spacer: { height: 24 }
});
