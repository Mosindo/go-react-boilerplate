import { useNavigation } from "@react-navigation/native";
import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type TopBarProps = {
  title?: string;
  back?: boolean;
  right?: React.ReactNode;
  left?: React.ReactNode;
  large?: boolean;
};

export function TopBar({ title, back = false, right, left, large = false }: TopBarProps) {
  const navigation = useNavigation();
  const { spacing } = useTheme();
  return (
    <View style={[styles.bar, { paddingVertical: spacing.xs, minHeight: large ? 64 : 52 }]}>
      {back || left || !large ? (
        <View style={styles.side}>
          {back ? <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} testID="topbar-back" /> : left}
        </View>
      ) : null}
      {title ? (
        <Text
          variant={large ? "title" : "heading"}
          numberOfLines={1}
          style={[styles.title, large ? styles.titleLarge : null]}
          accessibilityRole="header"
        >
          {title}
        </Text>
      ) : (
        <View style={styles.title} />
      )}
      <View style={[styles.side, styles.right]}>{right}</View>
    </View>
  );
}

const styles = StyleSheet.create({
  bar: { flexDirection: "row", alignItems: "center", gap: 8 },
  side: { minWidth: 44, flexDirection: "row", alignItems: "center" },
  right: { justifyContent: "flex-end", gap: 4 },
  title: { flex: 1, textAlign: "center" },
  titleLarge: { textAlign: "left" }
});
