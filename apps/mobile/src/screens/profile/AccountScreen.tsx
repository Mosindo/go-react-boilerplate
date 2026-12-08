import React, { useState } from "react";
import { View } from "react-native";
import { authApi } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { useAuth } from "../../auth/AuthProvider";
import { passwordProblem } from "../../lib/validation";
import { useTheme } from "../../theme/ThemeProvider";
import { ActionSheet, Button, Row, Screen, Section, Text, TextField, toast } from "../../ui";

export function AccountScreen() {
  const t = useTheme();
  const { user, signOut, deleteAccount } = useAuth();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [pwBusy, setPwBusy] = useState(false);
  const [deletePassword, setDeletePassword] = useState("");
  const [deleting, setDeleting] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [confirmSignOut, setConfirmSignOut] = useState(false);

  const changePassword = async () => {
    const problem = passwordProblem(next);
    if (!current || problem) {
      toast(problem ?? "Enter your current password.", "error");
      return;
    }
    setPwBusy(true);
    try {
      await authApi.changePassword(current, next);
      setCurrent("");
      setNext("");
      toast("Password changed. Other devices were signed out.", "success");
    } catch (e) {
      toast(errorMessage(e), "error");
    } finally {
      setPwBusy(false);
    }
  };

  const doDelete = async () => {
    setDeleting(true);
    try {
      await deleteAccount(deletePassword);
    } catch (e) {
      toast(errorMessage(e), "error");
      setDeleting(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <Section title="Signed in as">
        <Row icon="mail-outline" label={user?.email ?? ""} />
        <Row icon="log-out-outline" label="Sign out" onPress={() => setConfirmSignOut(true)} testID="account-signout" />
      </Section>

      <Section title="Change password">
        <View style={{ padding: t.spacing.md, gap: t.spacing.sm }}>
          <TextField label="Current password" value={current} onChangeText={setCurrent} secureTextEntry autoComplete="password" />
          <TextField
            label="New password"
            value={next}
            onChangeText={setNext}
            secureTextEntry
            autoComplete="new-password"
            hint="At least 8 characters, with letters and a digit."
          />
          <Button label="Update password" variant="secondary" onPress={changePassword} loading={pwBusy} />
        </View>
      </Section>

      <Section title="Delete account">
        <View style={{ padding: t.spacing.md, gap: t.spacing.sm }}>
          <Text tone="muted">This permanently deletes your profile, photos, matches, messages and notifications. It cannot be undone.</Text>
          <TextField
            label="Confirm with your password"
            value={deletePassword}
            onChangeText={setDeletePassword}
            secureTextEntry
            testID="delete-password"
          />
          <Button
            label="Delete my account"
            variant="danger"
            disabled={!deletePassword}
            loading={deleting}
            onPress={() => setConfirmDelete(true)}
            testID="delete-account"
          />
        </View>
      </Section>

      <ActionSheet
        visible={confirmDelete}
        title="Delete your account?"
        message="Everything will be erased immediately."
        actions={[{ label: "Delete permanently", destructive: true, onPress: () => void doDelete(), testID: "confirm-delete" }]}
        onClose={() => setConfirmDelete(false)}
      />
      <ActionSheet
        visible={confirmSignOut}
        title="Sign out?"
        actions={[{ label: "Sign out", onPress: () => void signOut(), testID: "confirm-signout" }]}
        onClose={() => setConfirmSignOut(false)}
      />
    </Screen>
  );
}
