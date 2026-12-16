import React from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { RootScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Card, Header, ListRow, Loading, Screen, Text, showToast } from "../../ui";
import { useOwnProfile, useSavePrivacy } from "./hooks";
import { LocationCard } from "./LocationCard";

export function SettingsScreen({ navigation }: RootScreenProps<"Settings">) {
  const { spacing } = useTheme();
  const profile = useOwnProfile();
  const save = useSavePrivacy();

  if (!profile.data) {
    return <Loading />;
  }
  const privacy = profile.data.privacy;
  const update = async (patch: { discoverable?: boolean; showDistance?: boolean }) => {
    try {
      await save.mutateAsync(patch);
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen scroll>
      <Header onBack={() => navigation.goBack()} title="Confidentialité et sécurité" />
      <View style={{ gap: spacing.lg, maxWidth: 640, width: "100%", alignSelf: "center" }}>
        <Card>
          <ListRow
            icon="eye-outline"
            subtitle="Désactivez pour faire une pause : vous restez joignable par vos matchs."
            title="Apparaître dans la découverte"
            toggle={{ value: privacy.discoverable, onChange: (discoverable) => void update({ discoverable }), disabled: save.isPending }}
          />
          <ListRow
            icon="navigate-circle-outline"
            subtitle="Si désactivé, votre distance n'est jamais affichée aux autres."
            title="Afficher ma distance"
            toggle={{ value: privacy.showDistance, onChange: (showDistance) => void update({ showDistance }), disabled: save.isPending }}
          />
        </Card>
        <View style={{ gap: spacing.sm }}>
          <Text tone="muted" variant="overline">
            Position
          </Text>
          <LocationCard profile={profile.data} />
        </View>
        <Card>
          <ListRow icon="ban-outline" onPress={() => navigation.navigate("BlockedUsers")} subtitle="Gérer les profils que vous avez bloqués" title="Profils bloqués" />
        </Card>
        <Text tone="subtle" variant="caption">
          Votre email n’est jamais visible. Votre position est arrondie à environ 1 km et seule une distance approximative est montrée. Les photos sont débarrassées de leurs métadonnées.
        </Text>
      </View>
    </Screen>
  );
}
