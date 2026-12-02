import React from "react";
import type { AppScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { Header, LoadingState, Screen, Text } from "../../ui";
import { PhotoGrid } from "./components/PhotoGrid";

export function EditPhotosScreen({ navigation }: AppScreenProps<"EditPhotos">) {
  const profile = useMyProfile();
  return (
    <Screen scroll>
      <Header title="Mes photos" onBack={navigation.goBack} />
      <Text tone="muted" style={{ marginBottom: 12 }}>
        Les photos sont recadrées et compressées sur votre téléphone, puis nettoyées de leurs métadonnées (dont la position GPS) par nos serveurs.
      </Text>
      {profile.data ? <PhotoGrid photos={profile.data.photos} /> : <LoadingState />}
    </Screen>
  );
}
