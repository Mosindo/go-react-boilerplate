import React from "react";
import { View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useAuth } from "../../auth/AuthProvider";
import type { AuthStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Screen, Text } from "../../ui";

type Props = NativeStackScreenProps<AuthStackParamList, "Welcome">;

export function WelcomeScreen({ navigation }: Props) {
  const t = useTheme();
  const { notice } = useAuth();
  return (
    <Screen edges={["top", "bottom"]} contentStyle={{ justifyContent: "space-between", paddingVertical: t.spacing.xxl }}>
      <View style={{ flex: 1, justifyContent: "center", gap: t.spacing.md }}>
        <View
          style={{
            width: 64,
            height: 64,
            borderRadius: 20,
            backgroundColor: t.colors.primary,
            alignItems: "center",
            justifyContent: "center"
          }}
        >
          <View style={{ width: 22, height: 22, borderRadius: 11, backgroundColor: t.colors.accent }} />
        </View>
        <Text variant="display">Lueur</Text>
        <Text variant="heading" tone="muted" style={{ fontWeight: "400" }}>
          Meet people worth meeting. Free, for everyone — no paywalls, no limits on likes.
        </Text>
        {notice ? (
          <Text tone="primary" accessibilityLiveRegion="polite">
            {notice}
          </Text>
        ) : null}
      </View>
      <View style={{ gap: t.spacing.sm }}>
        <Button label="Create an account" onPress={() => navigation.navigate("SignUp")} testID="welcome-signup" />
        <Button
          label="I already have an account"
          variant="secondary"
          onPress={() => navigation.navigate("SignIn")}
          testID="welcome-signin"
        />
        <Text variant="caption" tone="subtle" align="center" style={{ marginTop: t.spacing.xs }}>
          You must be 18 or older to join.
        </Text>
      </View>
    </Screen>
  );
}
