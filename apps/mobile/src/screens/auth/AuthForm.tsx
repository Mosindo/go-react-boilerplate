import React, { type ReactNode } from "react";
import { StyleSheet, View } from "react-native";
import { Screen, Text } from "../../ui";

/** Shared layout of the authentication forms. */
export function AuthForm({ title, subtitle, children }: { title: string; subtitle?: string; children: ReactNode }) {
  return (
    <Screen scroll keyboard edges={["left", "right", "bottom"]} contentStyle={styles.container}>
      <View style={styles.header}>
        <Text variant="title">{title}</Text>
        {subtitle ? <Text tone="muted">{subtitle}</Text> : null}
      </View>
      <View style={styles.body}>{children}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  container: { paddingTop: 16, maxWidth: 520, width: "100%", alignSelf: "center" },
  header: { gap: 6, marginBottom: 24 },
  body: { gap: 16 }
});
