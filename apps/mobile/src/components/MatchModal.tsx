import React, { useEffect, useRef } from "react";
import { Animated, Modal, StyleSheet, View } from "react-native";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { useMyProfile } from "../hooks/queries";
import type { AppStackParamList } from "../navigation/types";
import { useRealtime } from "../realtime/RealtimeProvider";
import { Avatar, Button, Text, colors, spacing } from "../shared/ui";

export function MatchModal() {
  const { pendingMatch, dismissMatch } = useRealtime();
  const { data: me } = useMyProfile();
  const navigation = useNavigation<NavigationProp<AppStackParamList>>();
  const scale = useRef(new Animated.Value(0.85)).current;

  useEffect(() => {
    if (pendingMatch) {
      scale.setValue(0.85);
      Animated.spring(scale, { toValue: 1, useNativeDriver: true, friction: 6 }).start();
    }
  }, [pendingMatch, scale]);

  if (!pendingMatch) {
    return null;
  }
  const other = pendingMatch.user;
  return (
    <Modal animationType="fade" onRequestClose={dismissMatch} transparent visible>
      <View style={styles.backdrop}>
        <Animated.View accessibilityViewIsModal style={[styles.card, { transform: [{ scale }] }]} testID="match-modal">
          <Text center tone="accent" variant="eyebrow">
            C’est réciproque
          </Text>
          <Text center variant="display">
            Nouveau match !
          </Text>
          <View style={styles.avatars}>
            <Avatar name={me?.firstName ?? "Moi"} ring size={96} uri={me?.photos[0]?.url} />
            <View style={styles.overlap}>
              <Avatar name={other.firstName} ring size={96} uri={other.photos[0]?.url} />
            </View>
          </View>
          <Text center tone="muted">
            Vous et {other.firstName} vous êtes plu. Dites bonjour sans attendre !
          </Text>
          <Button
            icon="chatbubble-ellipses-outline"
            label="Envoyer un message"
            onPress={() => {
              dismissMatch();
              navigation.navigate("ChatThread", {
                userId: other.userId,
                firstName: other.firstName,
                photoUrl: other.photos[0]?.url ?? null
              });
            }}
            style={styles.full}
            testID="match-send-message"
          />
          <Button
            label="Continuer à découvrir"
            onPress={dismissMatch}
            style={styles.full}
            testID="match-continue"
            variant="ghost"
          />
        </Animated.View>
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
  card: {
    width: "100%",
    maxWidth: 420,
    backgroundColor: colors.backgroundElevated,
    borderRadius: 32,
    borderWidth: 1,
    borderColor: colors.primaryBorder,
    padding: spacing.xxl,
    gap: spacing.lg,
    alignItems: "center"
  },
  avatars: {
    flexDirection: "row",
    marginVertical: spacing.md
  },
  overlap: {
    marginLeft: -20
  },
  full: {
    alignSelf: "stretch"
  }
});
