import React from "react";
import { StyleSheet, View } from "react-native";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Screen, Text } from "../../shared/ui";

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors, spacing } = useTheme();
  return (
    <Screen edges={["top", "bottom"]} contentStyle={styles.content}>
      <View style={styles.hero}>
        <View style={[styles.mark, { backgroundColor: colors.accentSoft }]}>
          <View style={[styles.markInner, { backgroundColor: colors.accent }]} />
        </View>
        <Text variant="display" align="center" style={{ marginTop: spacing.xl }}>
          Lueur
        </Text>
        <Text variant="body" tone="muted" align="center" style={{ marginTop: spacing.sm, maxWidth: 300 }}>
          Meet people worth a real conversation. Free for everyone — no subscriptions, no paywalls.
        </Text>
      </View>
      <View style={{ gap: spacing.sm }}>
        <Button label="Create an account" fullWidth onPress={() => navigation.navigate("Register")} testID="welcome-register-button" />
        <Button
          label="I already have an account"
          variant="secondary"
          fullWidth
          onPress={() => navigation.navigate("Login")}
          testID="welcome-login-button"
        />
        <Text variant="caption" tone="subtle" align="center" style={{ marginTop: spacing.sm }}>
          You must be 18 or older to use Lueur.
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { justifyContent: "space-between", paddingTop: 48 },
  hero: { flex: 1, alignItems: "center", justifyContent: "center" },
  mark: { width: 96, height: 96, borderRadius: 48, alignItems: "center", justifyContent: "center" },
  markInner: { width: 36, height: 36, borderRadius: 18 }
});
