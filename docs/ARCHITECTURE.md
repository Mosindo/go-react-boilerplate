# Architecture de Braise

## Vue d'ensemble

```text
 Expo app (iOS / Android / web)
   │  REST (JSON, Bearer JWT)          WebSocket /ws (événements serveur → client)
   ▼                                    ▼
 Gin HTTP server ── middleware : recovery, en-têtes de sécurité, CORS, request id,
   │                  métriques, logs, limite de taille, rate limiting, auth (JWT + session)
   ├─ features/auth           comptes, sessions, récupération, suppression
   ├─ features/profiles       profil, préférences, localisation, centres d'intérêt
   ├─ features/photos         upload / traitement / ordre / URLs signées
   ├─ features/matching       découverte, classement, swipes, matchs
   ├─ features/chat           conversations, messages, lecture
   ├─ features/safety         blocages, signalements
   ├─ features/notifications  boîte de réception in-app
   └─ platform/               config, db + migrations, httpx, realtime, storage, mailer, logger
   │
   ▼
 PostgreSQL (pool pgx unique)          Disque / volume (photos JPEG)
```

Un seul serveur HTTP (Gin). Les handlers sont fins (parsing, codes HTTP), la logique métier est dans les services, le SQL uniquement dans les repositories. Les fonctionnalités dépendent les unes des autres par de petites interfaces définies côté consommateur (`Notifier`, `Publisher`, `URLSigner`, `MediaRemover`) ; `cmd/api/main.go` est la seule racine de composition.

## Modèle de données

| Table | Rôle | Contraintes et index notables |
| --- | --- | --- |
| `users` | Compte (e-mail normalisé, hash bcrypt, `is_demo`, `last_active_at`) | `UNIQUE(email)`, `CHECK` e-mail en minuscules |
| `sessions` | Refresh tokens hachés (SHA-256), expiration, révocation | `UNIQUE(token_hash)`, `(user_id, created_at)` |
| `password_reset_codes` | Codes de récupération hachés, tentatives, expiration | `(user_id, created_at)` |
| `profiles` | Prénom, date de naissance, genre, bio, métier, ville, position arrondie, `is_complete`, `under_review` | `CHECK` longueurs/genre/coordonnées, index partiel `(latitude, longitude) WHERE is_complete AND NOT under_review` |
| `preferences` | Genres recherchés, âge min/max, distance, `show_distance`, `discoverable` | `CHECK 18 ≤ age_min ≤ age_max ≤ 99`, distance 1–300 |
| `photos` | Clé de stockage, dimensions, position 0–5 | `UNIQUE(user_id, position) DEFERRABLE`, `UNIQUE(storage_key)` |
| `interests`, `user_interests` | Catalogue et association | PK composite, `(interest_id, user_id)` |
| `swipes` | Un like **ou** un « passer » par paire orientée | PK `(swiper_id, target_id)`, `CHECK` action et pas soi-même, index partiel des likes reçus |
| `matches` | Paire ordonnée | `CHECK user_a_id < user_b_id`, `UNIQUE(user_a_id, user_b_id)`, `(user_b_id, user_a_id)` |
| `conversations` | Une par match | `UNIQUE(match_id)` avec `ON DELETE CASCADE` |
| `conversation_participants` | Lecture (`last_read_at`) et masquage local (`hidden_at`) | PK `(conversation_id, user_id)`, `(user_id, conversation_id)` |
| `messages` | Texte 1–2000 caractères, `client_id` d'idempotence | `(conversation_id, created_at DESC, id DESC)`, unicité partielle sur `client_id` |
| `blocks` | Blocage orienté | PK `(blocker_id, blocked_id)`, `(blocked_id, blocker_id)` |
| `reports` | Motif, détails, statut | `reporter_id ON DELETE SET NULL`, unicité partielle d'un signalement ouvert par paire |
| `notifications` | match / message / système | `(user_id, created_at DESC)`, index partiel non lus, unicité partielle « un message non lu par conversation » |

Fonctions SQL explicites (appelées par les repositories, sans trigger) : `distance_km` (haversine) et `refresh_profile_completeness(user_id)`.

Toute donnée personnelle référence `users(id) ON DELETE CASCADE` : la suppression d'un compte est une seule instruction transactionnelle, suivie de la suppression des fichiers photo.

## Flux principaux

### Inscription et onboarding
`POST /auth/register` crée l'utilisateur, son profil et ses préférences vides dans une transaction. L'application lit `GET /profile/me` : tant que `isComplete` est faux, elle affiche l'onboarding, qui enregistre chaque étape (`PATCH /profile/me`, `PUT /profile/me/preferences`, upload de photo, `PUT /profile/me/location`). Après chaque mutation, `refresh_profile_completeness` recalcule `is_complete` (prénom, date de naissance, genre, préférences, au moins une photo, position).

### Découverte
1. `GetViewer` charge le profil et les préférences du demandeur (profil complet obligatoire).
2. `FindCandidates` applique en une requête toutes les règles strictes : profil complet, visible et non en revue ; genre compatible **dans les deux sens** ; âge compatible **dans les deux sens** (bornes de date de naissance calculées en Go) ; boîte englobante indexée puis distance haversine ≤ min(distance des deux personnes) ; aucun blocage dans un sens ou l'autre ; pas déjà « swipé ». Jusqu'à 150 candidats triés par activité récente.
3. `SharedInterestCounts` (une requête groupée) ajoute le signal « centres d'intérêt communs ».
4. Le `Ranker` ordonne ; les N premiers sont hydratés par `LoadCards` (3 requêtes groupées, pas de N+1).
5. Les cartes ne contiennent jamais e-mail, date de naissance ni coordonnées.

