import React from "react";
import { View } from "react-native";
import type { ProfileCard } from "../../api/types";
import type { AppScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/profile";
import { Header, LoadingState, Screen } from "../../ui";
import { ProfileDetails } from "./ProfileDetails";

/** Shows the user's own profile exactly as other members see it. */
export default function ProfilePreviewScreen(_props: AppScreenProps<"ProfilePreview">) {
  const me = useMyProfile();
  const p = me.data?.profile;
  if (!me.data || !p) {
    return (
      <Screen>
        <Header back title="Aperçu" />
        <LoadingState />
      </Screen>
    );
  }
  const card: ProfileCard = {
    userId: "me",
    firstName: p.firstName,
    age: p.age,
    gender: p.gender,
    bio: p.bio,
    jobTitle: p.jobTitle,
    education: p.education,
    city: p.city,
    heightCm: p.heightCm,
    relationshipGoal: p.relationshipGoal,
    interests: p.interests,
    sharedInterests: 0,
    photos: me.data.photos,
    distanceKm: p.showDistance && p.hasLocation ? 1 : null,
    isDemo: false
  };
  return (
    <Screen scroll>
      <Header back title="Mon profil vu par les autres" />
      <View style={{ maxWidth: 560, width: "100%", alignSelf: "center" }}>
        <ProfileDetails card={card} />
      </View>
    </Screen>
  );
}
