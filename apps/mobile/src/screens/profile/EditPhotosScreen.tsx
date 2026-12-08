import React from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { useMyProfile } from "../../api/hooks";
import { PhotoManager } from "../../components/PhotoManager";
import { useTheme } from "../../theme/ThemeProvider";
import { ErrorState, LoadingState, Screen, Text } from "../../ui";

export function EditPhotosScreen() {
  const t = useTheme();
  const profile = useMyProfile();
  if (profile.isLoading) {
    return <LoadingState />;
  }
  if (!profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />;
  }
  return (
    <Screen scroll edges={["bottom"]}>
      <View style={{ gap: t.spacing.md, paddingTop: t.spacing.md }}>
        <Text tone="muted">Tap a photo to make it your main one, replace it or delete it. Up to 6 photos (JPEG, PNG or WebP).</Text>
        <PhotoManager photos={profile.data.photos} />
        <Text variant="caption" tone="subtle">
          Photos are re-encoded on our servers: location and camera metadata are removed.
        </Text>
      </View>
    </Screen>
  );
}
