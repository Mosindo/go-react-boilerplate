import React, { useEffect, useRef } from "react";
import { Animated, Modal, View } from "react-native";
import type { MatchSummary, Photo } from "../../api/types";
import { useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../ui";

type Props = {
  match: MatchSummary | null;
  myPhoto: Photo | null | undefined;
  onMessage: (match: MatchSummary) => void;
  onClose: () => void;
};

export function MatchCelebration({ match, myPhoto, onMessage, onClose }: Props) {
  const { colors, spacing } = useTheme();
  const scale = useRef(new Animated.Value(0.85)).current;

  useEffect(() => {
    if (match) {
      scale.setValue(0.85);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [match, scale]);

  return (
    <Modal animationType="fade" onRequestClose={onClose} transparent visible={match !== null}>
      <View style={{ flex: 1, backgroundColor: colors.scrim, justifyContent: "center", padding: spacing.xl }}>
        {match ? (
          <Animated.View accessibilityViewIsModal style={{ alignItems: "center", gap: spacing.lg, transform: [{ scale }], maxWidth: 420, width: "100%", alignSelf: "center" }}>
            <Text align="center" serif tone="inverse" variant="display">
              C’est un match !
            </Text>
            <Text align="center" tone="inverse" style={{ opacity: 0.85 }}>
              Vous et {match.partner.firstName} vous plaisez mutuellement.
            </Text>
            <View style={{ flexDirection: "row", marginVertical: spacing.md }}>
              <View style={{ borderWidth: 3, borderColor: "#FFFFFF", borderRadius: 64 }}>
                <Avatar label="Votre photo" photo={myPhoto} size={116} />
              </View>
              <View style={{ borderWidth: 3, borderColor: colors.primary, borderRadius: 64, marginLeft: -20 }}>
                <Avatar label={`Photo de ${match.partner.firstName}`} photo={match.partner.photo} size={116} />
              </View>
            </View>
            <Button label={`Écrire à ${match.partner.firstName}`} onPress={() => onMessage(match)} style={{ alignSelf: "stretch" }} testID="match-message" />
            <Button label="Continuer à découvrir" onPress={onClose} style={{ alignSelf: "stretch" }} variant="secondary" />
          </Animated.View>
        ) : null}
      </View>
    </Modal>
  );
}
