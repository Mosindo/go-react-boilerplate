import React from "react";
import { Modal, Platform, StyleSheet, View } from "react-native";
import { mediaUrl } from "../../api/config";
import type { MatchSummary } from "../../api/types";
import { Avatar, Button, Text, colors, spacing } from "../../shared/ui";

type MatchModalProps = {
  match: MatchSummary | null;
  myPhotoUrl: string | null;
  myName: string;
  onMessage: (match: MatchSummary) => void;
  onClose: () => void;
};

export function MatchModal({ match, myName, myPhotoUrl, onClose, onMessage }: MatchModalProps) {
  return (
    <Modal animationType={Platform.OS === "web" ? "none" : "fade"} onRequestClose={onClose} transparent visible={match !== null}>
      <View style={styles.backdrop} testID="match-modal">
        {match ? (
          <View style={styles.content}>
            <Text style={styles.title} weight="bold">
              C’est réciproque
            </Text>
            <Text style={styles.center} tone="muted">
              {match.user.firstName} et vous vous plaisez mutuellement. Lancez la conversation !
            </Text>
            <View style={styles.avatars}>
              <Avatar name={myName} size={104} style={styles.avatarLeft} uri={mediaUrl(myPhotoUrl)} />
              <Avatar name={match.user.firstName} size={104} style={styles.avatarRight} uri={mediaUrl(match.user.photoUrl)} />
            </View>
            <Button fullWidth label="Envoyer un message" onPress={() => onMessage(match)} size="lg" testID="match-send-message" />
            <Button fullWidth label="Continuer à découvrir" onPress={onClose} variant="ghost" />
          </View>
        ) : null}
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: {
    flex: 1,
    backgroundColor: colors.overlay,
    alignItems: "center",
    justifyContent: "center",
    padding: spacing.xl
  },
  content: {
    width: "100%",
    maxWidth: 420,
    alignItems: "center",
    gap: spacing.lg,
    backgroundColor: colors.backgroundElevated,
    borderRadius: 28,
    borderWidth: 1,
    borderColor: colors.primaryBorder,
    padding: spacing.xl
  },
  title: {
    fontSize: 34,
    lineHeight: 40,
    color: colors.primary,
    letterSpacing: -0.5
  },
  center: {
    textAlign: "center"
  },
  avatars: {
    flexDirection: "row",
    marginVertical: spacing.md
  },
  avatarLeft: {
    borderWidth: 3,
    borderColor: colors.backgroundElevated,
    transform: [{ rotate: "-6deg" }],
    marginRight: -18
  },
  avatarRight: {
    borderWidth: 3,
    borderColor: colors.backgroundElevated,
    transform: [{ rotate: "6deg" }]
  }
});
