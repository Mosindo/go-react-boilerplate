import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { RemoteImage } from "./RemoteImage";
import { Text } from "./Text";

type AvatarProps = { uri?: string | null; name: string; size?: number; ring?: boolean };

export function Avatar({ uri, name, size = 52, ring = false }: AvatarProps) {
  const { colors } = useTheme();
  const dimension = { width: size, height: size, borderRadius: size / 2 };
  return (
    <View style={[dimension, ring ? { borderWidth: 2.5, borderColor: colors.primary, padding: 2 } : null]}>
      {uri ? (
        <RemoteImage
          uri={uri}
          style={[styles.fill, { borderRadius: size / 2 }]}
          accessibilityLabel={`Photo de ${name}`}
        />
      ) : (
        <View
          style={[styles.fill, styles.placeholder, { borderRadius: size / 2, backgroundColor: colors.primarySoft }]}
        >
          <Text variant="heading" tone="primary">
            {name.slice(0, 1).toUpperCase()}
          </Text>
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  placeholder: { alignItems: "center", justifyContent: "center" }
});
