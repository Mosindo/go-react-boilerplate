import React from "react";
import { StyleSheet, View } from "react-native";
import { useMyProfile } from "../../hooks/queries";
import type { TabScreenProps } from "../../navigation/types";
import { Avatar, Card, ErrorState, ListRow, LoadingState, Screen, Text, colors, spacing } from "../../shared/ui";

export default function MeScreen({ navigation }: TabScreenProps<"Me">) {
  const { data: profile, isLoading, refetch } = useMyProfile();
  if (isLoading) return <LoadingState />;
  if (!profile) return <ErrorState message="Profil introuvable." onRetry={() => void refetch()} />;

  return (
    <Screen scroll testID="me-screen">
      <View style={styles.hero}>
        <Avatar name={profile.firstName} ring size={112} uri={profile.photos[0]?.url} />
        <Text variant="title">
          {profile.firstName}, {profile.age}
        </Text>
        {profile.city ? <Text tone="muted">{profile.city}</Text> : null}
        {!profile.isVisible ? (
          <View style={styles.paused}>
            <Text tone="accent" variant="caption">
              Profil en pause : vous n’apparaissez pas dans Découvrir
            </Text>
          </View>
        ) : null}
      </View>
      <Card>
        <ListRow
          description="Prénom, bio, centres d'intérêt"
          icon="create-outline"
          label="Modifier mon profil"
          onPress={() => navigation.navigate("EditProfile")}
          testID="me-edit"
        />
        <ListRow
          description={`${profile.photos.length}/6 photos`}
          icon="images-outline"
          label="Mes photos"
          onPress={() => navigation.navigate("Photos")}
          testID="me-photos"
        />
        <ListRow
          description="Qui, quel âge, quelle distance"
          icon="options-outline"
          label="Préférences de rencontre"
          onPress={() => navigation.navigate("Preferences")}
          testID="me-preferences"
        />
        <ListRow
          description="Visibilité, localisation, blocages"
          icon="shield-checkmark-outline"
          label="Confidentialité et sécurité"
          onPress={() => navigation.navigate("Privacy")}
          testID="me-privacy"
        />
        <ListRow
          description="Mot de passe, déconnexion, suppression"
          icon="person-circle-outline"
          label="Compte"
          onPress={() => navigation.navigate("Account")}
          testID="me-account"
        />
      </Card>
      <Text center tone="subtle" variant="caption">
        Lueur est 100 % gratuit : pas d’abonnement, pas de boost payant, pas de publicité.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { alignItems: "center", gap: spacing.sm, paddingVertical: spacing.lg },
  paused: { backgroundColor: colors.accentSoft, borderRadius: 999, paddingHorizontal: spacing.md, paddingVertical: spacing.xs }
});
