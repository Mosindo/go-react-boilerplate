import React, { type ReactNode } from "react";
import { StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import { useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type HeaderProps = {
  title?: string;
  subtitle?: string;
  back?: boolean;
  onBack?: () => void;
  right?: ReactNode;
  large?: boolean;
};

export function Header({ title, subtitle, back, onBack, right, large }: HeaderProps) {
  const navigation = useNavigation();
  const { spacing } = useTheme();
  return (
    <View style={[styles.row, { paddingVertical: spacing.sm, minHeight: 56 }]}>
      {back ? (
        <IconButton
          icon="chevron-back"
          label="Retour"
          onPress={onBack ?? (() => navigation.goBack())}
          style={{ marginLeft: -spacing.xs }}
        />
      ) : null}
      <View style={styles.titles}>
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
      {right ? <View style={styles.right}>{right}</View> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 6 },
  titles: { flex: 1, gap: 2 },
  right: { flexDirection: "row", alignItems: "center", gap: 6 }
});
