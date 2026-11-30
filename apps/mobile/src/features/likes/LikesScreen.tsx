import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View, useWindowDimensions } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { useNavigation } from "@react-navigation/native";
import { discoveryApi } from "../../api/endpoints";
import { errorMessage } from "../../lib/errors";
import { relativeTime } from "../../lib/format";
import { queryKeys } from "../../lib/queryKeys";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, Loading, Photo, Screen, Text } from "../../ui";

export function LikesScreen() {
  const navigation = useNavigation();
  const { colors, radii } = useTheme();
  const { width } = useWindowDimensions();
  const columns = width > 700 ? 3 : 2;
  const query = useQuery({ queryKey: queryKeys.likes, queryFn: () => discoveryApi.likes(0) });

  return (
    <Screen testID="likes-screen">
      <Header large title="Ils vous ont liké" />
      {query.isPending ? (
        <Loading />
      ) : query.isError ? (
        <ErrorState message={errorMessage(query.error)} onRetry={() => query.refetch()} />
      ) : (
        <FlatList
          ListEmptyComponent={
            <EmptyState
              icon="heart-outline"
              message="Quand quelqu'un vous like, son profil apparaît ici. Likez en retour pour créer un match — c'est gratuit."
              title="Pas encore de like"
            />
          }
          ListHeaderComponent={
            query.data.length > 0 ? (
              <Text style={styles.intro} tone="muted">
                Gratuit et sans flou : voyez qui vous a liké et répondez si l’envie est partagée.
              </Text>
            ) : null
          }
          columnWrapperStyle={query.data.length > 0 ? styles.row : undefined}
          contentContainerStyle={styles.list}
          data={query.data}
          key={columns}
          keyExtractor={(item) => item.userId}
          numColumns={columns}
          refreshControl={<RefreshControl onRefresh={() => query.refetch()} refreshing={query.isRefetching} tintColor={colors.primary} />}
          renderItem={({ item }) => (
            <Pressable
              accessibilityLabel={`${item.firstName}, ${item.age} ans. Voir le profil`}
              accessibilityRole="button"
              onPress={() => navigation.navigate("Profile", { userId: item.userId, canSwipe: true })}
              style={[styles.tile, { borderRadius: radii.lg, backgroundColor: colors.surfaceMuted, flexBasis: `${100 / columns - 3}%` }]}
              testID={`like-${item.firstName}`}
            >
              <Photo photo={item.photos[0]} style={StyleSheet.absoluteFill} variant="thumb" />
              <View style={[styles.caption, { backgroundColor: colors.scrim }]}>
                <Text tone="inverse" variant="label">
                  {item.firstName}, {item.age}
                </Text>
                <Text style={{ color: "rgba(255,255,255,0.8)" }} variant="caption">
                  {relativeTime(item.likedAt)}
                </Text>
              </View>
            </Pressable>
          )}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: {
    paddingHorizontal: 16,
    paddingBottom: 24,
    flexGrow: 1
  },
  intro: {
    paddingHorizontal: 4,
    paddingBottom: 14
  },
  row: {
    gap: 12,
    marginBottom: 12
  },
  tile: {
    flexGrow: 1,
    aspectRatio: 3 / 4,
    overflow: "hidden",
    justifyContent: "flex-end"
  },
  caption: {
    padding: 10
  }
});
