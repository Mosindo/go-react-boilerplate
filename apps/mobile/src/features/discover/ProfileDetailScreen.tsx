import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import React, { useState } from "react";
import { ScrollView, StyleSheet, View, useWindowDimensions } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { mediaUrl } from "../../api/client";
import { formatDistance, genderLabel } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { usePublicProfile } from "../../state/queries";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Chip, ErrorState, IconButton, LoadingState, Text } from "../../ui";
import { useSwipe } from "./useSwipe";

export function ProfileDetailScreen({ navigation, route }: AppScreenProps<"ProfileDetail">) {
  const { userId, actions = "none" } = route.params;
  const { colors } = useTheme();
  const { width } = useWindowDimensions();
  const query = usePublicProfile(userId);
  const profile = query.data ?? route.params.profile;
  const swipe = useSwipe();
  const [page, setPage] = useState(0);
  const photoWidth = Math.min(width, 640);

  if (!profile) {
    return (
      <SafeAreaView style={[styles.root, { backgroundColor: colors.background }]}>
        {query.isLoading ? (
          <LoadingState />
        ) : (
          <ErrorState title="Profil indisponible" message="Ce profil n'est plus accessible." actionLabel="Fermer" onAction={navigation.goBack} />
        )}
      </SafeAreaView>
    );
  }

  const answer = (action: "like" | "pass") => {
    swipe.mutate({ profile, action });
    navigation.goBack();
  };
  const distance = formatDistance(profile.distanceKm);

  return (
    <SafeAreaView edges={["bottom"]} style={[styles.root, { backgroundColor: colors.background }]} testID="profile-detail">
      <ScrollView contentContainerStyle={styles.scroll}>
        <View style={{ width: photoWidth, alignSelf: "center" }}>
          <ScrollView
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            onMomentumScrollEnd={(e) => setPage(Math.round(e.nativeEvent.contentOffset.x / photoWidth))}
          >
            {profile.photos.map((p, i) => (
              <Image
                key={p.id}
                source={{ uri: mediaUrl(p.url) ?? undefined }}
                style={{ width: photoWidth, height: photoWidth * 1.25 }}
                contentFit="cover"
                transition={150}
                accessibilityLabel={`Photo ${i + 1} de ${profile.firstName}`}
              />
            ))}
          </ScrollView>
          {profile.photos.length > 1 ? (
            <View style={styles.dots}>
              {profile.photos.map((p, i) => (
                <View key={p.id} style={[styles.dot, { backgroundColor: i === page ? "#FFFFFF" : "rgba(255,255,255,0.45)" }]} />
              ))}
            </View>
          ) : null}
          <IconButton icon="chevron-down" label="Fermer" onPress={navigation.goBack} background="rgba(0,0,0,0.35)" color="#FFFFFF" style={styles.close} />
        </View>

        <View style={styles.content}>
          <Text variant="display">
            {profile.firstName}, {profile.age}
          </Text>
          <View style={styles.metaRow}>
            <Meta icon="person-outline" text={genderLabel(profile.gender)} />
            {distance ? <Meta icon="location-outline" text={distance} /> : null}
            {profile.city ? <Meta icon="home-outline" text={profile.city} /> : null}
            {profile.recentlyActive ? <Meta icon="ellipse" text="En ligne récemment" tint={colors.success} /> : null}
          </View>
          {profile.isDemo ? (
            <Text variant="caption" tone="primary">
              Profil de démonstration : ce n’est pas un vrai membre.
            </Text>
          ) : null}
          {profile.bio ? (
            <View style={styles.block}>
              <Text variant="label" tone="muted">
                À propos
              </Text>
              <Text variant="lead">{profile.bio}</Text>
            </View>
          ) : null}
          {profile.interests.length > 0 ? (
            <View style={styles.block}>
              <Text variant="label" tone="muted">
                Centres d’intérêt
              </Text>
              <View style={styles.chips}>
                {profile.interests.map((i) => (
                  <Chip key={i.id} label={i.label} tone="highlight" />
                ))}
              </View>
            </View>
          ) : null}
          <View style={[styles.safety, { borderTopColor: colors.border }]}>
            <Button
              label={`Signaler ${profile.firstName}`}
              variant="ghost"
              icon={<Ionicons name="flag-outline" size={18} color={colors.text} />}
              onPress={() => navigation.navigate("Report", { userId: profile.userId, firstName: profile.firstName })}
              testID="detail-report"
            />
          </View>
        </View>
      </ScrollView>
      {actions === "swipe" ? (
        <View style={[styles.actions, { backgroundColor: colors.background, borderTopColor: colors.border }]}>
          <IconButton icon="close" label="Passer" size={60} color={colors.pass} background={colors.surface} onPress={() => answer("pass")} />
          <IconButton
            icon="heart"
            label="J'aime"
            size={68}
            color={colors.onPrimary}
            background={colors.like}
            onPress={() => answer("like")}
            testID="detail-like"
          />
        </View>
      ) : null}
    </SafeAreaView>
  );
}

function Meta({ icon, text, tint }: { icon: React.ComponentProps<typeof Ionicons>["name"]; text: string; tint?: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.meta}>
      <Ionicons name={icon} size={icon === "ellipse" ? 10 : 16} color={tint ?? colors.textMuted} />
      <Text tone="muted">{text}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1 },
  scroll: { paddingBottom: spacing.xxl },
  dots: { position: "absolute", top: spacing.md, left: spacing.md, right: 64, flexDirection: "row", gap: 4 },
  dot: { flex: 1, height: 3, borderRadius: 2 },
  close: { position: "absolute", top: spacing.sm, right: spacing.sm },
  content: { padding: spacing.lg, gap: spacing.md, width: "100%", maxWidth: 640, alignSelf: "center" },
  metaRow: { flexDirection: "row", flexWrap: "wrap", gap: spacing.md },
  meta: { flexDirection: "row", alignItems: "center", gap: 4 },
  block: { gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  safety: { borderTopWidth: StyleSheet.hairlineWidth, paddingTop: spacing.md, marginTop: spacing.sm, borderRadius: radii.sm },
  actions: { flexDirection: "row", justifyContent: "center", gap: spacing.xxl, paddingVertical: spacing.md, borderTopWidth: StyleSheet.hairlineWidth }
});
