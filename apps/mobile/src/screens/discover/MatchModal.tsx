import React from "react";
import { Modal, StyleSheet, View } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import type { MatchInfo } from "../../api/types";
import { spacing, useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../ui";

export function MatchModal({
  match,
  myPhotoUrl,
  onMessage,
  onClose
}: {
  match: MatchInfo | null;
  myPhotoUrl: string | null;
  onMessage: () => void;
  onClose: () => void;
}) {
  const { colors } = useTheme();
  return (
    <Modal animationType="fade" onRequestClose={onClose} transparent visible={!!match}>
      <View style={[styles.backdrop, { backgroundColor: colors.scrim }]} testID="match-modal">
        <LinearGradient colors={[colors.accent, colors.primary]} style={styles.glow} />
        <Text center tone="inverse" variant="display">
          Câest un match !
        </Text>
        <Text center style={styles.sub} tone="inverse">
          Vous et {match?.profile.firstName} vous êtes plu mutuellement.
        </Text>
        <View style={styles.avatars}>
          <View style={[styles.ring, { borderColor: colors.accent }]}>
            <Avatar size={112} uri={myPhotoUrl} />
          </View>
          <View style={[styles.ring, styles.overlap, { borderColor: colors.primary }]}>
            <Avatar size={112} uri={match?.profile.photos[0]?.url} />
          </View>
        </View>
        <View style={styles.actions}>
          <Button icon="chatbubble-ellipses-outline" label="Envoyer un message" onPress={onMessage} testID="match-send-message" />
          <Button label="Continuer à découvrir" onPress={onClose} variant="secondary" />
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: spacing.xl, gap: spacing.md },
  glow: { position: "absolute", width: 360, height: 360, borderRadius: 180, opacity: 0.25 },
  sub: { opacity: 0.9, maxWidth: 320 },
  avatars: { flexDirection: "row", marginVertical: spacing.lg },
  ring: { borderWidth: 3, borderRadius: 62, padding: 3 },
  overlap: { marginLeft: -24 },
  actions: { alignSelf: "stretch", maxWidth: 420, width: "100%", gap: spacing.sm }
});
