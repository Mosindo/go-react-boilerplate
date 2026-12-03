import React, { useCallback, useRef, useState } from "react";
import { Modal, StyleSheet, View } from "react-native";
import { useFocusEffect, useNavigation } from "@react-navigation/native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { discoveryApi, notificationsApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { MatchCreated, PublicProfile, SwipeDirection } from "../../api/types";
import { useMe } from "../../auth/AuthProvider";
import { useRealtimeConnected } from "../../realtime/RealtimeProvider";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Button, EmptyState, ErrorState, IconButton, LoadingState, Screen, showToast } from "../../ui";
import { MatchModal } from "./MatchModal";
import { ProfileView } from "./ProfileView";
import { SwipeDeck, type SwipeDeckHandle } from "./SwipeDeck";
import { isAlreadySwiped, useDiscoverQueue } from "./useDiscoverQueue";

export default function DiscoverScreen() {
  const t = useTheme();
  const navigation = useNavigation();
  const queryClient = useQueryClient();
  const me = useMe().data;
  const connected = useRealtimeConnected();
  const deck = useRef<SwipeDeckHandle>(null);
  const resetKey = JSON.stringify([me?.preferences, me?.profile?.hasLocation, me?.profile?.city]);
  const { queue, status, error, reload, remove, restore } = useDiscoverQueue(resetKey);

  // Coming back to an empty deck: look again for new members.
  useFocusEffect(
    useCallback(() => {
      if (queue.length === 0 && status === "ready") {
        void reload();
      }
    }, [queue.length, status, reload])
  );
  const [opened, setOpened] = useState<PublicProfile | null>(null);
  const [match, setMatch] = useState<MatchCreated | null>(null);

  const unread = useQuery({
    queryKey: queryKeys.unreadNotifications,
    queryFn: notificationsApi.unreadCount,
    refetchInterval: connected ? false : 30_000
  });

  const swipe = (profile: PublicProfile, direction: SwipeDirection) => {
    remove(profile.id);
    discoveryApi
      .swipe(profile.id, direction)
      .then((result) => {
        if (result.matched && result.match) {
          setMatch(result.match);
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
        }
      })
      .catch((e: unknown) => {
        if (isAlreadySwiped(e)) {
          return;
        }
        restore(profile);
        showToast(errorMessage(e), "error");
      });
  };

  const actFromSheet = (direction: SwipeDirection) => {
    const profile = opened;
    setOpened(null);
    if (profile && queue[0]?.id === profile.id) {
      deck.current?.swipe(direction);
    } else if (profile) {
      swipe(profile, direction);
    }
  };

  let body: React.ReactNode;
  if (status === "loading" && queue.length === 0) {
    body = <LoadingState label="Recherche de profils…" />;
  } else if (status === "error" && queue.length === 0) {
    body = <ErrorState message={error ?? ""} onRetry={reload} />;
  } else if (queue.length === 0) {
    body = (
      <EmptyState
        actionLabel="Élargir mes critères"
        body="Revenez un peu plus tard, ou élargissez l'âge ou la distance pour rencontrer plus de monde."
        icon="sparkles-outline"
        onAction={() => navigation.navigate("Preferences")}
        testID="discover-empty"
        title="Vous avez fait le tour"
      />
    );
  } else {
    body = (
      <>
        <SwipeDeck onOpen={setOpened} onSwipe={swipe} profiles={queue} ref={deck} />
        <View style={styles.actions}>
          <IconButton
            background={t.colors.surfaceRaised}
            color={t.colors.pass}
            icon="close"
            label="Passer"
            onPress={() => deck.current?.swipe("pass")}
            size={64}
            testID="swipe-pass"
          />
          <IconButton
            background={t.colors.surfaceAlt}
            color={t.colors.text}
            icon="information"
            label="Voir le profil complet"
            onPress={() => setOpened(queue[0])}
            size={48}
            testID="swipe-info"
          />
          <IconButton
            background={t.colors.primary}
            color={t.colors.onPrimary}
            icon="heart"
            label="J'aime"
            onPress={() => deck.current?.swipe("like")}
            size={64}
            testID="swipe-like"
          />
        </View>
      </>
    );
  }

  return (
    <Screen padded={false} testID="discover-screen">
      <View style={styles.header}>
        <AppText style={{ color: t.colors.primary }} variant="title">
          lueur
        </AppText>
        <View style={styles.headerActions}>
          <IconButton
            icon="options-outline"
            label="Critères de recherche"
            onPress={() => navigation.navigate("Preferences")}
          />
          <IconButton
            badge={unread.data}
            icon="notifications-outline"
            label="Notifications"
            onPress={() => navigation.navigate("Notifications")}
            testID="open-notifications"
          />
        </View>
      </View>
      <View style={styles.body}>{body}</View>

      <Modal
        animationType="slide"
        onRequestClose={() => setOpened(null)}
        presentationStyle="pageSheet"
        visible={!!opened}
      >
        <View style={[styles.sheet, { backgroundColor: t.colors.background }]}>
          <View style={styles.sheetHeader}>
            <IconButton icon="chevron-down" label="Fermer" onPress={() => setOpened(null)} testID="sheet-close" />
          </View>
          {opened ? <ProfileView profile={opened} /> : null}
          <View style={[styles.sheetActions, { backgroundColor: t.colors.background }]}>
            <Button
              icon="close"
              label="Passer"
              onPress={() => actFromSheet("pass")}
              style={styles.grow}
              variant="secondary"
            />
            <Button
              icon="heart"
              label="J'aime"
              onPress={() => actFromSheet("like")}
              style={styles.grow}
              testID="sheet-like"
            />
          </View>
          {opened ? (
            <Button
              compact
              label={`Signaler ou bloquer ${opened.firstName}`}
              onPress={() => {
                const target = opened;
                setOpened(null);
                remove(target.id);
                navigation.navigate("Report", { userId: target.id, firstName: target.firstName });
              }}
              style={styles.report}
              variant="ghost"
            />
          ) : null}
        </View>
      </Modal>

      <MatchModal
        match={match}
        myName={me?.profile?.firstName ?? ""}
        myPhotoUrl={me?.photos[0]?.url ?? null}
        onClose={() => setMatch(null)}
        onMessage={(matchId) => {
          setMatch(null);
          navigation.navigate("Chat", { matchId });
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingHorizontal: 20,
    height: 56
  },
  headerActions: { flexDirection: "row", gap: 4 },
  body: { flex: 1, paddingHorizontal: 14, paddingBottom: 12 },
  actions: { flexDirection: "row", alignItems: "center", justifyContent: "center", gap: 28, paddingTop: 14 },
  sheet: { flex: 1 },
  sheetHeader: { flexDirection: "row", justifyContent: "center", paddingTop: 8 },
  sheetActions: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 44,
    flexDirection: "row",
    gap: 12,
    paddingHorizontal: 16
  },
  report: { position: "absolute", bottom: 6, alignSelf: "center" },
  grow: { flex: 1 }
});
