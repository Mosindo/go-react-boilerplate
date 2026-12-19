import React from "react";
import { StyleSheet, View } from "react-native";
import { spacing } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type HeaderProps = {
  title?: string;
  onBack?: () => void;
  right?: React.ReactNode;
  large?: boolean;
};

export function Header({ title, onBack, right, large }: HeaderProps) {
  if (large) {
    return (
      <View style={styles.large}>
        <Text variant="title" accessibilityRole="header" style={styles.flex}>
          {title}
        </Text>
        {right}
      </View>
    );
  }
  return (
    <View style={styles.bar}>
      <View style={styles.side}>
        {onBack ? <IconButton icon="chevron-back" label="Retour" onPress={onBack} /> : null}
      </View>
      <Text variant="heading" accessibilityRole="header" numberOfLines={1} style={styles.title}>
        {title}
      </Text>
      <View style={[styles.side, styles.right]}>{right}</View>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  large: {
    flexDirection: "row",
    alignItems: "center",
    paddingHorizontal: spacing.lg,
    paddingTop: spacing.sm,
    paddingBottom: spacing.sm,
    width: "100%",
    maxWidth: 640,
    alignSelf: "center"
  },
  bar: {
    height: 56,
    flexDirection: "row",
    alignItems: "center",
    paddingHorizontal: spacing.xs,
    width: "100%",
    maxWidth: 640,
    alignSelf: "center"
  },
  side: { width: 56, alignItems: "flex-start" },
  right: { alignItems: "flex-end" },
  title: { flex: 1, textAlign: "center" }
});
