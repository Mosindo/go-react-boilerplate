import React from "react";
import { Modal, StyleSheet, View } from "react-native";
import type { Match } from "../../api/types";
import { useMyProfile } from "../../hooks/queries";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Photo, Text } from "../../ui";

type Props = {
  match: Match | null;
  onMessage: (match: Match) => void;
  onClose: () => void;
};

export function MatchModal({ match, onMessage, onClose }: Props) {
  const { colors } = useTheme();
  const me = useMyProfile().data?.profile;
  return (
    <Modal visible={!!match} transparent animationType="fade" onRequestClose={onClose}>
      <View style={[styles.backdrop, { backgroundColor: colors.overlay }]}>
        {match ? (
          <View style={[styles.sheet, { backgroundColor: colors.surface, borderColor: colors.border }]} testID="match-modal">
            <Text variant="caption" tone="primary" weight="800" center style={styles.kicker}>
              C’EST RÉCIPROQUE
            </Text>
            <Text variant="title" center accessibilityRole="header">
              Nouveau match !
            </Text>
            <View style={styles.photos}>
              <Photo url={me?.photos[0]?.url} style={[styles.photo, styles.left, { borderColor: colors.surface }]} />
              <Photo url={match.profile.photos[0]?.url} style={[styles.photo, styles.right, { borderColor: colors.surface }]} />
            </View>
            <Text tone="muted" center>
              Vous et {match.profile.firstName} vous plaisez mutuellement. Pourquoi ne pas briser la glace ?
            </Text>
            <Button
              testID="match-send-message"
              label="Envoyer un message"
              icon="chatbubble-ellipses"
              onPress={() => onMessage(match)}
            />
            <Button label="Continuer à découvrir" variant="ghost" onPress={onClose} />
          </View>
        ) : null}
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, justifyContent: "center", padding: spacing.lg },
  sheet: {
    borderRadius: radii.xl,
    borderWidth: 1,
    padding: spacing.xl,
    gap: spacing.md,
    maxWidth: 440,
    width: "100%",
    alignSelf: "center"
  },
  kicker: { letterSpacing: 2 },
  photos: { flexDirection: "row", justifyContent: "center", marginVertical: spacing.sm },
  photo: { width: 112, height: 140, borderRadius: radii.lg, borderWidth: 3 },
  left: { transform: [{ rotate: "-6deg" }], marginRight: -18 },
  right: { transform: [{ rotate: "6deg" }] }
});
