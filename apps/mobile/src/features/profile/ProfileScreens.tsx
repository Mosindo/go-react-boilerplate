import React, { useState } from "react";
import { FlatList, Image, StyleSheet, View } from "react-native";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage, mediaUrl } from "../../api/client";
import { authApi, profileApi, safetyApi } from "../../api/endpoints";
import { queryKeys, useMyProfile } from "../../api/queries";
import type { OwnProfile } from "../../api/types";
import {
  Button,
  Card,
  Chip,
  ChipGroup,
  Dialog,
  EmptyState,
  ErrorState,
  Header,
  InlineError,
  ListRow,
  LoadingState,
  Screen,
  Text,
  TextField,
  ToggleRow,
  useToast
} from "../../components";
import { GENDER_LABELS } from "../../domain/format";
import type { MainScreenProps, MainStackParamList } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { LocationPanel, PhotoManager, PreferencesForm, ProfileDetailsForm } from "./forms";

function useProfileSaver() {
  const queryClient = useQueryClient();
  const toast = useToast();
  return (profile: OwnProfile, message = "Modifications enregistrées") => {
    queryClient.setQueryData(queryKeys.myProfile, profile);
    // Preferences or visibility changes alter who should be suggested.
    void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
    toast(message, "success");
  };
}

export function MeScreen() {
  const { colors, radii, spacing } = useTheme();
  const navigation = useNavigation<NavigationProp<MainStackParamList>>();
  const query = useMyProfile();
  const profile = query.data;

  if (query.isLoading) return <LoadingState />;
  if (!profile)
    return <ErrorState message={errorMessage(query.error, "Profil indisponible.")} onRetry={() => void query.refetch()} />;

  const main = profile.photos[0];
  return (
    <Screen scroll testID="me-screen">
      <Text variant="title" style={{ paddingVertical: spacing.sm }}>
        Mon profil
      </Text>
      <View style={[styles.hero, { marginBottom: spacing.lg }]}>
        {main ? (
          <Image
            source={{ uri: mediaUrl(main.url) }}
            style={[styles.heroPhoto, { borderRadius: radii.lg, backgroundColor: colors.surfaceMuted }]}
          />
        ) : null}
        <View style={{ marginLeft: spacing.md, flex: 1 }}>
          <Text variant="heading">
            {profile.firstName}, {profile.age}
          </Text>
          <Text color="textMuted">{GENDER_LABELS[profile.gender]}</Text>
          {profile.city ? <Text color="textMuted">{profile.city}</Text> : null}
          {!profile.privacy.isVisible ? (
            <Text variant="caption" color="primary" style={{ marginTop: spacing.xxs }}>
              Profil masqué de Découvrir
            </Text>
          ) : null}
        </View>
      </View>
      {profile.bio ? (
        <Card title="Bio">
          <Text style={{ marginBottom: spacing.xs }}>{profile.bio}</Text>
        </Card>
      ) : null}
      {profile.interests.length ? (
        <Card title="Centres d'intérêt">
          <ChipGroup>
            {profile.interests.map((i) => (
              <Chip key={i.id} label={i.label} />
            ))}
          </ChipGroup>
        </Card>
      ) : null}
      <Card>
        <ListRow
          icon="create-outline"
          label="Modifier mes informations"
          onPress={() => navigation.navigate("EditProfile")}
          testID="me-edit"
        />
        <ListRow
          icon="images-outline"
          label={`Mes photos (${profile.photos.length}/6)`}
          onPress={() => navigation.navigate("Photos")}
          testID="me-photos"
        />
        <ListRow
          icon="options-outline"
          label="Préférences et localisation"
          onPress={() => navigation.navigate("Preferences")}
          testID="me-preferences"
        />
        <ListRow
          icon="shield-checkmark-outline"
          label="Confidentialité et compte"
          onPress={() => navigation.navigate("Settings")}
          testID="me-settings"
        />
      </Card>
      <Text variant="caption" color="textSubtle" align="center">
        Meetsme est 100 % gratuit : pas d’abonnement, pas de limite de likes, pas de publicité.
      </Text>
    </Screen>
  );
}

export function EditProfileScreen({ navigation }: MainScreenProps<"EditProfile">) {
  const { data: profile } = useMyProfile();
  const save = useProfileSaver();
  return (
    <Screen scroll>
      <Header title="Mes informations" onBack={navigation.goBack} />
      {profile ? (
        <ProfileDetailsForm
          profile={profile}
          submitLabel="Enregistrer"
          onSaved={(p) => {
            save(p);
            navigation.goBack();
          }}
        />
      ) : (
        <LoadingState />
      )}
    </Screen>
  );
}

export function PhotosScreen({ navigation }: MainScreenProps<"Photos">) {
  const { spacing } = useTheme();
  const queryClient = useQueryClient();
  const { data: profile } = useMyProfile();
  return (
    <Screen scroll>
      <Header title="Mes photos" onBack={navigation.goBack} />
      <Text color="textMuted" style={{ marginBottom: spacing.md }}>
        La première photo est votre photo principale. Touchez une photo pour la remplacer, la supprimer ou la mettre en avant.
      </Text>
      {profile ? (
        <PhotoManager
          photos={profile.photos}
          onChange={(photos) => {
            queryClient.setQueryData<OwnProfile>(queryKeys.myProfile, { ...profile, photos, isComplete: photos.length > 0 });
          }}
        />
      ) : (
        <LoadingState />
      )}
      {profile && profile.photos.length === 0 ? (
        <InlineError message="Sans photo, votre profil n'apparaît plus dans Découvrir." />
      ) : null}
    </Screen>
  );
}

