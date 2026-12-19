import React from "react";
import { StyleSheet, View } from "react-native";
import { PhotoGrid } from "../../components/PhotoGrid";
import { useMyProfile } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Header, Loading, Screen, Text } from "../../ui";

export default function PhotosScreen({ navigation }: MainScreenProps<"Photos">) {
  const profile = useMyProfile();
  return (
    <Screen scroll header={<Header title="Mes photos" onBack={navigation.goBack} />}>
      {profile.data ? (
        <View style={styles.body}>
          <Text tone="muted">
            Touchez une photo pour la remplacer, la déplacer ou la supprimer. Les photos sont recompressées et leurs
            métadonnées (dont la localisation) supprimées.
          </Text>
          <PhotoGrid photos={profile.data.photos} />
        </View>
      ) : (
        <Loading />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.lg }
});
