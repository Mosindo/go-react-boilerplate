import { useNavigation } from "@react-navigation/native";
import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { useOwnProfile } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import { useTheme } from "../../theme";
import { Avatar, Card, ErrorState, ListRow, LoadingState, Screen, Text, confirm } from "../../ui";

export default function MeScreen() {
  const navigation = useNavigation();
  const { signOut } = useAuth();
  const { colors, spacing } = useTheme();
  const profile = useOwnProfile();

  if (profile.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (!profile.data) {
    return (
      <Screen>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />
      </Screen>
    );
  }
  const p = profile.data;

  return (
    <Screen scroll testID="me-screen">
      <Pressable
        accessibilityRole="button"
        accessibilityLabel="Voir mon profil tel que les autres le voient"
        onPress={() => navigation.navigate("ProfileDetail", { userId: p.userId, preview: true })}
        style={[styles.hero, { paddingVertical: spacing.lg }]}
        testID="me-preview"
      >
        <Avatar uri={p.photos[0]?.url} name={p.firstName} size={104} ring />
        <Text variant="title">
          {p.firstName}, {p.age}
        </Text>
        <Text tone="primary" weight="semibold">
          Voir mon profil
        </Text>
      </Pressable>

      {p.underReview ? (
        <Card style={{ backgroundColor: colors.primarySoft, borderColor: colors.primarySoft, marginBottom: spacing.md }}>
          <Text weight="semibold">Votre profil est en cours de vérification</Text>
          <Text variant="label" tone="muted">
            Suite à plusieurs signalements, il n’apparaît plus dans la découverte le temps qu’un modérateur l’examine. Vos conversations
            restent accessibles.
          </Text>
        </Card>
      ) : !p.isVisible ? (
        <Card style={{ backgroundColor: colors.primarySoft, borderColor: colors.primarySoft, marginBottom: spacing.md }}>
          <Text weight="semibold">Votre profil est en pause</Text>
          <Text variant="label" tone="muted">
            Vous n’apparaissez plus dans la découverte et ne pouvez pas liker. Réactivez-le dans Confidentialité.
          </Text>
        </Card>
      ) : null}

      <Card>
        <ListRow icon="create-outline" label="Modifier mon profil" onPress={() => navigation.navigate("EditProfile")} testID="me-edit" />
        <ListRow
          icon="images-outline"
          label="Mes photos"
          value={`${p.photos.length}/6`}
          onPress={() => navigation.navigate("Photos")}
          testID="me-photos"
        />
        <ListRow
          icon="sparkles-outline"
          label="Centres d'intérêt"
          value={`${p.interests.length}`}
          onPress={() => navigation.navigate("Interests")}
        />
        <ListRow
          icon="options-outline"
          label="Préférences"
          value={`${p.preferences.ageMin}-${p.preferences.ageMax} ans · ${p.preferences.maxDistanceKm} km`}
          onPress={() => navigation.navigate("Preferences")}
          testID="me-preferences"
        />
      </Card>

      <Card style={{ marginTop: spacing.md }}>
        <ListRow
          icon="lock-closed-outline"
          label="Confidentialité et position"
          onPress={() => navigation.navigate("Privacy")}
          testID="me-privacy"
        />
        <ListRow icon="ban-outline" label="Personnes bloquées" onPress={() => navigation.navigate("BlockedUsers")} />
        <ListRow
          icon="heart-dislike-outline"
          label="Anciens matchs"
          onPress={() => navigation.navigate("EndedMatches")}
          testID="me-ended-matches"
        />
        <ListRow icon="notifications-outline" label="Notifications" onPress={() => navigation.navigate("Notifications")} />
        <ListRow
          icon="document-text-outline"
          label="Règles et données"
          onPress={() => navigation.navigate("Guidelines")}
          testID="me-guidelines"
        />
      </Card>

      <Card style={{ marginTop: spacing.md }}>
        <ListRow
          icon="key-outline"
          label="Changer mon mot de passe"
          onPress={() => navigation.navigate("ChangePassword")}
          testID="me-password"
        />
        <ListRow
          icon="log-out-outline"
          label="Se déconnecter"
          onPress={async () => {
            if (await confirm("Se déconnecter ?", "Vous pourrez vous reconnecter à tout moment.", "Se déconnecter")) {
              void signOut();
            }
          }}
          testID="me-logout"
        />
        <ListRow
          icon="trash-outline"
          label="Supprimer mon compte"
          destructive
          onPress={() => navigation.navigate("DeleteAccount")}
          testID="me-delete"
        />
      </Card>

      <View style={[styles.free, { marginTop: spacing.lg }]}>
        <Text variant="caption" tone="subtle" align="center">
          Meetsme est 100 % gratuit : pas d’abonnement, pas de publicité, pas de fonctionnalité payante.
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { alignItems: "center", gap: 8 },
  free: { paddingHorizontal: 12 }
});
