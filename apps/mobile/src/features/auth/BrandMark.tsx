import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { APP_NAME } from "../../config";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Text } from "../../ui";

export function BrandMark({ tagline = true }: { tagline?: boolean }) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  return (
    <View style={styles.wrap}>
      <View style={styles.logo}>
        <Ionicons color={theme.colors.onPrimary} name="heart-half" size={26} />
      </View>
      <Text accessibilityRole="header" variant="display">
        {APP_NAME}
      </Text>
      {tagline ? (
        <Text align="center" color="textMuted">
          Des rencontres sincères. Gratuites, pour tout le monde, sans exception.
        </Text>
      ) : null}
    </View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    wrap: { alignItems: "center", gap: t.spacing.xs, marginTop: t.spacing.xl },
    logo: {
      width: 56,
      height: 56,
      borderRadius: 18,
      backgroundColor: t.colors.primary,
      alignItems: "center",
      justifyContent: "center",
      transform: [{ rotate: "-8deg" }]
    }
  });
