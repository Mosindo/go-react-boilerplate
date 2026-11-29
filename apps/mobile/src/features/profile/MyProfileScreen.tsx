import React from "react";
import { StyleSheet, View } from "react-native";
import type { TabScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/profile";
import { useTheme } from "../../theme";
import { Avatar, Card, Header, Icon, ListRow, LoadingState, Screen, Text } from "../../ui";

export default function MyProfileScreen({ navigation }: TabScreenProps<"Me">) {
  const me = useMyProfile();
  const { colors, spacing } = useTheme();
  const p = me.data?.profile;
  if (!me.data || !p) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  return (
    <Screen scroll testID="me-screen">
      <Header title="Profil" large />
      <View style={[styles.content, { gap: spacing.lg }]}>
        <View style={styles.identity}>
          <Avatar url={me.data.photos[0]?.url} name={p.firstName} size={112} ring />
          <Text variant="title">
            {p.firstName}, {p.age}
          </Text>
          {!p.discoverable ? (
            <View style={[styles.pill, { backgroundColor: colors.goldSoft }]}>
              <Icon name="eye-off-outline" size={14} color={colors.gold} />
              <Text variant="caption" weight="600">
                Profil en pause : invisible dans Découvrir
              </Text>
            </View>
          ) : null}
        </View>
        <Card>
          <ListRow icon="create-outline" label="Modifier mon profil" onPress={() => navigation.navigate("EditProfile")} testID="me-edit" />
          <ListRow icon="eye-outline" label="Voir mon profil" onPress={() => navigation.navigate("ProfilePreview")} />
          <ListRow icon="options-outline" label="Critères de rencontre" onPress={() => navigation.navigate("Preferences")} testID="me-preferences" />
          <ListRow icon="notifications-outline" label="Notifications" onPress={() => navigation.navigate("Notifications")} />
          <ListRow icon="settings-outline" label="Confidentialité et compte" onPress={() => navigation.navigate("Settings")} testID="me-settings" />
        </Card>
        <View style={[styles.free, { backgroundColor: colors.accentSoft, borderRadius: 16 }]}>
          <Icon name="gift-outline" size={22} color={colors.accent} />
          <Text variant="caption" style={styles.flex}>
            Hearth est entièrement gratuit : likes illimités, voir qui vous a aimé, messagerie… sans abonnement ni publicité.
          </Text>
        </View>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  identity: { alignItems: "center", gap: 10, paddingTop: 8 },
  pill: { flexDirection: "row", alignItems: "center", gap: 6, paddingHorizontal: 12, paddingVertical: 6, borderRadius: 999 },
  free: { flexDirection: "row", gap: 12, padding: 14, alignItems: "center" },
  flex: { flex: 1 }
});
