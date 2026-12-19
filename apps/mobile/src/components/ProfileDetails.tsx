import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { CardInterest, Interest } from "../api/types";
import { formatDistance } from "../lib/format";
import { spacing, useTheme } from "../theme";
import { Chip, Text } from "../ui";

type Props = {
  firstName: string;
  age: number | null;
  jobTitle: string;
  city: string;
  distanceKm?: number | null;
  bio: string;
  interests: (Interest | CardInterest)[];
  recentlyActive?: boolean;
  isDemo?: boolean;
};

function Meta({ icon, label }: { icon: keyof typeof Ionicons.glyphMap; label: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.meta}>
      <Ionicons name={icon} size={16} color={colors.textMuted} />
      <Text tone="muted">{label}</Text>
    </View>
  );
}

export function ProfileDetails(p: Props) {
  const distance = formatDistance(p.distanceKm);
  return (
    <View style={styles.wrap}>
      <View style={styles.titleRow}>
        <Text variant="title">
          {p.firstName}
          {p.age ? <Text variant="title" tone="muted">{`, ${p.age}`}</Text> : null}
        </Text>
        {p.isDemo ? <Chip label="Démo" highlighted /> : null}
      </View>
      <View style={styles.metas}>
        {p.recentlyActive ? <Meta icon="ellipse" label="Actif·ve récemment" /> : null}
        {p.jobTitle ? <Meta icon="briefcase-outline" label={p.jobTitle} /> : null}
        {p.city ? <Meta icon="home-outline" label={p.city} /> : null}
        {distance ? <Meta icon="navigate-outline" label={distance} /> : null}
      </View>
      {p.bio ? (
        <View style={styles.block}>
          <Text variant="overline" tone="subtle">
            À propos
          </Text>
          <Text>{p.bio}</Text>
        </View>
      ) : null}
      {p.interests.length > 0 ? (
        <View style={styles.block}>
          <Text variant="overline" tone="subtle">
            Centres d&apos;intérêt
          </Text>
          <View style={styles.chips}>
            {p.interests.map((i) => (
              <Chip key={i.id} label={i.label} highlighted={"shared" in i && i.shared} />
            ))}
          </View>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.md },
  titleRow: { flexDirection: "row", alignItems: "center", gap: spacing.sm, flexWrap: "wrap" },
  metas: { gap: spacing.xxs + 2 },
  meta: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  block: { gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
