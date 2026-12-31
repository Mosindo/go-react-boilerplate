import React from "react";
import { StyleSheet, View } from "react-native";
import { Screen, Text, TopBar } from "../../ui";

const sections: { title: string; items: string[] }[] = [
  {
    title: "Règles de bienveillance",
    items: [
      "Meetsme est réservé aux personnes de 18 ans et plus.",
      "Soyez vous-même : utilisez vos propres photos, votre vrai prénom et votre âge réel.",
      "Respectez chacun. Le harcèlement, les menaces, la haine et les discriminations sont interdits.",
      "Le consentement avant tout : n'envoyez pas de contenu sexuel ou choquant non sollicité, et acceptez un refus.",
      "Pas de demande d'argent, d'arnaque, de publicité ni de prostitution.",
      "Signalez tout comportement déplacé depuis le profil ou la conversation : c'est confidentiel."
    ]
  },
  {
    title: "En cas de non-respect",
    items: [
      "Un signalement bloque immédiatement la personne pour vous.",
      "Un profil signalé par plusieurs membres est retiré de la découverte le temps d'une vérification.",
      "Un modérateur peut lire les messages échangés entre l'auteur du signalement et la personne signalée.",
      "Il peut supprimer un compte qui enfreint ces règles et refuser que son email soit réutilisé.",
      "Annuler un match n'empêche pas d'être signalé : les matchs terminés restent accessibles 30 jours dans « Moi », « Anciens matchs »."
    ]
  },
  {
    title: "Vos données",
    items: [
      "Votre email et votre date de naissance ne sont jamais montrés : les autres voient seulement votre âge.",
      "Votre genre et les personnes que vous souhaitez rencontrer servent à vous proposer des profils compatibles.",
      "Votre position est facultative, arrondie à environ 1 km, et supprimable à tout moment. Les autres voient au plus une distance approximative.",
      "Les métadonnées de vos photos, dont le lieu de prise de vue, sont effacées à l'envoi.",
      "Si vous activez les notifications du téléphone, elles passent par les services d'Expo, d'Apple ou de Google, sans aucun nom ni contenu de message.",
      "Supprimer votre compte efface votre profil, vos photos, vos likes, vos matchs et vos messages. Les signalements sont conservés sans votre identité.",
      "Si un compte est banni, seule une empreinte de son email est conservée."
    ]
  },
  {
    title: "Rencontrer en sécurité",
    items: [
      "Gardez vos coordonnées, votre adresse et vos informations bancaires pour vous.",
      "Pour un premier rendez-vous, choisissez un lieu public et prévenez un proche."
    ]
  }
];

/** Community rules and data practices, reachable before and after sign-up. */
export default function GuidelinesScreen() {
  return (
    <Screen scroll testID="guidelines-screen">
      <TopBar back title="Règles et données" />
      <View style={styles.body}>
        {sections.map((section) => (
          <View key={section.title} style={styles.section}>
            <Text variant="heading" accessibilityRole="header">
              {section.title}
            </Text>
            {section.items.map((item) => (
              <View key={item} style={styles.item}>
                <Text tone="primary">•</Text>
                <Text style={styles.itemText}>{item}</Text>
              </View>
            ))}
          </View>
        ))}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: 24, paddingBottom: 16 },
  section: { gap: 10 },
  item: { flexDirection: "row", gap: 10 },
  itemText: { flex: 1 }
});
