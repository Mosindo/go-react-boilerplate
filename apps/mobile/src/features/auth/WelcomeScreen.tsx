import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { StyleSheet, View } from "react-native";
import type { AuthScreenProps } from "../../navigation/types";
import { spacing, useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";

const PROMISES = [
  { icon: "heart-outline", text: "Likes illimités, matchs et messages : tout est gratuit." },
  { icon: "shield-checkmark-outline", text: "Position approximative, blocage et signalement en un geste." },
  { icon: "sparkles-outline", text: "Pas d'abonnement, pas de boost payant, pas de pub." }
] as const;

export function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors } = useTheme();
  return (
    <Screen
      testID="welcome-screen"
      footer={
        <View style={styles.actions}>
          <Button label="Créer un compte" onPress={() => navigation.navigate("SignUp")} testID="welcome-signup" />
          <Button label="J'ai déjà un compte" variant="ghost" onPress={() => navigation.navigate("SignIn")} testID="welcome-signin" />
        </View>
      }
    >
      <View style={styles.hero}>
        <View style={[styles.logo, { backgroundColor: colors.primarySoft }]}>
          <Ionicons name="flame" size={42} color={colors.primary} />
        </View>
        <Text variant="display" align="center">
          Lueur
        </Text>
        <Text variant="lead" tone="muted" align="center" style={styles.tagline}>
          Des rencontres sincères, près de chez vous. Gratuites, pour de vrai.
        </Text>
      </View>
      <View style={styles.promises}>
        {PROMISES.map((p) => (
          <View key={p.text} style={styles.promise}>
            <Ionicons name={p.icon} size={22} color={colors.accent} />
            <Text style={styles.promiseText}>{p.text}</Text>
          </View>
        ))}
      </View>
      <Text variant="caption" tone="subtle" align="center">
        Réservé aux personnes de 18 ans et plus.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, alignItems: "center", justifyContent: "center", gap: spacing.sm },
  logo: { width: 84, height: 84, borderRadius: 42, alignItems: "center", justifyContent: "center", marginBottom: spacing.sm },
  tagline: { maxWidth: 320 },
  promises: { gap: spacing.md, marginBottom: spacing.xl },
  promise: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  promiseText: { flex: 1 },
  actions: { gap: spacing.xs }
});
