import React, { useMemo, useState } from "react";
import { ScrollView, StyleSheet, View, useWindowDimensions } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import type { SwipeAction } from "../../api/types";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { ProfileDetails } from "../../components/ProfileDetails";
import { ReportDialog } from "../../components/ReportDialog";
import { useMyProfile, useProfileCard } from "../../hooks/queries";
import { useSafetyActions } from "../../hooks/useSafetyActions";
import type { AppScreenProps } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { showToast } from "../../shared/feedback";
import { Button, ErrorState, IconButton, LoadingState, colors, layout, spacing } from "../../shared/ui";
import { decide, findCard } from "../discover/deckStore";

export default function ProfileDetailScreen({ navigation, route }: AppScreenProps<"ProfileDetail">) {
  const { userId, fromDiscovery } = route.params;
  const deckCard = fromDiscovery ? findCard(userId) : undefined;
  const query = useProfileCard(userId);
  const profile = deckCard ?? query.data;
  const { data: me } = useMyProfile();
  const { showMatch } = useRealtime();
  const { width } = useWindowDimensions();
  const [reporting, setReporting] = useState(false);
  const { block } = useSafetyActions(() => navigation.popToTop());
  const sharedIds = useMemo(() => new Set(me?.interests.map((i) => i.id) ?? []), [me?.interests]);

  if (!profile && query.isLoading) {
    return <LoadingState />;
  }
  if (!profile) {
    return <ErrorState message="Ce profil n'est plus disponible." onRetry={() => navigation.goBack()} />;
  }

  async function answer(action: SwipeAction) {
    navigation.goBack();
    try {
      const match = await decide(userId, action);
      if (match) showMatch(match);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Action impossible.", "danger");
    }
  }

  const photoHeight = Math.min(width, layout.maxContentWidth) * 1.2;
  return (
    <SafeAreaView edges={["bottom"]} style={styles.safe} testID="profile-detail-screen">
      <ScrollView contentContainerStyle={styles.scroll}>
        <View style={styles.inner}>
          <PhotoCarousel name={profile.firstName} photos={profile.photos} rounded={false} style={{ height: photoHeight }} />
          <View style={styles.content}>
            <ProfileDetails profile={profile} sharedInterestIds={sharedIds} />
            <View style={styles.safety}>
              <Button
                compact
                icon="ban-outline"
                label={`Bloquer ${profile.firstName}`}
                onPress={() => block(userId, profile.firstName)}
                variant="ghost"
              />
              <Button
                compact
                icon="flag-outline"
                label="Signaler"
                onPress={() => setReporting(true)}
                testID="profile-report"
                variant="ghost"
              />
            </View>
          </View>
        </View>
      </ScrollView>
      {fromDiscovery ? (
        <View style={styles.actions}>
          <IconButton
            accessibilityLabel="Passer"
            color={colors.textMuted}
            icon="close"
            onPress={() => void answer("pass")}
            size={28}
          />
          <IconButton
            accessibilityLabel="Aimer"
            background={colors.primary}
            color={colors.onPrimary}
            icon="heart"
            onPress={() => void answer("like")}
            size={28}
            testID="profile-like"
          />
        </View>
      ) : null}
      <ReportDialog
        firstName={profile.firstName}
        onClose={() => setReporting(false)}
        onReported={() => {
          setReporting(false);
          navigation.popToTop();
        }}
        userId={userId}
        visible={reporting}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: { flex: 1, backgroundColor: colors.background },
  scroll: { alignItems: "center", paddingBottom: spacing.xxxl * 2 },
  inner: { width: "100%", maxWidth: layout.maxContentWidth },
  content: { padding: spacing.xl, gap: spacing.xl },
  safety: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm, justifyContent: "center" },
  actions: {
    position: "absolute",
    bottom: spacing.xl,
    left: 0,
    right: 0,
    flexDirection: "row",
    justifyContent: "center",
    gap: spacing.xxl
  }
});
