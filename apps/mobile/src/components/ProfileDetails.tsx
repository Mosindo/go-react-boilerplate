import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { ProfileCard } from "../api/types";
import { Chip, Text, colors, spacing } from "../shared/ui";
import { formatDistance, genderLabels } from "../utils/format";

type Props = {
  profile: ProfileCard;
  sharedInterestIds?: Set<number>;
};

export function ProfileDetails({ profile, sharedInterestIds }: Props) {
  const distance = formatDistance(profile.distanceKm);
  const facts: { icon: React.ComponentProps<typeof Ionicons>["name"]; label: string }[] = [
    ...(profile.jobTitle ? [{ icon: "briefcase-outline" as const, label: profile.jobTitle }] : []),
    ...(profile.city ? [{ icon: "location-outline" as const, label: profile.city }] : []),
    ...(distance ? [{ icon: "navigate-outline" as const, label: distance }] : []),
    { icon: "person-outline", label: genderLabels[profile.gender] }
  ];
  return (
    <View style={styles.wrap}>
      <View style={styles.titleRow}>
        <Text variant="title">
          {profile.firstName}, {profile.age}
        </Text>
        {profile.isDemo ? (
          <View style={styles.demo}>
            <Text tone="accent" variant="caption">
              Démo
            </Text>
          </View>
        ) : null}
      </View>
      <View style={styles.facts}>
        {facts.map((f) => (
          <View key={f.label} style={styles.fact}>
            <Ionicons color={colors.textMuted} name={f.icon} size={16} />
            <Text tone="muted" variant="caption">
              {f.label}
            </Text>
          </View>
        ))}
      </View>
      {profile.bio ? (
        <View style={styles.section}>
          <Text tone="muted" variant="eyebrow">
            À propos
          </Text>
          <Text>{profile.bio}</Text>
        </View>
      ) : null}
      {profile.interests.length > 0 ? (
        <View style={styles.section}>
          <Text tone="muted" variant="eyebrow">
            Centres d’intérêt
          </Text>
          <View style={styles.chips}>
            {profile.interests.map((i) => (
              <Chip highlighted={sharedInterestIds?.has(i.id)} key={i.id} label={i.label} />
            ))}
          </View>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.lg },
  titleRow: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  demo: {
    borderWidth: 1,
    borderColor: colors.accent,
    borderRadius: 999,
    paddingHorizontal: spacing.sm,
    paddingVertical: 2
  },
  facts: { flexDirection: "row", flexWrap: "wrap", gap: spacing.md },
  fact: { flexDirection: "row", alignItems: "center", gap: 4 },
  section: { gap: spacing.sm },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm }
});
