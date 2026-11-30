import React from "react";
import { View, type StyleProp, type ViewStyle } from "react-native";
import { useTheme } from "../theme";

export function Card({ children, style }: { children: React.ReactNode; style?: StyleProp<ViewStyle> }) {
  const { colors, radii } = useTheme();
  return (
    <View
      style={[
        { backgroundColor: colors.surface, borderColor: colors.border, borderWidth: 1, borderRadius: radii.lg, padding: 18, gap: 12 },
        style
      ]}
    >
      {children}
    </View>
  );
}
