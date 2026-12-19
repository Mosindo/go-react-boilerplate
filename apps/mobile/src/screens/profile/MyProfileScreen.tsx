import React from "react";
import { StyleSheet, View } from "react-native";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/errors";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { ProfileDetails } from "../../components/ProfileDetails";
import { useMyProfile } from "../../hooks/queries";
import type { MainStackParamList, TabParamList } from "../../navigation/types";
import { radii, spacing } from "../../theme";
import { ErrorState, Header, IconButton, ListRow, ListSection, Loading, Screen } from "../../ui";

type Props = CompositeScreenProps<BottomTabScreenProps<TabParamList, "Me">, NativeStackScreenProps<MainStackParamList>>;

export default function MyProfileScreen({ navigation }: Props) {
  const profile = useMyProfile();
  const header = (
    <Header
      large
      title="Profil"
      right={<IconButton icon="settings-outline" label="Réglages" onPress={() => navigation.navigate("Settings")} />}
    />
  );
  if (profile.isPending) {
    return (
      <Screen header={header}>
        <Loading />
      </Screen>
    );
  }
  if (profile.isError) {
    return (
      <Screen header={header}>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />
      </Screen>
    );
  }
  const p = profile.data;
  return (
    <Screen scroll header={header} testID="my-profile-screen">
      <View style={styles.body}>
        <PhotoCarousel photos={p.photos} name={p.firstName} style={styles.photo} />
        <ProfileDetails
          firstName={p.firstName}
          age={p.age}
          jobTitle={p.jobTitle}
          city={p.city}
          bio={p.bio}
          interests={p.interests}
        />
        <ListSection title="Mon profil">
          <ListRow
            icon="create-outline"
            title="Modifier mes informations"
            onPress={() => navigation.navigate("EditProfile")}
            testID="edit-profile"
          />
          <ListRow
            icon="images-outline"
            title="Mes photos"
            subtitle={`${p.photos.length}/6`}
            onPress={() => navigation.navigate("Photos")}
          />
          <ListRow
            icon="options-outline"
            title="Préférences de rencontre"
            onPress={() => navigation.navigate("Preferences")}
          />
        </ListSection>
        {!p.settings.discoverable ? (
          <ListSection>
            <ListRow
              icon="eye-off-outline"
              title="Votre profil est masqué"
              subtitle="Réactivez-le dans les réglages pour être découvert·e."
              onPress={() => navigation.navigate("Settings")}
            />
          </ListSection>
        ) : null}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.xl },
  photo: { width: "100%", aspectRatio: 4 / 5, borderRadius: radii.xl, maxHeight: 520 }
});
