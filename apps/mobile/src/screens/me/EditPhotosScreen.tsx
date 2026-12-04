import React from "react";
import { StyleSheet } from "react-native";
import { PhotoManager } from "../../features/profile/PhotoManager";
import { useMyProfile } from "../../features/profile/hooks";
import { LoadingState, Screen, Text } from "../../ui";

export default function EditPhotosScreen() {
  const query = useMyProfile();
  const photos = query.data?.profile?.photos;
  return (
    <Screen scroll edges={["left", "right", "bottom"]} contentStyle={styles.content}>
      <Text tone="muted">
        Touchez une photo pour la définir comme principale, la remplacer ou la supprimer. Les métadonnées (dont la
        position GPS) sont retirées automatiquement.
      </Text>
      {photos ? <PhotoManager photos={photos} /> : <LoadingState />}
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { gap: 20, paddingTop: 16, maxWidth: 560, width: "100%", alignSelf: "center" }
});
