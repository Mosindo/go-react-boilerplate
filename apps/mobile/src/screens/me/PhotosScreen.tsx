import React from "react";
import { PhotoGrid } from "../../components/PhotoGrid";
import { useMyProfile } from "../../hooks/queries";
import { LoadingState, Notice, Screen, Text } from "../../shared/ui";

export default function PhotosScreen() {
  const { data } = useMyProfile();
  if (!data) return <LoadingState />;
  return (
    <Screen edges={["left", "right"]} scroll testID="photos-screen">
      <Text tone="muted">Touchez une photo pour la définir comme principale, la remplacer ou la supprimer.</Text>
      <PhotoGrid photos={data.photos} />
      {data.photos.length === 0 ? (
        <Notice message="Sans photo, votre profil n'apparaît pas dans Découvrir." tone="danger" />
      ) : null}
      <Notice message="Formats JPEG, PNG ou WebP, 10 Mo max. Les photos sont recompressées et leurs métadonnées (position GPS comprise) supprimées." />
    </Screen>
  );
}
