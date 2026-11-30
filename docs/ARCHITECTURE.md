# Architecture de Lueur

Ce document décrit l'organisation du code pour que développeurs et agents puissent faire évoluer
l'application sans casser ses frontières.

## 1. Vue d'ensemble

```text
 Expo app (iOS / Android / web)
   │  REST JSON (Bearer JWT)          WebSocket (ticket à usage unique)
   ▼                                   ▼
 API Go (Gin) ── features ── platform ──► PostgreSQL (pgxpool unique)
                                        └► stockage photos (disque local)
```

Un seul serveur HTTP (Gin), un seul pool de connexions, aucune connexion par requête, aucun ORM.

## 2. Backend (`services/api`)

```text
cmd/api/main.go          composition : config → pool → migrations → stores → features → routes
cmd/seed/main.go         profils de démonstration
internal/platform/
  config/                variables d'environnement validées (APP_ENV, JWT_SECRET, SMTP…)
  db/                    connexion avec retry, migrations versionnées embarquées
  apperr/                erreurs métier typées (Invalid, NotFound, Conflict, Forbidden…)
  httpx/                 enveloppe d'erreur unique, pagination, validation d'UUID
  middleware/            en-têtes de sécurité, CORS, request-id, logs, auth JWT + session
  ratelimit/             token bucket en mémoire (par IP ou par membre)
  storage/               interface Store + implémentation disque (clés validées)
  imaging/               validation et réencodage des photos (EXIF supprimé, orientation)
  media/                 URL signées HMAC pour servir les photos
  mailer/                SMTP ou journalisation en développement
  realtime/              hub WebSocket, tickets, handler
  logger/                logs JSON avec masquage des secrets
internal/features/
  auth/                  inscription, connexion, refresh, logout, récupération, suppression de compte
  profiles/              profil, préférences, intérêts, position approximative, hydratation des profils publics
  photos/                upload, remplacement, ordre, suppression, service des fichiers
  discovery/             flux de découverte, ranker, swipes, création des matchs, likes reçus
  chat/                  conversations (= matchs), messages, lu/non lu, effacement, annulation
  notifications/         notifications in-app (créées par le serveur uniquement)
  safety/                blocages et signalements
```

### Règles

- `handler → service → repository` : le handler lie la requête et traduit les erreurs, le service porte
  les règles métier et l'autorisation, le repository contient tout le SQL.
- Les services renvoient des `apperr.Error` ; `httpx.Fail` les convertit en statut HTTP et
  `{"error","code"}`. Toute autre erreur devient un `500` générique (journalisé, jamais exposé).
- Les dépendances entre features passent par de petites interfaces (`discovery.Notifier`,
  `realtime.Publisher`, `auth.AccountHooks`) ; `profiles.Service.PublicProfiles` est le seul point
  d'hydratation des profils publics (3 requêtes quel que soit le nombre de profils : pas de N+1).

### Modèle de données

| Table | Rôle |
| --- | --- |
| `users`, `sessions`, `password_reset_codes` | Comptes, sessions (refresh token haché), codes de récupération hachés. |
| `profiles`, `preferences` | Profil public (coordonnées arrondies jamais exposées) et critères de recherche. |
| `interests`, `user_interests` | Catalogue d'intérêts (migration `002`) et choix des membres. |
| `photos` | 0–5 positions par membre, position 0 = photo principale. |
| `swipes` | Like ou pass, clé primaire `(swiper_id, target_id)`. |
| `matches`, `match_members`, `messages` | Match = conversation ; état lu/effacé par membre ; messages indexés `(match_id, created_at)`. |
| `blocks`, `reports` | Blocages bidirectionnels ; signalements conservés pour la modération. |
| `notifications` | Notifications in-app indexées `(user_id, created_at)` + index partiel non lues. |

### Matching

1. `POST /swipes` vérifie la compatibilité (préférences mutuelles, âges, visibilité, photo, blocages) ou
   l'existence d'un like reçu.
2. Transaction : verrou consultatif sur la paire → insertion/mise à jour du swipe → si like réciproque,
   insertion du match (`ON CONFLICT DO NOTHING`) et des deux `match_members`.
3. Après commit : notifications (`like` ou `match`) et événements temps réel `match.new`.

### Découverte

`Candidates` sélectionne au plus 200 profils compatibles non encore vus (avec pré-filtre géographique
indexé), le `Ranker` les classe, puis les N premiers sont hydratés. Remplacer `DefaultRanker` suffit pour
changer l'algorithme.

## 3. Frontend (`apps/mobile`)

- **Navigation** : pile racine conditionnelle — non connecté (bienvenue, connexion, inscription,
  récupération) → onboarding tant que `me.onboardingComplete` est faux → onglets (Découvrir, Likes, Matchs,
  Moi) + écrans empilés (chat, profil, réglages, signalement…) et modale de match.
- **Données** : TanStack Query pour tout l'état serveur (`lib/queryKeys.ts`), le client `api/client.ts`
  rafraîchit le jeton de façon transparente (une seule rotation concurrente) et signale l'expiration.
- **Temps réel** : `RealtimeProvider` maintient le WebSocket, applique les événements au cache (nouveau
  message inséré, conversations invalidées…) et se resynchronise à chaque reconnexion ; les écrans
  basculent sur un polling lent si la connexion tombe.
- **UI** : composants du dossier `ui/` uniquement, thème clair/sombre via `useTheme()`, dialogues et feuilles
  d'actions maison (fonctionnent aussi sur le web), libellés accessibles, steppers au lieu de sliders.
- **Aucun accès réseau depuis les composants** : tout passe par `api/endpoints.ts`.

## 4. Tests

- Go : tests unitaires par paquet ; tests d'intégration HTTP dans `cmd/api/main_integration_test.go`
  (base dédiée via `DATABASE_URL_TEST`, tronquée à chaque test).
- Client : tests Node des modules purs de `src/lib`.
- Bout en bout : `scripts/smoke-api.mjs` (HTTP) et `apps/mobile/e2e/run-e2e.mjs` (navigateur).
