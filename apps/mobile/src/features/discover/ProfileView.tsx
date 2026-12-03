import React from "react";
import { ScrollView, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { PublicProfile } from "../../api/types";
import { distanceLabel, genderLabel } from "../../lib/format";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Chip, RemoteImage } from "../../ui";
import { PhotoCarousel } from "./PhotoCarousel";

/** Full public profile, used from discovery, likes and conversations. */
export function ProfileView({ profile, footer }: { profile: PublicProfile; footer?: React.ReactNode }) {
  const t = useTheme();
  const distance = distanceLabel(profile.distanceKm);
  return (
    <ScrollView contentContainerStyle={styles.content} testID="profile-view">
      <PhotoCarousel
        name={profile.firstName}
        photos={profile.photos}
        priority="high"
        style={[styles.hero, { borderRadius: t.radii.xl }]}
      />
      <View style={styles.block}>
        <View style={styles.nameRow}>
          <AppText variant="display">
            {profile.firstName}, {profile.age}
          </AppText>
          {profile.isDemo ? <DemoBadge /> : null}
        </View>
        <View style={styles.metaRow}>
          <Meta icon="person-outline" text={genderLabel(profile.gender)} />
          {profile.city ? <Meta icon="business-outline" text={profile.city} /> : null}
          {distance ? <Meta icon="location-outline" text={distance} /> : null}
        </View>
      </View>
      {profile.bio ? (
        <View style={[styles.card, { backgroundColor: t.colors.surface, borderColor: t.colors.border }]}>
          <AppText tone="subtle" variant="caption">
            À PROPOS
          </AppText>
          <AppText variant="lead">{profile.bio}</AppText>
        </View>
      ) : null}
      {profile.interests.length > 0 ? (
        <View style={styles.block}>
          <AppText tone="subtle" variant="caption">
            CENTRES D’INTÉRÊT
          </AppText>
          <View style={styles.chips}>
            {profile.interests.map((i) => (
              <Chip key={i.slug} label={i.label} />
            ))}
          </View>
        </View>
      ) : null}
      {profile.photos.slice(1).map((p) => (
        <RemoteImage key={p.id} style={[styles.extraPhoto, { borderRadius: t.radii.xl }]} url={p.url} />
      ))}
      {footer}
    </ScrollView>
  );
}

function Meta({ icon, text }: { icon: keyof typeof Ionicons.glyphMap; text: string }) {
  const t = useTheme();
  return (
    <View style={styles.meta}>
      <Ionicons color={t.colors.textMuted} name={icon} size={15} />
      <AppText tone="muted" variant="label">
        {text}
      </AppText>
    </View>
  );
}

export function DemoBadge() {
  const t = useTheme();
  return (
    <View
      accessibilityLabel="Profil de démonstration"
      style={[styles.demo, { backgroundColor: t.colors.surfaceAlt, borderColor: t.colors.accent }]}
    >
      <AppText style={{ color: t.colors.accent }} variant="caption">
        Profil démo
      </AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  content: { padding: 16, gap: 18, paddingBottom: 140, width: "100%", maxWidth: 560, alignSelf: "center" },
  hero: { width: "100%", aspectRatio: 4 / 5 },
  block: { gap: 8 },
  nameRow: { flexDirection: "row", alignItems: "center", gap: 10, flexWrap: "wrap" },
  metaRow: { flexDirection: "row", flexWrap: "wrap", gap: 14 },
  meta: { flexDirection: "row", alignItems: "center", gap: 4 },
  card: { borderRadius: 20, padding: 16, gap: 6, borderWidth: StyleSheet.hairlineWidth },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  extraPhoto: { width: "100%", aspectRatio: 4 / 5 },
  demo: { borderWidth: 1, borderRadius: 999, paddingHorizontal: 8, paddingVertical: 2 }
});
