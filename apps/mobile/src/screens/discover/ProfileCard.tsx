import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { StyleSheet, View } from "react-native";
import type { PublicProfile } from "../../api/types";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { useTheme } from "../../theme";
import { Chip, Text } from "../../ui";
import { formatDistance, goalShortLabels } from "../../utils/format";

type Props = {
  profile: PublicProfile;
  interactive?: boolean;
};

// Gradient made of thin strips: no native gradient dependency needed.
const FADE_MAX = 0.55;
const FADE_STEPS = 24;
const FADE_ALPHAS = Array.from({ length: FADE_STEPS }, (_, i) => Number((FADE_MAX * ((i + 1) / (FADE_STEPS + 1)) ** 1.5).toFixed(4)));

/** Discovery card: photos with the essentials overlaid at the bottom. */
export function ProfileCard({ profile, interactive = true }: Props) {
  const { radii, colors } = useTheme();
  const distance = formatDistance(profile.distanceKm);
  const shared = new Set(profile.sharedInterests);
  const topInterests = [...profile.interests].sort((a, b) => Number(shared.has(b.slug)) - Number(shared.has(a.slug))).slice(0, 3);

  return (
    <PhotoCarousel
      photos={profile.photos}
      interactive={interactive}
      style={[styles.card, { borderRadius: radii.xl, backgroundColor: colors.surfaceAlt }]}
    >
      <View style={styles.info} pointerEvents="none">
        {FADE_ALPHAS.map((alpha) => (
          <View key={alpha} style={[styles.fadeStep, { backgroundColor: `rgba(15,10,12,${alpha})` }]} />
        ))}
        <View style={styles.fadeBottom}>
          <View style={styles.nameRow}>
            <Text variant="title" tone="onPhoto" numberOfLines={1} style={styles.name}>
              {profile.firstName}, {profile.age}
            </Text>
            {profile.isDemo ? (
              <View style={styles.demo}>
                <Text variant="caption" weight="bold" tone="onPhoto">
                  DÉMO
                </Text>
              </View>
            ) : null}
          </View>
          <View style={styles.metaRow}>
            {distance ? (
              <View style={styles.meta}>
                <Ionicons name="location-outline" size={15} color="#fff" />
                <Text variant="label" tone="onPhoto">
                  {distance}
                </Text>
              </View>
            ) : null}
            {profile.jobTitle ? (
              <View style={styles.meta}>
                <Ionicons name="briefcase-outline" size={15} color="#fff" />
                <Text variant="label" tone="onPhoto" numberOfLines={1}>
                  {profile.jobTitle}
                </Text>
              </View>
            ) : null}
          </View>
          <View style={styles.chips}>
            <Chip label={goalShortLabels[profile.relationshipGoal]} tone="onPhoto" icon="sparkles-outline" />
            {topInterests.map((i) => (
              <Chip key={i.slug} label={i.label} tone="onPhoto" icon={shared.has(i.slug) ? "heart" : undefined} />
            ))}
          </View>
        </View>
      </View>
    </PhotoCarousel>
  );
}

const styles = StyleSheet.create({
  card: { flex: 1 },
  info: { position: "absolute", left: 0, right: 0, bottom: 0 },
  fadeStep: { height: 4 },
  fadeBottom: { backgroundColor: `rgba(15,10,12,${FADE_MAX})`, paddingHorizontal: 18, paddingTop: 12, paddingBottom: 18, gap: 8 },
  nameRow: { flexDirection: "row", alignItems: "center", gap: 10 },
  name: { flexShrink: 1 },
  demo: { borderWidth: 1, borderColor: "rgba(255,255,255,0.7)", borderRadius: 6, paddingHorizontal: 6, paddingVertical: 1 },
  metaRow: { flexDirection: "row", flexWrap: "wrap", gap: 14 },
  meta: { flexDirection: "row", alignItems: "center", gap: 4, maxWidth: "70%" },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 6 }
});
