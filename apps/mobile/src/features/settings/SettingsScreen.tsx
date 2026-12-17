import React from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { useAuth } from "../../hooks/useAuth";
import { useMe, useSetMe } from "../../hooks/queries";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Card, Header, ListRow, Screen, Text, Toggle, toast, useConfirm } from "../../ui";

export function SettingsScreen({ navigation }: AppScreenProps<"Settings">) {
  const { spacing } = useTheme();
  const { user, signOut } = useAuth();
  const me = useMe();
  const setMe = useSetMe();
  const [dialog, confirm] = useConfirm();
  const profile = me.data?.profile;

  const updatePrivacy = async (patch: { discoverable?: boolean; showDistance?: boolean }) => {
    try {
      setMe(await profileApi.updatePrivacy(patch));
    } catch (error) {
      toast(errorMessage(error), "error");
    }
  };

  return (
    <Screen scroll>
      <Header title="Paramètres" onBack={() => navigation.goBack()} />
      <View style={{ gap: spacing.md, paddingTop: spacing.sm }}>
        <Card title="Confidentialité">
          <Toggle
            label="Apparaître dans Découvrir"
            description="Désactive pour faire une pause : tes matchs et conversations restent accessibles."
            value={profile?.discoverable ?? true}
            onChange={(discoverable) => void updatePrivacy({ discoverable })}
          />
          <Toggle
            label="Afficher ma distance"
            description="Les autres verront une distance arrondie, jamais ta position."
            value={profile?.showDistance ?? true}
            onChange={(showDistance) => void updatePrivacy({ showDistance })}
          />
          <ListRow icon="hand-left-outline" label="Membres bloqués" onPress={() => navigation.navigate("BlockedUsers")} />
        </Card>

        <Card title="Compte">
          <Text variant="caption" tone="muted">
            Connecté·e avec {user?.email}
          </Text>
          <ListRow icon="key-outline" label="Changer de mot de passe" onPress={() => navigation.navigate("ChangePassword")} />
          <ListRow
            icon="log-out-outline"
            testID="logout"
            label="Se déconnecter"
            onPress={async () => {
              if (await confirm({ title: "Se déconnecter ?", confirmLabel: "Se déconnecter" })) {
                await signOut();
              }
            }}
          />
          <ListRow icon="trash-outline" label="Supprimer mon compte" danger onPress={() => navigation.navigate("DeleteAccount")} />
        </Card>

        <Card title="Sécurité et bienveillance">
          <Text variant="caption" tone="muted">
            Ne partage jamais d&apos;informations bancaires. Pour un premier rendez-vous, choisis un lieu public et préviens un proche. Signale tout
            comportement inapproprié depuis le profil ou la conversation : la personne est immédiatement bloquée pour toi.
          </Text>
        </Card>

        <Text variant="caption" tone="subtle" center>
          Lueur · 100 % gratuit, sans abonnement ni publicité
        </Text>
      </View>
      {dialog}
    </Screen>
  );
}
