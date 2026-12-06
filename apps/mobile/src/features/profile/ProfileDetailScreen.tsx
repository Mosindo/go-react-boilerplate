import React, { useState } from "react";
import { ScrollView, StyleSheet, View, useWindowDimensions } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import type { ProfileCard } from "../../api/types";
import { useProfileView } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Chip, ErrorState, IconButton, LoadingState, Photo, Screen, Text } from "../../ui";
import { formatDistance } from "../../utils/format";
import { genderLabel, lookingForLabel } from "../../utils/labels";
import { emitDiscoverSwipe } from "../discover/events";
import { ReportSheet } from "../safety/ReportSheet";
import { useSafetyActions } from "../safety/useSafetyActions";

type Props = NativeStackScreenProps<AppStackParamList, "ProfileDetail">;

export function ProfileDetailScreen({ route, navigation }: Props) {
  const { userId, fromDiscover } = route.params;
  const query = useProfileView(userId);

  if (query.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (query.isError || !query.data) {
    return (
      <Screen>
        <View style={styles.topBar}>
          <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        </View>
        <ErrorState message={errorMessage(query.error, "Ce profil n'est plus disponible.")} />
      </Screen>
    );
  }
  return <ProfileDetail profile={query.data} fromDiscover={!!fromDiscover} onClose={() => navigation.goBack()} />;
}

function ProfileDetail({ profile, fromDiscover, onClose }: { profile: ProfileCard; fromDiscover: boolean; onClose: () => void }) {
  const { colors } = useTheme();
  const { width } = useWindowDimensions();
  const [photoIndex, setPhotoIndex] = useState(0);
  const safety = useSafetyActions(profile, onClose);
  const photoWidth = Math.min(width, 640);
  const distance = formatDistance(profile.distanceKm);

  return (
    <Screen edges={["left", "right"]}>
      <ScrollView contentContainerStyle={styles.scroll}>
        <View style={{ width: photoWidth, height: photoWidth * 1.2, alignSelf: "center" }}>
          <ScrollView
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            onMomentumScrollEnd={(e) => setPhotoIndex(Math.round(e.nativeEvent.contentOffset.x / photoWidth))}
          >
            {profile.photos.map((photo, i) => (
              <Photo
                key={photo.id}
                url={photo.url}
                accessibilityLabel={`Photo ${i + 1} de ${profile.firstName}`}
                style={{ width: photoWidth, height: photoWidth * 1.2 }}
              />
            ))}
          </ScrollView>
          <View style={styles.dots}>
            {profile.photos.map((p, i) => (
              <View key={p.id} style={[styles.dot, { backgroundColor: i === photoIndex ? "#FFF" : "rgba(255,255,255,0.4)" }]} />
            ))}
          </View>
          <IconButton
            icon="chevron-down"
            label="Fermer"
            onPress={onClose}
            style={styles.close}
            background="rgba(0,0,0,0.45)"
            color="#FFF"
          />
        </View>

        <View style={styles.body}>
          <View style={styles.nameRow}>
            <Text variant="title">
              {profile.firstName}, {profile.age}
            </Text>
            {profile.isDemo ? <Chip label="Profil de démonstration" /> : null}
          </View>
          <View style={styles.facts}>
            <Fact icon="person-outline" text={genderLabel(profile.gender)} />
            {profile.jobTitle ? <Fact icon="briefcase-outline" text={profile.jobTitle} /> : null}
            {profile.city ? <Fact icon="home-outline" text={profile.city} /> : null}
            {distance ? <Fact icon="location-outline" text={distance} /> : null}
            <Fact icon="heart-outline" text={lookingForLabel(profile.lookingFor)} />
          </View>

          {profile.bio ? (
            <View style={[styles.block, { backgroundColor: colors.surface, borderColor: colors.border }]}>
              <Text variant="label" tone="muted">
                À propos
              </Text>
              <Text>{profile.bio}</Text>
            </View>
          ) : null}

          {profile.interests.length > 0 ? (
            <View style={[styles.block, { backgroundColor: colors.surface, borderColor: colors.border }]}>
              <Text variant="label" tone="muted">
                Centres d’intérêt
              </Text>
              <View style={styles.chips}>
                {profile.interests.map((i) => (
                  <Chip key={i.slug} label={i.label} />
                ))}
              </View>
            </View>
          ) : null}

          <View style={styles.safety}>
            <Button
              label={`Signaler ${profile.firstName}`}
              variant="ghost"
              icon="flag-outline"
              onPress={safety.openReport}
              compact
            />
            <Button label={`Bloquer ${profile.firstName}`} variant="ghost" icon="ban-outline" onPress={safety.block} compact />
          </View>
        </View>
      </ScrollView>

      {fromDiscover ? (
        <View style={[styles.footer, { backgroundColor: colors.scrim }]}>
          <IconButton
            icon="close"
            label="Passer"
            size={60}
            color={colors.pass}
            onPress={() => {
              emitDiscoverSwipe(profile, "pass");
              onClose();
            }}
          />
          <IconButton
            icon="heart"
            label="J'aime"
            size={60}
            color={colors.onPrimary}
            background={colors.like}
            onPress={() => {
              emitDiscoverSwipe(profile, "like");
              onClose();
            }}
          />
        </View>
      ) : null}

      <ReportSheet
        userId={safety.reportOpen ? profile.userId : null}
        firstName={profile.firstName}
        onClose={safety.closeReport}
        onReported={safety.onReported}
      />
    </Screen>
  );
}

function Fact({ icon, text }: { icon: React.ComponentProps<typeof Ionicons>["name"]; text: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.fact}>
      <Ionicons name={icon} size={16} color={colors.textMuted} />
      <Text tone="muted">{text}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  topBar: { padding: spacing.md },
  scroll: { paddingBottom: 140 },
  dots: { position: "absolute", top: 50, left: spacing.md, right: spacing.md, flexDirection: "row", gap: 4 },
  dot: { flex: 1, height: 3, borderRadius: 2 },
  close: { position: "absolute", top: 64, right: spacing.md },
  body: { padding: spacing.lg, gap: spacing.md, maxWidth: 640, width: "100%", alignSelf: "center" },
  nameRow: { flexDirection: "row", alignItems: "center", flexWrap: "wrap", gap: spacing.sm },
  facts: { gap: spacing.xs },
  fact: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  block: { borderRadius: radii.lg, borderWidth: 1, padding: spacing.md, gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  safety: { flexDirection: "row", flexWrap: "wrap", justifyContent: "center", gap: spacing.xs, marginTop: spacing.md },
  footer: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    flexDirection: "row",
    justifyContent: "center",
    gap: spacing.xxl,
    paddingTop: spacing.md,
    paddingBottom: spacing.xl
  }
});
