import React from "react";
import { StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import { IconButton, Text } from "../ui";

type Props = { title?: string; right?: React.ReactNode; onBack?: () => void };

export function ScreenHeader({ title, right, onBack }: Props) {
  const navigation = useNavigation();
  return (
    <View style={styles.row}>
      <IconButton
        icon="chevron-back"
        label="Retour"
        onPress={onBack ?? (() => navigation.goBack())}
        testID="header-back"
      />
      <Text numberOfLines={1} style={styles.title} variant="heading">
        {title ?? ""}
      </Text>
      <View style={styles.right}>{right}</View>
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 8, minHeight: 48, marginHorizontal: -8 },
  title: { flex: 1 },
  right: { flexDirection: "row", alignItems: "center", minWidth: 42, justifyContent: "flex-end" }
});
