import React, { useEffect, useRef } from "react";
import { Animated, Modal, StyleSheet, View } from "react-native";
import type { MatchCreated } from "../../api/types";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, Avatar, Button } from "../../ui";

type Props = {
  match: MatchCreated | null;
  myPhotoUrl: string | null;
  myName: string;
  onMessage: (matchId: string) => void;
  onClose: () => void;
};

export function MatchModal({ match, myPhotoUrl, myName, onMessage, onClose }: Props) {
  const t = useTheme();
  const scale = useRef(new Animated.Value(0.8)).current;
  useEffect(() => {
    if (match) {
      scale.setValue(0.8);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [match, scale]);

  return (
    <Modal animationType="fade" onRequestClose={onClose} transparent visible={!!match}>
      <View style={[styles.backdrop, { backgroundColor: t.colors.overlay }]}>
        {match ? (
          <Animated.View
            accessibilityViewIsModal
            style={[styles.card, { backgroundColor: t.colors.surface, transform: [{ scale }] }]}
            testID="match-modal"
          >
            <AppText align="center" style={{ color: t.colors.primary }} variant="display">
              C’est réciproque !
            </AppText>
            <AppText align="center" tone="muted">
              Vous et {match.user.firstName} vous plaisez mutuellement.
            </AppText>
            <View style={styles.avatars}>
              <View style={[styles.ring, { borderColor: t.colors.primary }]}>
                <Avatar name={myName} size={96} url={myPhotoUrl} />
              </View>
              <View style={[styles.ring, styles.overlap, { borderColor: t.colors.accent }]}>
                <Avatar name={match.user.firstName} size={96} url={match.user.photos[0]?.url} />
              </View>
            </View>
            <Button
              icon="chatbubble-ellipses"
              label={`Écrire à ${match.user.firstName}`}
              onPress={() => onMessage(match.id)}
              testID="match-write"
            />
            <Button label="Continuer à découvrir" onPress={onClose} testID="match-continue" variant="ghost" />
          </Animated.View>
        ) : null}
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  card: { width: "100%", maxWidth: 420, borderRadius: 28, padding: 24, gap: 14 },
  avatars: { flexDirection: "row", justifyContent: "center", marginVertical: 10 },
  ring: { borderWidth: 3, borderRadius: 52, padding: 2 },
  overlap: { marginLeft: -18 }
});
