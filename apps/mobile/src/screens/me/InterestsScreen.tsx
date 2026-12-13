import { useNavigation } from "@react-navigation/native";
import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { InterestPicker } from "../../components/InterestPicker";
import { useInterests, useOwnProfile, useSetProfile } from "../../hooks/queries";
import { Button, LoadingState, Screen, Text, TopBar, showToast } from "../../ui";

export default function InterestsScreen() {
  const navigation = useNavigation();
  const profile = useOwnProfile();
  const catalog = useInterests();
  const setProfile = useSetProfile();
  const [selected, setSelected] = useState<string[] | null>(null);
  const [saving, setSaving] = useState(false);
  const current = selected ?? profile.data?.interests.map((i) => i.slug) ?? [];

  const save = async () => {
    setSaving(true);
    try {
      setProfile(await profileApi.updateInterests(current));
      showToast("Centres d'intérêt enregistrés.", "success");
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setSaving(false);
    }
  };

  return (
    <Screen scroll footer={<Button label="Enregistrer" onPress={save} loading={saving} size="lg" />}>
      <TopBar back title="Centres d'intérêt" />
      {catalog.data && profile.data ? (
        <View style={styles.body}>
          <Text tone="muted">Les intérêts en commun remontent les profils compatibles dans votre découverte.</Text>
          <InterestPicker catalog={catalog.data} selected={current} onChange={setSelected} />
        </View>
      ) : (
        <LoadingState />
      )}
    </Screen>
  );
}

const styles = StyleSheet.create({ body: { gap: 16, paddingBottom: 16 } });
