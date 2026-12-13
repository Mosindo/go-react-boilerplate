import { useNavigation } from "@react-navigation/native";
import React, { useEffect, useRef } from "react";
import { Animated, Modal, StyleSheet, View } from "react-native";
import { useOwnProfile } from "../hooks/queries";
import { useTheme } from "../theme";
import { Avatar, Button, Text } from "../ui";
import { dismissMatch, useCurrentMatch } from "./matchStore";

export function MatchModal() {
  const match = useCurrentMatch();
  const navigation = useNavigation();
  const { data: me } = useOwnProfile();
  const { colors, spacing } = useTheme();
  const scale = useRef(new Animated.Value(0.8)).current;

  useEffect(() => {
    if (match) {
      scale.setValue(0.8);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [match, scale]);

  if (!match) {
    return null;
  }
  const other = match.profile;

  return (
    <Modal visible transparent animationType="fade" onRequestClose={dismissMatch}>
      <View style={[styles.backdrop, { backgroundColor: colors.scrim }]} testID="match-modal">
        <Animated.View style={[styles.content, { transform: [{ scale }] }]}>
          <Text variant="display" tone="onPhoto" align="center">
            C’est un match !
          </Text>
          <Text tone="onPhoto" align="center" style={styles.subtitle}>
            Vous et {other.firstName} vous êtes plu mutuellement.
          </Text>
          <View style={styles.avatars}>
            <View style={styles.left}>
              <Avatar uri={me?.photos[0]?.url} name={me?.firstName ?? "Moi"} size={112} ring />
            </View>
            <View style={styles.right}>
              <Avatar uri={other.photos[0]?.url} name={other.firstName} size={112} ring />
            </View>
          </View>
          <View style={{ gap: spacing.sm, alignSelf: "stretch" }}>
            <Button
              label={`Écrire à ${other.firstName}`}
              icon="chatbubble-ellipses-outline"
              size="lg"
              onPress={() => {
                dismissMatch();
                navigation.navigate("Chat", { conversationId: match.conversationId });
              }}
              testID="match-chat"
            />
            <Button label="Continuer à découvrir" variant="secondary" onPress={dismissMatch} testID="match-continue" />
          </View>
        </Animated.View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 28 },
  content: { width: "100%", maxWidth: 380, alignItems: "center", gap: 16 },
  subtitle: { opacity: 0.9 },
  avatars: { flexDirection: "row", marginVertical: 18 },
  left: { transform: [{ rotate: "-8deg" }, { translateX: 12 }] },
  right: { transform: [{ rotate: "8deg" }, { translateX: -12 }] }
});
