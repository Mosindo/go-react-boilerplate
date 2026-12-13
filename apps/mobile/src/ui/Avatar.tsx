import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { RemoteImage, photoCacheKey } from "./RemoteImage";
import { Text } from "./Text";

type AvatarProps = {
  uri?: string | null;
  name: string;
  size?: number;
  ring?: boolean;
};

export function Avatar({ uri, name, size = 48, ring = false }: AvatarProps) {
  const { colors } = useTheme();
  const initial = name.trim().charAt(0).toUpperCase() || "?";
  return (
    <View
      style={[
        styles.wrap,
        { width: size, height: size, borderRadius: size / 2, backgroundColor: colors.primarySoft },
        ring ? { borderWidth: 2.5, borderColor: colors.primary, padding: 2 } : null
      ]}
      accessibilityLabel={`Photo de ${name}`}
    >
      {uri ? (
        <RemoteImage uri={uri} cacheKey={photoCacheKey(uri)} style={[styles.image, { borderRadius: size / 2 }]} />
      ) : (
        <Text variant="heading" tone="primary" style={{ fontSize: size * 0.4, lineHeight: size * 0.5 }}>
          {initial}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { alignItems: "center", justifyContent: "center", overflow: "hidden" },
  image: { width: "100%", height: "100%" }
});
