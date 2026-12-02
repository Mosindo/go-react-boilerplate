import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { Image } from "expo-image";
import React from "react";
import { StyleSheet, View } from "react-native";
import { mediaUrl } from "../../api/client";
import { genderLabel } from "../../lib/format";
import type { AppStackParamList, MainTabParamList } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { radii, spacing, useTheme } from "../../theme";
import { Card, Chip, ErrorState, Header, IconButton, ListRow, LoadingState, Screen, Text } from "../../ui";

type Props = CompositeScreenProps<BottomTabScreenProps<MainTabParamList, "Me">, NativeStackScreenProps<AppStackParamList>>;

export function MeScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const profile = useMyProfile();
  const p = profile.data;

  if (profile.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (!p) {
    return (
      <Screen>
        <ErrorState onAction={() => void profile.refetch()} />
      </Screen>
    );
  }

  return (
    <Screen scroll testID="me-screen">
      <Header
        title="Mon profil"
        right={<IconButton icon="settings-outline" label="Réglages" onPress={() => navigation.navigate("Settings")} testID="open-settings" />}
      />
      <View style={styles.hero}>
        <View style={[styles.photo, { backgroundColor: colors.surfaceAlt }]}>
          {p.photos[0] ? <Image source={{ uri: mediaUrl(p.photos[0].url) ?? undefined }} style={StyleSheet.absoluteFill} contentFit="cover" /> : null}
        </View>
        <Text variant="title" align="center">
          {p.firstName}, {p.age}
        </Text>
        <Text tone="muted" align="center">
          {[genderLabel(p.gender), p.city].filter(Boolean).join(" · ")}
        </Text>
        {!p.isVisible ? (
          <Text variant="caption" tone="primary" align="center">
            Profil masqué : vous n’apparaissez pas dans la découverte.
          </Text>
        ) : null}
      </View>

      <Card>
        <ListRow
          icon="create-outline"
          title="Modifier mes informations"
          subtitle="Prénom, bio, centres d'intérêt"
          onPress={() => navigation.navigate("EditProfile")}
          testID="open-edit-profile"
        />
        <ListRow icon="images-outline" title="Mes photos" subtitle={`${p.photos.length}/6`} onPress={() => navigation.navigate("EditPhotos")} />
        <ListRow icon="options-outline" title="Ce que je recherche" subtitle="Genres, âge, distance" onPress={() => navigation.navigate("Preferences")} />
        <ListRow icon="eye-off-outline" title="Confidentialité et compte" onPress={() => navigation.navigate("Settings")} />
      </Card>

      {p.bio ? (
        <View style={styles.block}>
          <Text variant="label" tone="muted">
            Ma bio
          </Text>
          <Text>{p.bio}</Text>
        </View>
      ) : null}
      {p.interests.length > 0 ? (
        <View style={styles.block}>
          <Text variant="label" tone="muted">
            Mes centres d’intérêt
          </Text>
          <View style={styles.chips}>
            {p.interests.map((i) => (
              <Chip key={i.id} label={i.label} tone="highlight" />
            ))}
          </View>
        </View>
      ) : null}
      <Text variant="caption" tone="subtle" align="center" style={styles.free}>
        Lueur est entièrement gratuit : aucune fonctionnalité n’est payante.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { alignItems: "center", gap: spacing.xs, marginVertical: spacing.lg },
  photo: { width: 132, height: 132, borderRadius: 66, overflow: "hidden", marginBottom: spacing.sm },
  block: { gap: spacing.xs, marginTop: spacing.lg },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  free: { marginTop: spacing.xl, borderRadius: radii.sm }
});
