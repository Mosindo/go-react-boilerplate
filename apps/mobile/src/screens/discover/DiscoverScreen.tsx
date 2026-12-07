import { Ionicons } from "@expo/vector-icons";
import { useFocusEffect, useNavigation } from "@react-navigation/native";
import React, { useCallback, useEffect, useRef, useState } from "react";
import { Modal, ScrollView, StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { discoveryApi } from "../../api/endpoints";
import type { ProfileCard, SwipeAction } from "../../api/types";
import { ProfileView } from "../../components/ProfileView";
import { errorCode, errorMessage } from "../../lib/errors";
import { queryClient } from "../../state/AuthProvider";
import { keys } from "../../state/queries";
import { useRealtime } from "../../state/RealtimeProvider";
import { showToast } from "../../state/toast";
import { useTheme } from "../../theme/ThemeProvider";
import { EmptyState, ErrorState, IconButton, Loading, Logo, Screen } from "../../ui";
import { SwipeCard, type SwipeCardHandle } from "./SwipeCard";
import { useDeck } from "./useDeck";

export function DiscoverScreen() {
  const navigation = useNavigation();
  const { colors, spacing } = useTheme();
  const { markMatchSeen } = useRealtime();
  const deck = useDeck(true);
  const cardRef = useRef<SwipeCardHandle>(null);
  const [details, setDetails] = useState<ProfileCard | null>(null);
  const top = deck.cards[0];
  const next = deck.cards[1];

  // Coming back to an empty deck (after editing criteria or adding a photo)
  // fetches fresh recommendations.
  const deckRef = useRef(deck);
  useEffect(() => {
    deckRef.current = deck;
  });
  useFocusEffect(
    useCallback(() => {
      const d = deckRef.current;
      if (d.cards.length === 0 && !d.loading) d.refresh();
    }, [])
  );

  const send = useCallback(
    async (card: ProfileCard, action: SwipeAction) => {
      deck.pop(card.userId);
      try {
        const result = await discoveryApi.swipe(card.userId, action);
        if (result.matched && result.match) {
          markMatchSeen(result.match.id);
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          navigation.navigate("Match", {
            conversationId: result.match.conversationId,
            matchId: result.match.id,
            profile: result.match.profile ?? card
          });
        }
      } catch (error) {
        const code = errorCode(error);
        if (code === "already_swiped" || code === "profile_not_found") return;
        deck.pushBack(card);
        showToast(errorMessage(error), { tone: "error" });
      }
    },
    [deck, markMatchSeen, navigation]
  );

  const header = (
    <View style={[styles.header, { paddingHorizontal: spacing.lg }]}>
      <Logo size={30} />
      <IconButton icon="options-outline" label="Préférences de recherche" onPress={() => navigation.navigate("Preferences")} />
    </View>
  );

  let body: React.ReactNode;
  if (deck.loading && !top) {
    body = <Loading label="Recherche de profils…" />;
  } else if (deck.error && !top) {
    body =
      errorCode(deck.error) === "profile_incomplete" ? (
        <EmptyState
          icon="camera-outline"
          title="Ajoutez une photo"
          body="Votre profil doit avoir au moins une photo pour découvrir d'autres personnes."
          actionLabel="Ajouter une photo"
          onAction={() => navigation.navigate("EditPhotos")}
        />
      ) : (
        <ErrorState message={errorMessage(deck.error)} onRetry={deck.refresh} />
      );
  } else if (!top) {
    body = (
      <EmptyState
        testID="discover-empty"
        icon="sparkles-outline"
        title="Vous avez fait le tour"
        body="Revenez plus tard ou élargissez vos critères (âge, distance) pour découvrir plus de monde."
        actionLabel="Modifier mes critères"
        onAction={() => navigation.navigate("Preferences")}
      />
    );
  } else {
    body = (
      <View style={styles.flex}>
        <View style={[styles.deck, { marginHorizontal: spacing.md }]}>
          {next ? (
            <View style={[StyleSheet.absoluteFill, styles.behind, { borderRadius: 24, backgroundColor: colors.surfaceAlt }]} />
          ) : null}
          <SwipeCard key={top.userId} ref={cardRef} card={top} onSwiped={(a) => void send(top, a)} onOpen={() => setDetails(top)} />
        </View>
        <View style={[styles.actions, { gap: spacing.xl }]}>
          <IconButton
            testID="discover-pass"
            icon="close"
            label={`Passer ${top.firstName}`}
            tone="pass"
            size={64}
            onPress={() => cardRef.current?.swipe("pass")}
          />
          <IconButton icon="person-outline" label="Voir le profil complet" tone="default" size={48} onPress={() => setDetails(top)} />
          <IconButton
            testID="discover-like"
            icon="heart"
            label={`Aimer ${top.firstName}`}
            tone="like"
            size={64}
            onPress={() => cardRef.current?.swipe("like")}
          />
        </View>
      </View>
    );
  }

  return (
    <Screen padded={false} testID="discover-screen">
      {header}
      {body}
      <Modal visible={!!details} animationType="slide" onRequestClose={() => setDetails(null)}>
        {details ? (
          <SafeAreaView style={[styles.flex, { backgroundColor: colors.background }]}>
            <View style={[styles.header, { paddingHorizontal: spacing.lg }]}>
              <IconButton icon="chevron-down" label="Fermer" tone="plain" onPress={() => setDetails(null)} />
              <IconButton
                icon="flag-outline"
                label="Signaler"
                tone="plain"
                onPress={() => {
                  const target = details;
                  setDetails(null);
                  deck.pop(target.userId);
                  navigation.navigate("Report", { userId: target.userId, firstName: target.firstName });
                }}
              />
            </View>
            <ScrollView contentContainerStyle={{ padding: spacing.lg, paddingBottom: 120 }}>
              <ProfileView profile={details} />
            </ScrollView>
            <View style={[styles.floating, { gap: spacing.xl }]}>
              <IconButton
                icon="close"
                label={`Passer ${details.firstName}`}
                tone="pass"
                size={60}
                onPress={() => {
                  setDetails(null);
                  setTimeout(() => cardRef.current?.swipe("pass"), 250);
                }}
              />
              <IconButton
                icon="heart"
                label={`Aimer ${details.firstName}`}
                tone="like"
                size={60}
                onPress={() => {
                  setDetails(null);
                  setTimeout(() => cardRef.current?.swipe("like"), 250);
                }}
              />
            </View>
          </SafeAreaView>
        ) : null}
      </Modal>
    </Screen>
  );
}

export function TabIcon({ name, color }: { name: keyof typeof Ionicons.glyphMap; color: string }) {
  return <Ionicons name={name} size={24} color={color} />;
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: 8 },
  deck: { flex: 1, marginTop: 4, maxWidth: 520, width: "100%", alignSelf: "center" },
  behind: { transform: [{ scale: 0.96 }, { translateY: 10 }] },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", paddingVertical: 16 },
  floating: { position: "absolute", bottom: 28, left: 0, right: 0, flexDirection: "row", justifyContent: "center" }
});
