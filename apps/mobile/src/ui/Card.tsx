import React from "react";
import { View, type StyleProp, type ViewStyle } from "react-native";
import { useTheme } from "../theme";

export function Card({ children, style }: { children: React.ReactNode; style?: StyleProp<ViewStyle> }) {
  const theme = useTheme();
  return (
    <View
      style={[
        {
          backgroundColor: theme.colors.surface,
          borderRadius: theme.radii.lg,
          borderWidth: 1,
          borderColor: theme.colors.border,
          padding: theme.spacing.md,
          gap: theme.spacing.sm
        },
        style
      ]}
    >
      {children}
    </View>
  );
}
