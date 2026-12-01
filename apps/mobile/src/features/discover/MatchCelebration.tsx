import React, { useEffect, useRef } from "react";
import { Animated, Modal, Platform, StyleSheet, View } from "react-native";
import type { MatchSummary, OwnProfile } from "../../api/types";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Photo, Text } from "../../ui";

type Props = {
  match: MatchSummary | null;
  me: OwnProfile | null;
  onChat: (match: MatchSummary) => void;
  onClose: () => void;
};

export function MatchCelebration({ match, me, onChat, onClose }: Props) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const scale = useRef(new Animated.Value(0.85)).current;

  useEffect(() => {
    if (match) {
      scale.setValue(0.85);
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: Platform.OS !== "web" }).start();
    }
  }, [match, scale]);

  return (
    <Modal animationType="none" onRequestClose={onClose} transparent visible={match !== null}>
      <View style={[styles.backdrop, { backgroundColor: theme.colors.scrim }]} testID="match-modal">
        {match ? (
          <Animated.View style={[styles.content, { transform: [{ scale }] }]}>
            <Text align="center" style={styles.title} variant="display">
              C’est un match !
            </Text>
            <Text align="center" style={styles.subtitle}>
              Vous et {match.user.firstName} vous plaisez mutuellement.
            </Text>
            <View style={styles.photos}>
              <Photo style={[styles.photo, styles.left]} url={me?.photos[0]?.url} />
              <Photo style={[styles.photo, styles.right]} url={match.user.photos[0]?.url} />
            </View>
            <Button
              icon="chatbubble-ellipses"
              label={`Écrire à ${match.user.firstName}`}
              onPress={() => onChat(match)}
              testID="match-chat"
            />
            <Button label="Continuer à découvrir" onPress={onClose} testID="match-close" variant="secondary" />
          </Animated.View>
        ) : null}
      </View>
    </Modal>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: t.spacing.lg },
    content: { width: "100%", maxWidth: 420, gap: t.spacing.md },
    title: { color: "#FFFFFF" },
    subtitle: { color: "rgba(255,255,255,0.85)" },
    photos: { flexDirection: "row", justifyContent: "center", marginVertical: t.spacing.lg },
    photo: { width: 132, height: 176, borderRadius: t.radius.lg, borderWidth: 3, borderColor: "#FFFFFF" },
    left: { transform: [{ rotate: "-7deg" }], marginRight: -18 },
    right: { transform: [{ rotate: "7deg" }], marginLeft: -18 }
  });
