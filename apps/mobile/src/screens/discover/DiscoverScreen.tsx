import React, { useEffect, useMemo, useRef } from "react";
import { View } from "react-native";
import { useNavigation, type CompositeNavigationProp } from "@react-navigation/native";
import type { BottomTabNavigationProp } from "@react-navigation/bottom-tabs";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { useCandidates, useMyProfile } from "../../api/hooks";
import { queryKeys } from "../../api/queryKeys";
import { discoveryApi } from "../../api/social";
import { SwipeCard, type SwipeCardHandle } from "../../components/SwipeCard";
import type { AppStackParamList, MainTabParamList } from "../../navigation/types";
import { resetHandled, useHandledProfiles } from "../../lib/handledProfiles";
import { useSwipe } from "../../lib/useSwipe";
import { useTheme } from "../../theme/ThemeProvider";
import { ErrorState, IconButton, LoadingState, MessageState, Screen, Text, toast } from "../../ui";

type Nav = CompositeNavigationProp<BottomTabNavigationProp<MainTabParamList, "Discover">, NativeStackNavigationProp<AppStackParamList>>;

export function DiscoverScreen() {
  const t = useTheme();
  const navigation = useNavigation<Nav>();
  const queryClient = useQueryClient();
  const profile = useMyProfile();
  const complete = profile.data?.isComplete ?? false;
  const candidates = useCandidates(complete);

  const handled = useHandledProfiles();
  const swipe = useSwipe();
  const cardRef = useRef<SwipeCardHandle>(null);
  const deck = useMemo(() => (candidates.data ?? []).filter((c) => !handled.has(c.userId)), [candidates.data, handled]);

  // Top up the deck before it runs out (the server skips handled profiles).
  useEffect(() => {
    if (complete && deck.length <= 2 && !candidates.isFetching && candidates.data && candidates.data.length > deck.length) {
      void candidates.refetch();
    }
  }, [candidates, complete, deck.length]);

  const resetPasses = async () => {
    try {
      const { restored } = await discoveryApi.resetPasses();
      resetHandled();
      await queryClient.invalidateQueries({ queryKey: queryKeys.candidates });
      toast(restored > 0 ? `${restored} profile${restored > 1 ? "s" : ""} back in your deck.` : "No passed profiles to bring back.");
    } catch (e) {
      toast(errorMessage(e), "error");
    }
  };

  const header = (
    <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: t.spacing.sm }}>
      <Text variant="title" style={{ color: t.colors.primary }}>
        Lueur
      </Text>
      <IconButton icon="options-outline" label="Discovery settings" onPress={() => navigation.navigate("Preferences")} />
    </View>
  );

  let body: React.ReactNode;
  if (profile.isLoading || (complete && candidates.isLoading && deck.length === 0)) {
    body = <LoadingState label="Finding people for you…" />;
  } else if (profile.data && !complete) {
    body = (
      <MessageState
        icon="person-circle-outline"
        title="Finish your profile"
        message="Add your name, birthdate, gender and at least one photo to start discovering people."
        actionLabel={profile.data.missing.includes("photos") ? "Add photos" : "Edit profile"}
        onAction={() => navigation.navigate(profile.data?.missing.includes("photos") ? "EditPhotos" : "EditProfile")}
      />
    );
  } else if (profile.isError || (candidates.isError && deck.length === 0)) {
    body = (
      <ErrorState
        message={errorMessage(profile.error ?? candidates.error)}
        onRetry={() => {
          void profile.refetch();
          void candidates.refetch();
        }}
      />
    );
  } else if (deck.length === 0) {
    body = (
      <View style={{ flex: 1 }}>
        <MessageState
          icon="sparkles-outline"
          title="You're all caught up"
          message="Nobody new matches your preferences right now. Widen your distance or age range, or come back later."
          actionLabel="Adjust preferences"
          onAction={() => navigation.navigate("Preferences")}
        />
        <View style={{ alignItems: "center", paddingBottom: t.spacing.xl }}>
          <Text tone="primary" variant="label" onPress={resetPasses} accessibilityRole="button" style={{ padding: 8 }}>
            Show profiles I passed on
          </Text>
        </View>
      </View>
    );
  } else {
    const [top, next] = deck;
    body = (
      <View style={{ flex: 1, paddingBottom: t.spacing.md }}>
        <View style={{ flex: 1 }}>
          {next ? (
            <View style={{ position: "absolute", inset: 0, width: "100%", height: "100%", transform: [{ scale: 0.96 }], opacity: 0.9 }}>
              <SwipeCard key={next.userId} card={next} onSwiped={() => undefined} onOpen={() => undefined} />
            </View>
          ) : null}
          <SwipeCard
            key={top.userId}
            ref={cardRef}
            card={top}
            onSwiped={(action) => void swipe(top.userId, action)}
            onOpen={() => navigation.navigate("ProfileDetail", { userId: top.userId })}
          />
        </View>
        <View style={{ flexDirection: "row", justifyContent: "center", alignItems: "center", gap: t.spacing.xl, paddingTop: t.spacing.md }}>
          <IconButton
            icon="close"
            label={`Pass on ${top.firstName}`}
            size={64}
            color={t.colors.pass}
            background={t.colors.surface}
            style={[t.shadow, { borderWidth: 1, borderColor: t.colors.border }]}
            onPress={() => cardRef.current?.swipe("pass")}
            testID="discover-pass"
          />
          <IconButton
            icon="information"
            label={`See ${top.firstName}'s profile`}
            size={44}
            color={t.colors.textMuted}
            background={t.colors.surface}
            style={{ borderWidth: 1, borderColor: t.colors.border }}
            onPress={() => navigation.navigate("ProfileDetail", { userId: top.userId })}
          />
          <IconButton
            icon="heart"
            label={`Like ${top.firstName}`}
            size={64}
            color={t.colors.onPrimary}
            background={t.colors.like}
            style={t.shadow}
            onPress={() => cardRef.current?.swipe("like")}
            testID="discover-like"
          />
        </View>
      </View>
    );
  }

  return (
    <Screen>
      {header}
      {body}
    </Screen>
  );
}
