import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import { LinearGradient } from "expo-linear-gradient";
import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { mediaUrl } from "../../api/client";
import type { PublicProfile } from "../../api/types";
import { formatDistance } from "../../lib/format";
import { goalShortLabels } from "../../lib/labels";
import { useTheme } from "../../theme/ThemeProvider";
import { DemoBadge, Text } from "../../ui";

type Props = {
  profile: PublicProfile;
  onOpen: () => void;
};

/** Visual card: tap left/right edges to browse photos, tap the info area to open the full profile. */
export function ProfileCard({ profile, onOpen }: Props) {
  const { colors, radii, spacing } = useTheme();
  const [index, setIndex] = useState(0);
  const photo = profile.photos[index] ?? profile.photos[0];
  const distance = formatDistance(profile.distanceKm);

  return (
    <View style={[styles.card, { borderRadius: radii.xl, backgroundColor: colors.surfaceAlt, shadowColor: colors.shadow }]}>
      {photo ? (
        <Image
          source={{ uri: mediaUrl(photo.url) }}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          transition={200}
          cachePolicy="memory-disk"
          accessibilityLabel={`Photo de ${profile.firstName}`}
        />
      ) : null}

      {profile.photos.length > 1 ? (
        <View style={[styles.bars, { padding: spacing.sm }]}>
          {profile.photos.map((p, i) => (
            <View key={p.id} style={{ flex: 1, height: 3, borderRadius: 2, backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }} />
          ))}
        </View>
      ) : null}

      <View style={styles.tapZones}>
        <Pressable accessibilityLabel="Photo précédente" style={{ flex: 1 }} onPress={() => setIndex((i) => Math.max(0, i - 1))} />
        <Pressable accessibilityLabel="Photo suivante" style={{ flex: 1 }} onPress={() => setIndex((i) => Math.min(profile.photos.length - 1, i + 1))} />
      </View>

      <LinearGradient
        colors={["transparent", "rgba(15,8,12,0.55)", "rgba(15,8,12,0.92)"]}
        style={[styles.info, { padding: spacing.lg, paddingTop: spacing.xxxl }]}
        pointerEvents="box-none"
      >
        <Pressable accessibilityRole="button" accessibilityLabel={`Voir le profil complet de ${profile.firstName}`} onPress={onOpen} style={{ gap: 6 }}>
          {profile.isDemo ? <DemoBadge /> : null}
          <View style={{ flexDirection: "row", alignItems: "flex-end", gap: 8 }}>
            <Text variant="title" tone="inverse" style={{ fontSize: 30 }} numberOfLines={1}>
              {profile.firstName}
            </Text>
            <Text variant="heading" tone="inverse" style={{ fontWeight: "400", marginBottom: 2 }}>
              {profile.age}
            </Text>
            <View style={{ flex: 1 }} />
            <Ionicons name="information-circle-outline" size={26} color="#FFFFFF" />
          </View>
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 12 }}>
            {distance ? <Meta icon="location-outline" label={distance} /> : null}
            {profile.jobTitle ? <Meta icon="briefcase-outline" label={profile.jobTitle} /> : null}
            <Meta icon="heart-outline" label={goalShortLabels[profile.relationshipGoal]} />
          </View>
          {profile.bio ? (
            <Text tone="inverse" numberOfLines={2} style={{ opacity: 0.92 }}>
              {profile.bio}
            </Text>
          ) : null}
          {profile.interests.length > 0 ? (
            <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 6, marginTop: 2 }}>
              {profile.interests.slice(0, 4).map((i) => (
                <View key={i.slug} style={{ paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999, backgroundColor: "rgba(255,255,255,0.18)" }}>
                  <Text variant="caption" tone="inverse">
                    {i.label}
                  </Text>
                </View>
              ))}
            </View>
          ) : null}
        </Pressable>
      </LinearGradient>
    </View>
  );
}

function Meta({ icon, label }: { icon: keyof typeof Ionicons.glyphMap; label: string }) {
  return (
    <View style={{ flexDirection: "row", alignItems: "center", gap: 4 }}>
      <Ionicons name={icon} size={15} color="#FFFFFF" />
      <Text variant="caption" tone="inverse">
        {label}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { flex: 1, overflow: "hidden", shadowOpacity: 0.18, shadowRadius: 24, shadowOffset: { width: 0, height: 12 }, elevation: 8 },
  bars: { position: "absolute", top: 0, left: 0, right: 0, flexDirection: "row", gap: 4, zIndex: 2 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", bottom: "35%" },
  info: { position: "absolute", left: 0, right: 0, bottom: 0 }
});
