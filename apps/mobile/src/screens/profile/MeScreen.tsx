import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useAppNavigation } from "../../navigation/hooks";
import { useAuth } from "../../state/AuthProvider";
import { useOwnProfile } from "../../state/hooks";
import { radii, spacing, useTheme } from "../../theme";
import { Avatar, ErrorState, LoadingState, NavRow, Screen, Text } from "../../ui";

export default function MeScreen() {
  const navigation = useAppNavigation();
  const { colors } = useTheme();
  const { user } = useAuth();
  const { data, isLoading, isError, refetch } = useOwnProfile();

  if (isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (isError || !data?.profile) {
    return (
      <Screen>
        <ErrorState onRetry={refetch} />
      </Screen>
    );
  }
  const p = data.profile;
  return (
    <Screen scroll testID="me-screen">
      <View style={styles.hero}>
        <Pressable accessibilityLabel="Gérer mes photos" accessibilityRole="button" onPress={() => navigation.navigate("Photos")}>
          <View style={[styles.ring, { borderColor: colors.primary }]}>
            <Avatar size={120} uri={data.photos[0]?.url} />
          </View>
          <View style={[styles.edit, { backgroundColor: colors.primary }]}>
            <Ionicons color={colors.onPrimary} name="camera" size={16} />
          </View>
        </Pressable>
        <Text variant="title">
          {p.firstName}, {p.age}
        </Text>
        <Text tone="muted">{user?.email}</Text>
        {!data.preferences.isDiscoverable ? (
          <View style={[styles.paused, { backgroundColor: colors.surfaceAlt }]}>
            <Ionicons color={colors.textMuted} name="pause-circle-outline" size={16} />
            <Text tone="muted" variant="caption">
              Profil en pause : vous nâapparaissez pas dans la découverte
            </Text>
          </View>
        ) : null}
      </View>
      <NavRow
        icon="eye-outline"
        label="Aperçu de mon profil"
        onPress={() => user && navigation.navigate("ProfileDetail", { userId: user.id })}
      />
      <NavRow
        icon="create-outline"
        label="Modifier mon profil"
        onPress={() => navigation.navigate("EditProfile")}
        testID="me-edit"
      />
      <NavRow
        icon="images-outline"
        label={`Mes photos (${data.photos.length}/6)`}
        onPress={() => navigation.navigate("Photos")}
      />
      <NavRow
        icon="options-outline"
        label="Préférences de rencontre"
        onPress={() => navigation.navigate("Preferences")}
        testID="me-preferences"
      />
      <NavRow
        icon="settings-outline"
        label="Confidentialité et compte"
        onPress={() => navigation.navigate("Settings")}
        testID="me-settings"
      />
      <Text center style={styles.free} tone="subtle" variant="caption">
        Lueur est 100 % gratuit : likes illimités, aucune option payante, aucune publicité.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { alignItems: "center", gap: spacing.xs, marginBottom: spacing.md },
  ring: { borderWidth: 3, borderRadius: 66, padding: 3 },
  edit: {
    position: "absolute",
    right: 4,
    bottom: 4,
    width: 34,
    height: 34,
    borderRadius: 17,
    alignItems: "center",
    justifyContent: "center"
  },
  paused: {
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
    paddingHorizontal: spacing.sm,
    paddingVertical: 6,
    borderRadius: radii.pill
  },
  free: { marginTop: spacing.md }
});
