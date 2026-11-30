import React from "react";
import { StyleSheet, View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { RootStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../ui";

export function MatchScreen({ navigation, route }: NativeStackScreenProps<RootStackParamList, "Match">) {
  const { colors, radii } = useTheme();
  const { match } = route.params;
  return (
    <View style={[styles.backdrop, { backgroundColor: colors.scrim }]}>
      <View style={[styles.card, { backgroundColor: colors.surfaceRaised, borderRadius: radii.xl }]} testID="match-screen">
        <View style={[styles.ring, { borderColor: colors.primary }]}>
          <Avatar label={match.profile.firstName} photo={match.profile.photos[0]} size={120} />
        </View>
        <Text center variant="display">
          C’est réciproque !
        </Text>
        <Text center tone="muted">
          Vous et {match.profile.firstName} vous plaisez mutuellement. Lancez la conversation avec un message sincère.
        </Text>
        <Button
          icon="chatbubble-ellipses"
          label="Envoyer un message"
          onPress={() => navigation.replace("Chat", { matchId: match.id })}
          style={styles.full}
          testID="match-send-message"
        />
        <Button label="Continuer à découvrir" onPress={() => navigation.goBack()} style={styles.full} variant="ghost" />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  backdrop: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: 24
  },
  card: {
    width: "100%",
    maxWidth: 420,
    padding: 28,
    alignItems: "center",
    gap: 16
  },
  ring: {
    borderWidth: 3,
    borderRadius: 999,
    padding: 4
  },
  full: {
    alignSelf: "stretch"
  }
});
