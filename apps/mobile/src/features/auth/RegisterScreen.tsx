import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { authApi } from "../../api/endpoints";
import { useAuth } from "../../auth/AuthProvider";
import { errorMessage } from "../../lib/errors";
import { isValidEmail, passwordError } from "../../lib/validation";
import type { RootStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Header, Screen, Text, TextField } from "../../ui";

export function RegisterScreen({ navigation }: NativeStackScreenProps<RootStackParamList, "Register">) {
  const { applySession } = useAuth();
  const { colors } = useTheme();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [errors, setErrors] = useState<{ email?: string; password?: string; adult?: string; form?: string }>({});

  const register = useMutation({
    mutationFn: () => authApi.register(email.trim(), password),
    onSuccess: applySession,
    onError: (err) => setErrors({ form: errorMessage(err) })
  });

  const submit = () => {
    const next: typeof errors = {};
    if (!isValidEmail(email)) next.email = "Adresse e-mail invalide.";
    const pwd = passwordError(password);
    if (pwd) next.password = pwd;
    if (!adult) next.adult = "Vous devez confirmer avoir 18 ans ou plus.";
    setErrors(next);
    if (Object.keys(next).length === 0) {
      register.mutate();
    }
  };

  return (
    <Screen keyboard scroll testID="register-screen">
      <Header back title="" />
      <View style={styles.form}>
        <Text variant="title">Créer votre compte</Text>
        <Text tone="muted">Gratuit, sans carte bancaire. Vous compléterez votre profil juste après.</Text>
        <TextField
          autoCapitalize="none"
          autoComplete="email"
          error={errors.email}
          inputMode="email"
          keyboardType="email-address"
          label="E-mail"
          onChangeText={setEmail}
          placeholder="vous@exemple.fr"
          testID="register-email"
          value={email}
        />
        <TextField
          autoComplete="new-password"
          error={errors.password}
          hint="8 caractères minimum, avec une lettre et un chiffre."
          label="Mot de passe"
          onChangeText={setPassword}
          secureTextEntry
          testID="register-password"
          textContentType="newPassword"
          value={password}
        />
        <Pressable
          accessibilityRole="checkbox"
          accessibilityState={{ checked: adult }}
          onPress={() => setAdult((v) => !v)}
          style={styles.check}
          testID="register-adult"
        >
          <Ionicons color={adult ? colors.primary : colors.textMuted} name={adult ? "checkbox" : "square-outline"} size={24} />
          <Text style={styles.checkText}>J’ai 18 ans ou plus et je m’engage à respecter les autres membres.</Text>
        </Pressable>
        {errors.adult ? (
          <Text tone="danger" variant="caption">
            {errors.adult}
          </Text>
        ) : null}
        {errors.form ? (
          <Text accessibilityLiveRegion="polite" tone="danger" testID="register-error">
            {errors.form}
          </Text>
        ) : null}
        <Button label="Continuer" loading={register.isPending} onPress={submit} testID="register-submit" />
        <Button label="J'ai déjà un compte" onPress={() => navigation.replace("Login")} variant="ghost" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: {
    gap: 18,
    paddingTop: 12
  },
  check: {
    flexDirection: "row",
    gap: 12,
    alignItems: "flex-start"
  },
  checkText: {
    flex: 1
  }
});
