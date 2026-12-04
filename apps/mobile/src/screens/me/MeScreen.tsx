import React from "react";
import { StyleSheet, View } from "react-native";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../auth/AuthProvider";
import { useMyProfile } from "../../features/profile/hooks";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Avatar, Card, DemoBadge, ErrorState, LoadingState, Row, Screen, Text } from "../../ui";

export default function MeScreen() {
  const { colors } = useTheme();
  const { user } = useAuth();
  const navigation = useNavigation<NavigationProp<AppStackParamList>>();
  const query = useMyProfile();
  const profile = query.data?.profile;

  if (query.isPending) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError || !profile) {
    return (
      <Screen>
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen scroll contentStyle={styles.content}>
      <View style={styles.hero}>
        <Avatar uri={profile.photos[0]?.url} name={profile.firstName} size={120} ring />
        <Text variant="title">
          {profile.firstName}, {profile.age}
        </Text>
        {user?.isDemo ? <DemoBadge /> : null}
        {!profile.discoverable ? (
          <View style={[styles.paused, { backgroundColor: colors.surfaceMuted }]}>
            <Text variant="caption" tone="muted">
              Profil en pause : vous n’apparaissez pas dans Découvrir.
            </Text>
          </View>
        ) : null}
        <Text variant="caption" tone="subtle">
          {user?.email}
        </Text>
      </View>

      <Card>
        <Row
          icon="eye-outline"
          label="Aperçu de mon profil"
          description="Tel que les autres le voient"
          onPress={() =>
            user &&
            navigation.navigate("ProfileDetail", {
              userId: user.id,
              profile: {
                id: user.id,
                firstName: profile.firstName,
                age: profile.age,
                gender: profile.gender,
                bio: profile.bio,
                jobTitle: profile.jobTitle,
                city: profile.city,
                distanceKm: null,
                isDemo: user.isDemo,
                interests: profile.interests,
                photos: profile.photos
              }
            })
          }
        />
        <Row
          icon="create-outline"
          label="Modifier mon profil"
          description="Prénom, bio, centres d'intérêt"
          onPress={() => navigation.navigate("EditProfile")}
          testID="edit-profile"
        />
        <Row
          icon="images-outline"
          label="Mes photos"
          description={`${profile.photos.length}/6 photos`}
          onPress={() => navigation.navigate("EditPhotos")}
        />
        <Row
          icon="options-outline"
          label="Critères de recherche"
          description="Genre, âge, distance, position"
          onPress={() => navigation.navigate("Preferences")}
        />
        <Row
          icon="settings-outline"
          label="Confidentialité et compte"
          onPress={() => navigation.navigate("Settings")}
          testID="open-settings"
        />
      </Card>

      <Text variant="caption" tone="subtle" align="center" style={styles.free}>
        Lueur est 100 % gratuit : pas d’abonnement, pas de publicité, pas de likes limités.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { gap: 20, paddingTop: 16, maxWidth: 560, width: "100%", alignSelf: "center" },
  hero: { alignItems: "center", gap: 8 },
  paused: { paddingHorizontal: 12, paddingVertical: 6, borderRadius: 999 },
  free: { marginTop: 8 }
});
