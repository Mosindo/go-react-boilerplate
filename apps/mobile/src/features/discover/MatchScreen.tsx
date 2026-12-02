import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { StyleSheet, View } from "react-native";
import { mediaUrl } from "../../api/client";
import type { AppScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { spacing, useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../ui";

export function MatchScreen({ navigation, route }: AppScreenProps<"Match">) {
  const { conversationId, profile } = route.params;
  const { colors } = useTheme();
  const me = useMyProfile();

  return (
    <View style={[styles.root, { backgroundColor: colors.scrim }]} testID="match-screen">
      <View style={[styles.sheet, { backgroundColor: colors.surface }]}>
        <View style={styles.avatars}>
          <Avatar uri={mediaUrl(me.data?.photos[0]?.url)} name={me.data?.firstName ?? "Moi"} size={96} ring />
          <View style={[styles.heart, { backgroundColor: colors.primary }]}>
            <Ionicons name="heart" size={22} color={colors.onPrimary} />
          </View>
          <Avatar uri={mediaUrl(profile.photos[0]?.url)} name={profile.firstName} size={96} ring />
        </View>
        <Text variant="display" align="center">
          C’est un match !
        </Text>
        <Text tone="muted" align="center">
          {profile.firstName} et vous vous plaisez mutuellement. Pourquoi ne pas briser la glace ?
        </Text>
        <Button
          label="Envoyer un message"
          onPress={() => {
            navigation.goBack();
            navigation.navigate("Chat", { conversationId });
          }}
          testID="match-message"
        />
        <Button label="Continuer à découvrir" variant="ghost" onPress={navigation.goBack} testID="match-continue" />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, justifyContent: "center", padding: spacing.lg },
  sheet: { borderRadius: 28, padding: spacing.xl, gap: spacing.md, width: "100%", maxWidth: 440, alignSelf: "center" },
  avatars: { flexDirection: "row", justifyContent: "center", alignItems: "center", marginBottom: spacing.sm },
  heart: { width: 44, height: 44, borderRadius: 22, alignItems: "center", justifyContent: "center", marginHorizontal: -14, zIndex: 2 }
});
