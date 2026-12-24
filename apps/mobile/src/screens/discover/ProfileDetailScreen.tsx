import { Ionicons } from "@expo/vector-icons";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import React, { useState } from "react";
import { ScrollView, StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { ApiError, errorMessage } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { Conversation, Page, SwipeAction } from "../../api/types";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { showMatch } from "../../components/matchStore";
import { openSafetyMenu } from "../../components/safety";
import { keys } from "../../hooks/queryClient";
import { usePublicProfile } from "../../hooks/queries";
import type { MainStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Chip, ErrorState, IconButton, LoadingState, Text, showToast } from "../../ui";
import { formatDistance, genderLabels, goalLabels } from "../../utils/format";
import { emitDeckEvent } from "./deckEvents";

type Props = NativeStackScreenProps<MainStackParamList, "ProfileDetail">;

export default function ProfileDetailScreen({ navigation, route }: Props) {
  const { userId, preview } = route.params;
  const { colors, spacing, radii } = useTheme();
  const client = useQueryClient();
  const query = usePublicProfile(userId);
  const [acting, setActing] = useState(false);

  if (query.isLoading) {
    return (
      <SafeAreaView style={[styles.flex, { backgroundColor: colors.background }]}>
        <LoadingState />
      </SafeAreaView>
    );
  }
  if (!query.data) {
    return (
      <SafeAreaView style={[styles.flex, { backgroundColor: colors.background }]}>
        <View style={styles.topBar}>
          <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        </View>
        <ErrorState message={errorMessage(query.error, "Ce profil n'est plus disponible.")} />
      </SafeAreaView>
    );
  }

  const profile = query.data;
  const shared = new Set(profile.sharedInterests);
  const distance = formatDistance(profile.distanceKm);

  const conversationId = (): string | undefined => {
    const data = client.getQueryData<InfiniteData<Page<Conversation>>>(keys.conversations);
    return data?.pages.flatMap((p) => p.items).find((c) => c.matchId === profile.matchId)?.id;
  };

  const act = async (action: SwipeAction) => {
    setActing(true);
    try {
      const result = await discoveryApi.swipe(profile.userId, action);
      emitDeckEvent({ type: "removed", userId: profile.userId });
      void client.invalidateQueries({ queryKey: keys.likes });
      if (result.matched && result.match) {
        void client.invalidateQueries({ queryKey: keys.conversations });
        showMatch(result.match);
      }
      navigation.goBack();
    } catch (e) {
      if (e instanceof ApiError && e.code === "already_swiped") {
        emitDeckEvent({ type: "removed", userId: profile.userId });
        showToast("Vous avez déjà répondu à ce profil.");
        navigation.goBack();
      } else {
        showToast(errorMessage(e), "error");
      }
    } finally {
      setActing(false);
    }
  };

  const facts: { icon: keyof typeof Ionicons.glyphMap; text: string }[] = [
    ...(distance ? [{ icon: "location-outline" as const, text: profile.city ? `${profile.city} · ${distance}` : distance }] : []),
    ...(!distance && profile.city ? [{ icon: "location-outline" as const, text: profile.city }] : []),
    ...(profile.jobTitle ? [{ icon: "briefcase-outline" as const, text: profile.jobTitle }] : []),
    { icon: "person-outline", text: genderLabels[profile.gender] },
    { icon: "sparkles-outline", text: goalLabels[profile.relationshipGoal] }
  ];

  return (
    <SafeAreaView
      style={[styles.flex, { backgroundColor: colors.background }]}
      edges={["top", "left", "right", "bottom"]}
      testID="profile-detail"
    >
      <ScrollView contentContainerStyle={{ paddingBottom: spacing.xxl }}>
        <View style={styles.maxWidth}>
          <PhotoCarousel photos={profile.photos} style={[styles.photos, { borderRadius: radii.xl }]}>
            <View style={styles.overlayBar}>
              <IconButton icon="chevron-down" label="Fermer" variant="onPhoto" onPress={() => navigation.goBack()} testID="profile-close" />
              {!preview ? (
                <IconButton
                  icon="ellipsis-horizontal"
                  label="Bloquer ou signaler"
                  variant="onPhoto"
                  onPress={async () => {
                    if (await openSafetyMenu({ userId: profile.userId, firstName: profile.firstName, matchId: profile.matchId })) {
                      navigation.goBack();
                    }
                  }}
                  testID="profile-safety"
                />
              ) : null}
            </View>
          </PhotoCarousel>

          <View style={[styles.body, { paddingHorizontal: spacing.lg, gap: spacing.md }]}>
            <View style={styles.nameRow}>
              <Text variant="display">
                {profile.firstName}, {profile.age}
              </Text>
              {profile.isDemo ? <Chip label="Profil de démo" tone="highlight" /> : null}
            </View>
            <View style={{ gap: spacing.xs }}>
              {facts.map((f) => (
                <View key={f.text} style={styles.fact}>
                  <Ionicons name={f.icon} size={18} color={colors.textMuted} />
                  <Text tone="muted">{f.text}</Text>
                </View>
              ))}
            </View>
            {profile.bio ? (
              <View style={{ gap: spacing.xs }}>
                <Text variant="heading">À propos</Text>
                <Text>{profile.bio}</Text>
              </View>
            ) : null}
            {profile.interests.length ? (
              <View style={{ gap: spacing.xs }}>
                <Text variant="heading">Centres d’intérêt</Text>
                {shared.size ? (
                  <Text variant="caption" tone="accent">
                    {shared.size} en commun avec vous
                  </Text>
                ) : null}
                <View style={styles.chips}>
                  {profile.interests.map((i) => (
                    <Chip
                      key={i.slug}
                      label={i.label}
                      tone={shared.has(i.slug) ? "highlight" : "default"}
                      icon={shared.has(i.slug) ? "heart" : undefined}
                    />
                  ))}
                </View>
              </View>
            ) : null}
          </View>
        </View>
      </ScrollView>

      {!preview ? (
        <View style={[styles.footer, { padding: spacing.md, borderTopColor: colors.border, backgroundColor: colors.background }]}>
          {profile.matchId ? (
            <Button
              label={`Écrire à ${profile.firstName}`}
              icon="chatbubble-ellipses-outline"
              fullWidth
              onPress={() => {
                const id = conversationId();
                if (id) {
                  navigation.navigate("Chat", { conversationId: id });
                } else {
                  navigation.navigate("Tabs", { screen: "Messages" });
                }
              }}
            />
          ) : (
            <View style={styles.actions}>
              <IconButton
                icon="close"
                label={`Passer ${profile.firstName}`}
                size={60}
                variant="pass"
                disabled={acting}
                onPress={() => act("pass")}
                testID="detail-pass"
              />
              <IconButton
                icon="heart"
                label={`Liker ${profile.firstName}`}
                size={60}
                variant="primary"
                disabled={acting}
                onPress={() => act("like")}
                testID="detail-like"
              />
            </View>
          )}
        </View>
      ) : null}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  topBar: { paddingHorizontal: 12, paddingVertical: 8 },
  maxWidth: { width: "100%", maxWidth: 560, alignSelf: "center" },
  photos: { aspectRatio: 4 / 5, margin: 12 },
  overlayBar: { position: "absolute", top: 18, left: 12, right: 12, flexDirection: "row", justifyContent: "space-between" },
  body: { paddingTop: 8 },
  nameRow: { flexDirection: "row", alignItems: "center", flexWrap: "wrap", gap: 10 },
  fact: { flexDirection: "row", alignItems: "center", gap: 10 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  footer: { borderTopWidth: StyleSheet.hairlineWidth, alignItems: "center" },
  actions: { flexDirection: "row", gap: 40, justifyContent: "center" }
});
