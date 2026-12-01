import React, { useEffect, useState } from "react";
import { StyleSheet, Switch, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { resetPasses } from "../../api/matching";
import { clearLocation, savePreferences } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { MyProfile, Preferences } from "../../api/types";
import type { RootScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/auth";
import { useMyProfile } from "../../state/queries";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Card, Dialog, Header, LoadingState, Screen, Stepper, Text, TextField, showToast } from "../../ui";
import { shareApproximateLocation } from "../profile/location";
import { InterestedInSelect } from "../profile/ProfileFields";

export function SettingsScreen({ navigation }: RootScreenProps<"Settings">) {
  const query = useMyProfile();
  if (!query.data) return <LoadingState />;
  return <SettingsForm data={query.data} navigation={navigation} />;
}

function Toggle({
  label,
  description,
  value,
  onChange,
  testID
}: {
  label: string;
  description: string;
  value: boolean;
  onChange: (v: boolean) => void;
  testID?: string;
}) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  return (
    <View style={styles.toggle}>
      <View style={styles.flex}>
        <Text>{label}</Text>
        <Text color="textMuted" variant="caption">
          {description}
        </Text>
      </View>
      <Switch
        accessibilityLabel={label}
        onValueChange={onChange}
        testID={testID}
        thumbColor={theme.colors.surface}
        trackColor={{ true: theme.colors.primary, false: theme.colors.border }}
        value={value}
      />
    </View>
  );
}

