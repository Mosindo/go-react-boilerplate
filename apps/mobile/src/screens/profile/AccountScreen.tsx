import React, { useState } from "react";
import { View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import { deleteAccount } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme";
import { Button, Card, InlineError, Input, Screen, SectionTitle, Sheet, Text, showToast } from "../../shared/ui";

export default function AccountScreen() {
  const { spacing } = useTheme();
  const { me, signOut, forgetSession } = useSession();
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [password, setPassword] = useState("");
  const [signingOut, setSigningOut] = useState(false);

  const removeAccount = useMutation({
    mutationFn: () => deleteAccount(password),
    onSuccess: async () => {
      setConfirmOpen(false);
      await forgetSession();
      showToast({ title: "Your account was deleted", body: "Your profile, photos and messages have been removed.", tone: "success" });
    }
  });

  return (
    <Screen scroll edges={[]}>
      <SectionTitle>Signed in as</SectionTitle>
      <Text variant="label">{me?.email}</Text>
      <Button
        label="Sign out"
        variant="secondary"
        fullWidth
        loading={signingOut}
        onPress={async () => {
          setSigningOut(true);
          await signOut();
        }}
        style={{ marginTop: spacing.lg }}
        testID="logout-button"
      />

      <SectionTitle>Delete account</SectionTitle>
      <Card>
        <Text>
          Deleting your account permanently removes your profile, photos, matches, messages and notifications. This can&apos;t be undone.
        </Text>
        <Button
          label="Delete my account"
          variant="danger"
          fullWidth
          onPress={() => setConfirmOpen(true)}
          style={{ marginTop: spacing.md }}
          testID="settings-delete-account-button"
        />
      </Card>

      <Sheet visible={confirmOpen} title="Delete your account?" onClose={() => setConfirmOpen(false)}>
        <View style={{ gap: spacing.md }}>
          <Text tone="muted">Enter your password to confirm. Everything is deleted right away.</Text>
          <Input
            label="Password"
            value={password}
            onChangeText={setPassword}
            secureTextEntry
            autoComplete="current-password"
            testID="delete-account-password-input"
          />
          <InlineError message={removeAccount.isError ? errorMessage(removeAccount.error) : null} />
          <Button
            label="Permanently delete"
            variant="danger"
            fullWidth
            disabled={!password}
            loading={removeAccount.isPending}
            onPress={() => removeAccount.mutate()}
            testID="delete-account-confirm-button"
          />
          <Button label="Keep my account" variant="ghost" fullWidth onPress={() => setConfirmOpen(false)} />
        </View>
      </Sheet>
    </Screen>
  );
}
