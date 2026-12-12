import React, { useLayoutEffect, useState } from "react";
import { StyleSheet, View, useWindowDimensions } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { errorMessage, isApiError } from "../../api/client";
import { fetchPublicProfile } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import { PhotoPager } from "../../features/discovery/PhotoPager";
import { genderLabels } from "../../features/profile/labels";
import { ReportSheet } from "../../features/safety/ReportSheet";
import { useSafetyActions } from "../../features/safety/useSafetyActions";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Badge, Button, Chip, EmptyState, ErrorState, IconButton, Loading, MenuItem, Screen, SectionTitle, Sheet, Text, showToast } from "../../shared/ui";
import { formatDistance } from "../../utils/format";

export default function ProfileDetailScreen({ navigation, route }: AppScreenProps<"ProfileDetail">) {
  const { userId, matchId } = route.params;
  const { radii, spacing } = useTheme();
  const { width } = useWindowDimensions();
  const safety = useSafetyActions();
  const [menuOpen, setMenuOpen] = useState(false);
  const [reportOpen, setReportOpen] = useState(false);
  const profileQuery = useQuery({ queryKey: queryKeys.publicProfile(userId), queryFn: () => fetchPublicProfile(userId) });
  const name = profileQuery.data?.firstName ?? "Profile";

  useLayoutEffect(() => {
    navigation.setOptions({
      title: name,
      headerRight: () => <IconButton glyph="⋯" size={36} accessibilityLabel="Profile options" onPress={() => setMenuOpen(true)} testID="profile-detail-menu-button" />
    });
  }, [name, navigation]);

  if (profileQuery.isPending) {
    return <Loading />;
  }
  if (profileQuery.isError) {
    if (isApiError(profileQuery.error) && profileQuery.error.status === 404) {
      return <EmptyState title="Profile unavailable" message="This person is no longer available." actionLabel="Go back" onAction={() => navigation.goBack()} />;
    }
    return <ErrorState message={errorMessage(profileQuery.error)} onRetry={() => void profileQuery.refetch()} />;
  }

  const profile = profileQuery.data;
  const shared = new Set(profile.sharedInterestIds);
  const distance = formatDistance(profile.distanceKm);
  const photoHeight = Math.min(width, 640) * 1.2;

  return (
    <Screen scroll edges={[]} contentStyle={{ paddingHorizontal: 0 }} testID="profile-detail-screen">
      <PhotoPager photos={profile.photos} name={profile.firstName} style={{ width: "100%", height: photoHeight }} />
      <View style={{ paddingHorizontal: spacing.xl, paddingTop: spacing.lg }}>
        <View style={styles.nameRow}>
          <Text variant="display">
            {profile.firstName}, {profile.age}
          </Text>
          {profile.isDemo ? <Badge label="Demo" tone="neutral" /> : null}
        </View>
        <Text tone="muted" style={{ marginTop: spacing.xxs }}>
          {[genderLabels[profile.gender], profile.city, distance].filter(Boolean).join(" · ")}
        </Text>
        {profile.bio ? (
          <>
            <SectionTitle>About</SectionTitle>
            <Text>{profile.bio}</Text>
          </>
        ) : null}
        {profile.interests.length > 0 ? (
          <>
            <SectionTitle>Interests</SectionTitle>
            <View style={styles.chips}>
              {profile.interests.map((interest) => (
                <Chip key={interest.id} label={interest.label} highlighted={shared.has(interest.id)} />
              ))}
            </View>
          </>
        ) : null}
        {matchId ? (
          <Button
            label={`Message ${profile.firstName}`}
            fullWidth
            style={{ marginTop: spacing.xl, borderRadius: radii.pill }}
            onPress={() => navigation.navigate("Conversation", { matchId, name: profile.firstName })}
          />
        ) : null}
      </View>

      <Sheet visible={menuOpen} title={profile.firstName} onClose={() => setMenuOpen(false)}>
        <MenuItem
          label={`Block ${profile.firstName}`}
          description="You won't see each other anywhere on Lueur."
          destructive
          onPress={() =>
            safety.block.mutate(userId, {
              onSuccess: () => {
                setMenuOpen(false);
                showToast({ title: `${profile.firstName} is blocked`, tone: "success" });
                navigation.goBack();
              }
            })
          }
          testID="profile-detail-block"
        />
        <MenuItem
          label={`Report ${profile.firstName}`}
          destructive
          onPress={() => {
            setMenuOpen(false);
            setReportOpen(true);
          }}
          testID="profile-detail-report"
        />
      </Sheet>
      <ReportSheet
        visible={reportOpen}
        userId={userId}
        name={profile.firstName}
        onClose={() => setReportOpen(false)}
        onDone={() => {
          setReportOpen(false);
          navigation.goBack();
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  nameRow: { flexDirection: "row", alignItems: "center", gap: 10 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
