import React from "react";
import { FlatList, Pressable, RefreshControl, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { LinearGradient } from "expo-linear-gradient";
import { errorMessage } from "../../api/client";
import { mediaUrl } from "../../api/config";
import type { TabScreenProps } from "../../navigation/types";
import { useLikesReceived } from "../../state/matching";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, LoadingState, Screen, Text } from "../../ui";

export default function LikesScreen({ navigation }: TabScreenProps<"Likes">) {
  const likes = useLikesReceived();
  const { colors, radii, spacing } = useTheme();

  let body: React.ReactNode;
  if (likes.isPending) body = <LoadingState />;
  else if (likes.isError) body = <ErrorState message={errorMessage(likes.error)} onRetry={() => void likes.refetch()} />;
  else
    body = (
      <FlatList
        data={likes.data}
        keyExtractor={(item) => item.userId}
        numColumns={2}
        columnWrapperStyle={{ gap: spacing.sm }}
        contentContainerStyle={[{ gap: spacing.sm, paddingBottom: spacing.xl }, likes.data.length === 0 && styles.flex]}
        refreshControl={<RefreshControl refreshing={likes.isRefetching} onRefresh={() => void likes.refetch()} tintColor={colors.accent} />}
        ListEmptyComponent={
          <EmptyState
            icon="heart-outline"
            title="Pas encore de like"
            body="Quand quelqu'un aime votre profil, il apparaît ici. Sans flou, sans abonnement."
            actionLabel="Découvrir des profils"
            onAction={() => navigation.navigate("Discover")}
          />
        }
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`${item.firstName}, ${item.age} ans. Voir le profil`}
            onPress={() => navigation.navigate("ProfileView", { userId: item.userId, source: "likes" })}
            style={({ pressed }) => [styles.tile, { borderRadius: radii.lg, backgroundColor: colors.surfaceMuted, opacity: pressed ? 0.9 : 1 }]}
            testID={`like-${item.firstName}`}
          >
            <Image source={{ uri: mediaUrl(item.photos[0]?.url) }} style={StyleSheet.absoluteFill} contentFit="cover" transition={120} />
            <LinearGradient colors={["transparent", "rgba(15,8,10,0.85)"]} style={styles.caption}>
              <Text variant="subheading" style={styles.white} numberOfLines={1}>
                {item.firstName}, {item.age}
              </Text>
            </LinearGradient>
          </Pressable>
        )}
      />
    );

  return (
    <Screen testID="likes-screen">
      <Header title="Ils vous ont aimé" subtitle="Likez en retour pour matcher." large />
      <View style={styles.flex}>{body}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  tile: { flex: 1, aspectRatio: 3 / 4, overflow: "hidden", maxWidth: "50%" },
  caption: { position: "absolute", left: 0, right: 0, bottom: 0, padding: 12, paddingTop: 40 },
  white: { color: "#FFFFFF" }
});
