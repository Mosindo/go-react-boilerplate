import React from "react";
import { View, type StyleProp, type ViewStyle } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export function Card({ children, style, title }: { children: React.ReactNode; style?: StyleProp<ViewStyle>; title?: string }) {
  const { colors, radii, spacing } = useTheme();
  return (
    <View
      style={[
        { backgroundColor: colors.surface, borderRadius: radii.lg, borderWidth: 1, borderColor: colors.border, padding: spacing.md, gap: spacing.xs },
        style
      ]}
    >
      {title ? (
        <Text variant="overline" tone="subtle" style={{ marginBottom: 2 }}>
          {title}
        </Text>
      ) : null}
      {children}
    </View>
  );
}
