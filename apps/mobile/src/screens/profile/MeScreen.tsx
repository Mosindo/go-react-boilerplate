import React from "react";
import { View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { useMyProfile } from "../../api/hooks";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { ErrorState, LoadingState, RemoteImage, Row, Screen, Section, Text } from "../../ui";

type Nav = NativeStackNavigationProp<AppStackParamList>;

export function MeScreen() {
  const t = useTheme();
  const navigation = useNavigation<Nav>();
  const profile = useMyProfile();

  if (profile.isLoading) {
    return <LoadingState />;
  }
  if (profile.isError || !profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />;
  }
  const p = profile.data;

  return (
    <Screen scroll>
      <View style={{ alignItems: "center", gap: t.spacing.sm, paddingTop: t.spacing.xl }}>
        <RemoteImage
          path={p.photos[0]?.url}
          style={{ width: 120, height: 150, borderRadius: t.radii.lg }}
          accessibilityLabel="Your main photo"
        />
        <Text variant="title">
          {p.firstName || "Your profile"}
          {p.age ? `, ${p.age}` : ""}
        </Text>
        {!p.isComplete ? (
          <Text tone="danger" align="center">
            Your profile is hidden until it has a name, birthdate, gender and a photo.
          </Text>
        ) : !p.isVisible ? (
          <Text tone="muted" align="center">
            Your profile is paused: you are not shown in discovery.
          </Text>
        ) : null}
      </View>

      <Section title="Profile">
        <Row icon="create-outline" label="Edit profile" onPress={() => navigation.navigate("EditProfile")} testID="me-edit-profile" />
        <Row icon="images-outline" label="Photos" value={`${p.photos.length}/6`} onPress={() => navigation.navigate("EditPhotos")} />
      </Section>
      <Section title="Settings">
        <Row icon="options-outline" label="Discovery preferences" onPress={() => navigation.navigate("Preferences")} />
        <Row icon="shield-checkmark-outline" label="Privacy & safety" onPress={() => navigation.navigate("Privacy")} />
        <Row icon="person-circle-outline" label="Account" onPress={() => navigation.navigate("Account")} testID="me-account" />
      </Section>
      <Text variant="caption" tone="subtle" align="center" style={{ marginTop: t.spacing.xl }}>
        Lueur is free. No subscriptions, no paid boosts, no like limits.
      </Text>
    </Screen>
  );
}
