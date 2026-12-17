import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Modal, View } from "react-native";
import type { MatchInfo } from "../../api/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Avatar, Button, Text } from "../../ui";

type Props = {
  match: MatchInfo | null;
  myPhoto?: string | null;
  myName: string;
  onMessage: () => void;
  onClose: () => void;
};

export function MatchModal({ match, myPhoto, myName, onMessage, onClose }: Props) {
  const { colors, spacing } = useTheme();
  return (
    <Modal visible={match !== null} transparent animationType="fade" onRequestClose={onClose}>
      <View
        style={{ flex: 1, backgroundColor: colors.scrim, alignItems: "center", justifyContent: "center", padding: spacing.xl, gap: spacing.lg }}
        accessibilityViewIsModal
      >
        <Ionicons name="sparkles" size={36} color={colors.primary} />
        <Text variant="display" tone="inverse" center style={{ fontStyle: "italic" }} accessibilityRole="header">
          C&apos;est réciproque !
        </Text>
        <Text tone="inverse" center style={{ opacity: 0.85 }}>
          {match?.user.firstName ?? "Cette personne"} et toi vous plaisez mutuellement.
        </Text>
        <View style={{ flexDirection: "row", alignItems: "center", marginVertical: spacing.md }}>
          <Avatar uri={myPhoto} name={myName} size={108} ring />
          <View
            style={{
              width: 44,
              height: 44,
              borderRadius: 22,
              backgroundColor: colors.primary,
              alignItems: "center",
              justifyContent: "center",
              marginHorizontal: -14,
              zIndex: 2
            }}
          >
            <Ionicons name="heart" size={22} color={colors.onPrimary} />
          </View>
          <Avatar uri={match?.user.photo?.url} name={match?.user.firstName ?? "?"} size={108} ring />
        </View>
        <View style={{ alignSelf: "stretch", gap: spacing.sm }}>
          <Button testID="match-message" label="Envoyer un message" icon="chatbubble-ellipses" onPress={onMessage} />
          <Button label="Continuer à découvrir" variant="ghost" onPress={onClose} style={{ borderColor: "transparent" }} />
        </View>
      </View>
    </Modal>
  );
}
