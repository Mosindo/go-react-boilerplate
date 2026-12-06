import React from "react";
import { StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import type { ProfileCard } from "../../api/types";
import { useMyProfile } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { spacing } from "../../theme";
import { Header, ListRow, LoadingState, Screen, Section, Text } from "../../ui";
import { ProfileCardView } from "../discover/ProfileCardView";

type Nav = NativeStackNavigationProp<AppStackParamList>;

export function MeScreen() {
  const navigation = useNavigation<Nav>();
  const { data } = useMyProfile();
  const profile = data?.profile;
  if (!profile) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  const preview: ProfileCard = {
    userId: profile.userId,
    firstName: profile.firstName,
    age: profile.age,
    gender: profile.gender,
    bio: profile.bio,
    jobTitle: profile.jobTitle,
    city: profile.city,
    lookingFor: profile.lookingFor,
    distanceKm: null,
    interests: profile.interests,
    photos: profile.photos,
    isDemo: false
  };
  return (
    <Screen scroll contentStyle={styles.content}>
      <View style={styles.headerWrap}>
        <Header title="Mon profil" />
      </View>
      <View style={styles.preview}>
        <ProfileCardView profile={preview} />
      </View>
      <Text variant="caption" tone="subtle" center>
        Aperçu de votre profil tel que les autres le voient.
      </Text>
      <Section>
        <ListRow
          testID="me-edit"
          icon="create-outline"
          label="Modifier mon profil"
          onPress={() => navigation.navigate("EditProfile")}
        />
        <ListRow
          icon="images-outline"
          label="Mes photos"
          detail={`${profile.photos.length}/6`}
          onPress={() => navigation.navigate("Photos")}
        />
        <ListRow icon="options-outline" label="Préférences de rencontre" onPress={() => navigation.navigate("Preferences")} />
        <ListRow
          testID="me-settings"
          icon="settings-outline"
          label="Confidentialité et compte"
          onPress={() => navigation.navigate("Settings")}
          last
        />
      </Section>
      <Text variant="caption" tone="subtle" center>
        Lueur est entièrement gratuit : pas d’abonnement, pas de fonctionnalité payante.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { maxWidth: 560, width: "100%", alignSelf: "center" },
  headerWrap: { marginHorizontal: -spacing.lg, marginTop: -spacing.lg },
  preview: { height: 440 }
});
