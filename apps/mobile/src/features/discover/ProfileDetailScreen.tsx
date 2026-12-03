import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { discoveryApi, profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { MatchCreated, SwipeDirection } from "../../api/types";
import { useMe } from "../../auth/AuthProvider";
import type { MainStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, ErrorState, Header, LoadingState, Screen, showToast } from "../../ui";
import { MatchModal } from "./MatchModal";
import { ProfileView } from "./ProfileView";

type Props = NativeStackScreenProps<MainStackParamList, "ProfileDetail">;

export default function ProfileDetailScreen({ navigation, route }: Props) {
  const { userId, mode } = route.params;
  const t = useTheme();
  const queryClient = useQueryClient();
  const me = useMe().data;
  const [busy, setBusy] = useState(false);
  const [match, setMatch] = useState<MatchCreated | null>(null);
  const profile = useQuery({ queryKey: queryKeys.profile(userId), queryFn: () => profileApi.view(userId) });

  const decide = async (direction: SwipeDirection) => {
    setBusy(true);
    try {
      const result = await discoveryApi.swipe(userId, direction);
      void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
      if (result.matched && result.match) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        setMatch(result.match);
      } else {
        navigation.goBack();
      }
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  };

  const title = profile.data ? profile.data.firstName : "Profil";
  return (
    <Screen padded={false} testID="profile-detail-screen">
      <Header onBack={navigation.goBack} title={title} />
      {profile.isPending ? (
        <LoadingState />
      ) : profile.isError ? (
        <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />
      ) : (
        <View style={styles.fill}>
          <ProfileView
            footer={
              <Button
                compact
                label={`Signaler ou bloquer ${profile.data.firstName}`}
                onPress={() => navigation.navigate("Report", { userId, firstName: profile.data.firstName })}
                variant="ghost"
              />
            }
            profile={profile.data}
          />
          {mode === "like-back" ? (
            <View style={[styles.actions, { backgroundColor: t.colors.background }]}>
              <Button
                disabled={busy}
                icon="close"
                label="Passer"
                onPress={() => decide("pass")}
                style={styles.grow}
                variant="secondary"
              />
              <Button
                icon="heart"
                label="Liker en retour"
                loading={busy}
                onPress={() => decide("like")}
                style={styles.grow}
                testID="like-back"
              />
            </View>
          ) : null}
        </View>
      )}
      <MatchModal
        match={match}
        myName={me?.profile?.firstName ?? ""}
        myPhotoUrl={me?.photos[0]?.url ?? null}
        onClose={() => {
          setMatch(null);
          navigation.goBack();
        }}
        onMessage={(matchId) => {
          setMatch(null);
          navigation.replace("Chat", { matchId });
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  actions: { position: "absolute", left: 0, right: 0, bottom: 0, flexDirection: "row", gap: 12, padding: 16 },
  grow: { flex: 1 }
});