function SettingsForm({
  data,
  navigation
}: {
  data: MyProfile;
  navigation: RootScreenProps<"Settings">["navigation"];
}) {
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const { user, signOut, deleteAccount } = useAuth();
  const [prefs, setPrefs] = useState<Preferences>(data.preferences);
  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  const [locating, setLocating] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [password, setPassword] = useState("");
  const [deleteError, setDeleteError] = useState<string | null>(null);

  useEffect(() => setPrefs(data.preferences), [data.preferences]);

  const update = (patch: Partial<Preferences>) => {
    setPrefs((p) => {
      const next = { ...p, ...patch };
      if (next.minAge > next.maxAge) {
        if (patch.minAge !== undefined) next.maxAge = next.minAge;
        else next.minAge = next.maxAge;
      }
      return next;
    });
    setDirty(true);
  };

  const save = async () => {
    setSaving(true);
    try {
      const saved = await savePreferences(prefs);
      queryClient.setQueryData<MyProfile>(queryKeys.myProfile, (d) => (d ? { ...d, preferences: saved } : d));
      void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
      setDirty(false);
      showToast("Préférences enregistrées.", "success");
    } catch (err) {
      showToast(errorMessage(err), "error");
    } finally {
      setSaving(false);
    }
  };

  const updateLocation = async (share: boolean) => {
    setLocating(true);
    try {
      if (share) {
        await shareApproximateLocation();
        showToast("Position approximative mise à jour.", "success");
      } else {
        await clearLocation();
        showToast("Position supprimée.", "success");
      }
      void queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
    } catch (err) {
      showToast(errorMessage(err), "error");
    } finally {
      setLocating(false);
    }
  };

  const confirmDelete = async () => {
    setDeleteError(null);
    try {
      await deleteAccount(password);
    } catch (err) {
      setDeleteError(errorMessage(err));
    }
  };

  return (
    <Screen
      edges={["top", "bottom"]}
      footer={
        dirty ? (
          <Button label="Enregistrer les préférences" loading={saving} onPress={save} testID="settings-save" />
        ) : undefined
      }
      scroll
      testID="settings-screen"
    >
      <Header onBack={() => navigation.goBack()} subtitle={user?.email} title="Réglages" />

      <Card title="Je souhaite rencontrer">
        <InterestedInSelect onChange={(interestedIn) => update({ interestedIn })} value={prefs.interestedIn} />
        <Stepper label="Âge minimum" max={99} min={18} onChange={(minAge) => update({ minAge })} value={prefs.minAge} />
        <Stepper label="Âge maximum" max={99} min={18} onChange={(maxAge) => update({ maxAge })} value={prefs.maxAge} />
        <Stepper
          format={(v) => `${v} km`}
          label="Distance maximale"
          max={500}
          min={5}
          onChange={(maxDistanceKm) => update({ maxDistanceKm })}
          step={5}
          value={prefs.maxDistanceKm}
        />
      </Card>

      <Card title="Confidentialité">
        <Toggle
          description="Désactivez pour mettre votre profil en pause : vous n'apparaîtrez plus dans Découvrir."
          label="Visible dans Découvrir"
          onChange={(discoverable) => update({ discoverable })}
          testID="toggle-discoverable"
          value={prefs.discoverable}
        />
        <Toggle
          description="Les autres voient une distance arrondie, jamais votre position."
          label="Afficher ma distance"
          onChange={(showDistance) => update({ showDistance })}
          value={prefs.showDistance}
        />
        <Text color="textMuted" variant="caption">
          {data.profile?.hasLocation
            ? "Une position approximative (~1 km) est enregistrée."
            : "Aucune position enregistrée : les distances ne sont pas utilisées."}
        </Text>
        <View style={styles.row}>
          <Button
            compact
            label={data.profile?.hasLocation ? "Mettre à jour" : "Partager ma position"}
            loading={locating}
            onPress={() => void updateLocation(true)}
            style={styles.flex}
            variant="secondary"
          />
          {data.profile?.hasLocation ? (
            <Button
              compact
              label="Supprimer"
              onPress={() => void updateLocation(false)}
              style={styles.flex}
              variant="ghost"
            />
          ) : null}
        </View>
      </Card>

      <Card title="Sécurité">
        <Button
          icon="ban-outline"
          label="Membres bloqués"
          onPress={() => navigation.navigate("Blocked")}
          testID="open-blocked"
          variant="secondary"
        />
        <Button
          icon="refresh-outline"
          label="Revoir les profils passés"
          onPress={() =>
            void resetPasses()
              .then((r) =>
                showToast(
                  r.reset > 0 ? `${r.reset} profil(s) réapparaîtront dans Découvrir.` : "Aucun profil passé.",
                  "success"
                )
              )
              .catch((err) => showToast(errorMessage(err), "error"))
          }
          variant="secondary"
        />
      </Card>

      <Card title="Compte">
        <Text color="textMuted" variant="caption">
          Accord est entièrement gratuit : aucun abonnement, aucune option payante, aucune publicité.
        </Text>
        <Button
          icon="log-out-outline"
          label="Se déconnecter"
          onPress={() => void signOut()}
          testID="sign-out"
          variant="secondary"
        />
        <Button
          icon="trash-outline"
          label="Supprimer mon compte"
          onPress={() => setDeleteOpen(true)}
          testID="delete-account"
          variant="danger"
        />
      </Card>

      <Dialog
        confirmDisabled={password.length === 0}
        confirmLabel="Supprimer définitivement"
        destructive
        message="Votre profil, vos photos, vos matchs et vos messages seront supprimés définitivement. Cette action est irréversible."
        onCancel={() => {
          setDeleteOpen(false);
          setPassword("");
          setDeleteError(null);
        }}
        onConfirm={confirmDelete}
        testID="delete-dialog"
        title="Supprimer votre compte ?"
        visible={deleteOpen}
      >
        <TextField
          error={deleteError}
          label="Confirmez avec votre mot de passe"
          onChangeText={setPassword}
          secureTextEntry
          testID="delete-password"
          value={password}
        />
      </Dialog>
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    toggle: { flexDirection: "row", alignItems: "center", gap: t.spacing.sm },
    flex: { flex: 1 },
    row: { flexDirection: "row", gap: t.spacing.xs }
  });
