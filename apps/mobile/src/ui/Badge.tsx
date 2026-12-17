import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export function CountBadge({ count }: { count: number }) {
  const { colors } = useTheme();
  if (count <= 0) {
    return null;
  }
  return (
    <View
      style={{
        minWidth: 20,
        height: 20,
        borderRadius: 10,
        paddingHorizontal: 6,
        backgroundColor: colors.primary,
        alignItems: "center",
        justifyContent: "center"
      }}
    >
      <Text variant="caption" style={{ color: colors.onPrimary, fontWeight: "700" }}>
        {count > 99 ? "99+" : count}
      </Text>
    </View>
  );
}

export function DemoBadge() {
  const { colors } = useTheme();
  return (
    <View style={{ alignSelf: "flex-start", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 6, backgroundColor: colors.accent }}>
      <Text variant="caption" style={{ color: "#FFFFFF", fontWeight: "700" }}>
        Profil démo
      </Text>
    </View>
  );
}
