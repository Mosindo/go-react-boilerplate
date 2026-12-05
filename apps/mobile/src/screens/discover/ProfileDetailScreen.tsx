import React, { useState } from "react";
import {
  ScrollView,
  StyleSheet,
  useWindowDimensions,
  View,
  type NativeScrollEvent,
  type NativeSyntheticEvent
} from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { resolveMediaUrl } from "../../api/config";
import { profileApi, safetyApi } from "../../api/endpoints";
import { queryKeys } from "../../hooks/queryClient";
import type { RootScreenProps } from "../../navigation/types";
import { colors, radii, spacing } from "../../theme/tokens";
import { Button, Chip, ErrorState, IconButton, LoadingState, Text, confirmAction, showToast } from "../../ui";
import { formatDistance, genderLabel } from "../../utils/format";
import { emitDeckDecision } from "./deckEvents";
import { SafeAreaView } from "react-native-safe-area-context";

export default function ProfileDetailScreen({ navigation, route }: RootScreenProps<"ProfileDetail">) {
  const { userId, card: initial } = route.params;
  const fromDeck = !!initial;
  const client = useQueryClient();
  const { width } = useWindowDimensions();
  const [photoIndex, setPhotoIndex] = useState(0);
  const query = useQuery({
    queryKey: queryKeys.profile(userId),
    queryFn: () => profileApi.view(userId),
    initialData: initial,
    staleTime: initial ? 60_000 : 0
  });

  if (query.isLoading) {
    return <LoadingState />;
  }
  if (!query.data) {
    return (
      <SafeAreaView style={styles.root}>
        <IconButton icon="close" label="Fermer" onPress={() => navigation.goBack()} />
        <ErrorState message={errorMessage(query.error, "Ce profil n'est plus disponible.")} />
      </SafeAreaView>
    );
  }
  const card = query.data;
  const photoWidth = Math.min(width, 640);
  const distance = formatDistance(card.distanceKm);

  const onScroll = (e: NativeSyntheticEvent<NativeScrollEvent>) => {
    setPhotoIndex(Math.round(e.nativeEvent.contentOffset.x / photoWidth));
  };

  const decide = (action: "like" | "pass") => {
    navigation.goBack();
    emitDeckDecision({ userId, action });
  };

  const block = async () => {
    const ok = await confirmAction({
      title: `Bloquer ${card.firstName} ?`,
      message:
        "Vous ne vous verrez plus, et votre éventuelle conversation sera supprimée. Vous pourrez débloquer depuis les réglages.",
      confirmLabel: "Bloquer",
      destructive: true
    });
    if (!ok) {
      return;
    }
    try {
      await safetyApi.block(userId);
      emitDeckDecision({ userId, action: "remove" });
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.blocks });
      showToast(`${card.firstName} a été bloqué·e.`);
      navigation.popToTop();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <View style={styles.root} testID="profile-detail">
      <ScrollView contentContainerStyle={styles.scroll}>
        <View style={[styles.photos, { width: photoWidth, height: photoWidth * 1.25 }]}>
          <ScrollView
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            onMomentumScrollEnd={onScroll}
            onScroll={onScroll}
            scrollEventThrottle={64}
          >
            {card.photos.map((p, i) => (
              <Image
                key={p.id}
                source={{ uri: resolveMediaUrl(p.url) }}
                style={{ width: photoWidth, height: photoWidth * 1.25 }}
                contentFit="cover"
                accessibilityLabel={`Photo ${i + 1} sur ${card.photos.length}`}
              />
            ))}
          </ScrollView>
          {card.photos.length > 1 ? (
            <View style={styles.dots} pointerEvents="none">
              {card.photos.map((p, i) => (
                <View key={p.id} style={[styles.dot, i === photoIndex ? styles.dotActive : null]} />
              ))}
            </View>
          ) : null}
          <SafeAreaView style={styles.close} edges={["top"]}>
            <IconButton
              icon="chevron-down"
              label="Fermer le profil"
              onPress={() => navigation.goBack()}
              background={colors.scrim}
              testID="profile-detail-close"
            />
          </SafeAreaView>
        </View>
        <View style={styles.body}>
          <View>
            <Text variant="display">
              {card.firstName}, {card.age}
            </Text>
            {card.isDemo ? (
              <Text variant="caption" tone="gold">
                Profil de démonstration
              </Text>
            ) : null}
          </View>
          <View style={styles.facts}>
            <Fact icon="person-outline" text={genderLabel(card.gender)} />
            {card.jobTitle ? <Fact icon="briefcase-outline" text={card.jobTitle} /> : null}
            {card.city ? <Fact icon="business-outline" text={card.city} /> : null}
            {distance ? <Fact icon="location-outline" text={distance} /> : null}
          </View>
          {card.bio ? (
            <View style={styles.block}>
              <Text variant="micro" tone="subtle">
                À PROPOS
              </Text>
              <Text>{card.bio}</Text>
            </View>
          ) : null}
          {card.interests.length > 0 ? (
            <View style={styles.block}>
              <Text variant="micro" tone="subtle">
                CENTRES D’INTÉRÊT
              </Text>
              <View style={styles.chips}>
                {card.interests.map((i) => (
                  <Chip key={i.slug} label={i.label} />
                ))}
              </View>
            </View>
          ) : null}
          <View style={styles.safety}>
            <Button
              label={`Signaler ${card.firstName}`}
              variant="ghost"
              icon={<Ionicons name="flag-outline" size={18} color={colors.text} />}
              onPress={() => navigation.navigate("Report", { userId, firstName: card.firstName })}
              testID="profile-report"
            />
            <Button
              label={`Bloquer ${card.firstName}`}
              variant="ghost"
              icon={<Ionicons name="ban-outline" size={18} color={colors.text} />}
              onPress={block}
              testID="profile-block"
            />
          </View>
        </View>
      </ScrollView>
      {fromDeck ? (
        <SafeAreaView edges={["bottom"]} style={styles.decision}>
          <IconButton
            icon="close"
            label="Passer"
            onPress={() => decide("pass")}
            diameter={60}
            size={28}
            color={colors.textMuted}
            background={colors.surfaceRaised}
          />
          <IconButton
            icon="heart"
            label="Aimer"
            onPress={() => decide("like")}
            diameter={68}
            size={32}
            color={colors.accentText}
            background={colors.accent}
            testID="profile-like"
          />
        </SafeAreaView>
      ) : null}
    </View>
  );
}

