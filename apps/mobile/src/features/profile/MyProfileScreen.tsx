import React from "react";
import { View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { goalLabels } from "../../lib/labels";
import type { RootStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Card, Chip, ErrorState, ListRow, Loading, ProfilePhoto, Screen, Text } from "../../ui";
import { useOwnProfile } from "./hooks";

export function MyProfileScreen() {
  const navigation = useNavigation<NativeStackNavigationProp<RootStackParamList>>();
  const { colors, spacing, radii } = useTheme();
  const profile = useOwnProfile();

  if (profile.isLoading) {
    return <Loading />;
  }
  if (profile.isError || !profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />;
  }
  const p = profile.data;

  return (
    <Screen contentStyle={{ paddingBottom: 120 }} scroll>
      <View style={{ gap: spacing.lg, paddingTop: spacing.md, maxWidth: 640, width: "100%", alignSelf: "center" }}>
        <View style={{ flexDirection: "row", gap: spacing.md, alignItems: "center" }}>
          <ProfilePhoto photo={p.photos[0]} style={{ width: 96, height: 120, borderRadius: radii.md }} />
          <View style={{ flex: 1, gap: 4 }}>
            <Text serif variant="title">
              {p.firstName}, {p.age}
            </Text>
            <Text tone="muted">{[p.occupation, p.city].filter(Boolean).join(" · ") || goalLabels[p.relationshipGoal]}</Text>
            {!p.privacy.discoverable ? (
              <View style={{ alignSelf: "flex-start", backgroundColor: colors.dangerSoft, borderRadius: radii.pill, paddingHorizontal: 10, paddingVertical: 3 }}>
                <Text tone="danger" variant="caption">
                  Profil masqué de la découverte
                </Text>
              </View>
            ) : null}
          </View>
        </View>

        {p.bio ? <Text>{p.bio}</Text> : <Text tone="subtle">Ajoutez une bio pour vous présenter.</Text>}
        {p.interests.length > 0 ? (
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }}>
            {p.interests.map((i) => (
              <Chip key={i.slug} label={i.label} />
            ))}
          </View>
        ) : null}

        <Card>
          <ListRow icon="create-outline" onPress={() => navigation.navigate("EditProfile")} subtitle="Prénom, bio, passions, intentions" title="Modifier mon profil" />
          <ListRow icon="images-outline" onPress={() => navigation.navigate("EditPhotos")} subtitle={`${p.photos.length}/6 photos`} title="Mes photos" />
          <ListRow icon="options-outline" onPress={() => navigation.navigate("Preferences")} subtitle={`${p.preferences.ageMin}–${p.preferences.ageMax} ans · ${p.preferences.maxDistanceKm} km`} title="Préférences de rencontre" />
          <ListRow icon="shield-checkmark-outline" onPress={() => navigation.navigate("Settings")} subtitle="Visibilité, position, blocages" title="Confidentialité et sécurité" />
          <ListRow icon="person-circle-outline" onPress={() => navigation.navigate("Account")} subtitle="Mot de passe, déconnexion, suppression" title="Compte" />
        </Card>
        <Text align="center" tone="subtle" variant="caption">
          Meetsme est 100 % gratuit : pas d’abonnement, pas de likes limités, pas de publicité.
        </Text>
      </View>
    </Screen>
  );
}
