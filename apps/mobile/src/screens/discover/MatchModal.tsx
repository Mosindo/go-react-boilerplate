import React from "react";
import { Modal, StyleSheet, View } from "react-native";
import type { SwipeResult } from "../../api/types";
import { spacing, useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../ui";

type Props = {
  match: SwipeResult["match"] | null;
  onMessage: (matchId: string) => void;
  onClose: () => void;
};

export function MatchModal({ match, onMessage, onClose }: Props) {
  const { colors } = useTheme();
  const photo = match?.profile.photos[0];
  return (
    <Modal visible={!!match} transparent animationType="fade" onRequestClose={onClose}>
      <View style={[styles.backdrop, { backgroundColor: colors.scrim }]} testID="match-modal">
        {match ? (
          <View style={styles.content}>
            <Text variant="overline" style={{ color: colors.accent }}>
              C&apos;est réciproque
            </Text>
            <Text variant="display" tone="inverse" center>
              Vous vous plaisez !
            </Text>
            <Avatar uri={photo?.url} cacheKey={photo?.id} name={match.profile.firstName} size={140} />
            <Text tone="inverse" center>
              {match.profile.firstName} vous a aussi liké·e. Lancez la conversation.
            </Text>
            <Button
              label="Envoyer un message"
              testID="match-send-message"
              icon="chatbubble-ellipses"
              onPress={() => onMessage(match.id)}
            />
            <Button label="Continuer à découvrir" variant="ghost" onPress={onClose} />
          </View>
        ) : null}
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: spacing.xl },
  content: { alignItems: "center", gap: spacing.md, width: "100%", maxWidth: 380 }
});
