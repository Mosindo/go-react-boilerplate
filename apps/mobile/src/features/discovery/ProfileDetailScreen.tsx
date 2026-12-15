import React from "react";
import { Image, ScrollView, StyleSheet, View, useWindowDimensions } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage, mediaUrl } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queries";
import { Button, Chip, ChipGroup, ErrorState, Header, LoadingState, Screen, Text } from "../../components";
import { GENDER_LABELS, distanceLabel } from "../../domain/format";
import type { MainScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { useSafetyActions } from "./SafetyActions";
import { useSwipe } from "./useSwipe";

export function ProfileDetailScreen({ route, navigation }: MainScreenProps<"ProfileDetail">) {
  const { colors, radii, spacing } = useTheme();
  const { width } = useWindowDimensions();
  const swipe = useSwipe();
  const { userId, card: initial, fromDiscovery } = route.params;
  const query = useQuery({
    queryKey: queryKeys.card(userId),
    queryFn: () => profileApi.card(userId),
    initialData: initial,
    staleTime: initial ? 60_000 : 0
  });
  const card = query.data;
  const safety = useSafetyActions(card ? { userId: card.userId, firstName: card.firstName } : null, () => navigation.goBack());

  if (!card) {
    return (
      <Screen>
        <Header title="Profil" onBack={navigation.goBack} />
        {query.isError ? <ErrorState message={errorMessage(query.error)} /> : <LoadingState />}
      </Screen>
    );
  }

  const photoWidth = Math.min(width, 560) - spacing.lg * 2;
  const distance = distanceLabel(card.distanceKm);

  return (
    <Screen padded={false} testID="profile-detail">
      <View style={{ paddingHorizontal: spacing.lg }}>
        <Header title={`${card.firstName}, ${card.age}`} onBack={navigation.goBack} />
      </View>
      <ScrollView contentContainerStyle={{ paddingHorizontal: spacing.lg, paddingBottom: spacing.xxl }}>
        <View style={styles.contentWidth}>
          {card.photos.map((photo) => (
            <Image
              key={photo.id}
              source={{ uri: mediaUrl(photo.url) }}
              style={{
                width: photoWidth,
                height: photoWidth * 1.25,
                borderRadius: radii.lg,
                marginBottom: spacing.sm,
                backgroundColor: colors.surfaceMuted
              }}
              accessibilityLabel={`Photo de ${card.firstName}`}
            />
          ))}
          <View style={{ marginTop: spacing.sm }}>
            {card.isDemo ? (
              <Text variant="micro" color="accent" style={{ marginBottom: spacing.xs }}>
                Profil de démonstration
              </Text>
            ) : null}
            <Meta icon="person-outline" text={GENDER_LABELS[card.gender]} />
            {card.jobTitle ? <Meta icon="briefcase-outline" text={card.jobTitle} /> : null}
            {distance || card.city ? (
              <Meta icon="location-outline" text={[distance, card.city].filter(Boolean).join(" · ")} />
            ) : null}
          </View>
          {card.bio ? (
            <View style={{ marginTop: spacing.lg }}>
              <Text variant="micro" color="textMuted">
                À propos
              </Text>
              <Text style={{ marginTop: spacing.xs }}>{card.bio}</Text>
            </View>
          ) : null}
          {card.interests.length ? (
            <View style={{ marginTop: spacing.lg }}>
              <Text variant="micro" color="textMuted" style={{ marginBottom: spacing.xs }}>
                Centres d’intérêt
              </Text>
              <ChipGroup>
                {card.interests.map((i) => (
                  <Chip key={i.id} label={i.label} />
                ))}
              </ChipGroup>
            </View>
          ) : null}
          {fromDiscovery ? (
            <View style={[styles.row, { marginTop: spacing.xl }]}>
              <Button
                label="Passer"
                variant="secondary"
                icon="close"
                onPress={() => {
                  void swipe(card, "pass");
                  navigation.goBack();
                }}
                style={styles.flex}
              />
              <View style={{ width: spacing.sm }} />
              <Button
                label="J'aime"
                icon="heart"
                onPress={() => {
                  void swipe(card, "like");
                  navigation.goBack();
                }}
                style={styles.flex}
                testID="detail-like"
              />
            </View>
          ) : null}
          <View style={{ marginTop: spacing.xl }}>
            <Button
              label={`Bloquer ${card.firstName}`}
              variant="ghost"
              icon="ban-outline"
              onPress={safety.openBlock}
              testID="detail-block"
            />
            <Button
              label="Signaler ce profil"
              variant="ghost"
              icon="flag-outline"
              onPress={safety.openReport}
              testID="detail-report"
            />
          </View>
        </View>
      </ScrollView>
      {safety.dialog}
    </Screen>
  );
}

function Meta({ icon, text }: { icon: keyof typeof Ionicons.glyphMap; text: string }) {
  const { colors, spacing } = useTheme();
  return (
    <View style={[styles.row, { marginBottom: spacing.xxs }]}>
      <Ionicons name={icon} size={16} color={colors.textMuted} />
      <Text color="textMuted" style={{ marginLeft: spacing.xs }}>
        {text}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center" },
  flex: { flex: 1 },
  contentWidth: { width: "100%", maxWidth: 560, alignSelf: "center" }
});
