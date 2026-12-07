import { Ionicons } from "@expo/vector-icons";
import { useMutation } from "@tanstack/react-query";
import React, { useRef, useState } from "react";
import { Pressable, StyleSheet, View, type TextInput } from "react-native";
import { authApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import { normalizeEmail, validateEmail, validatePassword } from "../../lib/validation";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { Banner, Button, Header, Screen, Text, TextField } from "../../ui";

export function RegisterScreen({ navigation }: RootScreenProps<"Register">) {
  const { signIn } = useAuth();
  const { colors } = useTheme();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [touched, setTouched] = useState(false);
  const passwordRef = useRef<TextInput>(null);

  const register = useMutation({
    mutationFn: () => authApi.register(normalizeEmail(email), password),
    onSuccess: signIn
  });

  const emailError = touched ? validateEmail(email) : null;
  const passwordError = touched ? validatePassword(password) : null;
  const submit = () => {
    setTouched(true);
    if (validateEmail(email) || validatePassword(password) || !adult) return;
    register.mutate();
  };

  return (
    <Screen scroll keyboard testID="register-screen">
      <Header onBack={navigation.goBack} />
      <View style={styles.form}>
        <Text variant="title">Créer votre compte</Text>
        <Text tone="muted">Votre e-mail n’est jamais visible par les autres membres.</Text>
        {register.error ? <Banner message={errorMessage(register.error)} /> : null}
        <TextField
          testID="register-email"
          label="E-mail"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
          returnKeyType="next"
          onSubmitEditing={() => passwordRef.current?.focus()}
          error={emailError}
        />
        <TextField
          ref={passwordRef}
          testID="register-password"
          label="Mot de passe"
          value={password}
          onChangeText={setPassword}
          secureToggle
          autoComplete="new-password"
          textContentType="newPassword"
          hint="8 caractères minimum, dont une lettre et un chiffre."
          error={passwordError}
        />
        <Pressable
          testID="register-adult"
          accessibilityRole="checkbox"
          accessibilityState={{ checked: adult }}
          onPress={() => setAdult((v) => !v)}
          style={styles.check}
        >
          <Ionicons name={adult ? "checkbox" : "square-outline"} size={24} color={adult ? colors.primary : colors.textMuted} />
          <Text variant="label" style={styles.flex}>
            J’ai 18 ans ou plus et je m’engage à respecter les autres membres.
          </Text>
        </Pressable>
        {touched && !adult ? (
          <Text variant="caption" tone="danger">
            Cette confirmation est obligatoire.
          </Text>
        ) : null}
        <Button label="Continuer" onPress={submit} loading={register.isPending} testID="register-submit" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingTop: 12, maxWidth: 520, width: "100%", alignSelf: "center" },
  check: { flexDirection: "row", gap: 12, alignItems: "center" },
  flex: { flex: 1 }
});
