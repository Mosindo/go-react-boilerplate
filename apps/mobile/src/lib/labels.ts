import type { Gender, RelationshipGoal, ReportReason } from "../api/types";

export const genderLabels: Record<Gender, string> = {
  woman: "Femme",
  man: "Homme",
  nonbinary: "Non-binaire"
};

export const meetLabels: Record<Gender, string> = {
  woman: "Des femmes",
  man: "Des hommes",
  nonbinary: "Des personnes non-binaires"
};

export const goalLabels: Record<RelationshipGoal, string> = {
  long_term: "Relation sérieuse",
  short_term: "Rencontre légère",
  friendship: "Nouvelles amitiés",
  unsure: "Je verrai bien"
};

export const reportReasonLabels: Record<ReportReason, string> = {
  fake_profile: "Faux profil",
  inappropriate_content: "Contenu inapproprié",
  harassment: "Harcèlement ou propos insultants",
  spam: "Spam ou arnaque",
  underage: "Personne mineure",
  other: "Autre raison"
};

export const genders: Gender[] = ["woman", "man", "nonbinary"];
export const goals: RelationshipGoal[] = ["long_term", "short_term", "friendship", "unsure"];
export const reportReasons: ReportReason[] = ["fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"];
