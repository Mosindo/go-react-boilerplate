import React, { useRef, useState } from "react";
import { View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { RootStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, Loading, Screen, Text, showToast } from "../../ui";
import { useOwnProfile } from "../profile/hooks";
import { useDiscoveryDeck } from "./hooks";
import { MatchCelebration } from "./MatchCelebration";
import { SwipeDeck, type SwipeDeckHandle } from "./SwipeDeck";

export function DiscoverScreen() {
  const navigation = useNavigation<NativeStackNavigationProp<RootStackParamList>>();
  const { colors, spacing } = useTheme();
  const deck = useRef<SwipeDeckHandle>(null);
  const { feed, profiles, swipe, match, clearMatch, reload } = useDiscoveryDeck();
  const ownProfile = useOwnProfile();
  const [resetting, setResetting] = useState(false);

  const resetPasses = async () => {
    setResetting(true);
    try {
      const { reset } = await discoveryApi.resetPasses();
      await reload();
      showToast(reset > 0 ? "Les profils passés vont réapparaître." : "Aucun profil passé à revoir.", "info");
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setResetting(false);
    }
  };

  let body: React.ReactNode;
  if (feed.isLoading) {
    body = <Loading label="Recherche de profils…" />;
  } else if (feed.isError) {
    body = <ErrorState message={errorMessage(feed.error)} onRetry={() => void feed.refetch()} />;
  } else if (profiles.length === 0) {
    body = (
      <EmptyState
        actionLabel={resetting ? "Chargement…" : "Revoir les profils passés"}
        icon="compass-outline"
        message="Revenez un peu plus tard, ou élargissez la distance et la tranche d'âge dans vos préférences."
        onAction={resetting ? undefined : resetPasses}
        title="Vous avez tout vu pour le moment"
      />
    );
  } else {
    body = (
      <>
        <View style={{ flex: 1 }}>
          <SwipeDeck
            onOpen={(p) => navigation.navigate("ProfileDetail", { userId: p.userId, fromDiscovery: true })}
            onSwipe={(p, action) => void swipe(p, action)}
            profiles={profiles}
            ref={deck}
          />
        </View>
        <View style={{ flexDirection: "row", justifyContent: "center", gap: spacing.xl, paddingVertical: spacing.md }}>
          <IconButton
            background={colors.surface}
            color={colors.pass}
            icon="close"
            label="Passer"
            onPress={() => deck.current?.swipe("pass")}
            size={30}
            style={{ borderWidth: 1, borderColor: colors.border }}
            testID="discovery-pass"
          />
          <IconButton
            background={colors.primary}
            color={colors.onPrimary}
            icon="heart"
            label="J'aime"
            onPress={() => deck.current?.swipe("like")}
            size={30}
            testID="discovery-like"
          />
        </View>
      </>
    );
  }

  return (
    <Screen>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: spacing.xs }}>
        <Text serif tone="primary" variant="title">
          meetsme
        </Text>
        <IconButton icon="options-outline" label="Préférences de découverte" onPress={() => navigation.navigate("Preferences")} />
      </View>
      <View style={{ flex: 1, paddingBottom: 84 }}>{body}</View>
      <MatchCelebration
        match={match}
        myPhoto={ownProfile.data?.photos[0]}
        onClose={clearMatch}
        onMessage={(m) => {
          clearMatch();
          navigation.navigate("Chat", { matchId: m.id });
        }}
      />
    </Screen>
  );
}
