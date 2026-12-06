import React from "react";
import { StyleSheet, View } from "react-native";
import { spacing } from "../../theme";
import { Header, Screen, Text } from "../../ui";
import { PhotoGrid } from "./PhotoGrid";

export function PhotosScreen() {
  return (
    <Screen scroll contentStyle={styles.content}>
      <View style={styles.headerWrap}>
        <Header title="Mes photos" back />
      </View>
      <Text tone="muted">
        La première photo est votre photo principale. Les métadonnées (position GPS, appareil) sont supprimées à l’envoi.
      </Text>
      <PhotoGrid />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg }
});
