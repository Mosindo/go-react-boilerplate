import React from "react";
import { View } from "react-native";
import type { RootScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Header, Loading, Screen, Text } from "../../ui";
import { useOwnProfile } from "./hooks";
import { PhotoGrid } from "./PhotoGrid";

export function EditPhotosScreen({ navigation }: RootScreenProps<"EditPhotos">) {
  const { spacing } = useTheme();
  const profile = useOwnProfile();
  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} title="Mes photos" />
      {profile.data ? (
        <View style={{ gap: spacing.md, maxWidth: 640, width: "100%", alignSelf: "center" }}>
          <Text tone="muted">Touchez une photo pour la remplacer, la supprimer ou en faire votre photo principale. Jusqu’à 6 photos.</Text>
          <PhotoGrid photos={profile.data.photos} />
          <Text tone="subtle" variant="caption">
            Formats acceptés : JPEG, PNG, WebP. Les métadonnées (dont la position GPS) sont retirées automatiquement.
          </Text>
        </View>
      ) : (
        <Loading />
      )}
    </Screen>
  );
}
