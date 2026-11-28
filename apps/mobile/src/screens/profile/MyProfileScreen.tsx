import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import type { ProfileCard } from "../../api/types";
import { ProfileView } from "../../components/ProfileView";
import type { AppStackParamList, TabParamList } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { ErrorState, LoadingState, Screen, Text, colors, radii, spacing } from "../../ui";

type Props = CompositeScreenProps<BottomTabScreenProps<TabParamList, "Me">, NativeStackScreenProps<AppStackParamList>>;

type IconName = React.ComponentProps<typeof Ionicons>["name"];

export default function MyProfileScreen({ navigation }: Props) {
  const { data, isLoading, isError, refetch } = useMyProfile();
  if (isLoading) {
    return (
      <Screen edges={["top"]}>
        <LoadingState />
      </Screen>
    );
  }
  if (isError || !data) {
    return (
      <Screen edges={["top"]}>
        <ErrorState onRetry={() => void refetch()} />
      </Screen>
    );
  }

  const preview: ProfileCard = {
    userId: data.userId,
    firstName: data.firstName,
    age: data.age ?? 0,
    gender: data.gender ?? "nonbinary",
    bio: data.bio,
    jobTitle: data.jobTitle,
    city: data.city,
    distanceKm: null,
    photos: data.photos,
    interests: data.interests.map((i) => ({ id: i.id, label: i.label, shared: false })),
    isDemo: false
  };

  const entries: { icon: IconName; label: string; onPress: () => void; testID: string }[] = [
    { icon: "create-outline", label: "Modifier mon profil", onPress: () => navigation.navigate("EditProfile"), testID: "me-edit" },
    { icon: "options-outline", label: "Critères et confidentialité", onPress: () => navigation.navigate("Preferences"), testID: "me-preferences" },
    { icon: "settings-outline", label: "Compte et sécurité", onPress: () => navigation.navigate("Settings"), testID: "me-settings" }
  ];

  return (
    <Screen scroll edges={["top"]} testID="me-screen">
      <View style={styles.body}>
        <Text variant="title">Mon profil</Text>
        {data.underReview ? (
          <View style={styles.notice}>
            <Text variant="caption" tone="accent">
              Votre profil est temporairement masqué le temps d’une vérification par notre équipe de modération.
            </Text>
          </View>
        ) : null}
        <View style={styles.menu}>
          {entries.map((entry) => (
            <Pressable
              key={entry.label}
              onPress={entry.onPress}
              accessibilityRole="button"
              style={({ pressed }) => [styles.entry, pressed ? styles.pressed : null]}
              testID={entry.testID}
            >
              <Ionicons name={entry.icon} size={22} color={colors.primary} />
              <Text variant="bodyStrong" style={styles.entryLabel}>
                {entry.label}
              </Text>
              <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} />
            </Pressable>
          ))}
        </View>
        <Text variant="overline" tone="subtle">
          Aperçu de votre profil
        </Text>
        <ProfileView profile={preview} />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.md, paddingVertical: spacing.sm },
  notice: { backgroundColor: colors.accentSoft, borderRadius: radii.md, padding: spacing.sm },
  menu: { borderRadius: radii.lg, backgroundColor: colors.surface, overflow: "hidden" },
  entry: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    padding: spacing.md,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border
  },
  entryLabel: { flex: 1 },
  pressed: { backgroundColor: colors.surfaceMuted }
});
