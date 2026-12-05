import React from "react";
import { StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { resolveMediaUrl } from "../api/config";
import { colors } from "../theme/tokens";
import { Text } from "./Text";

type Props = {
  url: string | null | undefined;
  name: string;
  size?: number;
  ring?: boolean;
};

export function Avatar({ url, name, size = 52, ring }: Props) {
  const uri = resolveMediaUrl(url);
  const dimension = { width: size, height: size, borderRadius: size / 2 };
  return (
    <View style={[styles.wrap, dimension, ring ? styles.ring : null]}>
      {uri ? (
        <Image
          source={{ uri }}
          style={dimension}
          contentFit="cover"
          transition={150}
          accessibilityLabel={`Photo de ${name}`}
        />
      ) : (
        <Text variant="heading" tone="muted">
          {name.slice(0, 1).toUpperCase()}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { backgroundColor: colors.surfaceRaised, alignItems: "center", justifyContent: "center", overflow: "hidden" },
  ring: { borderWidth: 2, borderColor: colors.accent }
});
