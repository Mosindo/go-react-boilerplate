import React, { createContext, useCallback, useContext, useMemo, useRef, useState } from "react";
import { Modal, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import type { ConversationSummary } from "../api/types";
import { openConversation } from "../navigation/navigationRef";
import { useTheme } from "../theme";
import { Avatar, Button, Text } from "../ui";
import { useOwnProfile } from "./queries";

type MatchModalContextValue = { showMatch: (conversation: ConversationSummary) => void };

const MatchModalContext = createContext<MatchModalContextValue>({ showMatch: () => undefined });

export function MatchModalProvider({ children }: { children: React.ReactNode }) {
  const theme = useTheme();
  const [current, setCurrent] = useState<ConversationSummary | null>(null);
  const seen = useRef(new Set<string>());
  const ownProfile = useOwnProfile();
  const myPhoto = ownProfile.data?.photos[0]?.url ?? null;

  const showMatch = useCallback((conversation: ConversationSummary) => {
    if (seen.current.has(conversation.id)) {
      return;
    }
    seen.current.add(conversation.id);
    setCurrent(conversation);
  }, []);

  const value = useMemo(() => ({ showMatch }), [showMatch]);
  const close = () => setCurrent(null);

  return (
    <MatchModalContext.Provider value={value}>
      {children}
      <Modal animationType="fade" onRequestClose={close} transparent visible={current !== null}>
        <View style={[styles.backdrop, { backgroundColor: theme.colors.scrim }]}>
          {current ? (
            <View
              accessibilityViewIsModal
              style={[styles.card, { backgroundColor: theme.colors.surfaceRaised, borderRadius: theme.radii.xl }]}
              testID="match-modal"
            >
              <Text color="accent" variant="eyebrow">
                Nouveau match
              </Text>
              <Text align="center" variant="display">
                C&apos;est réciproque !
              </Text>
              <View style={styles.avatars}>
                <Avatar name="Moi" ring size={96} uri={myPhoto} />
                <View style={styles.overlap}>
                  {current.user.photoUrl ? (
                    <View style={[styles.photoRing, { borderColor: theme.colors.accent }]}>
                      <Image
                        accessibilityLabel={`Photo de ${current.user.firstName}`}
                        cachePolicy="memory-disk"
                        contentFit="cover"
                        source={{ uri: current.user.photoUrl }}
                        style={styles.photo}
                      />
                    </View>
                  ) : (
                    <Avatar name={current.user.firstName} ring size={96} uri={null} />
                  )}
                </View>
              </View>
              <Text align="center" color="textMuted">
                {current.user.firstName} et vous vous êtes plu. Lancez la conversation, sans pression.
              </Text>
              <Button
                icon="chatbubble-ellipses-outline"
                label="Envoyer un message"
                onPress={() => {
                  const target = current;
                  close();
                  openConversation({ conversationId: target.id, matchId: target.matchId, user: target.user });
                }}
                style={styles.fullWidth}
                testID="match-send-message"
              />
              <Button label="Continuer à découvrir" onPress={close} style={styles.fullWidth} testID="match-close" variant="ghost" />
            </View>
          ) : null}
        </View>
      </Modal>
    </MatchModalContext.Provider>
  );
}

export function useMatchModal(): MatchModalContextValue {
  return useContext(MatchModalContext);
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 20 },
  card: { width: "100%", maxWidth: 420, padding: 26, alignItems: "center", gap: 16 },
  avatars: { flexDirection: "row", alignItems: "center", marginVertical: 8 },
  overlap: { marginLeft: -18 },
  photoRing: { width: 96, height: 96, borderRadius: 48, borderWidth: 2.5, overflow: "hidden" },
  photo: { width: "100%", height: "100%" },
  fullWidth: { alignSelf: "stretch" }
});
