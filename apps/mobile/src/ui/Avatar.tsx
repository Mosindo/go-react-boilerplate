import React from "react";
import { Image, StyleSheet, View } from "react-native";
import { Text } from "./Text";
import { colors } from "./theme";
import { resolveMediaUrl } from "../api/client";

type AvatarProps = {
  name: string;
  photoUrl?: string | null;
  size?: number;
  ring?: boolean;
};

export function Avatar({ name, photoUrl, size = 52, ring = false }: AvatarProps) {
  const dimension = { width: size, height: size, borderRadius: size / 2 };
  return (
    <View style={[dimension, styles.container, ring ? styles.ring : null]} accessibilityLabel={`Photo de ${name}`}>
      {photoUrl ? (
        <Image source={{ uri: resolveMediaUrl(photoUrl) }} style={dimension} />
      ) : (
        <Text variant="heading" tone="muted">
          {name.trim().charAt(0).toUpperCase() || "?"}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    alignItems: "center",
    justifyContent: "center",
    backgroundColor: colors.surfaceStrong,
    overflow: "hidden"
  },
  ring: { borderWidth: 2, borderColor: colors.primary }
});
