import React from "react";
import { StyleSheet, View } from "react-native";
import { PhotoGrid } from "../../components/PhotoGrid";
import { useOwnProfile } from "../../hooks/queries";
import { LoadingState, Screen, Text, TopBar } from "../../ui";

export default function PhotosScreen() {
  const profile = useOwnProfile();
  return (
    <Screen scroll>
      <TopBar back title="Mes photos" />
      {profile.data ? (
        <View style={styles.body}>
          <Text tone="muted">Touchez une photo pour la définir comme principale, la remplacer ou la supprimer. 6 photos maximum.</Text>
          <PhotoGrid photos={profile.data.photos} />
          <Text variant="caption" tone="muted">
            Formats acceptés : JPEG, PNG, WebP (10 Mo max). Les photos sont recadrées, compressées et nettoyées de leurs métadonnées.
          </Text>
        </View>
      ) : (
        <LoadingState />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: 16 } });
