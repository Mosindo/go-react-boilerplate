import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { PublicProfile } from "../api/types";
import { formatDistance, GENDER_LABELS } from "../lib/format";
import { radii, spacing, useTheme } from "../theme";
import { Chip, Text } from "../ui";

/** Details block shown below photos on the full profile view. */
export function ProfileFacts({ profile }: { profile: PublicProfile }) {
  const { colors } = useTheme();
  const facts: [keyof typeof Ionicons.glyphMap, string][] = [];
  if (profile.jobTitle) {
    facts.push(["briefcase-outline", profile.jobTitle]);
  }
  if (profile.city) {
    facts.push(["home-outline", profile.city]);
  }
  const distance = formatDistance(profile.distanceKm);
  if (distance) {
    facts.push(["location-outline", distance]);
  }
  facts.push(["person-outline", GENDER_LABELS[profile.gender]]);

  return (
    <View style={styles.wrap}>
      <View style={styles.titleRow}>
        <Text variant="title">
          {profile.firstName}, {profile.age}
        </Text>
        {profile.isDemo ? (
          <View style={[styles.demo, { backgroundColor: colors.surfaceAlt }]}>
            <Text tone="muted" variant="caption">
              Profil de démonstration
            </Text>
          </View>
        ) : null}
      </View>
      <View style={styles.facts}>
        {facts.map(([icon, label]) => (
          <View key={label} style={styles.fact}>
            <Ionicons color={colors.textMuted} name={icon} size={17} />
            <Text tone="muted">{label}</Text>
          </View>
        ))}
      </View>
      {profile.bio ? (
        <View style={[styles.card, { backgroundColor: colors.surface, borderColor: colors.border }]}>
          <Text tone="muted" variant="label">
            À propos
          </Text>
          <Text>{profile.bio}</Text>
        </View>
      ) : null}
      {profile.interests.length > 0 ? (
        <View style={[styles.card, { backgroundColor: colors.surface, borderColor: colors.border }]}>
          <Text tone="muted" variant="label">
            Centres dâintérêt
          </Text>
          <View style={styles.chips}>
            {profile.interests.map((i) => (
              <Chip key={i.slug} label={i.label} />
            ))}
          </View>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.md },
  titleRow: { flexDirection: "row", alignItems: "center", flexWrap: "wrap", gap: spacing.sm },
  demo: { paddingHorizontal: spacing.xs, paddingVertical: 2, borderRadius: radii.pill },
  facts: { gap: spacing.xs },
  fact: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  card: { borderWidth: 1, borderRadius: radii.md, padding: spacing.md, gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
