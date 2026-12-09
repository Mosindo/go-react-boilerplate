import React from "react";
import { PhotoManager } from "../../components/PhotoManager";
import { useOwnProfile } from "../../state/hooks";
import { LoadingState, Screen, Text } from "../../ui";

export default function PhotosScreen() {
  const { data } = useOwnProfile();
  if (!data) {
    return <LoadingState />;
  }
  return (
    <Screen scroll>
      <Text tone="muted">
        Jusqu’à 6 photos. La première est votre photo principale. Au moins une photo est nécessaire pour apparaître dans la
        découverte.
      </Text>
      <PhotoManager photos={data.photos} />
    </Screen>
  );
}
