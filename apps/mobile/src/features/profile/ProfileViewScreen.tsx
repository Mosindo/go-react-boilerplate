import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { Decision } from "../../api/types";
import type { AppScreenProps } from "../../navigation/types";
import { useDecide, useProfileView } from "../../state/matching";
import { useMyProfile } from "../../state/profile";
import { useTheme } from "../../theme";
import { ErrorState, Header, IconButton, LoadingState, Screen, showToast } from "../../ui";
import { SafetySheet } from "../safety/SafetySheet";
import { ProfileDetails } from "./ProfileDetails";

export default function ProfileViewScreen({ navigation, route }: AppScreenProps<"ProfileView">) {
  const { userId } = route.params;
  const view = useProfileView(userId);
  const me = useMyProfile();
  const decide = useDecide();
  const [menu, setMenu] = useState(false);
  const { spacing } = useTheme();

  async function act(action: Decision) {
    try {
      await decide.mutateAsync({ userId, action });
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  if (view.isPending) {
    return (
      <Screen>
        <Header back />
        <LoadingState />
      </Screen>
    );
  }
  if (view.isError) {
    return (
      <Screen>
        <Header back />
        <ErrorState message={errorMessage(view.error)} onRetry={() => void view.refetch()} />
      </Screen>
    );
  }

  const { profile, myDecision, matchId } = view.data;
  const canDecide = !myDecision && !matchId;

  return (
    <Screen
      scroll
      testID="profile-view-screen"
      footer={
        canDecide ? (
          <View style={[styles.actions, { gap: spacing.xxl }]}>
            <IconButton icon="close" label="Passer" variant="pass" size={60} onPress={() => void act("pass")} disabled={decide.isPending} testID="profile-pass" />
            <IconButton icon="heart" label="J'aime" variant="like" size={68} onPress={() => void act("like")} disabled={decide.isPending} testID="profile-like" />
          </View>
        ) : null
      }
    >
      <Header
        back
        right={<IconButton icon="ellipsis-horizontal" label="Plus d'options" onPress={() => setMenu(true)} testID="profile-menu" />}
      />
      <View style={styles.content}>
        <ProfileDetails card={profile} myInterests={me.data?.profile?.interests} />
      </View>
      <SafetySheet
        userId={userId}
        name={profile.firstName}
        visible={menu}
        onClose={() => setMenu(false)}
        onDone={() => navigation.popToTop()}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center" }
});
