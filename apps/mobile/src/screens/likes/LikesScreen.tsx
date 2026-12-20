import React, { memo, useCallback } from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View, useWindowDimensions } from "react-native";
import { Image } from "expo-image";
import { errorMessage } from "../../api/client";
import type { PublicProfile } from "../../api/types";
import { useLikesReceived } from "../../hooks/queries";
import { useSwipeMutation } from "../../hooks/useSwipe";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text } from "../../ui";
import { distanceLabel } from "../../utils/format";

type ItemProps = {
  profile: PublicProfile;
  width: number;
  index: number;
  onOpen: (profile: PublicProfile) => void;
  onSwipe: (profile: PublicProfile, action: "like" | "pass") => void;
  disabled: boolean;
};

const LikeItem = memo(function LikeItem({ profile, width, index, onOpen, onSwipe, disabled }: ItemProps) {
  const theme = useTheme();
  const photo = profile.photos[0];
  const distance = distanceLabel(profile.distanceKm);
  return (
    <View style={[styles.item, { width, borderRadius: theme.radii.lg, backgroundColor: theme.colors.surface, borderColor: theme.colors.border }]}>
      <Pressable
        accessibilityLabel={`Voir le profil de ${profile.firstName}, ${profile.age} ans`}
        accessibilityRole="button"
        onPress={() => onOpen(profile)}
        testID={`likes-item-${index}`}
      >
        <View style={{ width, height: width * 1.25, backgroundColor: theme.colors.surfaceMuted }}>
          {photo ? (
            <Image cachePolicy="memory-disk" contentFit="cover" source={{ uri: photo.url }} style={StyleSheet.absoluteFill} />
          ) : null}
        </View>
        <View style={styles.meta}>
          <Text numberOfLines={1} variant="bodyStrong">
            {profile.firstName}, {profile.age}
          </Text>
          {distance ? (
            <Text color="textMuted" numberOfLines={1} variant="caption">
              {distance}
            </Text>
          ) : null}
        </View>
      </Pressable>
      <View style={styles.buttons}>
        <IconButton
          background="surfaceMuted"
          color="pass"
          disabled={disabled}
          icon="close"
          label={`Passer ${profile.firstName}`}
          onPress={() => onSwipe(profile, "pass")}
          size={20}
          testID={`likes-pass-${index}`}
        />
        <IconButton
          background="accent"
          color="onAccent"
          disabled={disabled}
          icon="heart"
          label={`Liker ${profile.firstName} en retour`}
          onPress={() => onSwipe(profile, "like")}
          size={20}
          testID={`likes-like-${index}`}
        />
      </View>
    </View>
  );
});

export default function LikesScreen({ navigation }: TabScreenProps<"Likes">) {
  const { width } = useWindowDimensions();
  const query = useLikesReceived();
  const swipeMutation = useSwipeMutation();
  const itemWidth = (Math.min(width, 560) - 40 - 12) / 2;
  const profiles = query.data?.pages.flatMap((page) => page.items) ?? [];

  const onOpen = useCallback(
    (profile: PublicProfile) => navigation.navigate("ProfileDetail", { userId: profile.userId, source: "likes" }),
    [navigation]
  );
  const { mutate } = swipeMutation;
  const onSwipe = useCallback(
    (profile: PublicProfile, action: "like" | "pass") => mutate({ userId: profile.userId, action }),
    [mutate]
  );

  return (
    <Screen testID="likes-screen">
      <Text variant="title">Ils vous ont liké</Text>
      <Text color="textMuted">Sur Meetsme, voir qui vous apprécie est gratuit. Likez en retour pour matcher.</Text>
      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => void query.refetch()} />
      ) : (
        <FlatList
          columnWrapperStyle={styles.column}
          contentContainerStyle={profiles.length === 0 ? styles.emptyContainer : styles.list}
          data={profiles}
          keyExtractor={(item) => item.userId}
          ListEmptyComponent={
            <EmptyState
              icon="heart-outline"
              message="Quand quelqu'un vous likera, il apparaîtra ici. Pendant ce temps, continuez à découvrir."
              title="Pas encore de like"
            />
          }
          ListFooterComponent={query.isFetchingNextPage ? <LoadingState /> : null}
          numColumns={2}
          onEndReached={() => {
            if (query.hasNextPage && !query.isFetchingNextPage) void query.fetchNextPage();
          }}
          onEndReachedThreshold={0.5}
          refreshControl={<RefreshControl onRefresh={() => void query.refetch()} refreshing={query.isRefetching} />}
          renderItem={({ item, index }) => (
            <LikeItem
              disabled={swipeMutation.isPending}
              index={index}
              onOpen={onOpen}
              onSwipe={onSwipe}
              profile={item}
              width={itemWidth}
            />
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { gap: 12, paddingBottom: 24 },
  emptyContainer: { flexGrow: 1 },
  column: { gap: 12 },
  item: { overflow: "hidden", borderWidth: 1 },
  meta: { paddingHorizontal: 12, paddingTop: 10, gap: 2 },
  buttons: { flexDirection: "row", justifyContent: "space-between", padding: 10 }
});
