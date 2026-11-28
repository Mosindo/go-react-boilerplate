import React from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import type { AuthStackParamList } from "../../navigation/types";
import { Button, Screen, Text, colors, spacing } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "Welcome">;

const promises = [
  { icon: "heart-outline" as const, text: "Likes illimités, aucun abonnement" },
  { icon: "shield-checkmark-outline" as const, text: "Position approximative, jamais exacte" },
  { icon: "chatbubbles-outline" as const, text: "On ne discute qu'après un intérêt mutuel" }
];

export default function WelcomeScreen({ navigation }: Props) {
  return (
    <Screen
      testID="welcome-screen"
      footer={
        <View style={styles.actions}>
          <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
          <Button label="J'ai déjà un compte" variant="secondary" onPress={() => navigation.navigate("Login")} testID="welcome-login" />
        </View>
      }
    >
      <View style={styles.hero}>
        <View style={styles.logo}>
          <Ionicons name="flame" size={44} color={colors.primary} />
        </View>
        <Text variant="display" align="center">
          Braise
        </Text>
        <Text variant="heading" tone="muted" align="center" style={styles.tagline}>
          Des rencontres sincères.{"\n"}Entièrement gratuites.
        </Text>
        <View style={styles.promises}>
          {promises.map((p) => (
            <View key={p.text} style={styles.promise}>
              <Ionicons name={p.icon} size={20} color={colors.accent} />
              <Text tone="muted">{p.text}</Text>
            </View>
          ))}
        </View>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, justifyContent: "center", alignItems: "center", gap: spacing.md },
  logo: {
    width: 96,
    height: 96,
    borderRadius: 48,
    backgroundColor: colors.primarySoft,
    alignItems: "center",
    justifyContent: "center",
    marginBottom: spacing.sm
  },
  tagline: { fontWeight: "400" },
  promises: { marginTop: spacing.xl, gap: spacing.sm, alignSelf: "stretch", paddingHorizontal: spacing.md },
  promise: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  actions: { gap: spacing.sm }
});
