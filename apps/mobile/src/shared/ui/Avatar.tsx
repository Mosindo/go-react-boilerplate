import React from "react";
import { StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { mediaUrl } from "../../api/client";
import { Text } from "./Text";
import { colors } from "./tokens";

type AvatarProps = {
  name: string;
  uri?: string | null;
  size?: number;
  ring?: boolean;
};

export function Avatar({ name, uri, size = 52, ring }: AvatarProps) {
  const dimension = { width: size, height: size, borderRadius: size / 2 };
  return (
    <View accessibilityLabel={`Photo de ${name}`} style={[styles.base, dimension, ring ? styles.ring : null]}>
      {uri ? (
        <Image cachePolicy="memory-disk" contentFit="cover" source={{ uri: mediaUrl(uri) }} style={dimension} transition={150} />
      ) : (
        <Text style={{ fontSize: size * 0.38 }} tone="muted" variant="heading">
          {name.slice(0, 1).toUpperCase() || "?"}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  base: {
    overflow: "hidden",
    alignItems: "center",
    justifyContent: "center",
    backgroundColor: colors.surfaceSubtle
  },
  ring: {
    borderWidth: 2,
    borderColor: colors.primary
  }
});
