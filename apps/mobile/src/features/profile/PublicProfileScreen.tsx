import React, { useMemo } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { profileApi, safetyApi } from "../../api/endpoints";
import type { MyProfile } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import type { RootStackParamList } from "../../navigation/types";
import { Button, ErrorState, Header, IconButton, Loading, Screen, useFeedback } from "../../ui";
import { ProfileDetails } from "../discover/ProfileDetails";
import { useSwipe } from "../discover/useSwipe";

export function PublicProfileScreen({ navigation, route }: NativeStackScreenProps<RootStackParamList, "Profile">) {
  const { userId, canSwipe } = route.params;
  const client = useQueryClient();
  const { toast, confirm, choose } = useFeedback();
  const swipe = useSwipe();
  const query = useQuery({ queryKey: queryKeys.publicProfile(userId), queryFn: () => profileApi.publicProfile(userId) });
  const mine = client.getQueryData<MyProfile>(queryKeys.profile);
  const shared = useMemo(() => new Set(mine?.interests.map((i) => i.id) ?? []), [mine]);

  const block = useMutation({
    mutationFn: () => safetyApi.block(userId),
    onSuccess: () => {
      toast("Membre bloqué. Vous ne vous verrez plus.", "success");
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.discover });
      void client.invalidateQueries({ queryKey: queryKeys.likes });
      navigation.goBack();
    },
    onError: (err) => toast(errorMessage(err), "danger")
  });

  const profile = query.data;

  const moreActions = async () => {
    if (!profile) return;
    const action = await choose(profile.firstName, [
      { label: "Signaler", value: "report", destructive: true },
      { label: "Bloquer", value: "block", destructive: true }
    ]);
    if (action === "report") {
      navigation.navigate("Report", { userId, firstName: profile.firstName });
    } else if (action === "block") {
      const ok = await confirm({
        title: `Bloquer ${profile.firstName} ?`,
        message: "Vous ne verrez plus son profil et elle·il ne verra plus le vôtre. Votre conversation éventuelle sera supprimée.",
        confirmLabel: "Bloquer",
        destructive: true
      });
      if (ok) block.mutate();
    }
  };

  const act = (action: "like" | "pass") => {
    swipe.mutate({ userId, action });
    // A reciprocal like opens the match screen on top once the API answers.
    navigation.goBack();
  };

  return (
    <Screen edges={["top", "left", "right", "bottom"]} testID="public-profile-screen">
      <Header
        back
        right={<IconButton icon="ellipsis-horizontal" label="Plus d'actions" onPress={moreActions} testID="profile-more" />}
        title=""
      />
      {query.isPending ? (
        <Loading />
      ) : query.isError || !profile ? (
        <ErrorState message={errorMessage(query.error, "Ce profil n'est plus disponible.")} onRetry={() => query.refetch()} />
      ) : (
        <>
          <Screen edges={[]} scroll>
            <ProfileDetails profile={profile} sharedInterestIds={shared} />
          </Screen>
          {canSwipe ? (
            <View style={styles.actions}>
              <Button icon="close" label="Passer" onPress={() => act("pass")} style={styles.flex} variant="secondary" />
              <Button icon="heart" label="J'aime" onPress={() => act("like")} style={styles.flex} testID="profile-like" />
            </View>
          ) : null}
        </>
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  actions: {
    flexDirection: "row",
    gap: 12,
    paddingHorizontal: 20,
    paddingVertical: 12
  },
  flex: {
    flex: 1
  }
});
