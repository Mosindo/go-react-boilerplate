# Architecture

Ce document décrit l'organisation de Lueur et les règles qui la gardent maintenable.

## Vue d'ensemble

```text
 App Expo (iOS / Android / web)
   │  REST JSON (Bearer access token, refresh automatique)
   │  WebSocket /realtime (événements)
   ▼
 API Go (Gin, un seul serveur HTTP)
   ├─ platform/   config · db (pool unique + migrations) · middleware · httpx · ratelimit
   │              storage (+ URLs signées) · realtime (hub) · mailer · geo · logger
   └─ features/   auth · profiles · photos · matching · chat · safety · notifications · realtime
   ▼
 PostgreSQL 16            Stockage de fichiers (disque local, interface Store)
```

## Backend

### Règles

- `handler → service → repository` : les handlers lisent/valident la requête et traduisent les erreurs en
  réponses (`httpx.Fail`), les services portent les règles métier, les repositories contiennent **tout** le SQL.
- Pas d'ORM, pas de magie : requêtes explicites, transactions explicites.
- Un seul pool `pgxpool` partagé, injecté au démarrage (`cmd/api/main.go`, racine de composition).
- Les dépendances entre features passent par des types exportés et des interfaces, dans un seul sens :
  `matching → profiles, notifications` ; `safety → matching` (fin de match transactionnelle) ;
  `chat → profiles` (calcul d'âge). Aucun cycle.
- Le temps réel est découplé : les services publient via `realtime.Publisher` ; le hub en mémoire est une
  implémentation remplaçable.

### Modules

| Feature | Responsabilité |
| --- | --- |
| `auth` | Comptes, sessions (refresh tournant, révocation), récupération par code, suppression de compte, validation de session pour le middleware |
| `profiles` | Profil, préférences, position arrondie, confidentialité, catalogue d'intérêts, cartes publiques (hydratation en 3 requêtes quel que soit le nombre de profils) |
| `photos` | Upload multipart, assainissement d'image, ordre/remplacement/suppression, service des URLs signées |
| `matching` | Requête d'éligibilité mutuelle (`candidateSQL`), `Ranker`, swipes, création atomique des matchs, unmatch |
| `chat` | Conversations liées aux matchs, messages paginés par curseur, accusés de lecture, effacement local |
| `safety` | Blocages, signalements, mise en revue automatique |
| `notifications` | Création interne uniquement (`Notify`), lecture, badges |
| `realtime` | Endpoint WebSocket (auth par premier message, ping/pong, revalidation périodique) |

### Matching

1. `GET /discovery` exécute `candidateSQL` : profils complets, visibles, actifs, non bloqués, jamais swipés,
   compatibles **dans les deux sens** (genre, âge, distance ≤ min des deux distances max), avec pré-filtre
   indexé sur la latitude. Limité à 100 candidats.
2. `ScoreRanker` ordonne (a liké l'utilisateur, intérêts communs, activité récente, proximité) ; les N premiers
   sont hydratés.
3. `POST /swipes` : verrou consultatif sur la paire, refus si déjà swipé, revalidation de l'éligibilité avec la
   même requête, insertion, et si le like est réciproque création du match + conversation + participants dans la
   même transaction. Notifications et événements temps réel sont envoyés après commit.

### Chat

- Une conversation par match. L'accès est autorisé par la présence d'une ligne `conversation_participants`
  **et** un match actif ; la conversation est supprimée à l'unmatch ou au blocage.
- Messages paginés du plus récent au plus ancien avec un curseur opaque `(created_at, id)`.
- Lu/non-lu : `last_read_at` par participant ; un message est lu si `created_at ≤ last_read_at` du destinataire.
- Effacement local : `cleared_at` masque l'historique antérieur pour un seul participant.

### Migrations

Fichiers SQL embarqués (`internal/platform/db/migrations`), appliqués dans l'ordre, une fois chacun, chacun
dans sa transaction avec un verrou consultatif ; l'historique est dans `schema_migrations`.

## Client

- `src/api/client.ts` est le **seul** endroit qui fait du réseau : ajout du token, refresh unique partagé
  (single-flight) sur 401 puis rejeu, erreurs typées `ApiError { status, code }`.
- `src/auth/AuthProvider.tsx` possède la session (stockée dans le trousseau via expo-secure-store ;
  `sessionStorage` sur le web).
- `src/realtime/RealtimeProvider.tsx` maintient la connexion WebSocket (backoff, reconnexion au retour au
  premier plan, refresh sur code 4401) et met à jour le cache React Query ; les écrans s'abonnent aux événements
  via `useRealtimeEvent`. Hors connexion, les requêtes basculent en polling.
- Navigation : pile d'authentification → onboarding (tant que `profileComplete` est faux) → application
  (onglets Découvrir, Matchs, Activité, Profil + écrans empilés).
- `features/` regroupe la logique réutilisable (formulaires de profil, gestion des photos, deck de swipe,
  centre des matchs) ; `screens/` assemble ; `ui/` et `theme/` portent l'identité visuelle.

## Tests

- Go : unitaires par package ; intégration dans `cmd/api` sur une vraie base (schéma réinitialisé une fois par
  exécution, scénarios isolés géographiquement), ignorés proprement sans `DATABASE_URL_TEST`.
- Client : Jest pour la logique pure ; E2E API (`e2e/api-flow.js`) et navigateur (`e2e/web-flow.js`, Playwright).
