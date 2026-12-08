import React, { useEffect, useRef } from "react";
import { Animated, Modal, View } from "react-native";
import { useMyProfile } from "../api/hooks";
import type { MatchInfo } from "../api/types";
import { useRealtime } from "../realtime/RealtimeProvider";
import { useTheme } from "../theme/ThemeProvider";
import { Avatar, Button, Text } from "../ui";

export function MatchModal({ onOpenChat }: { onOpenChat: (match: MatchInfo) => void }) {
  const t = useTheme();
  const { lastMatch, dismissMatch } = useRealtime();
  const me = useMyProfile();
  const scale = useRef(new Animated.Value(0.9)).current;

  useEffect(() => {
    if (lastMatch) {
      scale.setValue(0.9);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [lastMatch, scale]);

  if (!lastMatch) {
    return null;
  }
  return (
    <Modal visible transparent animationType="fade" onRequestClose={dismissMatch}>
      <View style={{ flex: 1, backgroundColor: t.colors.overlay, alignItems: "center", justifyContent: "center", padding: t.spacing.xl }}>
        <Animated.View
          accessibilityViewIsModal
          testID="match-modal"
          style={{
            width: "100%",
            maxWidth: 400,
            backgroundColor: t.colors.surface,
            borderRadius: t.radii.xl,
            padding: t.spacing.xl,
            alignItems: "center",
            gap: t.spacing.md,
            transform: [{ scale }]
          }}
        >
          <View style={{ flexDirection: "row", marginBottom: t.spacing.sm }}>
            <View style={{ borderWidth: 3, borderColor: t.colors.surface, borderRadius: 48, transform: [{ rotate: "-6deg" }] }}>
              <Avatar path={me.data?.photos[0]?.url} size={88} label="Your photo" />
            </View>
            <View
              style={{ borderWidth: 3, borderColor: t.colors.surface, borderRadius: 48, marginLeft: -20, transform: [{ rotate: "6deg" }] }}
            >
              <Avatar path={lastMatch.user.photoUrl} size={88} label={`${lastMatch.user.firstName}'s photo`} />
            </View>
          </View>
          <Text variant="title" tone="primary" align="center">
            It’s a match!
          </Text>
          <Text tone="muted" align="center">
            You and {lastMatch.user.firstName} like each other. Why not say hello?
          </Text>
          <Button
            label="Send a message"
            icon="chatbubble-ellipses-outline"
            style={{ alignSelf: "stretch" }}
            testID="match-send-message"
            onPress={() => {
              dismissMatch();
              onOpenChat(lastMatch);
            }}
          />
          <Button label="Keep discovering" variant="ghost" onPress={dismissMatch} testID="match-dismiss" />
        </Animated.View>
      </View>
    </Modal>
  );
}
