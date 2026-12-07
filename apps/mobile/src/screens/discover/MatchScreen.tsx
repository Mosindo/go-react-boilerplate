import { Image } from "expo-image";
import { LinearGradient } from "expo-linear-gradient";
import React from "react";
import { StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import type { RootScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, Button, Text } from "../../ui";

export function MatchScreen({ navigation, route }: RootScreenProps<"Match">) {
  const { colors, fonts } = useTheme();
  const me = useMyProfile();
  const { profile, conversationId, matchId } = route.params;
  const name = profile?.firstName ?? "Votre match";

  return (
    <View style={[styles.flex, { backgroundColor: colors.scrim }]} testID="match-screen">
      {profile?.photos[0] ? (
        <Image source={{ uri: profile.photos[0].url }} style={[StyleSheet.absoluteFill, styles.bg]} contentFit="cover" blurRadius={30} />
      ) : null}
      <LinearGradient colors={["rgba(20,12,10,0.55)", "rgba(20,12,10,0.95)"]} style={StyleSheet.absoluteFill} />
      <SafeAreaView style={[styles.flex, styles.content]}>
        <View style={styles.avatars}>
          <Avatar uri={me.data?.photos[0]?.url} name={me.data?.firstName ?? "Moi"} size={112} ring />
          <View style={styles.overlap}>
            <Avatar uri={profile?.photos[0]?.url} name={name} size={112} ring />
          </View>
        </View>
        <Text center style={{ fontFamily: fonts.display, fontSize: 40, lineHeight: 46, color: "#FFF6F0" }}>
          C’est un match !
        </Text>
        <Text center tone="inverse" style={styles.subtitle}>
          {name} et vous vous plaisez mutuellement.
        </Text>
        <View style={styles.actions}>
          <Button
            testID="match-send-message"
            label="Envoyer un message"
            icon="chatbubble-ellipses-outline"
            onPress={() =>
              navigation.replace("Chat", {
                conversationId,
                peerName: name,
                peerUserId: profile?.userId,
                matchId,
                peerPhotoUrl: profile?.photos[0]?.url ?? null
              })
            }
          />
          <Button label="Continuer à découvrir" variant="ghost" onPress={navigation.goBack} style={{ borderColor: "transparent" }} />
        </View>
      </SafeAreaView>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  bg: { opacity: 0.6 },
  content: { justifyContent: "center", alignItems: "center", padding: 28, gap: 18 },
  avatars: { flexDirection: "row", marginBottom: 12 },
  overlap: { marginLeft: -24 },
  subtitle: { opacity: 0.85, maxWidth: 320 },
  actions: { width: "100%", maxWidth: 420, gap: 10, marginTop: 24 }
});
