# Lueur — Architecture

## 1. Vue d'ensemble

```text
Expo app (iOS / Android / Web)
   │  REST JSON (Bearer access token)          WebSocket (ticket 60 s)
   ▼                                              ▼
Go API (Gin) ── features ── platform ──► PostgreSQL ◄── LISTEN/NOTIFY (fan-out temps réel)
                                  └────► stockage photos (disque local, interface Storage)
```

Un seul serveur HTTP, un seul pool de connexions partagé, des migrations embarquées.

## 2. Backend (`services/api`)

- `cmd/api` : chargement de la config, connexion DB (avec retry), migrations, hub temps réel, serveur avec arrêt gracieux.
- `cmd/seed` : données de démonstration (refusé en production).
- `internal/app` : composition root (`app.New`) qui câble toutes les features ; réutilisé par les tests d'intégration.
- `internal/platform` : préoccupations transverses.
  - `config` : variables d'environnement validées.
  - `db` : pool pgx + migrations versionnées (`schema_migrations`, verrou consultatif).
  - `middleware` : `RequireUser` (JWT strict + session active), rate limiting, en-têtes de sécurité, CORS, logs.
  - `httpx` : forme d'erreur unique `{error, code}`, mapping erreurs métier → HTTP, validation des paramètres.
  - `authtoken` : émission / vérification des JWT (access et ticket temps réel).
  - `media` : URLs signées HMAC expirantes pour les photos.
  - `storage` : interface `Storage` + implémentation disque.
  - `imaging` : validation et ré-encodage des images.
  - `mailer` : SMTP, journal (dev) ou désactivé.
  - `realtime` : hub WebSocket, diffusion via `pg_notify`.
- `internal/features/<feature>` : `model.go`, `repository.go` (SQL uniquement), `service.go` (règles métier),
  `handler.go` (HTTP mince), `routes.go`.

| Feature | Responsabilité |
| --- | --- |
| `auth` | Inscription, connexion, sessions, reset, changement de mot de passe, suppression de compte |
| `profiles` | Profil, préférences, intérêts, position, confidentialité, cartes publiques (chargement groupé sans N+1) |
| `photos` | Upload, remplacement, ordre, suppression, service des médias signés |
| `discovery` | Éligibilité, classement (`ranking.go`), swipes, création atomique des matchs |
| `matches` | Liste des conversations, messages paginés, lecture, effacement local, annulation |
| `safety` | Blocages (ferment le match), signalements (bloquent aussi) |
| `notifications` | Notifications de match / message (regroupées), badges |

Les features communiquent par interfaces étroites injectées dans `app.New` (ex. `discovery.ProfileService`,
`discovery.MatchNotifier`, `matches.MessageNotifier`, `realtime.Publisher`).

## 3. Modèle de données

- `users` (e-mail unique normalisé, `is_demo`, `last_active_at`) — `sessions` (hash du refresh token) — `password_resets`.
- `profiles` (1:1, coordonnées arrondies) — `preferences` (1:1) — `interests` / `user_interests` — `photos` (position unique par utilisateur, différable pour réordonner).
- `swipes` (PK `(swiper_id, target_id)`, `like|pass`) — `matches` (paire ordonnée unique, `ended_at` pour l'annulation / le blocage).
- `conversations` (même id que le match) — `conversation_participants` (`last_read_at`, `cleared_at`) — `messages`.
- `blocks` — `reports` (conservés après suppression du compte, auteurs anonymisés).
- `notifications` (une notification « message » non lue maximum par conversation).

La fonction SQL `distance_km` (haversine) sert au filtrage et au classement, précédée d'un filtre par latitude.

## 4. Frontend (`apps/mobile/src`)

- `api/` : seul point d'accès réseau. `client.ts` ajoute le jeton, rafraîchit la session une seule fois en cas de
  401 (single-flight) et normalise les erreurs (`ApiError` avec `code`).
- `session/` : `SessionProvider` (état de connexion), `tokenStore` (SecureStore natif, mémoire sur le Web), `queryClient`.
- `realtime/` : connexion WebSocket avec reconnexion exponentielle ; les événements mettent à jour le cache React Query.
- `hooks/queries.ts` : clés et hooks de requêtes, helpers purs de cache (testés).
- `navigation/` : Auth → Onboarding (tant que l'utilisateur ne l'a pas terminé) → onglets (Découvrir, Messages,
  Activité, Profil) + écrans empilés (chat, profil détaillé, signalement, réglages…).
- `ui/` et `theme/` : design system thémé (clair / sombre), composants accessibles (rôles, libellés, `aria-checked`).

Les écrans n'appellent jamais `fetch` directement.

## 5. Ajouter une fonctionnalité

1. Migration `00N_*.sql` si nécessaire.
2. Dossier `internal/features/<nom>` avec les cinq fichiers.
3. Câblage dans `internal/app/app.go`.
4. Tests d'intégration dans `internal/app`.
5. Côté app : client dans `src/api`, hook dans `src/hooks`, écran dans `src/screens`.
