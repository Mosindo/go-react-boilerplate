import { Image } from "expo-image";
import React from "react";
import { View } from "react-native";
import { mediaUrl } from "../../api/client";
import { useAuth } from "../../hooks/useAuth";
import { useMe } from "../../hooks/queries";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Card, DemoBadge, ListRow, LoadingState, Screen, Text } from "../../ui";

export function MyProfileScreen({ navigation }: TabScreenProps<"MyProfile">) {
  const { colors, radii, spacing } = useTheme();
  const { user } = useAuth();
  const me = useMe();
  if (!me.data?.profile) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  const { profile, photos } = me.data;
  const main = photos[0];
  return (
    <Screen scroll>
      <View style={{ alignItems: "center", gap: spacing.sm, paddingVertical: spacing.xl }}>
        {main ? (
          <Image
            source={{ uri: mediaUrl(main.url) }}
            style={{ width: 132, height: 132, borderRadius: 66, borderWidth: 3, borderColor: colors.primary }}
            contentFit="cover"
            accessibilityLabel="Ma photo principale"
          />
        ) : null}
        <Text variant="title" accessibilityRole="header">
          {profile.firstName}, {profile.age}
        </Text>
        {me.data.isDemo ? <DemoBadge /> : null}
        <Text tone="muted">{profile.city || "Ville non renseignée"}</Text>
        <Button
          label="Voir mon profil comme les autres"
          variant="secondary"
          size="md"
          icon="eye-outline"
          onPress={() => user && navigation.navigate("ProfileDetail", { userId: user.id, source: "self" })}
        />
      </View>

      {!profile.discoverable ? (
        <Card style={{ backgroundColor: colors.primarySoft, borderColor: colors.primarySoft, marginBottom: spacing.md }}>
          <Text variant="bodyStrong">Ton profil est masqué</Text>
          <Text tone="muted">Personne ne peut te découvrir. Tes matchs existants restent actifs.</Text>
        </Card>
      ) : null}

      <View style={{ gap: spacing.md }}>
        <Card>
          <ListRow icon="create-outline" label="Modifier mon profil" onPress={() => navigation.navigate("EditProfile")} />
          <ListRow icon="images-outline" label="Mes photos" value={`${photos.length}/6`} onPress={() => navigation.navigate("Photos")} />
          <ListRow icon="options-outline" label="Mes critères de recherche" onPress={() => navigation.navigate("Preferences")} />
        </Card>
        <Card>
          <ListRow icon="settings-outline" testID="open-settings" label="Paramètres et confidentialité" onPress={() => navigation.navigate("Settings")} />
        </Card>
        <View style={{ padding: spacing.md, borderRadius: radii.lg, backgroundColor: colors.surfaceAlt, gap: 4 }}>
          <Text variant="bodyStrong">Lueur est gratuit, pour de vrai</Text>
          <Text variant="caption" tone="muted">
            Likes illimités, tous les matchs visibles, aucune option payante ni publicité.
          </Text>
        </View>
      </View>
    </Screen>
  );
}
