import { Image } from "expo-image";
import { useNavigation } from "@react-navigation/native";
import React from "react";
import { StyleSheet, View } from "react-native";
import { useAuth } from "../../state/AuthProvider";
import { useMyProfile } from "../../state/queries";
import { useTheme } from "../../theme/ThemeProvider";
import { Banner, Card, Header, ListRow, Loading, Screen, Text } from "../../ui";

export function MeScreen() {
  const navigation = useNavigation();
  const { user } = useAuth();
  const { colors, radii, spacing } = useTheme();
  const profile = useMyProfile();
  const p = profile.data;

  if (!p) {
    return (
      <Screen>
        <Header title="Mon profil" />
        <Loading />
      </Screen>
    );
  }

  const tips = [
    p.photos.length < 3 ? "Ajoutez au moins 3 photos : les profils complets reçoivent plus de likes." : null,
    !p.bio ? "Écrivez quelques mots dans votre bio." : null,
    p.interests.length < 3 ? "Choisissez quelques centres d'intérêt pour trouver des points communs." : null,
    !p.hasLocation ? "Activez la localisation pour voir les personnes proches de vous." : null
  ].filter(Boolean) as string[];

  return (
    <Screen scroll testID="me-screen">
      <Header title="Mon profil" />
      <View style={[styles.hero, { gap: spacing.md }]}>
        <View style={[styles.photo, { borderRadius: radii.xl, backgroundColor: colors.surfaceAlt }]}>
          {p.photos[0] ? <Image source={{ uri: p.photos[0].url }} style={StyleSheet.absoluteFill} contentFit="cover" /> : null}
        </View>
        <View style={styles.flex}>
          <Text variant="title">
            {p.firstName}, {p.age}
          </Text>
          <Text variant="label" tone="muted">
            {user?.email}
          </Text>
          {!p.isVisible ? (
            <Text variant="label" tone="primary">
              Profil en pause
            </Text>
          ) : null}
        </View>
      </View>

      {tips.length > 0 ? (
        <View style={{ gap: 8, marginBottom: spacing.md }}>
          {tips.slice(0, 2).map((t) => (
            <Banner key={t} tone="info" message={t} />
          ))}
        </View>
      ) : null}

      <Card>
        <ListRow
          icon="eye-outline"
          label="Aperçu de mon profil"
          onPress={() => navigation.navigate("ProfileDetail", { userId: p.userId })}
        />
        <ListRow
          icon="create-outline"
          label="Modifier mon profil"
          onPress={() => navigation.navigate("EditProfile")}
          testID="me-edit-profile"
        />
        <ListRow
          icon="images-outline"
          label="Mes photos"
          value={`${p.photos.length}/6`}
          onPress={() => navigation.navigate("EditPhotos")}
        />
        <ListRow icon="options-outline" label="Préférences de recherche" onPress={() => navigation.navigate("Preferences")} />
        <ListRow
          icon="settings-outline"
          label="Confidentialité et compte"
          onPress={() => navigation.navigate("Settings")}
          testID="me-settings"
        />
      </Card>
      <Text variant="caption" tone="subtle" center style={{ marginTop: spacing.lg }}>
        Lueur est 100 % gratuite : pas d’abonnement, pas de publicité, likes illimités.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flexDirection: "row", alignItems: "center", marginVertical: 12 },
  photo: { width: 96, height: 120, overflow: "hidden" },
  flex: { flex: 1, gap: 4 }
});
