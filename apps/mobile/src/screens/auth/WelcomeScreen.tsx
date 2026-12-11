import React from "react";
import { StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import type { AuthScreenProps } from "../../navigation/types";
import { Button, Text, colors, spacing } from "../../shared/ui";

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  return (
    <SafeAreaView style={styles.safe}>
      <View style={styles.glow} />
      <View style={styles.content} testID="welcome-screen">
        <View style={styles.brand}>
          <Text style={styles.logo} weight="bold">
            lueur
          </Text>
          <Text style={styles.tagline} variant="heading" weight="semibold">
            Des rencontres sincères, près de chez vous.
          </Text>
          <Text tone="muted">
            Entièrement gratuite : pas d’abonnement, pas de likes limités, pas de publicité. Juste des personnes qui ont envie de se
            rencontrer.
          </Text>
        </View>
        <View style={styles.actions}>
          <Button fullWidth label="Créer un compte" onPress={() => navigation.navigate("Register")} size="lg" testID="welcome-register" />
          <Button fullWidth label="J'ai déjà un compte" onPress={() => navigation.navigate("Login")} size="lg" testID="welcome-login" variant="outline" />
          <Text style={styles.legal} tone="subtle" variant="caption">
            Réservé aux personnes majeures. Votre position exacte n’est jamais partagée.
          </Text>
        </View>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background,
    overflow: "hidden"
  },
  glow: {
    position: "absolute",
    width: 520,
    height: 520,
    borderRadius: 260,
    top: -220,
    right: -160,
    backgroundColor: colors.primary,
    opacity: 0.16
  },
  content: {
    flex: 1,
    width: "100%",
    maxWidth: 560,
    alignSelf: "center",
    justifyContent: "space-between",
    padding: spacing.xl
  },
  brand: {
    marginTop: spacing.xxxl * 2,
    gap: spacing.lg
  },
  logo: {
    fontSize: 56,
    lineHeight: 62,
    color: colors.primary,
    letterSpacing: -2
  },
  tagline: {
    fontSize: 26,
    lineHeight: 32
  },
  actions: {
    gap: spacing.md
  },
  legal: {
    textAlign: "center"
  }
});
