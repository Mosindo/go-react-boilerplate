import { useNavigation } from "@react-navigation/native";
import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { LikedProfile } from "../../api/types";
import { useLikes } from "../../hooks/queries";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, LoadingState, RemoteImage, Screen, Text, TopBar } from "../../ui";
import { formatDistance } from "../../utils/format";

export default function LikesScreen() {
  const navigation = useNavigation();
  const { colors, radii, spacing } = useTheme();
  const likes = useLikes();
  const items = likes.data?.pages.flatMap((p) => p.items) ?? [];

  const renderItem = ({ item }: { item: LikedProfile }) => (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${item.firstName}, ${item.age} ans, vous a liké`}
      onPress={() => navigation.navigate("ProfileDetail", { userId: item.userId, fromLikes: true })}
      style={({ pressed }) => [styles.cell, { opacity: pressed ? 0.85 : 1 }]}
      testID={`like-${item.userId}`}
    >
      <View style={[styles.tile, { borderRadius: radii.lg, backgroundColor: colors.surfaceAlt }]}>
        <RemoteImage uri={item.photos[0]?.url} cacheKey={item.photos[0]?.id} style={StyleSheet.absoluteFill} />
        <View style={styles.caption}>
          <Text weight="bold" tone="onPhoto" numberOfLines={1}>
            {item.firstName}, {item.age}
          </Text>
          {formatDistance(item.distanceKm) ? (
            <Text variant="caption" tone="onPhoto">
              {formatDistance(item.distanceKm)}
            </Text>
          ) : null}
        </View>
      </View>
    </Pressable>
  );

  return (
    <Screen testID="likes-screen">
      <TopBar title="Ils vous ont liké" large />
      <Text tone="muted" style={{ marginBottom: spacing.sm }}>
        Gratuit et sans flou : likez en retour pour matcher.
      </Text>
      {likes.isLoading ? (
        <LoadingState />
      ) : likes.isError && !likes.data ? (
        <ErrorState message={errorMessage(likes.error)} onRetry={() => likes.refetch()} />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(item) => item.userId}
          numColumns={2}
          renderItem={renderItem}
          columnWrapperStyle={styles.row}
          contentContainerStyle={items.length ? { paddingBottom: spacing.xl } : styles.emptyContainer}
          onEndReached={() => likes.hasNextPage && !likes.isFetchingNextPage && likes.fetchNextPage()}
          onEndReachedThreshold={0.5}
          refreshControl={<RefreshControl refreshing={likes.isRefetching} onRefresh={() => likes.refetch()} tintColor={colors.primary} />}
          ListEmptyComponent={
            <EmptyState
              icon="heart-outline"
              title="Pas encore de like"
              message="Un profil complet avec plusieurs photos et une bio attire plus de monde."
              actionLabel="Améliorer mon profil"
              onAction={() => navigation.navigate("EditProfile")}
            />
          }
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  row: { gap: 12 },
  cell: { flex: 1, marginBottom: 12, maxWidth: "50%" },
  tile: { aspectRatio: 3 / 4, overflow: "hidden", justifyContent: "flex-end" },
  caption: { backgroundColor: "rgba(15,10,12,0.5)", paddingHorizontal: 10, paddingVertical: 8 },
  emptyContainer: { flexGrow: 1 }
});
