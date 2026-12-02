import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { Image } from "expo-image";
import { LinearGradient } from "expo-linear-gradient";
import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { mediaUrl } from "../../api/client";
import type { AppStackParamList, MainTabParamList } from "../../navigation/types";
import { useReceivedLikes } from "../../state/queries";
import { radii, spacing, useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, IconButton, LoadingState, Screen, Text } from "../../ui";
import { useSwipe } from "../discover/useSwipe";

type Props = CompositeScreenProps<BottomTabScreenProps<MainTabParamList, "Likes">, NativeStackScreenProps<AppStackParamList>>;

export function LikesScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const likes = useReceivedLikes();
  const swipe = useSwipe();
  const items = likes.data?.pages.flatMap((p) => p.likes) ?? [];

  return (
    <Screen testID="likes-screen">
      <Header title="Ils vous ont liké" subtitle="Ici, voir qui vous apprécie est gratuit. Likez en retour pour matcher." />
      {likes.isLoading ? (
        <LoadingState />
      ) : likes.isError ? (
        <ErrorState onAction={() => void likes.refetch()} />
      ) : (
        <FlatList
          data={items}
          keyExtractor={(item) => item.profile.userId}
          numColumns={2}
          columnWrapperStyle={styles.column}
          contentContainerStyle={items.length === 0 ? styles.emptyContainer : styles.list}
          refreshControl={<RefreshControl refreshing={likes.isRefetching} onRefresh={() => void likes.refetch()} tintColor={colors.primary} />}
          onEndReached={() => likes.hasNextPage && !likes.isFetchingNextPage && void likes.fetchNextPage()}
          ListEmptyComponent={
            <EmptyState
              icon="heart-outline"
              title="Pas encore de like"
              message="Complétez votre profil et ajoutez de belles photos : les likes arrivent souvent ensuite."
            />
          }
          renderItem={({ item }) => {
            const p = item.profile;
            return (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={`${p.firstName}, ${p.age} ans`}
                style={[styles.tile, { backgroundColor: colors.surfaceAlt }]}
                onPress={() => navigation.navigate("ProfileDetail", { userId: p.userId, profile: p, actions: "swipe" })}
                testID={`like-tile-${p.firstName}`}
              >
                <Image source={{ uri: mediaUrl(p.photos[0]?.url) ?? undefined }} style={StyleSheet.absoluteFill} contentFit="cover" transition={150} />
                <LinearGradient colors={["transparent", "rgba(15,10,12,0.8)"]} style={styles.gradient} />
                <View style={styles.tileInfo}>
                  <Text weight="700" tone="inverse" numberOfLines={1}>
                    {p.firstName}, {p.age}
                  </Text>
                  <View style={styles.tileActions}>
                    <IconButton
                      icon="close"
                      label={`Passer ${p.firstName}`}
                      size={36}
                      color={colors.pass}
                      background={colors.surface}
                      onPress={() => swipe.mutate({ profile: p, action: "pass" })}
                    />
                    <IconButton
                      icon="heart"
                      label={`Liker ${p.firstName}`}
                      size={36}
                      color={colors.onPrimary}
                      background={colors.like}
                      onPress={() => swipe.mutate({ profile: p, action: "like" })}
                      testID={`like-back-${p.firstName}`}
                    />
                  </View>
                </View>
              </Pressable>
            );
          }}
        />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({
  list: { paddingBottom: spacing.xl, gap: spacing.sm },
  emptyContainer: { flexGrow: 1 },
  column: { gap: spacing.sm },
  tile: { flex: 1, aspectRatio: 3 / 4, borderRadius: radii.lg, overflow: "hidden", maxWidth: "50%" },
  gradient: { position: "absolute", left: 0, right: 0, bottom: 0, height: "50%" },
  tileInfo: { position: "absolute", left: spacing.sm, right: spacing.sm, bottom: spacing.sm, gap: spacing.xs },
  tileActions: { flexDirection: "row", gap: spacing.xs }
});
