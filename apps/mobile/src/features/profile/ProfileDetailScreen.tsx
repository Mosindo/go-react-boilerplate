import React, { useState } from "react";
import { ScrollView, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQuery } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { viewProfile } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import { formatDistance } from "../../lib/format";
import { genderLabel, goalOptions } from "../../lib/labels";
import type { RootScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Chip, ErrorState, IconButton, LoadingState, Photo, Screen, Text } from "../../ui";
import { SafetyDialogs } from "../safety/SafetyDialogs";

export function ProfileDetailScreen({ navigation, route }: RootScreenProps<"ProfileDetail">) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const { userId } = route.params;
  const me = useMyProfile();
  const [dialog, setDialog] = useState<"report" | "block" | null>(null);
  const query = useQuery({ queryKey: queryKeys.profile(userId), queryFn: () => viewProfile(userId) });

  if (query.isLoading) {
    return <LoadingState />;
  }
  if (query.error || !query.data) {
    return (
      <Screen>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} style={styles.back} />
        <ErrorState
          message={query.error ? errorMessage(query.error) : "Profil indisponible."}
          onRetry={() => void query.refetch()}
        />
      </Screen>
    );
  }

  const p = query.data;
  const mine = new Set(me.data?.profile?.interests.map((i) => i.slug) ?? []);
  const goal = goalOptions.find((g) => g.value === p.relationshipGoal);
  const distance = formatDistance(p.distanceKm);
  const facts: { icon: keyof typeof Ionicons.glyphMap; label: string }[] = [
    { icon: "person-outline", label: genderLabel(p.gender) },
    ...(p.occupation ? [{ icon: "briefcase-outline" as const, label: p.occupation }] : []),
    ...(p.city ? [{ icon: "home-outline" as const, label: p.city }] : []),
    ...(distance ? [{ icon: "location-outline" as const, label: distance }] : []),
    ...(goal ? [{ icon: "heart-outline" as const, label: goal.label }] : [])
  ];

  return (
    <Screen edges={["top"]} testID="profile-detail">
      <ScrollView contentContainerStyle={styles.content}>
        <View style={styles.topBar}>
          <IconButton background="surface" icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        </View>
        <Photo
          accessibilityLabel={`Photo principale de ${p.firstName}`}
          priority="high"
          style={styles.hero}
          url={p.photos[0]?.url}
        />
        <View style={styles.section}>
          <Text variant="display">
            {p.firstName}, {p.age}
          </Text>
          <View style={styles.facts}>
            {facts.map((f) => (
              <View key={f.label} style={styles.fact}>
                <Ionicons color={theme.colors.textMuted} name={f.icon} size={16} />
                <Text color="textMuted">{f.label}</Text>
              </View>
            ))}
          </View>
        </View>
        {p.bio ? (
          <View style={styles.section}>
            <Text color="textMuted" variant="overline">
              À propos
            </Text>
            <Text>{p.bio}</Text>
          </View>
        ) : null}
        {p.interests.length > 0 ? (
          <View style={styles.section}>
            <Text color="textMuted" variant="overline">
              Centres d’intérêt
            </Text>
            <View style={styles.chips}>
              {p.interests.map((i) => (
                <Chip highlighted={mine.has(i.slug)} key={i.slug} label={i.label} />
              ))}
            </View>
          </View>
        ) : null}
        {p.photos.slice(1).map((photo) => (
          <Photo key={photo.id} style={styles.photo} url={photo.url} />
        ))}
        <View style={styles.safety}>
          <Button
            icon="flag-outline"
            label={`Signaler ${p.firstName}`}
            onPress={() => setDialog("report")}
            testID="profile-report"
            variant="secondary"
          />
          <Button
            icon="ban-outline"
            label={`Bloquer ${p.firstName}`}
            onPress={() => setDialog("block")}
            testID="profile-block"
            variant="danger"
          />
        </View>
      </ScrollView>
      <SafetyDialogs
        firstName={p.firstName}
        mode={dialog}
        onClose={() => setDialog(null)}
        onDone={() => {
          setDialog(null);
          navigation.navigate("Main", { screen: "Discover" });
        }}
        userId={p.userId}
      />
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    content: {
      padding: t.spacing.md,
      gap: t.spacing.md,
      paddingBottom: t.spacing.xxl,
      width: "100%",
      maxWidth: 640,
      alignSelf: "center"
    },
    topBar: { flexDirection: "row" },
    back: { margin: t.spacing.md },
    hero: { width: "100%", aspectRatio: 3 / 4, borderRadius: t.radius.xl },
    photo: { width: "100%", aspectRatio: 3 / 4, borderRadius: t.radius.lg },
    section: { gap: t.spacing.xs, paddingHorizontal: t.spacing.xxs },
    facts: { flexDirection: "row", flexWrap: "wrap", gap: t.spacing.sm },
    fact: { flexDirection: "row", alignItems: "center", gap: 4 },
    chips: { flexDirection: "row", flexWrap: "wrap", gap: t.spacing.xs },
    safety: { gap: t.spacing.xs, marginTop: t.spacing.md }
  });
