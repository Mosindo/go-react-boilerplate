import React from "react";
import { ScrollView, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { SafeAreaView } from "react-native-safe-area-context";
import { errorMessage } from "../../api/client";
import { useProfileCard } from "../../api/hooks";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { useSafetyMenu } from "../../components/SafetyMenu";
import { distanceLabel, genderLabels, goalLabels } from "../../lib/format";
import { useHandledProfiles } from "../../lib/handledProfiles";
import { useSwipe } from "../../lib/useSwipe";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Chip, ChipGroup, ErrorState, IconButton, LoadingState, Text } from "../../ui";

type Props = NativeStackScreenProps<AppStackParamList, "ProfileDetail">;

export function ProfileDetailScreen({ navigation, route }: Props) {
  const t = useTheme();
  const { width } = useWindowDimensions();
  const { userId, matchId } = route.params;
  const card = useProfileCard(userId);
  const handled = useHandledProfiles();
  const swipe = useSwipe();
  const safety = useSafetyMenu({
    userId,
    name: card.data?.firstName ?? "this person",
    matchId,
    onEnded: () => navigation.popToTop()
  });

  if (card.isLoading) {
    return <LoadingState />;
  }
  if (card.isError || !card.data) {
    return (
      <SafeAreaView style={{ flex: 1, backgroundColor: t.colors.background }}>
        <ErrorState message={errorMessage(card.error, "This profile is no longer available.")} onRetry={() => void card.refetch()} />
      </SafeAreaView>
    );
  }

  const p = card.data;
  const shared = new Set(p.sharedInterestIds);
  type Fact = { icon: keyof typeof Ionicons.glyphMap; text: string };
  const distance = distanceLabel(p.distanceKm);
  const candidates: (Fact | null)[] = [
    p.jobTitle ? { icon: "briefcase-outline", text: p.jobTitle } : null,
    p.city ? { icon: "home-outline", text: p.city } : null,
    distance ? { icon: "location-outline", text: distance } : null,
    { icon: "person-outline", text: genderLabels[p.gender] },
    p.heightCm ? { icon: "resize-outline", text: `${p.heightCm} cm` } : null,
    p.relationshipGoal ? { icon: "heart-outline", text: goalLabels[p.relationshipGoal] } : null
  ];
  const facts = candidates.filter((f): f is Fact => f !== null);
  const canSwipe = !matchId && !handled.has(userId);
  const photoHeight = Math.min(width, 640) * 1.25;

  return (
    <View style={{ flex: 1, backgroundColor: t.colors.background }}>
      <ScrollView contentContainerStyle={{ paddingBottom: 140 }}>
        <View style={{ width: "100%", maxWidth: 640, alignSelf: "center" }}>
          <PhotoCarousel photos={p.photos} name={p.firstName} style={{ width: "100%", height: photoHeight }} />
          <View style={{ padding: t.spacing.lg, gap: t.spacing.lg }}>
            <Text variant="title">
              {p.firstName}, {p.age}
            </Text>
            <View style={{ gap: t.spacing.sm }}>
              {facts.map((f) => (
                <View key={f.text} style={{ flexDirection: "row", alignItems: "center", gap: t.spacing.sm }}>
                  <Ionicons name={f.icon} size={18} color={t.colors.textMuted} />
                  <Text tone="muted">{f.text}</Text>
                </View>
              ))}
            </View>
            {p.bio ? (
              <View style={{ gap: t.spacing.xs }}>
                <Text variant="overline" tone="subtle">
                  About
                </Text>
                <Text>{p.bio}</Text>
              </View>
            ) : null}
            {p.interests.length > 0 ? (
              <View style={{ gap: t.spacing.sm }}>
                <Text variant="overline" tone="subtle">
                  Interests
                </Text>
                <ChipGroup>
                  {p.interests.map((i) => (
                    <Chip key={i.id} label={i.label} highlighted={shared.has(i.id)} />
                  ))}
                </ChipGroup>
                {shared.size > 0 ? (
                  <Text variant="caption" tone="primary">
                    Highlighted interests are ones you share.
                  </Text>
                ) : null}
              </View>
            ) : null}
            <Text
              tone="primary"
              variant="label"
              onPress={safety.open}
              accessibilityRole="button"
              style={{ paddingVertical: t.spacing.sm }}
              testID="profile-safety"
            >
              Block or report {p.firstName}
            </Text>
          </View>
        </View>
      </ScrollView>

      <SafeAreaView edges={["top"]} style={{ position: "absolute", top: 0, left: 0, right: 0 }} pointerEvents="box-none">
        <View style={{ flexDirection: "row", justifyContent: "space-between", padding: t.spacing.sm }} pointerEvents="box-none">
          <IconButton
            icon="chevron-down"
            label="Close profile"
            background="rgba(0,0,0,0.35)"
            color="#FFFFFF"
            onPress={() => navigation.goBack()}
          />
          <IconButton icon="ellipsis-horizontal" label="More options" background="rgba(0,0,0,0.35)" color="#FFFFFF" onPress={safety.open} />
        </View>
      </SafeAreaView>

      {canSwipe ? (
        <SafeAreaView edges={["bottom"]} style={{ position: "absolute", bottom: 0, left: 0, right: 0 }} pointerEvents="box-none">
          <View
            style={{ flexDirection: "row", justifyContent: "center", gap: t.spacing.xxl, padding: t.spacing.md }}
            pointerEvents="box-none"
          >
            <IconButton
              icon="close"
              label={`Pass on ${p.firstName}`}
              size={60}
              color={t.colors.pass}
              background={t.colors.surface}
              style={[t.shadow, { borderWidth: 1, borderColor: t.colors.border }]}
              onPress={() => {
                void swipe(p.userId, "pass");
                navigation.goBack();
              }}
            />
            <IconButton
              icon="heart"
              label={`Like ${p.firstName}`}
              size={60}
              color={t.colors.onPrimary}
              background={t.colors.like}
              style={t.shadow}
              onPress={() => {
                void swipe(p.userId, "like");
                navigation.goBack();
              }}
            />
          </View>
        </SafeAreaView>
      ) : null}
      {safety.element}
    </View>
  );
}
