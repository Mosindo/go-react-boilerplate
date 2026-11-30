import React from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { RootStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";
import { Brand } from "./Brand";

export function WelcomeScreen({ navigation }: NativeStackScreenProps<RootStackParamList, "Welcome">) {
  const { colors } = useTheme();
  return (
    <Screen edges={["top", "bottom", "left", "right"]} testID="welcome-screen">
      <View style={styles.container}>
        <View style={styles.hero}>
          <Brand />
          <Text center style={styles.tagline} variant="title">
            Des rencontres sincères, sans rien payer.
          </Text>
          <Text center tone="muted">
            Likes illimités, messagerie, tout est inclus. Pas d’abonnement, pas de publicité, pas de fonctionnalités cachées.
          </Text>
        </View>
        <View style={[styles.points, { borderColor: colors.border }]}>
          {["100 % gratuit, pour toujours", "Position approximative uniquement", "Blocage et signalement en un geste"].map((p) => (
            <Text key={p} tone="muted" variant="label">
              ✦ {p}
            </Text>
          ))}
        </View>
        <View style={styles.actions}>
          <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
          <Button label="J'ai déjà un compte" onPress={() => navigation.navigate("Login")} testID="welcome-login" variant="secondary" />
        </View>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    padding: 24,
    justifyContent: "space-between",
    width: "100%",
    maxWidth: 520,
    alignSelf: "center"
  },
  hero: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    gap: 18
  },
  tagline: {
    marginTop: 12
  },
  points: {
    gap: 10,
    paddingVertical: 18,
    borderTopWidth: 1,
    borderBottomWidth: 1,
    marginBottom: 24
  },
  actions: {
    gap: 12
  }
});
