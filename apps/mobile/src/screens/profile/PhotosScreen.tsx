import React from "react";
import { errorMessage } from "../../api/client";
import { PhotoManager } from "../../components/PhotoManager";
import { ScreenHeader } from "../../components/ScreenHeader";
import { useOwnProfile } from "../../hooks/queries";
import { ErrorState, LoadingState, Screen, Text } from "../../ui";

export default function PhotosScreen() {
  const profile = useOwnProfile();
  return (
    <Screen scroll>
      <ScreenHeader title="Mes photos" />
      <Text color="textMuted">La première photo est celle que l&apos;on voit en premier. Soignez-la !</Text>
      {profile.isLoading ? (
        <LoadingState />
      ) : profile.isError || !profile.data ? (
        <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />
      ) : (
        <PhotoManager photos={profile.data.photos} />
      )}
    </Screen>
  );
}
