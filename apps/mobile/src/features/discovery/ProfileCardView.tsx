import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import { Ionicons } from "@expo/vector-icons";
import type { ProfileCard } from "../../api/types";
import { distanceLabel } from "../../lib/format";
import { goalLabels } from "../../lib/labels";
import { useTheme } from "../../theme";
import { ProfilePhoto, Text } from "../../ui";

type Props = {
  profile: ProfileCard;
  onOpen: () => void;
};

/** Full-bleed card; tap left/right to browse photos, tap the name for details. */
export function ProfileCardView({ profile, onOpen }: Props) {
  const { colors, radii, spacing } = useTheme();
  const [index, setIndex] = useState(0);
  const photo = profile.photos[index] ?? profile.photos[0];
  const distance = distanceLabel(profile.distanceKm);
  const shared = profile.interests.filter((i) => profile.sharedInterests.includes(i.slug));

  const step = (delta: number) => setIndex((i) => Math.max(0, Math.min(profile.photos.length - 1, i + delta)));

  return (
    <View style={[styles.card, { borderRadius: radii.xl, backgroundColor: colors.surfaceMuted }]}>
      <ProfilePhoto accessibilityLabel={`Photo de ${profile.firstName}`} photo={photo} priority="high" style={StyleSheet.absoluteFill} />
      <View style={[styles.bars, { padding: spacing.sm }]}>
        {profile.photos.length > 1
          ? profile.photos.map((p, i) => (
              <View key={p.id} style={{ flex: 1, height: 3, borderRadius: 2, backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }} />
            ))
          : null}
      </View>
      <View style={styles.tapZones}>
        <Pressable accessibilityLabel="Photo précédente" onPress={() => step(-1)} style={{ flex: 1 }} />
        <Pressable accessibilityLabel="Photo suivante" onPress={() => step(1)} style={{ flex: 1 }} />
      </View>
      <LinearGradient colors={["transparent", "rgba(15,8,10,0.85)"]} pointerEvents="box-none" style={[styles.info, { padding: spacing.lg, paddingTop: 80 }]}>
        <Pressable accessibilityHint="Ouvre le profil complet" accessibilityRole="button" onPress={onOpen} style={{ gap: 6 }}>
          <View style={{ flexDirection: "row", alignItems: "baseline", gap: 10 }}>
            <Text serif tone="inverse" variant="display">
              {profile.firstName}
            </Text>
            <Text tone="inverse" variant="title" style={{ fontWeight: "400" }}>
              {profile.age}
            </Text>
            <Ionicons color="#FFFFFF" name="information-circle-outline" size={22} style={{ marginLeft: "auto" }} />
          </View>
          {profile.occupation ? (
            <Text tone="inverse" style={{ opacity: 0.9 }}>
              {profile.occupation}
            </Text>
          ) : null}
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8, alignItems: "center" }}>
            {distance ? <Meta icon="location-outline" label={profile.city ? `${profile.city} · ${distance.toLowerCase()}` : distance} /> : profile.city ? <Meta icon="location-outline" label={profile.city} /> : null}
            <Meta icon="heart-outline" label={goalLabels[profile.relationshipGoal]} />
          </View>
          {shared.length > 0 ? (
            <Text tone="inverse" variant="caption" style={{ opacity: 0.9 }}>
              En commun : {shared.map((i) => i.label).join(", ")}
            </Text>
          ) : null}
        </Pressable>
      </LinearGradient>
    </View>
  );
}

function Meta({ icon, label }: { icon: keyof typeof Ionicons.glyphMap; label: string }) {
  return (
    <View style={{ flexDirection: "row", alignItems: "center", gap: 4, backgroundColor: "rgba(255,255,255,0.16)", borderRadius: 999, paddingHorizontal: 10, paddingVertical: 4 }}>
      <Ionicons color="#FFFFFF" name={icon} size={14} />
      <Text tone="inverse" variant="caption">
        {label}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { flex: 1, overflow: "hidden" },
  bars: { position: "absolute", top: 0, left: 0, right: 0, flexDirection: "row", gap: 4, zIndex: 2 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", bottom: 160 },
  info: { position: "absolute", left: 0, right: 0, bottom: 0 }
});