### Like, passer, match
`POST /swipes` vérifie que la cible est éligible (même requête avec `TargetUserID`), puis `RecordSwipe` :
- prend `pg_advisory_xact_lock` sur la paire ordonnée ;
- insère le swipe (`ON CONFLICT DO NOTHING` → 409 si déjà répondu) ;
- si c'est un like et que le like réciproque existe : crée le match (paire ordonnée unique), la conversation et ses deux participants dans la même transaction.
Les blocages prennent le même verrou de paire et `RecordSwipe` revérifie les blocages sous ce verrou : un like en vol ne peut pas créer de match après un blocage. Ensuite, le service crée les notifications et publie `match.created` aux deux personnes. Le verrou garantit qu'avec deux likes simultanés exactement une transaction voit l'autre like et crée le match (testé).

### Chat
Chaque requête passe par `GetMembership` : la conversation n'est retournée que si l'utilisateur en est participant et qu'aucun blocage n'existe ; sinon 404 (impossible de sonder des identifiants). L'envoi est idempotent via `clientId`, met à jour `last_message_at`, marque l'expéditeur comme ayant lu, publie `message.created` aux deux participants et met à jour (ou crée) la notification « nouveau message » du destinataire. `POST /read` avance `last_read_at`, marque les notifications de la conversation comme lues et publie `conversation.read` (accusé « Lu »). Le masquage local (`hidden_at`) dure jusqu'au prochain message.

### Blocage, signalement, annulation de match
Bloquer insère le blocage, supprime le match (et donc conversation et messages par cascade) et les notifications causées par la personne bloquée. Signaler fait la même chose et enregistre le signalement ; au-delà de 3 signalants distincts avec un signalement ouvert, `under_review` retire le profil de la découverte. Annuler un match supprime le match ; les swipes restent, donc les deux profils ne se reproposent jamais.

### Temps réel
`GET /ws` : le client envoie `{"type":"auth","token":...}` en premier message (10 s max). Le hub en mémoire associe chaque utilisateur à ses connexions ; les envois vers un client lent sont abandonnés plutôt que bloquants (il se resynchronise par REST). Ping/pong toutes les 25 s. Les connexions d'un utilisateur sont fermées à la suppression du compte ou à la réinitialisation du mot de passe.

## Sécurité

- **JWT** HS256 strict : méthode HMAC et algorithme vérifiés, expiration obligatoire, claims `uid`/`sid` requis ; secret ≥ 32 caractères, valeurs d'exemple refusées au démarrage.
- **Sessions** révocables instantanément : chaque requête authentifiée vérifie la session en base (lookup par clé primaire).
- **Mots de passe** bcrypt, politique minimale (8+ caractères, lettre + chiffre), comparaison factice pour les e-mails inconnus (pas d'énumération par le temps de réponse).
- **Récupération** : code à 6 chiffres haché et lié à l'utilisateur, 15 min, 5 tentatives décomptées atomiquement (des essais parallèles ne dépassent pas le quota), un seul code actif, 5 demandes par jour ; la création et l'envoi du code se font en arrière-plan pour que la réponse soit identique (contenu et durée) que le compte existe ou non ; toutes les sessions sont révoquées après réinitialisation. L'inscription indique en revanche qu'un e-mail est déjà utilisé (choix d'ergonomie assumé, atténué par le rate limiting).
- **Temps réel** : la déconnexion ferme les WebSocket de la session, le changement de mot de passe celles des autres sessions, la réinitialisation et la suppression du compte toutes celles de l'utilisateur.
- **Rate limiting** (par IP ou par utilisateur) : inscription/connexion, récupération, localisation, uploads, messages, signalements, et un plafond anti-robot sur les swipes (largement au-dessus d'un usage humain : les likes restent illimités en pratique).
- **IP client** : seuls les proxys listés dans `TRUSTED_PROXIES` peuvent fournir `X-Forwarded-For`.
- **Entrées** : corps de requête limités à 1 Mo (10 Mo pour les deux routes d'upload, choisies par route et non par en-tête client), validation stricte (binding + service), nettoyage des caractères de contrôle, identifiants UUID et curseurs de pagination validés.
- **Photos** : voir la section dédiée du README ; 24 mégapixels maximum, images 16 bits refusées, au plus deux décodages simultanés (mémoire bornée) ; servies avec `Content-Type: image/jpeg`, `nosniff`, `CSP default-src 'none'`, clés non devinables et URLs signées expirantes.
- **En-têtes** : `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, HSTS derrière HTTPS ; CORS par liste blanche.
- **Logs** : jetons, mots de passe et JWT masqués.

## Frontend

- `src/api/client.ts` est le seul point d'accès réseau : base URL, timeouts, erreurs typées (`ApiError` avec `code`/`field`, `NetworkError`), traduction des erreurs en français, rafraîchissement transparent et mutualisé du token sur 401.
- `src/state/session.ts` conserve la session (trousseau sur mobile, mémoire sur web) et notifie `AuthProvider` ; une expiration ramène à l'écran d'accueil.
- React Query gère le cache (`queryKeys`), la pagination infinie (matchs, messages, notifications) et les invalidations. `RealtimeProvider` met à jour ces caches à partir des événements WebSocket.
- Navigation : pile d'authentification → onboarding (tant que le profil est incomplet) → onglets (Découvrir, Matchs, Activité, Profil) + écrans empilés (chat, profil, édition, préférences, réglages…).
- Le design system (`src/ui`) centralise couleurs, typographie et composants accessibles (rôles, labels, états, cibles tactiles ≥ 44 px, textes redimensionnables).
- La logique pure (validation, formatage, décision de swipe, fusion de la pile) vit dans `src/utils` et est testée unitairement.
