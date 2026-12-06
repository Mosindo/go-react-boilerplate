import React from "react";
import { StyleSheet, View } from "react-native";
import { spacing } from "../../theme";
import { Header, Screen, Text } from "../../ui";

export function AuthLayout({ title, subtitle, children }: { title: string; subtitle?: string; children: React.ReactNode }) {
  return (
    <Screen scroll keyboard>
      <View style={styles.headerWrap}>
        <Header title="" back />
      </View>
      <View style={styles.intro}>
        <Text variant="title" accessibilityRole="header">
          {title}
        </Text>
        {subtitle ? <Text tone="muted">{subtitle}</Text> : null}
      </View>
      <View style={styles.form}>{children}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg },
  intro: { gap: spacing.xs },
  form: { gap: spacing.md, maxWidth: 480, width: "100%" }
});