function Fact({ icon, text }: { icon: React.ComponentProps<typeof Ionicons>["name"]; text: string }) {
  return (
    <View style={styles.fact}>
      <Ionicons name={icon} size={16} color={colors.textMuted} />
      <Text tone="muted">{text}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, backgroundColor: colors.background },
  scroll: { paddingBottom: 120, alignItems: "center" },
  photos: { backgroundColor: colors.surfaceRaised },
  dots: { position: "absolute", bottom: spacing.sm, alignSelf: "center", flexDirection: "row", gap: 6 },
  dot: { width: 7, height: 7, borderRadius: 4, backgroundColor: "rgba(255,255,255,0.4)" },
  dotActive: { backgroundColor: colors.white },
  close: { position: "absolute", top: 0, left: spacing.sm },
  body: { padding: spacing.lg, gap: spacing.lg, width: "100%", maxWidth: 640 },
  facts: { gap: spacing.xs },
  fact: { flexDirection: "row", gap: spacing.xs, alignItems: "center" },
  block: { gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 6 },
  safety: {
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: colors.border,
    paddingTop: spacing.md,
    gap: spacing.xxs
  },
  decision: {
    position: "absolute",
    bottom: 0,
    left: 0,
    right: 0,
    flexDirection: "row",
    justifyContent: "center",
    gap: spacing.xxl,
    paddingVertical: spacing.md,
    backgroundColor: "rgba(20,16,15,0.9)",
    borderTopLeftRadius: radii.xl,
    borderTopRightRadius: radii.xl
  }
});
