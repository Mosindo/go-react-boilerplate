import React, { useState } from "react";
import { ScrollView, StyleSheet, View, useWindowDimensions, type NativeScrollEvent, type NativeSyntheticEvent } from "react-native";
import { Image } from "expo-image";
import { mediaUrl } from "../../api/config";
import type { Interest, ProfileCard } from "../../api/types";
import { formatDistance, formatHeight } from "../../lib/format";
import { genderLabels, goalLabels } from "../../lib/labels";
import { useTheme } from "../../theme";
import { Chip, ChipRow, Icon, SectionTitle, Text, type IconName } from "../../ui";

function Fact({ icon, label }: { icon: IconName; label: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.fact}>
      <Icon name={icon} size={18} color={colors.textMuted} />
      <Text tone="muted">{label}</Text>
    </View>
  );
}

/** Read-only full profile: photo carousel, essentials, bio and interests. */
export function ProfileDetails({ card, myInterests = [] }: { card: ProfileCard; myInterests?: Interest[] }) {
  const { width } = useWindowDimensions();
  const { colors, radii, spacing } = useTheme();
  const photoWidth = Math.min(width, 560) - spacing.lg * 2;
  const [index, setIndex] = useState(0);
  const mine = new Set(myInterests.map((i) => i.id));
  const distance = formatDistance(card.distanceKm);
  const height = formatHeight(card.heightCm);

  const onScroll = (e: NativeSyntheticEvent<NativeScrollEvent>) => {
    setIndex(Math.round(e.nativeEvent.contentOffset.x / photoWidth));
  };

  return (
    <View style={{ gap: spacing.md }}>
      <View style={{ borderRadius: radii.xl, overflow: "hidden", backgroundColor: colors.surfaceMuted }}>
        <ScrollView horizontal pagingEnabled showsHorizontalScrollIndicator={false} onMomentumScrollEnd={onScroll} onScroll={onScroll} scrollEventThrottle={64}>
          {card.photos.map((p, i) => (
            <Image
              key={p.id}
              source={{ uri: mediaUrl(p.url) }}
              style={{ width: photoWidth, aspectRatio: 4 / 5 }}
              contentFit="cover"
              transition={120}
              accessibilityLabel={`Photo ${i + 1} sur ${card.photos.length} de ${card.firstName}`}
            />
          ))}
        </ScrollView>
        {card.photos.length > 1 ? (
          <View style={styles.dots} pointerEvents="none">
            {card.photos.map((p, i) => (
              <View key={p.id} style={[styles.dot, { backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.45)" }]} />
            ))}
          </View>
        ) : null}
      </View>

      <View style={{ gap: 4 }}>
        <Text variant="title">
          {card.firstName}, {card.age}
        </Text>
        {card.isDemo ? (
          <Text variant="caption" tone="gold" weight="700">
            Profil de démonstration (données fictives)
          </Text>
        ) : null}
      </View>

      <View style={{ gap: 8 }}>
        {distance ? <Fact icon="location-outline" label={distance} /> : null}
        {card.city ? <Fact icon="home-outline" label={card.city} /> : null}
        {card.jobTitle ? <Fact icon="briefcase-outline" label={card.jobTitle} /> : null}
        {card.education ? <Fact icon="school-outline" label={card.education} /> : null}
        {height ? <Fact icon="resize-outline" label={height} /> : null}
        <Fact icon="person-outline" label={genderLabels[card.gender]} />
        {card.relationshipGoal ? <Fact icon="heart-circle-outline" label={goalLabels[card.relationshipGoal]} /> : null}
      </View>

      {card.bio ? (
        <View>
          <SectionTitle>À propos</SectionTitle>
          <Text>{card.bio}</Text>
        </View>
      ) : null}

      {card.interests.length > 0 ? (
        <View>
          <SectionTitle>Centres d’intérêt</SectionTitle>
          <ChipRow>
            {card.interests.map((i) => (
              <Chip key={i.id} label={i.label} highlight={mine.has(i.id)} icon={mine.has(i.id) ? "sparkles" : undefined} />
            ))}
          </ChipRow>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  fact: { flexDirection: "row", alignItems: "center", gap: 10 },
  dots: { position: "absolute", bottom: 12, left: 0, right: 0, flexDirection: "row", justifyContent: "center", gap: 6 },
  dot: { width: 7, height: 7, borderRadius: 4 }
});
