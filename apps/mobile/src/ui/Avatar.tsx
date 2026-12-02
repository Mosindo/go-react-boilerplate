import { Image } from "expo-image";
import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

type AvatarProps = { uri?: string | null; name: string; size?: number; ring?: boolean };

export function Avatar({ uri, name, size = 52, ring = false }: AvatarProps) {
  const { colors } = useTheme();
  const dims = { width: size, height: size, borderRadius: size / 2 };
  return (
    <View style={[dims, styles.wrap, { backgroundColor: colors.primarySoft }, ring ? { borderWidth: 2, borderColor: colors.primary } : null]}>
      {uri ? (
        <Image source={{ uri }} style={dims} contentFit="cover" transition={150} accessibilityLabel={`Photo de ${name}`} />
      ) : (
        <Text variant="heading" tone="primary">
          {name.slice(0, 1).toUpperCase()}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({ wrap: { alignItems: "center", justifyContent: "center", overflow: "hidden" } });
