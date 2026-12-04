import React, { useEffect, useRef } from "react";
import { Animated, Modal, Platform, StyleSheet, View } from "react-native";
import type { MatchSummary } from "../../api/types";
import { useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../ui";

type Props = {
  match: MatchSummary | null;
  myPhotoUrl?: string | null;
  myName: string;
  onMessage: (match: MatchSummary) => void;
  onClose: () => void;
};

export function MatchOverlay({ match, myPhotoUrl, myName, onMessage, onClose }: Props) {
  const { colors, spacing } = useTheme();
  const scale = useRef(new Animated.Value(0.85)).current;

  useEffect(() => {
    if (match) {
      scale.setValue(0.85);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [match, scale]);

  return (
    <Modal
      visible={!!match}
      transparent
      animationType={Platform.OS === "web" ? "none" : "fade"}
      onRequestClose={onClose}
    >
      <View style={[styles.backdrop, { backgroundColor: colors.scrim }]}>
        {match ? (
          <Animated.View style={[styles.content, { transform: [{ scale }], gap: spacing.lg }]} accessibilityViewIsModal>
            <Text variant="display" align="center" style={styles.white}>
              C’est réciproque !
            </Text>
            <Text align="center" style={styles.whiteSoft}>
              Vous et {match.profile.firstName} vous êtes plu.
            </Text>
            <View style={styles.avatars}>
              <Avatar uri={myPhotoUrl} name={myName} size={112} ring />
              <Avatar uri={match.profile.photos[0]?.url} name={match.profile.firstName} size={112} ring />
            </View>
            <Button
              label="Envoyer un message"
              icon="chatbubble-ellipses"
              onPress={() => onMessage(match)}
              testID="match-send-message"
            />
            <Button label="Continuer à découvrir" variant="ghost" onPress={onClose} />
          </Animated.View>
        ) : null}
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  content: { width: "100%", maxWidth: 420, alignItems: "stretch" },
  avatars: { flexDirection: "row", justifyContent: "center", gap: 18, marginVertical: 12 },
  white: { color: "#fff" },
  whiteSoft: { color: "rgba(255,255,255,0.85)" }
});
