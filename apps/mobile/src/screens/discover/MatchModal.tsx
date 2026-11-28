import React, { useEffect, useRef } from "react";
import { Animated, Modal, StyleSheet, View } from "react-native";
import type { MatchSummary } from "../../api/types";
import { Avatar, Button, Text, colors, spacing } from "../../ui";

type MatchModalProps = {
  match: MatchSummary | null;
  myName: string;
  myPhotoUrl?: string;
  onMessage: (match: MatchSummary) => void;
  onClose: () => void;
};

export function MatchModal({ match, myName, myPhotoUrl, onMessage, onClose }: MatchModalProps) {
  const scale = useRef(new Animated.Value(0.8)).current;
  useEffect(() => {
    if (match) {
      scale.setValue(0.8);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [match, scale]);

  return (
    <Modal visible={match !== null} transparent animationType="fade" onRequestClose={onClose}>
      <View style={styles.backdrop} testID="match-modal">
        {match ? (
          <Animated.View style={[styles.content, { transform: [{ scale }] }]}>
            <Text variant="overline" tone="accent" align="center">
              C’est réciproque
            </Text>
            <Text variant="display" align="center">
              C’est un match !
            </Text>
            <Text tone="muted" align="center">
              Vous et {match.user.firstName} vous plaisez mutuellement.
            </Text>
            <View style={styles.avatars}>
              <Avatar name={myName} photoUrl={myPhotoUrl} size={104} ring />
              <View style={styles.overlap}>
                <Avatar name={match.user.firstName} photoUrl={match.user.photoUrl} size={104} ring />
              </View>
            </View>
            <Button label="Envoyer un message" onPress={() => onMessage(match)} testID="match-message" />
            <Button label="Continuer à découvrir" variant="ghost" onPress={onClose} testID="match-continue" />
          </Animated.View>
        ) : null}
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, backgroundColor: colors.background, alignItems: "center", justifyContent: "center", padding: spacing.xl },
  content: { width: "100%", maxWidth: 420, gap: spacing.md, alignItems: "stretch" },
  avatars: { flexDirection: "row", justifyContent: "center", marginVertical: spacing.xl },
  overlap: { marginLeft: -24 }
});