export function PreferencesScreen({ navigation }: MainScreenProps<"Preferences">) {
  const { spacing } = useTheme();
  const { data: profile } = useMyProfile();
  const save = useProfileSaver();
  return (
    <Screen scroll>
      <Header title="Préférences" onBack={navigation.goBack} />
      {profile ? (
        <>
          <Card title="Qui je souhaite rencontrer">
            <View style={{ paddingVertical: spacing.xs }}>
              <PreferencesForm initial={profile.preferences} submitLabel="Enregistrer mes préférences" onSaved={(p) => save(p)} />
            </View>
          </Card>
          <Card title="Localisation">
            <View style={{ paddingVertical: spacing.xs }}>
              <LocationPanel hasLocation={profile.hasLocation} onSaved={(p) => save(p, "Localisation mise à jour")} />
            </View>
          </Card>
        </>
      ) : (
        <LoadingState />
      )}
    </Screen>
  );
}

export function SettingsScreen({ navigation }: MainScreenProps<"Settings">) {
  const { spacing } = useTheme();
  const { data: profile } = useMyProfile();
  const { user, signOut, forgetSession } = useSession();
  const save = useProfileSaver();
  const toast = useToast();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const updatePrivacy = async (next: { isVisible: boolean; showDistance: boolean }) => {
    try {
      save(await profileApi.savePrivacy(next), "Confidentialité mise à jour");
    } catch (e) {
      toast(errorMessage(e), "danger");
    }
  };

  const deleteAccount = async () => {
    setBusy(true);
    setError(null);
    try {
      await authApi.deleteAccount(password);
      setDeleteOpen(false);
      await forgetSession();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen scroll testID="settings-screen">
      <Header title="Confidentialité et compte" onBack={navigation.goBack} />
      {profile ? (
        <Card title="Confidentialité">
          <ToggleRow
            label="Apparaître dans Découvrir"
            description="Désactivez pour faire une pause : vos matchs et conversations restent accessibles."
            value={profile.privacy.isVisible}
            onChange={(v) => void updatePrivacy({ ...profile.privacy, isVisible: v })}
            testID="settings-visible"
          />
          <ToggleRow
            label="Afficher ma distance"
            description="La distance reste toujours approximative."
            value={profile.privacy.showDistance}
            onChange={(v) => void updatePrivacy({ ...profile.privacy, showDistance: v })}
          />
        </Card>
      ) : null}
      <Card title="Sécurité">
        <ListRow
          icon="ban-outline"
          label="Personnes bloquées"
          onPress={() => navigation.navigate("Blocked")}
          testID="settings-blocked"
        />
      </Card>
      <Card title="Compte">
        <Text variant="caption" color="textMuted" style={{ marginTop: spacing.xs }}>
          Connecté avec {user?.email}
        </Text>
        <ListRow icon="log-out-outline" label="Se déconnecter" onPress={() => void signOut()} testID="settings-logout" />
        <ListRow
          icon="trash-outline"
          label="Supprimer mon compte"
          tone="danger"
          onPress={() => setDeleteOpen(true)}
          testID="settings-delete"
        />
      </Card>
      <Dialog
        visible={deleteOpen}
        title="Supprimer définitivement votre compte ?"
        message="Votre profil, vos photos, vos matchs et vos messages seront effacés. Cette action est irréversible."
        confirmLabel="Supprimer mon compte"
        destructive
        loading={busy}
        confirmDisabled={!password}
        onConfirm={deleteAccount}
        onCancel={() => {
          setDeleteOpen(false);
          setPassword("");
          setError(null);
        }}
      >
        <InlineError message={error} />
        <TextField
          label="Confirmez avec votre mot de passe"
          value={password}
          onChangeText={setPassword}
          secureTextEntry
          testID="delete-password"
        />
      </Dialog>
    </Screen>
  );
}

export function BlockedScreen({ navigation }: MainScreenProps<"Blocked">) {
  const { spacing } = useTheme();
  const toast = useToast();
  const queryClient = useQueryClient();
  const query = useQuery({ queryKey: queryKeys.blocked, queryFn: safetyApi.blocked });

  const unblock = async (userId: string, name: string) => {
    try {
      await safetyApi.unblock(userId);
      toast(`${name || "Cette personne"} est débloqué·e`);
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocked });
    } catch (e) {
      toast(errorMessage(e), "danger");
    }
  };

  return (
    <Screen>
      <Header title="Personnes bloquées" onBack={navigation.goBack} />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : (query.data ?? []).length === 0 ? (
        <EmptyState
          icon="shield-outline"
          title="Personne n'est bloqué"
          message="Vous pouvez bloquer quelqu'un depuis son profil ou une conversation."
        />
      ) : (
        <FlatList
          data={query.data}
          keyExtractor={(b) => b.userId}
          renderItem={({ item }) => (
            <View style={[styles.row, { paddingVertical: spacing.sm }]}>
              <Text variant="bodyStrong" style={styles.flex}>
                {item.firstName || "Profil supprimé"}
              </Text>
              <Button label="Débloquer" variant="secondary" compact onPress={() => void unblock(item.userId, item.firstName)} />
            </View>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  hero: { flexDirection: "row", alignItems: "center" },
  heroPhoto: { width: 96, height: 120 },
  row: { flexDirection: "row", alignItems: "center" },
  flex: { flex: 1 }
});
