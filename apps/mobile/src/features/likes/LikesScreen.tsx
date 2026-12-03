import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import { useInfiniteQuery } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { ReceivedLike } from "../../api/types";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, EmptyState, ErrorState, Header, LoadingState, RemoteImage, Screen } from "../../ui";

export default function LikesScreen() {
  const t = useTheme();
  const navigation = useNavigation();
  const likes = useInfiniteQuery({
    queryKey: queryKeys.likes,
    queryFn: ({ pageParam }) => discoveryApi.likes(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextCursor ?? undefined
  });
  const items = likes.data?.pages.flatMap((p) => p.items) ?? [];

  let body: React.ReactNode;
  if (likes.isPending) {
    body = <LoadingState />;
  } else if (likes.isError) {
    body = <ErrorState message={errorMessage(likes.error)} onRetry={() => likes.refetch()} />;
  } else if (items.length === 0) {
    body = (
      <EmptyState
        body="Les personnes qui vous likent apparaîtront ici. Sur Lueur, c'est gratuit et visible par tous."
        icon="heart-outline"
        testID="likes-empty"
        title="Pas encore de like"
      />
    );
  } else {
    body = (
      <FlatList
        columnWrapperStyle={styles.row}
        contentContainerStyle={styles.list}
        data={items}
        keyExtractor={(item) => item.profile.id}
        numColumns={2}
        onEndReached={() => likes.hasNextPage && !likes.isFetchingNextPage && likes.fetchNextPage()}
        onEndReachedThreshold={0.4}
        refreshControl={
          <RefreshControl
            onRefresh={() => likes.refetch()}
            refreshing={likes.isRefetching}
            tintColor={t.colors.primary}
          />
        }
        renderItem={({ item }) => (
          <LikeTile
            item={item}
            onPress={() => navigation.navigate("ProfileDetail", { userId: item.profile.id, mode: "like-back" })}
          />
        )}
      />
    );
  }

  return (
    <Screen padded={false} testID="likes-screen">
      <Header title="Ils vous ont liké" />
      <View style={styles.fill}>{body}</View>
    </Screen>
  );
}

function LikeTile({ item, onPress }: { item: ReceivedLike; onPress: () => void }) {
  const t = useTheme();
  return (
    <Pressable
      accessibilityLabel={`${item.profile.firstName}, ${item.profile.age} ans, vous a liké`}
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [styles.tile, { borderRadius: t.radii.lg, opacity: pressed ? 0.85 : 1 }]}
      testID={`like-${item.profile.id}`}
    >
      <RemoteImage style={StyleSheet.absoluteFill} url={item.profile.photos[0]?.url} />
      <View style={styles.tileShade} />
      <AppText style={styles.tileName}>
        {item.profile.firstName}, {item.profile.age}
      </AppText>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  list: { padding: 14, gap: 12, paddingBottom: 32 },
  row: { gap: 12 },
  tile: { flex: 1, aspectRatio: 3 / 4, overflow: "hidden", justifyContent: "flex-end" },
  tileShade: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    height: "35%",
    backgroundColor: "rgba(10,6,10,0.45)"
  },
  tileName: { color: "#FFFFFF", fontWeight: "800", fontSize: 17, padding: 12 }
});
