import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/errors";
import type { AuthScreenProps } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { isValidEmail } from "../../lib/validation";
import { spacing } from "../../theme";
import { Button, Header, Input, Screen, Text } from "../../ui";

export default function SignInScreen({ navigation }: AuthScreenProps<"SignIn">) {
  const { signIn } = useSession();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    if (!isValidEmail(email) || !password) {
      setError("Renseignez votre e-mail et votre mot de passe.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await signIn(email, password);
    } catch (e) {
      setError(errorMessage(e));
      setBusy(false);
    }
  };

  return (
    <Screen scroll header={<Header onBack={navigation.goBack} />}>
      <View style={styles.form}>
        <Text variant="title">Bon retour</Text>
        <Input
          label="E-mail"
          testID="signin-email"
          value={email}
          onChangeText={setEmail}
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="emailAddress"
        />
        <Input
          label="Mot de passe"
          testID="signin-password"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          autoComplete="current-password"
          textContentType="password"
          onSubmitEditing={submit}
          error={error}
        />
        <Button label="Se connecter" testID="signin-submit" loading={busy} onPress={submit} />
        <Button
          label="Mot de passe oublié ?"
          variant="ghost"
          size="md"
          onPress={() => navigation.navigate("ForgotPassword", { email })}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: spacing.md, paddingTop: spacing.md }
});
