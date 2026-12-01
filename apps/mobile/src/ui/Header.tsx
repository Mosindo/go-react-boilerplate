import React from "react";
import { StyleSheet, View } from "react-native";
import { useStyles } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

type HeaderProps = {
  title: string;
  onBack?: () => void;
  right?: React.ReactNode;
  subtitle?: string;
};

export function Header({ title, onBack, right, subtitle }: HeaderProps) {
  const styles = useStyles(makeStyles);
  return (
    <View style={styles.row}>
      {onBack ? <IconButton icon="chevron-back" label="Retour" onPress={onBack} testID="header-back" /> : null}
      <View style={styles.titles}>
        <Text accessibilityRole="header" numberOfLines={1} variant={onBack ? "heading" : "title"}>
          {title}
        </Text>
        {subtitle ? (
          <Text color="textMuted" numberOfLines={1} variant="caption">
            {subtitle}
          </Text>
        ) : null}
      </View>
      {right}
    </View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    row: {
      flexDirection: "row",
      alignItems: "center",
      gap: t.spacing.xs,
      paddingHorizontal: t.spacing.md,
      paddingVertical: t.spacing.xs,
      minHeight: 56
    },
    titles: { flex: 1, paddingHorizontal: t.spacing.xxs }
  });
