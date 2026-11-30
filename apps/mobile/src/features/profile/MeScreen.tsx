import React from "react";
import { StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import { errorMessage } from "../../lib/errors";
import { useTheme } from "../../theme";
import { Avatar, Button, Card, ErrorState, Header, ListRow, Loading, Screen, Text } from "../../ui";
import { useMyProfile } from "./useMyProfile";

export function MeScreen() {
  const navigation = useNavigation();
  const { colors } = useTheme();
  const profile = useMyProfile();

  if (profile.isPending) return <Loading />;
  if (profile.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />
      </Screen>
    );
  }
  const p = profile.data;
  const completeness = [p.photos.length >= 3, !!p.bio, p.interests.length >= 3, !!p.jobTitle, p.hasLocation].filter(Boolean).length;

  return (
    <Screen scroll testID="me-screen">
      <Header large title="Mon profil" />
      <View style={styles.hero}>
        <View style={[styles.ring, { borderColor: colors.primary }]}>
          <Avatar photo={p.photos[0]} size={112} />
        </View>
        <Text variant="title">
          {p.firstName}, {p.age}
        </Text>
        {!p.settings.discoverable ? (
          <Text tone="danger" variant="label">
            Profil en pause : vous n’apparaissez pas dans la découverte.
          </Text>
        ) : null}
        <View style={styles.heroActions}>
          <Button icon="create-outline" label="Modifier" onPress={() => navigation.navigate("EditProfile")} testID="me-edit" />
          <Button
            icon="eye-outline"
            label="Aperçu"
            onPress={() => navigation.navigate("Profile", { userId: p.userId })}
            variant="secondary"
          />
        </View>
      </View>
      {completeness < 5 ? (
        <Card style={styles.card}>
          <Text variant="heading">Complétez votre profil ({completeness}/5)</Text>
          <Text tone="muted">
            Au moins 3 photos, une bio, 3 centres d’intérêt, votre métier et votre position approximative vous aident à faire de belles
            rencontres.
          </Text>
        </Card>
      ) : null}
      <Card style={styles.card}>
        <ListRow
          icon="options-outline"
          onPress={() => navigation.navigate("Settings")}
          subtitle="Préférences, confidentialité, position"
          title="Réglages"
          testID="me-settings"
        />
        <ListRow icon="notifications-outline" onPress={() => navigation.navigate("Notifications")} title="Notifications" />
        <ListRow icon="ban-outline" onPress={() => navigation.navigate("BlockedUsers")} title="Membres bloqués" />
      </Card>
      <Text center style={styles.free} tone="subtle" variant="caption">
        Lueur est entièrement gratuit : aucun abonnement, aucune option payante.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: {
    alignItems: "center",
    gap: 10,
    paddingVertical: 12
  },
  ring: {
    borderWidth: 3,
    borderRadius: 999,
    padding: 4
  },
  heroActions: {
    flexDirection: "row",
    gap: 10,
    marginTop: 6
  },
  card: {
    marginTop: 16
  },
  free: {
    marginTop: 24
  }
});
