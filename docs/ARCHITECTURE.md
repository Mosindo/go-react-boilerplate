# Architecture de Lueur

## Vue d'ensemble

```text
 Client Expo (iOS / Android / web)
   screens ─▶ state (React Query, session, realtime) ─▶ src/api (seul accès réseau)
                                    │ HTTPS (REST JSON)          │ WebSocket /realtime
                                    ▼                            ▼
 API Go (un seul serveur Gin)
   middleware : sécurité, CORS, request-id, logs, limite de corps, rate limiting, RequireUser (JWT)
   features   : handler ─▶ service ─▶ repository ─▶ PostgreSQL (pgxpool partagé)
   platform   : config · db/migrations · authtoken · httpx · errors · storage · realtime · geo · mailer · logger
```

## Backend

### Platform

| Package | Rôle |
| --- | --- |
| `config` | Chargement et validation des variables d'environnement (secret JWT fort, SMTP obligatoire en production). |
| `db` | Pool unique, connexion avec retry, migrations embarquées versionnées (`schema_migrations`, verrou consultatif). |
| `authtoken` | Signature et vérification strictes des jetons d'accès : HMAC-SHA256 uniquement, `exp` obligatoire, `iss`/`aud` vérifiés, durée 15 min. |
| `middleware` | En-têtes de sécurité, CORS par liste blanche, journalisation, `RequireUser`, rate limiter (fenêtre fixe, par IP ou utilisateur). |
| `httpx` | Réponses d'erreur homogènes, lecture d'identité, validation d'UUID, pagination par limite et curseur `(created_at, id)`. |
| `errors` | `AppError` (statut + code stable + message affichable) renvoyées par les services. |
| `storage` | Stockage disque privé (clés générées serveur, écriture atomique, permissions 0600) et signature HMAC des URLs média. |
| `realtime` | Hub en mémoire utilisateur → connexions ; interface `Publisher` utilisée par les features. |
| `geo` | Arrondi des coordonnées, haversine (Go et SQL), distance affichée approximative. |
| `mailer` | SMTP (STARTTLS) ou journalisation en développement. |

### Features

| Feature | Responsabilité |
| --- | --- |
| `auth` | Inscription, connexion (temps constant face aux emails inconnus), refresh à usage unique, logout, reset par code, suppression de compte. |
| `profiles` | Profil, préférences, centres d'intérêt, localisation ; construction des profils publics (photos et intérêts chargés en lot : pas de N+1). |
| `photos` | Upload/remplacement/suppression/réordonnancement, traitement d'image, service des fichiers signés. |
| `matching` | Découverte (règles SQL + `Ranker`), like/pass, création atomique du match et de la conversation, annulation de match. |
| `chat` | Liste des conversations, messages paginés, envoi, lecture, masquage local. |
| `safety` | Blocages, signalements. |
| `notifications` | Création serveur, regroupement des notifications de message, lecture. |
| `realtime` | Point d'entrée WebSocket. |

Les dépendances entre features passent par des interfaces déclarées côté consommateur (`Notifier`, `PhotoResolver`,
`CardBuilder`, `Publisher`), câblées dans `cmd/api/app.go`.

## Modèle de données

```text
users 1─1 profiles            users 1─1 preferences          users 1─n photos (position 0..5, 0 = principale)
users n─n interests (user_interests)                         users 1─n sessions, password_reset_tokens
users ─▶ swipes ◀─ users      (PK swiper_id+target_id, action like|pass)
matches (user_a_id < user_b_id, UNIQUE) 1─1 conversations 1─n messages
conversations 1─n conversation_participants (last_read_at, cleared_at)
blocks (PK blocker_id+blocked_id)   reports (reporter/reported ON DELETE SET NULL, UNIQUE par paire)
notifications (match|message, une seule « message » non lue par conversation)
```

Index principaux : `users(email)`, `profiles(gender, birthdate)`, `profiles(latitude, longitude)`,
`photos(user_id, position)` unique différable, `swipes(target_id, swiper_id) WHERE like`, `matches(user_b_id)`,
`conversation_participants(conversation_id, user_id)` + `(user_id, conversation_id)`,
`messages(conversation_id, created_at DESC, id DESC)`, `notifications(user_id, created_at DESC, id DESC)`,
`blocks(blocked_id)`, `reports(status, created_at)`.

Suppression d'un compte : la ligne `users` est supprimée et la cascade efface profil, préférences, intérêts, photos,
sessions, swipes, matchs, conversations, messages, blocages et notifications ; les fichiers photo sont ensuite supprimés
du disque ; les signalements sont conservés anonymisés.

## Règles de visibilité et de matching

Une personne C est proposée à M si et seulement si (`eligibleSQL` dans `features/matching/repository.go`) :

1. C ≠ M, C est découvrable et possède au moins une photo ;
2. le genre de C est dans les attentes de M **et** celui de M dans les attentes de C ;
3. l'âge de C est dans la tranche de M **et** celui de M dans la tranche de C ;
4. aucun blocage dans un sens ou dans l'autre ;
5. M n'a pas encore répondu à C ;
6. si les deux ont une position : distance ≤ min(rayon de M, rayon de C).

Les points 1 à 4 sont revérifiés dans la transaction de chaque like/pass. Un match est créé quand le like inverse
existe ; la transaction prend `pg_advisory_xact_lock` sur la paire ordonnée, ce qui sérialise deux likes simultanés.

Un profil complet (`GET /profiles/:id`) est visible pour soi-même, pour un match, ou pour un profil découvrable,
toujours sauf blocage.

## Temps réel

1. Le client ouvre `GET /realtime` puis envoie `{"type":"auth","token":"<access token>"}` (10 s max).
2. Le serveur répond `{"type":"ready"}` puis pousse les événements de l'utilisateur ; ping toutes les 25 s.
3. À l'expiration du jeton, fermeture avec le code `4001` ; le client rafraîchit sa session et se reconnecte
   (backoff exponentiel sinon). Un client trop lent est déconnecté et se resynchronise via REST.
4. Côté client, `RealtimeProvider` applique les événements au cache React Query ; si la socket est coupée, les écrans
   de chat, de conversations et de notifications basculent en polling.

## Client

- `src/api` est l'unique couche réseau : `client.ts` (timeout, erreurs typées, refresh transparent mutualisé),
  `endpoints.ts`, `realtime.ts`, `session.ts` (Keychain/Keystore via SecureStore ; `sessionStorage` sur le web).
- `src/state` : `AuthProvider` (statut de session), hooks React Query, `RealtimeProvider`.
- `src/navigation/RootNavigator.tsx` : non connecté → pile d'authentification ; connecté et profil incomplet →
  onboarding (reprend à la première étape manquante) ; sinon onglets Découvrir / Matchs / Activité / Moi.
- `src/ui` : composants thémés (clair/sombre), accessibles (rôles, libellés, zones tactiles ≥ 44 px), dialogues de
  confirmation multiplateformes.
- `src/lib` : logique pure sans dépendance React Native, testée avec `node --test`.

## Ajouter une fonctionnalité

1. Migration `NNN_*.sql` (nouvelle, jamais modifier une migration publiée).
2. `internal/features/<nom>/` avec `model.go`, `repository.go` (SQL), `service.go` (règles, `AppError`),
   `handler.go` (HTTP mince via `httpx`), `routes.go`.
3. Câblage dans `cmd/api/app.go`, tests unitaires du service et scénario dans `cmd/api/integration_test.go`.
4. Côté client : fonctions dans `src/api/endpoints.ts`, hook dans `src/state/hooks.ts`, écran dans `src/screens`.
