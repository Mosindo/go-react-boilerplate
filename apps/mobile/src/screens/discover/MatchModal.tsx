import React, { useEffect, useRef } from "react";
import { Animated, Modal, StyleSheet, View } from "react-native";
import type { Match } from "../../api/types";
import { spacing } from "../../theme/tokens";
import { Avatar, Button, Text } from "../../ui";

type Props = {
  match: Match | null;
  myPhotoUrl: string | null;
  onMessage: (match: Match) => void;
  onClose: () => void;
};

export function MatchModal({ match, myPhotoUrl, onMessage, onClose }: Props) {
  const scale = useRef(new Animated.Value(0.85)).current;
  useEffect(() => {
    if (match) {
      scale.setValue(0.85);
      Animated.spring(scale, { toValue: 1, friction: 6, useNativeDriver: true }).start();
    }
  }, [match, scale]);

  return (
    <Modal visible={!!match} transparent animationType="fade" onRequestClose={onClose}>
      <View style={styles.backdrop} testID="match-modal">
        {match ? (
          <Animated.View style={[styles.content, { transform: [{ scale }] }]}>
            <Text variant="micro" tone="gold">
              C’EST RÉCIPROQUE
            </Text>
            <Text variant="display" center>
              Nouveau match
            </Text>
            <View style={styles.avatars}>
              <Avatar url={myPhotoUrl} name="Moi" size={104} ring />
              <View style={styles.overlap}>
                <Avatar url={match.user.photos[0]?.url} name={match.user.firstName} size={104} ring />
              </View>
            </View>
            <Text tone="muted" center>
              Vous et {match.user.firstName} vous plaisez. Brisez la glace !
            </Text>
            <View style={styles.actions}>
              <Button label="Envoyer un message" onPress={() => onMessage(match)} testID="match-message" />
              <Button label="Continuer à découvrir" variant="ghost" onPress={onClose} testID="match-close" />
            </View>
          </Animated.View>
        ) : null}
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, backgroundColor: "rgba(20,16,15,0.94)", justifyContent: "center", padding: spacing.xl },
  content: { alignItems: "center", gap: spacing.lg, maxWidth: 420, width: "100%", alignSelf: "center" },
  avatars: { flexDirection: "row", marginVertical: spacing.md },
  overlap: { marginLeft: -22 },
  actions: { alignSelf: "stretch", gap: spacing.xs }
});
