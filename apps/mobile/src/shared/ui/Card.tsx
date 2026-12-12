import React from "react";
import { View, type StyleProp, type ViewProps, type ViewStyle } from "react-native";
import { useTheme } from "../../theme";

export type CardProps = ViewProps & { style?: StyleProp<ViewStyle> };

export function Card({ style, ...props }: CardProps) {
  const { colors, radii, spacing } = useTheme();
  return (
    <View
      style={[
        {
          backgroundColor: colors.surface,
          borderRadius: radii.lg,
          borderWidth: 1,
          borderColor: colors.border,
          padding: spacing.lg
        },
        style
      ]}
      {...props}
    />
  );
}
