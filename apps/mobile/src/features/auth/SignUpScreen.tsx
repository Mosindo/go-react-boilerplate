import React, { useRef, useState } from "react";
import { Pressable, StyleSheet, View, type TextInput } from "react-native";
import { errorMessage } from "../../api/client";
import { validateEmail, validatePassword } from "../../lib/validation";
import type { AuthScreenProps } from "../../navigation/types";
import { signUp } from "../../state/session";
import { useTheme } from "../../theme";
import { Button, Icon, Text, TextField } from "../../ui";
import { AuthLayout } from "./AuthLayout";

function Checkbox({ checked, onToggle, label, testID }: { checked: boolean; onToggle: () => void; label: string; testID?: string }) {
  const { colors, radii } = useTheme();
  return (
    <Pressable
      accessibilityRole="checkbox"
      accessibilityState={{ checked }}
      accessibilityLabel={label}
      onPress={onToggle}
      style={styles.check}
      testID={testID}
    >
      <View
        style={[
          styles.box,
          { borderColor: checked ? colors.accent : colors.borderStrong, backgroundColor: checked ? colors.accent : colors.surface, borderRadius: radii.sm / 2 }
        ]}
      >
        {checked ? <Icon name="checkmark" size={16} color={colors.textOnAccent} /> : null}
      </View>
      <Text variant="body" tone="muted" style={styles.flex}>
        {label}
      </Text>
    </Pressable>
  );
}

export default function SignUpScreen(_props: AuthScreenProps<"SignUp">) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [adult, setAdult] = useState(false);
  const [terms, setTerms] = useState(false);
  const [errors, setErrors] = useState<{ email?: string | null; password?: string | null; form?: string | null }>({});
  const [loading, setLoading] = useState(false);
  const passwordRef = useRef<TextInput>(null);

  async function submit() {
    const next = { email: validateEmail(email), password: validatePassword(password), form: null as string | null };
    if (!next.email && !next.password && (!adult || !terms)) {
      next.form = "Confirmez que vous êtes majeur·e et acceptez les règles de la communauté.";
    }
    setErrors(next);
    if (next.email || next.password || next.form) return;
    setLoading(true);
    try {
      await signUp(email, password);
    } catch (e) {
      setErrors({ form: errorMessage(e) });
      setLoading(false);
    }
  }

  return (
    <AuthLayout
      title="Créer un compte"
      subtitle="Quelques secondes, et c'est parti. Aucun moyen de paiement demandé."
      testID="signup-screen"
      footer={
        <View style={{ gap: 8 }}>
          {errors.form ? (
            <Text variant="caption" tone="danger" align="center" accessibilityLiveRegion="polite" testID="signup-error">
              {errors.form}
            </Text>
          ) : null}
          <Button label="Continuer" onPress={submit} loading={loading} testID="signup-submit" />
        </View>
      }
    >
      <TextField
        label="Email"
        value={email}
        onChangeText={setEmail}
        error={errors.email}
        autoCapitalize="none"
        autoComplete="email"
        keyboardType="email-address"
        textContentType="emailAddress"
        returnKeyType="next"
        onSubmitEditing={() => passwordRef.current?.focus()}
        testID="signup-email"
      />
      <TextField
        ref={passwordRef}
        label="Mot de passe"
        value={password}
        onChangeText={setPassword}
        error={errors.password}
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        secureToggle
        autoComplete="new-password"
        textContentType="newPassword"
        testID="signup-password"
      />
      <View style={{ gap: 12 }}>
        <Checkbox checked={adult} onToggle={() => setAdult((v) => !v)} label="J'ai 18 ans ou plus." testID="signup-adult" />
        <Checkbox
          checked={terms}
          onToggle={() => setTerms((v) => !v)}
          label="Je m'engage à respecter les autres membres : bienveillance, consentement, pas de harcèlement."
          testID="signup-terms"
        />
      </View>
    </AuthLayout>
  );
}

const styles = StyleSheet.create({
  check: { flexDirection: "row", alignItems: "flex-start", gap: 12 },
  box: { width: 24, height: 24, borderWidth: 2, alignItems: "center", justifyContent: "center", marginTop: 1 },
  flex: { flex: 1 }
});
