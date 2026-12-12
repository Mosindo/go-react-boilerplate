import React from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { useMyProfile } from "../../hooks/useProfile";
import type { TabScreenProps } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme";
import { Button, Card, Chip, ErrorState, Loading, MenuItem, PhotoImage, Screen, Text } from "../../shared/ui";

export default function ProfileScreen({ navigation }: TabScreenProps<"Profile">) {
  const { colors, radii, spacing } = useTheme();
  const { me } = useSession();
  const profileQuery = useMyProfile();

  if (profileQuery.isPending) {
    return (
      <Screen testID="profile-screen">
        <Loading />
      </Screen>
    );
  }
  if (profileQuery.isError || !profileQuery.data) {
    return (
      <Screen testID="profile-screen">
        <ErrorState message={profileQuery.isError ? errorMessage(profileQuery.error) : "Profile unavailable."} onRetry={() => void profileQuery.refetch()} />
      </Screen>
    );
  }

  const profile = profileQuery.data;

  return (
    <Screen scroll testID="profile-screen">
      <Text variant="title" style={{ paddingVertical: spacing.sm }}>
        Profile
      </Text>
      <Card style={{ padding: 0, overflow: "hidden" }}>
        <PhotoImage photo={profile.photos[0]} fallbackLabel={profile.firstName} style={[styles.hero, { borderTopLeftRadius: radii.lg, borderTopRightRadius: radii.lg }]} />
        <View style={{ padding: spacing.lg }}>
          <Text variant="title">
            {profile.firstName}, {profile.age}
          </Text>
          {profile.city ? <Text tone="muted">{profile.city}</Text> : null}
          {profile.bio ? <Text style={{ marginTop: spacing.sm }}>{profile.bio}</Text> : null}
          {profile.interests.length > 0 ? (
            <View style={[styles.chips, { marginTop: spacing.md }]}>
              {profile.interests.map((interest) => (
                <Chip key={interest.id} label={interest.label} />
              ))}
            </View>
          ) : null}
          {!profile.privacy.isVisible ? (
            <View style={{ marginTop: spacing.md, backgroundColor: colors.surfaceMuted, padding: spacing.sm, borderRadius: radii.sm }}>
              <Text variant="caption" tone="muted">
                Your profile is paused — you won&apos;t appear in Discover. Your matches can still message you.
              </Text>
            </View>
          ) : null}
          <Button
            label="Edit profile"
            variant="secondary"
            fullWidth
            onPress={() => navigation.navigate("EditProfile")}
            style={{ marginTop: spacing.lg }}
            testID="profile-edit-button"
          />
        </View>
      </Card>
      <View style={{ marginTop: spacing.lg }}>
        <MenuItem label="Discovery preferences" description="Who you see, age range and distance" onPress={() => navigation.navigate("Preferences")} />
        <MenuItem label="Privacy & safety" description="Visibility, location and blocked people" onPress={() => navigation.navigate("Privacy")} />
        <MenuItem label="Account" description={me?.email} onPress={() => navigation.navigate("Account")} testID="profile-account-button" />
      </View>
      <Text variant="caption" tone="subtle" align="center" style={{ marginTop: spacing.xxl }}>
        Lueur is free for everyone. No subscriptions, no paywalls, no limits on likes.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { width: "100%", aspectRatio: 4 / 5, maxHeight: 420 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
