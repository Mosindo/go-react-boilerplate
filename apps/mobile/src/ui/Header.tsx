import React from "react";
import { StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import { useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type HeaderProps = {
  title: string;
  back?: boolean;
  right?: React.ReactNode;
  large?: boolean;
};

export function Header({ title, back, right, large }: HeaderProps) {
  const navigation = useNavigation();
  const { spacing } = useTheme();
  return (
    <View style={[styles.row, { paddingHorizontal: back ? spacing.xs : spacing.lg, minHeight: large ? 64 : 56 }]}>
      {back ? <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} testID="header-back" /> : null}
      <Text numberOfLines={1} style={styles.title} variant={large ? "title" : "heading"}>
        {title}
      </Text>
      <View style={styles.right}>{right}</View>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 4
  },
  title: {
    flex: 1
  },
  right: {
    flexDirection: "row",
    alignItems: "center"
  }
});
