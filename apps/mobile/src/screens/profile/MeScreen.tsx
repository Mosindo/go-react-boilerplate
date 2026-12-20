import React from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { ProfileDetails } from "../../components/ProfileDetails";
import { useBadges, useOwnProfile } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Card, ErrorState, ListRow, LoadingState, Screen, Text } from "../../ui";

export default function MeScreen({ navigation }: TabScreenProps<"Me">) {
  const theme = useTheme();
  const { me, signOut } = useAuth();
  const profile = useOwnProfile();
  const badges = useBadges();
  const unreadNotifications = badges.data?.unreadNotifications ?? 0;

  return (
    <Screen scroll testID="me-screen">
      <Text variant="title">Mon profil</Text>
      {profile.isLoading ? (
        <LoadingState />
      ) : profile.isError || !profile.data ? (
        <ErrorState message={errorMessage(profile.error, "Profil introuvable.")} onRetry={() => void profile.refetch()} />
      ) : (
        <>
          {!profile.data.isVisible ? (
            <Card style={{ backgroundColor: theme.colors.accentSoft, borderColor: theme.colors.accent }}>
              <Text variant="bodyStrong">Votre profil est en pause</Text>
              <Text color="textMuted">Personne ne peut vous découvrir. Réactivez-le dans Confidentialité.</Text>
            </Card>
          ) : null}
          <ProfileDetails profile={profile.data} />
        </>
      )}
      <Card>
        <ListRow icon="create-outline" label="Modifier mon profil" onPress={() => navigation.navigate("EditProfile")} testID="me-edit" />
        <ListRow icon="images-outline" label="Mes photos" onPress={() => navigation.navigate("Photos")} testID="me-photos" />
        <ListRow
          icon="options-outline"
          label="Préférences de rencontre"
          onPress={() => navigation.navigate("Preferences")}
          testID="me-preferences"
        />
        <ListRow
          icon="notifications-outline"
          label="Notifications"
          onPress={() => navigation.navigate("Notifications")}
          right={
            unreadNotifications > 0 ? (
              <View style={[styles.badge, { backgroundColor: theme.colors.accent }]}>
                <Text style={{ color: theme.colors.onAccent }} variant="caption">
                  {unreadNotifications}
                </Text>
              </View>
            ) : undefined
          }
          testID="me-notifications"
        />
      </Card>
      <Card>
        <ListRow
          icon="shield-checkmark-outline"
          label="Confidentialité et sécurité"
          onPress={() => navigation.navigate("Privacy")}
          testID="me-privacy"
        />
        <ListRow icon="key-outline" label="Changer de mot de passe" onPress={() => navigation.navigate("ChangePassword")} />
        <ListRow icon="log-out-outline" label="Se déconnecter" onPress={() => void signOut()} testID="me-logout" value={me?.email} />
        <ListRow
          icon="trash-outline"
          label="Supprimer mon compte"
          onPress={() => navigation.navigate("DeleteAccount")}
          testID="me-delete"
          tone="danger"
        />
      </Card>
      <Text align="center" color="textSubtle" variant="caption">
        Meetsme est et restera gratuit. Aucun abonnement, aucune publicité.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  badge: { minWidth: 22, height: 22, borderRadius: 11, alignItems: "center", justifyContent: "center", paddingHorizontal: 6 }
});
