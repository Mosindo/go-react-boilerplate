import React from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { ProfileCard } from "../../api/types";
import type { TabScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, ErrorState, Header, IconButton, LoadingState, Screen, Text } from "../../ui";
import { ProfileCardView } from "../discover/ProfileCardView";

export function MeScreen({ navigation }: TabScreenProps<"Me">) {
  const styles = useStyles(makeStyles);
  const query = useMyProfile();

  if (query.isLoading) return <LoadingState />;
  if (query.error || !query.data?.profile) {
    return <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  }
  const p = query.data.profile;
  const preview: ProfileCard = { ...p, userId: "me" };
  const hidden = !query.data.preferences.discoverable;

  return (
    <Screen scroll testID="me-screen">
      <Header
        right={
          <IconButton
            icon="settings-outline"
            label="Réglages"
            onPress={() => navigation.navigate("Settings")}
            testID="open-settings"
          />
        }
        title="Mon profil"
      />
      {hidden ? (
        <View style={styles.notice}>
          <Text variant="label">Profil en pause</Text>
          <Text color="textMuted">
            Vous n’apparaissez plus dans Découvrir. Vos matchs peuvent toujours vous écrire.
          </Text>
        </View>
      ) : null}
      <View style={styles.preview}>
        <ProfileCardView profile={preview} />
      </View>
      <Text align="center" color="textMuted" variant="caption">
        Aperçu de votre carte telle que les autres la voient.
      </Text>
      <Button
        icon="create-outline"
        label="Modifier mon profil"
        onPress={() => navigation.navigate("EditProfile")}
        testID="edit-profile"
      />
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    preview: { width: "100%", aspectRatio: 3 / 4.2, maxHeight: 560 },
    notice: { padding: t.spacing.md, borderRadius: t.radius.md, backgroundColor: t.colors.accentSoft, gap: 2 }
  });
