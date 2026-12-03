import React from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { AuthStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Button, Screen } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "Welcome">;

export default function WelcomeScreen({ navigation }: Props) {
  const t = useTheme();
  return (
    <Screen edges={["top", "bottom"]} testID="welcome-screen">
      <View style={styles.hero}>
        <View style={[styles.glow, { backgroundColor: t.colors.primary }]} />
        <View style={[styles.glowInner, { backgroundColor: t.colors.accent }]} />
        <AppText align="center" style={styles.wordmark} variant="display">
          lueur
        </AppText>
        <AppText align="center" style={styles.tagline} tone="muted" variant="lead">
          Des rencontres sincères, près de chez vous.{"\n"}Entièrement gratuit, sans abonnement ni publicité.
        </AppText>
      </View>
      <View style={styles.actions}>
        <Button label="Créer un compte" onPress={() => navigation.navigate("Register")} testID="go-register" />
        <Button
          label="J'ai déjà un compte"
          onPress={() => navigation.navigate("Login")}
          testID="go-login"
          variant="secondary"
        />
        <AppText align="center" tone="subtle" variant="caption">
          Réservé aux personnes majeures. Vos données restent les vôtres : vous pouvez supprimer votre compte à tout
          moment.
        </AppText>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flex: 1, alignItems: "center", justifyContent: "center", gap: 16 },
  glow: { position: "absolute", width: 260, height: 260, borderRadius: 130, opacity: 0.16 },
  glowInner: { position: "absolute", width: 120, height: 120, borderRadius: 60, opacity: 0.18 },
  wordmark: { fontSize: 56, lineHeight: 64, letterSpacing: -1 },
  tagline: { maxWidth: 340 },
  actions: { gap: 12, width: "100%", maxWidth: 480, alignSelf: "center" }
});
