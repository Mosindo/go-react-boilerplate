import React from "react";
import { StyleSheet, View, useWindowDimensions } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { matchesApi, safetyApi } from "../../api/social";
import { errorMessage } from "../../api/errors";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { ProfileDetails } from "../../components/ProfileDetails";
import { keys, usePublicProfile } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { radii, spacing } from "../../theme";
import { Button, ErrorState, Header, Loading, Screen, confirm, showToast } from "../../ui";

export default function ProfileDetailScreen({ navigation, route }: MainScreenProps<"ProfileDetail">) {
  const { userId, matchId } = route.params;
  const profile = usePublicProfile(userId);
  const client = useQueryClient();
  const { height } = useWindowDimensions();

  const afterSafetyAction = () => {
    void client.invalidateQueries({ queryKey: keys.matches });
    void client.invalidateQueries({ queryKey: keys.discovery });
    void client.invalidateQueries({ queryKey: keys.blocks });
    navigation.popToTop();
  };

  const block = async () => {
    const name = profile.data?.firstName ?? "cette personne";
    const ok = await confirm({
      title: `Bloquer ${name} ?`,
      message:
        "Vous ne vous verrez plus, et votre éventuelle conversation sera fermée. Cette personne n'est pas prévenue.",
      confirmLabel: "Bloquer",
      destructive: true
    });
    if (!ok) return;
    try {
      await safetyApi.block(userId);
      showToast(`${name} est bloqué·e`, "success");
      afterSafetyAction();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const unmatch = async () => {
    if (!matchId) return;
    const ok = await confirm({
      title: "Annuler le match ?",
      message: "La conversation sera supprimée pour vous deux et vous ne vous reverrez plus.",
      confirmLabel: "Annuler le match",
      destructive: true
    });
    if (!ok) return;
    try {
      await matchesApi.unmatch(matchId);
      showToast("Match annulé");
      afterSafetyAction();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return (
    <Screen
      scroll
      padded={false}
      edges={["top", "left", "right", "bottom"]}
      header={<Header onBack={navigation.goBack} title={profile.data?.firstName} />}
    >
      {profile.isPending ? (
        <Loading />
      ) : profile.isError ? (
        <ErrorState message={errorMessage(profile.error)} />
      ) : (
        <View style={styles.body} testID="profile-detail">
          <PhotoCarousel
            photos={profile.data.photos}
            name={profile.data.firstName}
            style={{ ...styles.photos, height: Math.min(560, height * 0.62) }}
          />
          <View style={styles.padded}>
            <ProfileDetails {...profile.data} />
            <View style={styles.actions}>
              {matchId ? (
                <Button label="Annuler le match" variant="outline" icon="heart-dislike-outline" onPress={unmatch} />
              ) : null}
              <Button
                label={`Bloquer ${profile.data.firstName}`}
                variant="outline"
                icon="ban-outline"
                onPress={block}
              />
              <Button
                label={`Signaler ${profile.data.firstName}`}
                variant="ghost"
                icon="flag-outline"
                onPress={() => navigation.navigate("Report", { userId, firstName: profile.data.firstName })}
              />
            </View>
          </View>
        </View>
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.lg },
  photos: { marginHorizontal: spacing.md, borderRadius: radii.xl },
  padded: { paddingHorizontal: spacing.lg, gap: spacing.xl },
  actions: { gap: spacing.sm }
});
