import React, { useEffect, useMemo, useRef } from "react";
import { Image, Pressable, StyleSheet, View } from "react-native";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage, mediaUrl } from "../../api/client";
import { matchingApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queries";
import type { ProfileCard, SwipeAction } from "../../api/types";
import { EmptyState, ErrorState, LoadingState, Screen, Text } from "../../components";
import type { MainStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { SwipeDeck, type SwipeDeckHandle } from "./SwipeDeck";
import { useSwipe } from "./useSwipe";

const REFILL_THRESHOLD = 3;

export function DiscoveryScreen() {
  const { colors, spacing } = useTheme();
  const navigation = useNavigation<NavigationProp<MainStackParamList>>();
  const queryClient = useQueryClient();
  const swipe = useSwipe();
  const deckRef = useRef<SwipeDeckHandle>(null);
  const refilling = useRef(false);

  const query = useQuery({ queryKey: queryKeys.discovery, queryFn: () => matchingApi.discovery(10), staleTime: 5 * 60_000 });
  const cards = useMemo(() => query.data ?? [], [query.data]);

  // Prefetch the next photos so swiping feels instant.
  useEffect(() => {
    cards.slice(1, 3).forEach((c) => {
      const uri = mediaUrl(c.photos[0]?.url);
      if (uri) void Image.prefetch(uri).catch(() => undefined);
    });
  }, [cards]);

  // Keep the deck topped up without ever reloading everything.
  useEffect(() => {
    if (!query.isSuccess || refilling.current || cards.length > REFILL_THRESHOLD || cards.length === 0) return;
    refilling.current = true;
    matchingApi
      .discovery(10)
      .then((more) => {
        queryClient.setQueryData<ProfileCard[]>(queryKeys.discovery, (current = []) => {
          const known = new Set(current.map((c) => c.userId));
          return [...current, ...more.filter((c) => !known.has(c.userId))];
        });
      })
      .catch(() => undefined)
      .finally(() => {
        refilling.current = false;
      });
  }, [cards.length, query.isSuccess, queryClient]);

  const onSwipe = (card: ProfileCard, action: SwipeAction) => void swipe(card, action);

  let body: React.ReactNode;
  if (query.isLoading) {
    body = <LoadingState label="On cherche des profils pour vous…" />;
  } else if (query.isError) {
    body = <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />;
  } else if (cards.length === 0) {
    body = (
      <EmptyState
        icon="sparkles-outline"
        title="Vous avez fait le tour"
        message="Revenez un peu plus tard, ou élargissez vos préférences d'âge et de distance."
        actionLabel="Modifier mes préférences"
        onAction={() => navigation.navigate("Preferences")}
        testID="discovery-empty"
      />
    );
  } else {
    body = (
      <>
        <View style={[styles.deck, { marginTop: spacing.xs }]}>
          <SwipeDeck
            ref={deckRef}
            cards={cards}
            onSwipe={onSwipe}
            onOpenDetails={(card) => navigation.navigate("ProfileDetail", { userId: card.userId, card, fromDiscovery: true })}
          />
        </View>
        <View style={[styles.actions, { paddingVertical: spacing.md }]}>
          <RoundAction
            icon="close"
            label="Passer"
            color={colors.textMuted}
            onPress={() => deckRef.current?.swipe("pass")}
            testID="discovery-pass"
          />
          <RoundAction
            icon="heart"
            label="J'aime"
            color={colors.primary}
            large
            onPress={() => deckRef.current?.swipe("like")}
            testID="discovery-like"
          />
        </View>
      </>
    );
  }

  return (
    <Screen testID="discovery-screen">
      <View style={[styles.header, { paddingVertical: spacing.sm }]}>
        <Text variant="title">Découvrir</Text>
      </View>
      {body}
    </Screen>
  );
}

function RoundAction({
  icon,
  label,
  color,
  onPress,
  large,
  testID
}: {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  color: string;
  onPress: () => void;
  large?: boolean;
  testID?: string;
}) {
  const { colors } = useTheme();
  const size = large ? 72 : 60;
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={label}
      testID={testID}
      style={({ pressed }) => [
        styles.round,
        {
          width: size,
          height: size,
          borderRadius: size / 2,
          backgroundColor: colors.surface,
          borderColor: colors.border,
          transform: [{ scale: pressed ? 0.92 : 1 }]
        }
      ]}
    >
      <Ionicons name={icon} size={large ? 34 : 28} color={color} />
    </Pressable>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center" },
  deck: { flex: 1 },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", gap: 28, paddingBottom: 8 },
  round: {
    alignItems: "center",
    justifyContent: "center",
    borderWidth: 1,
    shadowColor: "#000",
    shadowOpacity: 0.08,
    shadowRadius: 12,
    shadowOffset: { width: 0, height: 6 },
    elevation: 3
  }
});
