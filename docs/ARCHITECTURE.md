# Architecture de Lueur

Ce document décrit l'organisation du code pour qu'un·e développeur·se (ou un agent) puisse faire évoluer l'application sans casser ses frontières.

## Vue d'ensemble

```text
Application Expo (iOS / Android / web)
  └─ src/api (client HTTP unique + WebSocket)
        │  REST JSON + WebSocket /ws
        ▼
API Go (Gin) ── PostgreSQL (pgxpool, pool unique)
        └─ storage.Local (photos, hors racine web)
```

## Backend (`services/api`)

```text
cmd/api/main.go          composition : config, pool, migrations, stockage, mailer, hub, routes, serveur HTTP
cmd/api/*_test.go        tests d'intégration HTTP + PostgreSQL de bout en bout
cmd/seed/                données de démonstration (dev uniquement)
internal/platform/       préoccupations transverses
  config/                variables d'environnement validées au démarrage
  db/                    connexion, migrations embarquées et tracées (schema_migrations)
  middleware/            JWT strict, rate limiting, en-têtes de sécurité, CORS, logs
  httpx/                 enveloppe d'erreur {error, code}, pagination, validation d'UUID
  storage/               interface Storage + implémentation disque
  urlsign/ media/        URLs de photos signées (HMAC) et construction des URLs
  mailer/                SMTP ou log (dev)
  realtime/              hub WebSocket en mémoire
  logger/                logs JSON expurgés
internal/features/       domaine (handler → service → repository)
  auth/                  comptes, sessions, récupération, mot de passe, suppression de compte
  profiles/              profil, préférences, confidentialité, localisation, intérêts, cartes publiques
  photos/                pipeline d'upload, ordre, remplacement, diffusion signée
  matching/              découverte (recommandation), swipes, matchs, annulation
  chat/                  conversations liées aux matchs, messages, lus, suppression locale
  notifications/         notifications in-app + événement temps réel
  safety/                blocages, signalements
```

Règles :

- Handlers fins : parsing, validation de forme, appel du service, mapping d'erreurs vers `httpx.Fail`.
- Règles métier dans les services (testables sans base grâce aux interfaces `Repository`, `Notifier`, `Publisher`…).
- SQL uniquement dans les repositories, toujours paramétré.
- Les dépendances entre features passent par de petites interfaces déclarées côté consommateur (ex. `matching.CardLoader` implémentée par `profiles.Service`).
- Un seul serveur HTTP (Gin) et un seul pool PostgreSQL.

### Flux clés

**Swipe et match** (`matching/repository.go#Swipe`) : transaction → verrou consultatif sur la paire → vérification d'éligibilité (profil visible, pas de blocage) → `INSERT … ON CONFLICT DO NOTHING` dans `swipes` (doublon = `409`) → si like réciproque, insertion du match (`UNIQUE (user_a_id, user_b_id)`) et de sa conversation → commit → notifications + événements temps réel aux deux membres.

**Découverte** (`matching/repository.go#candidatesSQL`) : filtres mutuels (genre recherché, tranche d'âge exprimée en bornes de date de naissance pour utiliser l'index, distance avec pré-filtre par boîte englobante puis haversine), au moins une photo, jamais swipé, pas de blocage ; classement : like déjà reçu, intérêts communs, activité récente. Les cartes sont ensuite chargées en une requête (`profiles.LoadCards`) : pas de N+1.

**Messagerie** : chaque accès vérifie l'appartenance via `chat.Repository.Access` (participant + match actif + pas de blocage), sinon `404`. Pagination par curseur `(created_at, id)`. « Lu » = `conversation_participants.last_read_at` (pas d'écriture par message). Suppression locale = `cleared_at` par participant.

**Temps réel** (`platform/realtime`) : `/ws`, authentification dans la première trame, événements `message`, `read`, `match`, `unmatch`, `notification`. Le client ne pousse rien sur le socket : toutes les écritures passent par REST.

## Frontend (`apps/mobile`)

```text
App.tsx                  SafeArea → Theme → Auth (+ QueryClient) → Navigation → Toasts
src/api/                 client.ts (seul point d'accès réseau, refresh auto), session.ts, endpoints.ts, realtime.ts, types.ts
src/state/               AuthProvider, queries.ts (clés + hooks React Query), RealtimeProvider (met à jour le cache), toast
src/navigation/          RootNavigator : (Welcome/Login/Register/Forgot) | Onboarding | Tabs + écrans empilés
src/screens/             écrans par domaine
src/components/          composants métier réutilisables (PhotoGrid, Pickers, ProfileView)
src/ui/                  design system sans logique métier
src/theme/               palettes claire/sombre, makeStyles/useTheme
src/lib/                 fonctions pures (validation, format, erreurs) + accès appareil (image, localisation)
```

Règles :

- Aucun écran n'appelle `fetch` ; tout passe par `src/api`.
- Les données serveur vivent dans React Query ; les événements temps réel mettent à jour ce cache (messages, accusés de lecture) ou l'invalident.
- Les messages d'erreur affichés viennent de `lib/errors.ts` (codes API → français).
- Les couleurs viennent du thème (`useTheme`) : jamais de couleur codée en dur hors palette, pour que le mode sombre reste cohérent.

## Évolutions prévues par la conception

- Recommandation : modifier uniquement `candidatesSQL` (ou le remplacer par un service de scoring) — l'API `/discover` ne change pas.
- Multi-instances : remplacer la diffusion de `realtime.Hub` par PostgreSQL `LISTEN/NOTIFY` ou Redis, et les buckets du rate limiter par un stockage partagé.
- Stockage objet : implémenter `storage.Storage` pour S3/GCS.
- Push mobile : brancher Expo Push / FCM / APNs dans `notifications.Service.Notify`.
- Modération : la table `reports` (statuts `open/reviewed/dismissed/actioned`) est prête pour une interface d'administration.
