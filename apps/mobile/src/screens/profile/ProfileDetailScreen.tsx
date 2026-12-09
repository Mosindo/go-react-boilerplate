import React, { useState } from "react";
import { ScrollView, StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { ProfileFacts } from "../../components/ProfileFacts";
import { SafetyMenu } from "../../components/SafetyMenu";
import type { AppScreenProps } from "../../navigation/types";
import { useAuth } from "../../state/AuthProvider";
import { usePublicProfile } from "../../state/hooks";
import { radii, spacing, useTheme } from "../../theme";
import { Button, EmptyState, IconButton, LoadingState } from "../../ui";

export default function ProfileDetailScreen({ route, navigation }: AppScreenProps<"ProfileDetail">) {
  const { userId, conversationId, matchId } = route.params;
  const { colors } = useTheme();
  const { user } = useAuth();
  const { data, isLoading, isError, refetch } = usePublicProfile(userId);
  const [menuOpen, setMenuOpen] = useState(false);
  const isSelf = user?.id === userId;

  return (
    <SafeAreaView
      edges={["top", "left", "right"]}
      style={[styles.fill, { backgroundColor: colors.background }]}
      testID="profile-detail"
    >
      <View style={styles.topBar}>
        <IconButton background={colors.surface} icon="chevron-down" label="Fermer" onPress={() => navigation.goBack()} />
        {data && !isSelf ? (
          <IconButton
            background={colors.surface}
            icon="ellipsis-horizontal"
            label="Options"
            onPress={() => setMenuOpen(true)}
            testID="profile-menu"
          />
        ) : null}
      </View>
      {isLoading ? (
        <LoadingState />
      ) : isError || !data ? (
        <EmptyState
          actionLabel="Réessayer"
          icon="person-remove-outline"
          message="Ce profil nâest plus disponible."
          onAction={() => refetch()}
          title="Profil introuvable"
        />
      ) : (
        <ScrollView contentContainerStyle={styles.content}>
          <View style={styles.column}>
            <PhotoCarousel name={data.firstName} photos={data.photos} style={styles.carousel} />
            <ProfileFacts profile={data} />
            {conversationId ? (
              <Button
                icon="chatbubble-outline"
                label={`Écrire à ${data.firstName}`}
                onPress={() => navigation.navigate("Chat", { conversationId })}
              />
            ) : null}
          </View>
        </ScrollView>
      )}
      {data && !isSelf ? (
        <SafetyMenu
          firstName={data.firstName}
          matchId={matchId}
          onClose={() => setMenuOpen(false)}
          onRemoved={() => navigation.popToTop()}
          userId={userId}
          visible={menuOpen}
        />
      ) : null}
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  topBar: { flexDirection: "row", justifyContent: "space-between", paddingHorizontal: spacing.md, paddingVertical: spacing.xs },
  content: { padding: spacing.lg, paddingTop: 0, paddingBottom: spacing.xxl },
  column: { width: "100%", maxWidth: 640, alignSelf: "center", gap: spacing.lg },
  carousel: { width: "100%", aspectRatio: 4 / 5, borderRadius: radii.lg }
});
