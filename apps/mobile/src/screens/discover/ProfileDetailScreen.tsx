import React, { useState } from "react";
import {
  ScrollView,
  StyleSheet,
  useWindowDimensions,
  View,
  type NativeScrollEvent,
  type NativeSyntheticEvent
} from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage, isApiError } from "../../api/client";
import { swipe } from "../../api/matching";
import { fetchPublicProfile } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import { blockUser } from "../../api/safety";
import { useAuth } from "../../auth/AuthProvider";
import { useShowMatch } from "../../features/discover/MatchCenter";
import { swipedSet } from "../../features/discover/swiped";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import {
  Button,
  Chip,
  DemoBadge,
  Dialog,
  ErrorState,
  IconButton,
  LoadingState,
  RemoteImage,
  Screen,
  Text,
  useToast
} from "../../ui";
import { distanceLabel, genderLabels } from "../../utils/format";

export default function ProfileDetailScreen({ navigation, route }: AppScreenProps<"ProfileDetail">) {
  const { userId, profile: initial, fromDiscovery } = route.params;
  const { colors, radii } = useTheme();
  const { width } = useWindowDimensions();
  const photoWidth = Math.min(width, 560);
  const toast = useToast();
  const showMatch = useShowMatch();
  const queryClient = useQueryClient();
  const { user } = useAuth();
  const [photoIndex, setPhotoIndex] = useState(0);
  const [menu, setMenu] = useState(false);
  const [confirmBlock, setConfirmBlock] = useState(false);
  const [busy, setBusy] = useState(false);

  const query = useQuery({
    queryKey: queryKeys.profile(userId),
    queryFn: () => fetchPublicProfile(userId),
    initialData: initial,
    staleTime: initial ? 60_000 : 0
  });
  const profile = query.data;

  const act = async (action: "like" | "pass") => {
    if (!profile) return;
    setBusy(true);
    swipedSet(user?.id ?? "anonymous").add(profile.id);
    try {
      const result = await swipe(profile.id, action);
      navigation.goBack();
      if (result.matched && result.match) showMatch(result.match);
    } catch (error) {
      if (isApiError(error, "already_swiped")) {
        navigation.goBack();
      } else {
        toast.show(errorMessage(error), "error");
      }
    } finally {
      setBusy(false);
    }
  };

  const block = async () => {
    setBusy(true);
    try {
      await blockUser(userId);
      swipedSet(user?.id ?? "anonymous").add(userId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      toast.show(`${profile?.firstName ?? "Ce membre"} est bloqué·e.`, "success");
      navigation.popToTop();
    } catch (error) {
      toast.show(errorMessage(error), "error");
    } finally {
      setBusy(false);
      setConfirmBlock(false);
    }
  };

  if (!profile) {
    return (
      <Screen>
        {query.isError ? (
          <ErrorState
            message={errorMessage(query.error, "Ce profil n'est plus disponible.")}
            onRetry={() => void query.refetch()}
          />
        ) : (
          <LoadingState />
        )}
      </Screen>
    );
  }

  const onScroll = (e: NativeSyntheticEvent<NativeScrollEvent>) => {
    setPhotoIndex(Math.round(e.nativeEvent.contentOffset.x / photoWidth));
  };
  const distance = distanceLabel(profile.distanceKm);

  return (
    <Screen edges={["left", "right"]} contentStyle={styles.noPad}>
      <ScrollView contentContainerStyle={styles.scroll}>
        <View style={{ width: photoWidth, alignSelf: "center" }}>
          <ScrollView
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            onMomentumScrollEnd={onScroll}
            onScroll={onScroll}
            scrollEventThrottle={64}
          >
            {profile.photos.map((photo, i) => (
              <RemoteImage
                key={photo.id}
                uri={photo.url}
                style={{ width: photoWidth, height: photoWidth * 1.25 }}
                accessibilityLabel={`Photo ${i + 1} de ${profile.firstName}`}
              />
            ))}
          </ScrollView>
          {profile.photos.length > 1 ? (
            <View style={styles.dots}>
              {profile.photos.map((p, i) => (
                <View
                  key={p.id}
                  style={[styles.dot, { backgroundColor: i === photoIndex ? "#fff" : "rgba(255,255,255,0.45)" }]}
                />
              ))}
            </View>
          ) : null}
          <View style={styles.topActions}>
            <IconButton
              icon="chevron-down"
              label="Fermer"
              onPress={() => navigation.goBack()}
              color="#fff"
              background="rgba(0,0,0,0.35)"
            />
            {userId !== user?.id ? (
              <IconButton
                icon="ellipsis-horizontal"
                label="Plus d'options"
                onPress={() => setMenu(true)}
                color="#fff"
                background="rgba(0,0,0,0.35)"
              />
            ) : null}
          </View>
        </View>

        <View style={styles.body}>
          {profile.isDemo ? <DemoBadge /> : null}
          <Text variant="display">
            {profile.firstName}, {profile.age}
          </Text>
          <View style={styles.meta}>
            <Meta icon="person-outline" text={genderLabels[profile.gender]} />
            {profile.jobTitle ? <Meta icon="briefcase-outline" text={profile.jobTitle} /> : null}
            {profile.city || distance ? (
              <Meta icon="location-outline" text={[profile.city, distance].filter(Boolean).join(" · ")} />
            ) : null}
          </View>
          {profile.bio ? (
            <View
              style={[
                styles.section,
                { backgroundColor: colors.surface, borderRadius: radii.lg, borderColor: colors.border }
              ]}
            >
              <Text variant="caption" tone="muted" weight="600">
                À PROPOS
              </Text>
              <Text>{profile.bio}</Text>
            </View>
          ) : null}
          {profile.interests.length ? (
            <View style={styles.chips}>
              {profile.interests.map((i) => (
                <Chip key={i.id} label={i.label} />
              ))}
            </View>
          ) : null}
        </View>
      </ScrollView>

      {fromDiscovery ? (
        <View style={[styles.footer, { backgroundColor: colors.background, borderColor: colors.border }]}>
          <Button
            label="Passer"
            icon="close"
            variant="secondary"
            onPress={() => void act("pass")}
            disabled={busy}
            style={styles.flex}
          />
          <Button
            label="J'aime"
            icon="heart"
            onPress={() => void act("like")}
            loading={busy}
            style={styles.flex}
            testID="detail-like"
          />
        </View>
      ) : null}

      <Dialog visible={menu} title={profile.firstName} onClose={() => setMenu(false)}>
        <Button
          label="Signaler"
          icon="flag-outline"
          variant="secondary"
          onPress={() => {
            setMenu(false);
            navigation.navigate("Report", { userId, firstName: profile.firstName });
          }}
        />
        <Button
          label="Bloquer"
          icon="ban-outline"
          variant="danger"
          onPress={() => {
            setMenu(false);
            setConfirmBlock(true);
          }}
        />
      </Dialog>
      <Dialog
        visible={confirmBlock}
        title={`Bloquer ${profile.firstName} ?`}
        message="Vous ne vous verrez plus, votre éventuel match et votre conversation seront supprimés. Cette personne n'en sera pas informée."
        onClose={() => setConfirmBlock(false)}
      >
        <Button label="Bloquer" variant="danger" onPress={() => void block()} loading={busy} />
        <Button label="Annuler" variant="ghost" onPress={() => setConfirmBlock(false)} />
      </Dialog>
    </Screen>
  );
}

function Meta({ icon, text }: { icon: keyof typeof Ionicons.glyphMap; text: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.metaItem}>
      <Ionicons name={icon} size={16} color={colors.textMuted} />
      <Text tone="muted">{text}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  noPad: { paddingHorizontal: 0, paddingBottom: 0 },
  scroll: { paddingBottom: 32 },
  dots: { position: "absolute", top: 12, left: 0, right: 0, flexDirection: "row", justifyContent: "center", gap: 6 },
  dot: { width: 7, height: 7, borderRadius: 4 },
  topActions: {
    position: "absolute",
    top: 28,
    left: 12,
    right: 12,
    flexDirection: "row",
    justifyContent: "space-between"
  },
  body: { padding: 20, gap: 14, maxWidth: 560, width: "100%", alignSelf: "center" },
  meta: { gap: 6 },
  metaItem: { flexDirection: "row", alignItems: "center", gap: 8 },
  section: { padding: 16, gap: 6, borderWidth: 1 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 },
  footer: { flexDirection: "row", gap: 12, padding: 16, borderTopWidth: StyleSheet.hairlineWidth },
  flex: { flex: 1 }
});
