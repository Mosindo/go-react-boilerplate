import React from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";

const promises: { icon: keyof typeof Ionicons.glyphMap; text: string }[] = [
  { icon: "heart-outline", text: "Likes illimités, matchs et messages : tout est gratuit." },
  { icon: "shield-checkmark-outline", text: "Votre position exacte n'est jamais partagée." },
  { icon: "hand-left-outline", text: "Bloquez ou signalez en un geste." }
];

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const { colors } = useTheme();
  return (
    <Screen edges={["top", "bottom", "left", "right"]} contentStyle={styles.container}>
      <View style={styles.hero}>
        <View style={[styles.logo, { backgroundColor: colors.primary }]}>
          <Ionicons name="flame" size={44} color={colors.primaryText} />
        </View>
        <Text variant="display" align="center">
          Lueur
        </Text>
        <Text variant="heading" tone="muted" align="center">
          Des rencontres sincères,{"\n"}sans rien payer.
        </Text>
      </View>
      <View style={styles.promises}>
        {promises.map((p) => (
          <View key={p.text} style={styles.promise}>
            <Ionicons name={p.icon} size={22} color={colors.primary} />
            <Text tone="muted" style={styles.flex}>
              {p.text}
            </Text>
          </View>
        ))}
      </View>
      <View style={styles.actions}>
        <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="go-register" />
        <Button
          label="J'ai déjà un compte"
          variant="secondary"
          onPress={() => navigation.navigate("Login")}
          testID="go-login"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  container: {
    justifyContent: "space-between",
    paddingVertical: 32,
    maxWidth: 520,
    width: "100%",
    alignSelf: "center"
  },
  hero: { alignItems: "center", gap: 12, marginTop: 40 },
  logo: { width: 88, height: 88, borderRadius: 28, alignItems: "center", justifyContent: "center", marginBottom: 8 },
  promises: { gap: 16 },
  promise: { flexDirection: "row", gap: 12, alignItems: "center" },
  flex: { flex: 1 },
  actions: { gap: 12 }
});
