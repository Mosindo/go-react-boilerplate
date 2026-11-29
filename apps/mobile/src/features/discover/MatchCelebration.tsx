import React, { useEffect, useRef } from "react";
import { Animated, Modal, StyleSheet, View } from "react-native";
import { navigationRef } from "../../navigation/navigationRef";
import { useMyProfile } from "../../state/profile";
import { dismissCelebration, useCelebration } from "../../state/celebration";
import { useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../ui";

/** "C'est réciproque !" overlay shown once per new match. */
export function MatchCelebration() {
  const match = useCelebration();
  const me = useMyProfile();
  const { colors, spacing } = useTheme();
  const scale = useRef(new Animated.Value(0.85)).current;

  useEffect(() => {
    if (match) {
      scale.setValue(0.85);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [match, scale]);

  if (!match) return null;
  const myPhoto = me.data?.photos[0]?.url;
  const myName = me.data?.profile?.firstName ?? "Moi";

  return (
    <Modal visible transparent animationType="fade" onRequestClose={dismissCelebration} statusBarTranslucent>
      <View style={[styles.backdrop, { backgroundColor: colors.scrim }]} testID="match-celebration">
        <Animated.View style={[styles.content, { gap: spacing.lg, transform: [{ scale }] }]}>
          <View style={styles.avatars}>
            <View style={styles.left}>
              <Avatar url={myPhoto} name={myName} size={120} ring />
            </View>
            <View style={styles.right}>
              <Avatar url={match.peer.photo?.url} name={match.peer.firstName} size={120} ring />
            </View>
          </View>
          <Text variant="display" align="center" style={{ color: "#FFFFFF" }}>
            C’est réciproque !
          </Text>
          <Text variant="subheading" align="center" style={{ color: "rgba(255,255,255,0.85)" }}>
            Vous et {match.peer.firstName} vous plaisez mutuellement.
          </Text>
          <View style={[styles.buttons, { gap: spacing.sm }]}>
            <Button
              label={`Écrire à ${match.peer.firstName}`}
              icon="chatbubble-ellipses-outline"
              testID="match-send-message"
              onPress={() => {
                dismissCelebration();
                if (navigationRef.isReady()) navigationRef.navigate("Chat", { conversationId: match.conversationId, matchId: match.id, name: match.peer.firstName });
              }}
            />
            <Button label="Continuer à découvrir" variant="secondary" onPress={dismissCelebration} testID="match-continue" />
          </View>
        </Animated.View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  content: { width: "100%", maxWidth: 420, alignItems: "center" },
  avatars: { flexDirection: "row", height: 130, marginBottom: 8 },
  left: { transform: [{ rotate: "-8deg" }, { translateX: 14 }] },
  right: { transform: [{ rotate: "8deg" }, { translateX: -14 }] },
  buttons: { width: "100%" }
});
