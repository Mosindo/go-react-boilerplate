import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type Props = {
  title?: string;
  subtitle?: string;
  onBack?: () => void;
  right?: React.ReactNode;
  large?: boolean;
};

export function Header({ title, subtitle, onBack, right, large }: Props) {
  const { spacing } = useTheme();
  return (
    <View style={{ flexDirection: "row", alignItems: "center", minHeight: 56, gap: spacing.xs, paddingVertical: spacing.xs }}>
      {onBack ? <IconButton icon="chevron-back" label="Retour" onPress={onBack} style={{ marginLeft: -10 }} /> : null}
      <View style={{ flex: 1 }}>
        {title ? (
          <Text variant={large ? "title" : "heading"} numberOfLines={1} accessibilityRole="header">
            {title}
          </Text>
        ) : null}
        {subtitle ? (
          <Text variant="caption" tone="muted" numberOfLines={1}>
            {subtitle}
          </Text>
        ) : null}
      </View>
      {right}
    </View>
  );
}
