import React, { useEffect, useRef } from "react";
import { Animated, Image, Modal, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { mediaUrl } from "../../api/client";
import { Button, Text } from "../../components";
import { MODAL_ANIMATION } from "../../theme/motion";
import { useTheme } from "../../theme/ThemeProvider";

type Props = {
  visible: boolean;
  firstName: string;
  photoUrl?: string;
  onMessage: () => void;
  onClose: () => void;
};

export function MatchModal({ visible, firstName, photoUrl, onMessage, onClose }: Props) {
  const { colors, spacing, radii } = useTheme();
  const scale = useRef(new Animated.Value(0.85)).current;
  useEffect(() => {
    if (visible) {
      scale.setValue(0.85);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }).start();
    }
  }, [visible, scale]);

  return (
    <Modal visible={visible} transparent animationType={MODAL_ANIMATION} onRequestClose={onClose}>
      <View style={[styles.backdrop, { backgroundColor: colors.overlay }]}>
        <Animated.View
          accessibilityViewIsModal
          testID="match-modal"
          style={[
            styles.card,
            { backgroundColor: colors.surface, borderRadius: radii.xl, padding: spacing.xl, transform: [{ scale }] }
          ]}
        >
          <View style={[styles.photoRing, { borderColor: colors.primary }]}>
            {photoUrl ? (
              <Image source={{ uri: mediaUrl(photoUrl) }} style={styles.photo} />
            ) : (
              <Ionicons name="heart" size={48} color={colors.primary} />
            )}
          </View>
          <Text variant="display" align="center" style={{ marginTop: spacing.lg, color: colors.primary }}>
            C’est un match !
          </Text>
          <Text color="textMuted" align="center" style={{ marginTop: spacing.xs }}>
            Vous et {firstName} vous plaisez mutuellement.
          </Text>
          <Button
            label={`Écrire à ${firstName}`}
            icon="chatbubble-ellipses-outline"
            onPress={onMessage}
            style={{ marginTop: spacing.xl, alignSelf: "stretch" }}
            testID="match-send-message"
          />
          <Button
            label="Continuer à découvrir"
            variant="ghost"
            onPress={onClose}
            style={{ marginTop: spacing.xs, alignSelf: "stretch" }}
            testID="match-continue"
          />
        </Animated.View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  card: { width: "100%", maxWidth: 400, alignItems: "center" },
  photoRing: {
    width: 132,
    height: 132,
    borderRadius: 66,
    borderWidth: 3,
    alignItems: "center",
    justifyContent: "center",
    overflow: "hidden"
  },
  photo: { width: 124, height: 124, borderRadius: 62 }
});
