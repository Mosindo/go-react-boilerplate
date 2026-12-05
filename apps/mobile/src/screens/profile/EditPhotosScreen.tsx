import React from "react";
import { PhotoGrid } from "../../components/PhotoGrid";
import { useMyProfile } from "../../hooks/queries";
import type { RootScreenProps } from "../../navigation/types";
import { Screen, Text } from "../../ui";

export default function EditPhotosScreen({ navigation }: RootScreenProps<"EditPhotos">) {
  const profile = useMyProfile();
  const photos = profile.data?.photos ?? [];
  return (
    <Screen title="Mes photos" onBack={() => navigation.goBack()} scroll testID="edit-photos-screen">
      <Text tone="muted">La première photo est votre photo principale. Utilisez les flèches pour changer l’ordre.</Text>
      <PhotoGrid photos={photos} />
      {photos.length === 1 ? (
        <Text variant="caption" tone="subtle">
          Gardez au moins une photo pour rester visible dans la découverte.
        </Text>
      ) : null}
    </Screen>
  );
}
