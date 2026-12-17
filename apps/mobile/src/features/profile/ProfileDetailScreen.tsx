import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import React, { useState } from "react";
import { ScrollView, View, useWindowDimensions } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { errorMessage, isApiError, mediaUrl } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { SwipeAction } from "../../api/types";
import { useProfile } from "../../hooks/queries";
import { useSafety } from "../../hooks/useSafety";
import { emit, pendingLikes } from "../../lib/events";
import { formatDistance } from "../../lib/format";
import { genderLabels, goalLabels } from "../../lib/labels";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { ActionSheet, Card, Chip, DemoBadge, ErrorState, IconButton, LoadingState, Screen, Text, toast } from "../../ui";

export function ProfileDetailScreen({ navigation, route }: AppScreenProps<"ProfileDetail">) {
  const { userId, source } = route.params;
  const { colors, spacing, radii } = useTheme();
  const insets = useSafeAreaInsets();
  const { width } = useWindowDimensions();
  const profile = useProfile(userId);
  const [page, setPage] = useState(0);
  const [menu, setMenu] = useState(false);
  const [busy, setBusy] = useState(false);
  const safety = useSafety(() => navigation.goBack());

  const swipe = async (action: SwipeAction) => {
    setBusy(true);
    if (action === "like") pendingLikes.add(userId);
    try {
      const res = await discoveryApi.swipe(userId, action);
      emit("swiped", { userId, action, match: res.match });
      navigation.goBack();
    } catch (e) {
      if (isApiError(e, "already_swiped")) {
        emit("swiped", { userId, action, match: null });
        navigation.goBack();
      } else {
        toast(errorMessage(e), "error");
      }
    } finally {
      pendingLikes.delete(userId);
      setBusy(false);
    }
  };

  if (profile.isPending) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (profile.isError) {
    return (
      <Screen>
        <IconButton icon="close" label="Fermer" onPress={() => navigation.goBack()} />
        <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />
      </Screen>
    );
  }

  const p = profile.data;
  const photoWidth = Math.min(width, 640);
  const distance = formatDistance(p.distanceKm);

  return (
    <Screen padded={false} edges={["left", "right"]}>
      <ScrollView contentContainerStyle={{ paddingBottom: source === "discover" ? 120 : spacing.xxl }} showsVerticalScrollIndicator={false}>
        <View style={{ width: photoWidth, alignSelf: "center" }}>
          <ScrollView
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            onMomentumScrollEnd={(e) => setPage(Math.round(e.nativeEvent.contentOffset.x / photoWidth))}
          >
            {p.photos.map((photo, i) => (
              <Image
                key={photo.id}
                source={{ uri: mediaUrl(photo.url) }}
                style={{ width: photoWidth, height: photoWidth * 1.25, backgroundColor: colors.surfaceAlt }}
                contentFit="cover"
                accessibilityLabel={`Photo ${i + 1} de ${p.firstName}`}
              />
            ))}
          </ScrollView>
          <View
            style={{
              position: "absolute",
              top: insets.top + spacing.xs,
              left: spacing.md,
              right: spacing.md,
              flexDirection: "row",
              justifyContent: "space-between"
            }}
          >
            <IconButton icon="chevron-down" label="Fermer" onPress={() => navigation.goBack()} background="rgba(0,0,0,0.35)" color="#FFFFFF" />
            {source !== "self" ? (
              <IconButton icon="ellipsis-horizontal" label="Options de sécurité" onPress={() => setMenu(true)} background="rgba(0,0,0,0.35)" color="#FFFFFF" />
            ) : null}
          </View>
          {p.photos.length > 1 ? (
            <View style={{ position: "absolute", bottom: spacing.sm, alignSelf: "center", flexDirection: "row", gap: 6 }}>
              {p.photos.map((ph, i) => (
                <View key={ph.id} style={{ width: 7, height: 7, borderRadius: 4, backgroundColor: i === page ? "#FFFFFF" : "rgba(255,255,255,0.45)" }} />
              ))}
            </View>
          ) : null}
        </View>

        <View style={{ padding: spacing.lg, gap: spacing.md, maxWidth: 640, width: "100%", alignSelf: "center" }}>
          <View style={{ gap: 4 }}>
            {p.isDemo ? <DemoBadge /> : null}
            <Text variant="display" accessibilityRole="header">
              {p.firstName}, {p.age}
            </Text>
            <View style={{ flexDirection: "row", flexWrap: "wrap", gap: spacing.md }}>
              {distance ? <Fact icon="location-outline" label={distance} /> : null}
              {p.city ? <Fact icon="business-outline" label={p.city} /> : null}
              {p.jobTitle ? <Fact icon="briefcase-outline" label={p.jobTitle} /> : null}
            </View>
          </View>

          {p.bio ? (
            <Card title="À propos">
              <Text>{p.bio}</Text>
            </Card>
          ) : null}

          <Card title="Infos">
            <Fact icon="heart-outline" label={goalLabels[p.relationshipGoal]} />
            <Fact icon="person-outline" label={genderLabels[p.gender]} />
            {p.heightCm ? <Fact icon="resize-outline" label={`${p.heightCm} cm`} /> : null}
          </Card>

          {p.interests.length > 0 ? (
            <Card title="Centres d'intérêt">
              <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
                {p.interests.map((i) => (
                  <Chip key={i.slug} label={i.label} />
                ))}
              </View>
            </Card>
          ) : null}
        </View>
      </ScrollView>

      {source === "discover" ? (
        <View
          style={{
            position: "absolute",
            bottom: insets.bottom + spacing.lg,
            alignSelf: "center",
            flexDirection: "row",
            gap: spacing.xl,
            backgroundColor: colors.elevated,
            padding: spacing.sm,
            borderRadius: radii.pill,
            shadowColor: colors.shadow,
            shadowOpacity: 0.15,
            shadowRadius: 18,
            elevation: 6
          }}
        >
          <IconButton
            icon="close"
            label={`Passer ${p.firstName}`}
            size={60}
            color={colors.pass}
            background={colors.surfaceAlt}
            disabled={busy}
            onPress={() => void swipe("pass")}
          />
          <IconButton
            testID="profile-like"
            icon="heart"
            label={`Aimer ${p.firstName}`}
            size={60}
            color={colors.onPrimary}
            background={colors.like}
            disabled={busy}
            onPress={() => void swipe("like")}
          />
        </View>
      ) : null}

      <ActionSheet
        visible={menu}
        title={p.firstName}
        onClose={() => setMenu(false)}
        actions={[
          { label: `Signaler ${p.firstName}`, icon: "flag-outline", destructive: true, onPress: () => safety.report(p.id, p.firstName) },
          { label: `Bloquer ${p.firstName}`, icon: "hand-left-outline", destructive: true, onPress: () => void safety.block(p.id, p.firstName) }
        ]}
      />
      {safety.element}
    </Screen>
  );
}

function Fact({ icon, label }: { icon: keyof typeof Ionicons.glyphMap; label: string }) {
  const { colors } = useTheme();
  return (
    <View style={{ flexDirection: "row", alignItems: "center", gap: 6 }}>
      <Ionicons name={icon} size={17} color={colors.textMuted} />
      <Text tone="muted">{label}</Text>
    </View>
  );
}
