import { LinearGradient } from "expo-linear-gradient";
import React from "react";
import { StyleSheet, View } from "react-native";
import type { RootScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Logo, Screen, Text } from "../../ui";

export function WelcomeScreen({ navigation }: RootScreenProps<"Welcome">) {
  const { colors, spacing } = useTheme();
  return (
    <Screen edges={["top", "bottom"]} testID="welcome-screen">
      <LinearGradient
        colors={[colors.primarySoft, colors.background]}
        style={StyleSheet.absoluteFill}
        start={{ x: 0, y: 0 }}
        end={{ x: 0.4, y: 0.7 }}
      />
      <View style={[styles.hero, { gap: spacing.md }]}>
        <Logo size={56} />
        <Text variant="title" style={styles.tagline}>
          Des rencontres sincères, sans rien payer.
        </Text>
        <Text tone="muted" style={styles.copy}>
          Likes illimités, messagerie, filtres : tout est gratuit, pour tout le monde. Pas d’abonnement, pas de publicité.
        </Text>
      </View>
      <View style={[styles.actions, { gap: spacing.sm, paddingBottom: spacing.lg }]}>
        <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
        <Button label="J'ai déjà un compte" variant="secondary" onPress={() => navigation.navigate("Login")} testID="welcome-login" />
        <Text variant="caption" tone="subtle" center>
          Réservé aux personnes majeures.
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, justifyContent: "center", maxWidth: 520 },
  tagline: { marginTop: 12 },
  copy: { maxWidth: 420 },
  actions: { maxWidth: 520, width: "100%", alignSelf: "center" }
});
