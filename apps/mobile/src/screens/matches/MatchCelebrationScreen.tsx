import React, { useEffect, useRef } from "react";
import { Animated, StyleSheet, View } from "react-native";
import { useMyProfile } from "../../hooks/useProfile";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Avatar, Button, Text } from "../../shared/ui";

export default function MatchCelebrationScreen({ navigation, route }: AppScreenProps<"MatchCelebration">) {
  const { colors, radii, spacing } = useTheme();
  const { match } = route.params;
  const myProfile = useMyProfile();
  const scale = useRef(new Animated.Value(0.8)).current;
  const opacity = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    Animated.parallel([
      Animated.spring(scale, { toValue: 1, friction: 5, useNativeDriver: true }),
      Animated.timing(opacity, { toValue: 1, duration: 250, useNativeDriver: true })
    ]).start();
  }, [opacity, scale]);

  return (
    <View style={[styles.backdrop, { backgroundColor: colors.scrim }]} testID="match-modal">
      <Animated.View
        style={[styles.card, { backgroundColor: colors.surface, borderRadius: radii.xl, padding: spacing.xxl, opacity, transform: [{ scale }] }]}
        accessibilityViewIsModal
      >
        <Text variant="caption" tone="accent" align="center" style={styles.eyebrow}>
          It&apos;s mutual
        </Text>
        <Text variant="display" align="center" style={{ marginTop: spacing.xs }}>
          You matched!
        </Text>
        <View style={[styles.avatars, { marginVertical: spacing.xl }]}>
          <View style={[styles.avatarWrap, { borderColor: colors.surface }]}>
            <Avatar photo={myProfile.data?.photos[0]} name={myProfile.data?.firstName ?? "You"} size={96} />
          </View>
          <View style={[styles.avatarWrap, styles.overlap, { borderColor: colors.surface }]}>
            <Avatar photo={match.user.photo} name={match.user.firstName} size={96} />
          </View>
        </View>
        <Text tone="muted" align="center" style={{ marginBottom: spacing.xl }}>
          You and {match.user.firstName} like each other. Why not say hello?
        </Text>
        <Button
          label="Send a message"
          fullWidth
          onPress={() => navigation.replace("Conversation", { matchId: match.id, name: match.user.firstName })}
          testID="match-send-message-button"
        />
        <Button
          label="Keep browsing"
          variant="ghost"
          fullWidth
          onPress={() => navigation.goBack()}
          style={{ marginTop: spacing.xs }}
          testID="match-keep-browsing-button"
        />
      </Animated.View>
    </View>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  card: { width: "100%", maxWidth: 420 },
  eyebrow: { textTransform: "uppercase", letterSpacing: 2 },
  avatars: { flexDirection: "row", justifyContent: "center" },
  avatarWrap: { borderWidth: 4, borderRadius: 60 },
  overlap: { marginLeft: -20 }
});
