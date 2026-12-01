import React from "react";
import { StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { useStyles } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { Text } from "./Text";

export function Card({
  children,
  title,
  style
}: {
  children: React.ReactNode;
  title?: string;
  style?: StyleProp<ViewStyle>;
}) {
  const styles = useStyles(makeStyles);
  return (
    <View style={[styles.card, style]}>
      {title ? (
        <Text color="textMuted" variant="overline">
          {title}
        </Text>
      ) : null}
      {children}
    </View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    card: {
      backgroundColor: t.colors.surface,
      borderRadius: t.radius.lg,
      borderWidth: 1,
      borderColor: t.colors.border,
      padding: t.spacing.md,
      gap: t.spacing.sm
    }
  });
