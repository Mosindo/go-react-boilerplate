import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { ProfileDetails } from "../../components/ProfileDetails";
import { SafetyDialogs, type SafetyMode } from "../../components/SafetyDialogs";
import { ScreenHeader } from "../../components/ScreenHeader";
import { usePublicProfile } from "../../hooks/queries";
import { notifySwiped, useSwipeMutation } from "../../hooks/useSwipe";
import type { MainScreenProps } from "../../navigation/types";
import { Button, Dialog, ErrorState, IconButton, LoadingState, Screen } from "../../ui";

export default function ProfileDetailScreen({ navigation, route }: MainScreenProps<"ProfileDetail">) {
  const { userId, source } = route.params;
  const query = usePublicProfile(userId);
  const [menuOpen, setMenuOpen] = useState(false);
  const [safety, setSafety] = useState<SafetyMode>(null);
  const swipeMutation = useSwipeMutation(() => navigation.goBack());
  const canSwipe = source !== "chat";

  const profile = query.data;

  return (
    <Screen
      edges={["top", "bottom"]}
      footer={
        canSwipe && profile ? (
          <View style={styles.row}>
            <Button
              disabled={swipeMutation.isPending}
              icon="close"
              label="Passer"
              onPress={() => swipeMutation.mutate({ userId, action: "pass" })}
              style={styles.flex}
              testID="profile-pass"
              variant="secondary"
            />
            <Button
              icon="heart"
              label="J'aime"
              loading={swipeMutation.isPending}
              onPress={() => swipeMutation.mutate({ userId, action: "like" })}
              style={styles.flex}
              testID="profile-like"
            />
          </View>
        ) : undefined
      }
      scroll
      testID="profile-detail-screen"
    >
      <ScreenHeader
        right={
          profile ? (
            <IconButton icon="ellipsis-horizontal" label="Plus d'options" onPress={() => setMenuOpen(true)} testID="profile-menu" />
          ) : undefined
        }
        title={profile?.firstName}
      />
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError || !profile ? (
        <ErrorState message={errorMessage(query.error, "Ce profil n'est plus disponible.")} onRetry={() => void query.refetch()} />
      ) : (
        <ProfileDetails profile={profile} />
      )}
      <Dialog onClose={() => setMenuOpen(false)} title="Options" visible={menuOpen}>
        <View style={styles.menu}>
          <Button
            icon="flag-outline"
            label="Signaler"
            onPress={() => {
              setMenuOpen(false);
              setSafety("report");
            }}
            testID="profile-report"
            variant="secondary"
          />
          <Button
            icon="ban-outline"
            label="Bloquer"
            onPress={() => {
              setMenuOpen(false);
              setSafety("block");
            }}
            testID="profile-block"
            variant="danger"
          />
        </View>
      </Dialog>
      {profile ? (
        <SafetyDialogs
          firstName={profile.firstName}
          mode={safety}
          onClose={() => setSafety(null)}
          onDone={() => {
            notifySwiped(userId);
            if (source === "chat") {
              navigation.navigate("Tabs", { screen: "Chats" });
            } else {
              navigation.goBack();
            }
          }}
          userId={userId}
        />
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", gap: 10 },
  flex: { flex: 1 },
  menu: { gap: 10 }
});
