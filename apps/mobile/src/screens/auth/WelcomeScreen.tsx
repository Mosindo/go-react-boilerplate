import React from "react";
import { StyleSheet, View } from "react-native";
import { BrandMark } from "../../components/BrandMark";
import type { AuthScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Screen, Text } from "../../ui";

const PROMISES = [
  "100 % gratuit : likes illimités, aucun abonnement, aucune pub.",
  "Voyez qui vous a liké, sans payer.",
  "Votre position exacte n'est jamais partagée."
];

export default function WelcomeScreen({ navigation }: AuthScreenProps<"Welcome">) {
  const theme = useTheme();
  return (
    <Screen
      contentStyle={styles.content}
      edges={["top", "bottom"]}
      footer={
        <>
          <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="welcome-register" />
          <Button
            label="J'ai déjà un compte"
            onPress={() => navigation.navigate("Login")}
            testID="welcome-login"
            variant="ghost"
          />
        </>
      }
      testID="welcome-screen"
    >
      <View style={styles.hero}>
        <BrandMark size={72} />
        <Text variant="display">meetsme</Text>
        <Text color="textMuted" variant="heading">
          Des rencontres sincères, à deux pas de chez vous.
        </Text>
      </View>
      <View style={[styles.promises, { backgroundColor: theme.colors.surface, borderRadius: theme.radii.lg, borderColor: theme.colors.border }]}>
        {PROMISES.map((promise) => (
          <View key={promise} style={styles.promise}>
            <View style={[styles.dot, { backgroundColor: theme.colors.accent }]} />
            <Text style={styles.flex}>{promise}</Text>
          </View>
        ))}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { justifyContent: "center", gap: 32 },
  hero: { gap: 14 },
  promises: { padding: 18, gap: 14, borderWidth: 1 },
  promise: { flexDirection: "row", gap: 12, alignItems: "flex-start" },
  dot: { width: 8, height: 8, borderRadius: 4, marginTop: 8 },
  flex: { flex: 1 }
});
