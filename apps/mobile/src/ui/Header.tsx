import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type Props = {
  title?: string;
  onBack?: () => void;
  right?: React.ReactNode;
  subtitle?: string;
};

export function Header({ title, onBack, right, subtitle }: Props) {
  const { spacing } = useTheme();
  return (
    <View style={{ flexDirection: "row", alignItems: "center", paddingVertical: spacing.xs, minHeight: 56, gap: spacing.xs }}>
      {onBack ? <IconButton icon="chevron-back" label="Retour" onPress={onBack} /> : null}
      <View style={{ flex: 1 }}>
        {title ? (
          <Text accessibilityRole="header" numberOfLines={1} variant="heading">
            {title}
          </Text>
        ) : null}
        {subtitle ? (
          <Text numberOfLines={1} tone="muted" variant="caption">
            {subtitle}
          </Text>
        ) : null}
      </View>
      {right}
    </View>
  );
}
