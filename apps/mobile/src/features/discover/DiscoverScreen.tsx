import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import React, { useEffect, useMemo, useRef } from "react";
import { StyleSheet, View } from "react-native";
import type { PublicProfile } from "../../api/types";
import type { AppStackParamList, MainTabParamList } from "../../navigation/types";
import { useBadges, useDiscovery } from "../../state/queries";
import { spacing, useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, IconButton, LoadingState, Screen } from "../../ui";
import { SwipeDeck, type SwipeDeckHandle } from "./SwipeDeck";
import { answeredIds, useSwipe } from "./useSwipe";

type Props = CompositeScreenProps<BottomTabScreenProps<MainTabParamList, "Discover">, NativeStackScreenProps<AppStackParamList>>;

export function DiscoverScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const discovery = useDiscovery();
  const badges = useBadges();
  const swipe = useSwipe();
  const deck = useRef<SwipeDeckHandle>(null);

  const profiles = useMemo(() => (discovery.data ?? []).filter((p) => !answeredIds.has(p.userId)), [discovery.data]);

  // Prefetch the next batch before the deck runs dry.
  const { refetch, isFetching } = discovery;
  const lastRefill = useRef(0);
  useEffect(() => {
    const canRefill = Date.now() - lastRefill.current > 5_000;
    if (profiles.length <= 2 && canRefill && !isFetching && discovery.isSuccess && (discovery.data?.length ?? 0) > 0) {
      lastRefill.current = Date.now();
      void refetch();
    }
  }, [profiles.length, isFetching, discovery.isSuccess, discovery.data, refetch]);

  const open = (profile: PublicProfile) => navigation.navigate("ProfileDetail", { userId: profile.userId, profile, actions: "swipe" });

  let body: React.ReactNode;
  if (discovery.isLoading) body = <LoadingState label="Nous cherchons des profils pour vous…" />;
  else if (discovery.isError) body = <ErrorState onAction={() => void refetch()} />;
  else if (profiles.length === 0)
    body = (
      <EmptyState
        icon="compass-outline"
        title="Vous avez fait le tour pour l'instant"
        message="Revenez un peu plus tard ou élargissez vos critères (âge, distance) pour découvrir plus de monde."
        actionLabel={discovery.isFetching ? "Recherche…" : "Actualiser"}
        onAction={() => void refetch()}
        secondaryLabel="Modifier mes critères"
        onSecondary={() => navigation.navigate("Preferences")}
        testID="discover-empty"
      />
    );
  else
    body = (
      <>
        <SwipeDeck ref={deck} profiles={profiles} onSwipe={(profile, action) => swipe.mutate({ profile, action })} onOpen={open} />
        <View style={styles.actions}>
          <IconButton
            icon="close"
            label="Passer"
            size={64}
            color={colors.pass}
            background={colors.surface}
            style={styles.shadow}
            onPress={() => deck.current?.swipe("pass")}
            testID="action-pass"
          />
          <IconButton
            icon="heart"
            label="J'aime"
            size={72}
            color={colors.onPrimary}
            background={colors.like}
            style={styles.shadow}
            onPress={() => deck.current?.swipe("like")}
            testID="action-like"
          />
        </View>
      </>
    );

  return (
    <Screen testID="discover-screen">
      <Header
        title="Découvrir"
        right={
          <>
            <IconButton icon="options-outline" label="Critères de recherche" onPress={() => navigation.navigate("Preferences")} />
            <IconButton
              icon="notifications-outline"
              label="Notifications"
              badge={badges.data?.unreadNotifications}
              onPress={() => navigation.navigate("Notifications")}
              testID="open-notifications"
            />
          </>
        }
      />
      <View style={styles.body}>{body}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { flex: 1, paddingBottom: spacing.md },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", gap: spacing.xxl, paddingTop: spacing.md },
  shadow: { shadowColor: "#000", shadowOpacity: 0.15, shadowRadius: 12, shadowOffset: { width: 0, height: 6 }, elevation: 6 }
});
