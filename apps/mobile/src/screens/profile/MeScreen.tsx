import React from "react";
import { StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { resolveMediaUrl } from "../../api/config";
import { useMyProfile } from "../../hooks/queries";
import { useAuth } from "../../hooks/useAuth";
import type { TabScreenProps } from "../../navigation/types";
import { colors, radii, spacing } from "../../theme/tokens";
import { Chip, ListRow, LoadingState, Screen, Section, Text } from "../../ui";
import { genderLabel } from "../../utils/format";

export default function MeScreen({ navigation }: TabScreenProps<"Me">) {
  const { user } = useAuth();
  const query = useMyProfile();
  const data = query.data;
  if (!data?.profile) {
    return (
      <Screen title="Mon profil">
        <LoadingState />
      </Screen>
    );
  }
  const profile = data.profile;
  const main = data.photos[0];

  return (
    <Screen title="Mon profil" scroll testID="me-screen">
      <View style={styles.hero}>
        {main ? (
          <Image
            source={{ uri: resolveMediaUrl(main.url) }}
            style={styles.photo}
            contentFit="cover"
            accessibilityLabel="Ma photo principale"
          />
        ) : null}
        <View style={styles.heroText}>
          <Text variant="title" testID="me-name">
            {profile.firstName}, {profile.age}
          </Text>
          <Text tone="muted">
            {genderLabel(profile.gender)}
            {profile.city ? ` · ${profile.city}` : ""}
          </Text>
          {!data.settings.discoverable ? (
            <Text variant="caption" tone="gold">
              Profil en pause : vous n’apparaissez plus dans la découverte.
            </Text>
          ) : null}
        </View>
      </View>
      {profile.bio ? <Text>{profile.bio}</Text> : null}
      {profile.interests.length > 0 ? (
        <View style={styles.chips}>
          {profile.interests.map((i) => (
            <Chip key={i.slug} label={i.label} />
          ))}
        </View>
      ) : null}

      <Section title="Profil">
        <ListRow
          icon="create-outline"
          title="Modifier mes informations"
          onPress={() => navigation.navigate("EditProfile")}
          testID="me-edit"
        />
        <ListRow
          icon="images-outline"
          title="Mes photos"
          subtitle={`${data.photos.length}/6`}
          onPress={() => navigation.navigate("EditPhotos")}
          testID="me-photos"
        />
        <ListRow
          icon="options-outline"
          title="Préférences de rencontre"
          onPress={() => navigation.navigate("Preferences")}
          testID="me-preferences"
        />
        <ListRow
          icon="eye-outline"
          title="Aperçu de mon profil"
          onPress={() => user && navigation.navigate("ProfileDetail", { userId: user.id })}
        />
      </Section>
      <Section title="Compte">
        <ListRow
          icon="shield-checkmark-outline"
          title="Confidentialité et sécurité"
          onPress={() => navigation.navigate("Settings")}
          testID="me-settings"
        />
      </Section>
      <Text variant="caption" tone="subtle" center>
        Braise est et restera gratuit : pas d’abonnement, pas de likes limités.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flexDirection: "row", gap: spacing.md, alignItems: "center" },
  photo: { width: 96, height: 128, borderRadius: radii.lg, backgroundColor: colors.surfaceRaised },
  heroText: { flex: 1, gap: 4 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 6 }
});
