import React from "react";
import { StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { mediaUrl } from "../api/config";
import { useTheme } from "../theme";
import { Text } from "./Text";

type AvatarProps = {
  url?: string | null;
  name: string;
  size?: number;
  ring?: boolean;
};

export function Avatar({ url, name, size = 52, ring }: AvatarProps) {
  const { colors } = useTheme();
  const uri = mediaUrl(url);
  return (
    <View
      style={[
        styles.wrap,
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          backgroundColor: colors.surfaceMuted,
          borderColor: ring ? colors.accent : "transparent",
          borderWidth: ring ? 2 : 0
        }
      ]}
      accessibilityLabel={`Photo de ${name}`}
    >
      {uri ? (
        <Image
          source={{ uri }}
          style={{ width: "100%", height: "100%" }}
          contentFit="cover"
          transition={150}
          cachePolicy="memory-disk"
          recyclingKey={uri}
        />
      ) : (
        <Text variant="subheading" tone="muted">
          {name.slice(0, 1).toUpperCase()}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { overflow: "hidden", alignItems: "center", justifyContent: "center" }
});
