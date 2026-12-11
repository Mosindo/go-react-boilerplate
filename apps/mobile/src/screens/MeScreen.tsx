import React from "react";
import { StyleSheet, View } from "react-native";
import { mediaUrl } from "../api/config";
import { useShareLocation } from "../features/location/useShareLocation";
import { useAuth } from "../hooks/useAuth";
import { useMyProfile } from "../hooks/queries";
import type { TabScreenProps } from "../navigation/types";
import { showToast } from "../shared/feedback";
import { FormScreen } from "../shared/layout";
import { Avatar, Badge, Loader, MenuRow, Notice, Text, spacing } from "../shared/ui";

export default function MeScreen({ navigation }: TabScreenProps<"Me">) {
  const { user } = useAuth();
  const me = useMyProfile();
  const location = useShareLocation();

  if (!me.data?.profile) {
    return <Loader fullScreen />;
  }
  const { photos, preferences, profile } = me.data;

  return (
    <FormScreen testID="me-screen" topInset>
      <View style={styles.identity}>
        <Avatar name={profile.firstName} size={112} uri={mediaUrl(photos[0]?.url)} />
        <Text variant="title" weight="bold">
          {profile.firstName}, {profile.age}
        </Text>
        {profile.city ? <Text tone="muted">{profile.city}</Text> : null}
        {!preferences.discoverable ? <Badge label="Profil en pause : invisible dans la découverte" variant="warning" /> : null}
      </View>

      <View style={styles.menu}>
        <MenuRow icon="eye-outline" label="Aperçu de mon profil" onPress={() => user && navigation.navigate("ProfileView", { userId: user.id })} />
        <MenuRow icon="create-outline" label="Modifier mon profil" description="Prénom, bio, centres d'intérêt…" onPress={() => navigation.navigate("EditProfile")} testID="me-edit-profile" />
        <MenuRow icon="images-outline" label="Mes photos" description={`${photos.length}/6 photos`} onPress={() => navigation.navigate("EditPhotos")} testID="me-photos" />
        <MenuRow
          icon="options-outline"
          label="Préférences et confidentialité"
          description={`${preferences.minAge}–${preferences.maxAge} ans · ${preferences.maxDistanceKm} km`}
          onPress={() => navigation.navigate("Preferences")}
          testID="me-preferences"
        />
        <MenuRow
          icon="navigate-outline"
          label={location.pending ? "Mise à jour…" : "Mettre à jour ma position"}
          description="Position approximative, jamais partagée"
          onPress={() => void location.share().then((ok) => ok && showToast({ title: "Position mise à jour", tone: "success" }))}
        />
        {location.error ? <Notice title={location.error} tone="danger" /> : null}
        <MenuRow icon="settings-outline" label="Paramètres du compte" description="Membres bloqués, mot de passe, suppression" onPress={() => navigation.navigate("Settings")} testID="me-settings" />
      </View>

      <Text style={styles.free} tone="subtle" variant="caption">
        Lueur est et restera entièrement gratuite : aucune fonctionnalité payante, aucune publicité.
      </Text>
    </FormScreen>
  );
}

const styles = StyleSheet.create({
  identity: {
    alignItems: "center",
    gap: spacing.sm,
    marginBottom: spacing.md
  },
  menu: {
    gap: spacing.sm
  },
  free: {
    textAlign: "center",
    marginTop: spacing.lg
  }
});
