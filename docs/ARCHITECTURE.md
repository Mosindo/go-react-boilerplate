# Architecture de Meetsme

Ce document décrit l'organisation du code, le modèle de données, les flux critiques (matching, chat temps réel,
photos) et les mesures de sécurité. Le [README](../README.md) couvre l'installation et l'exploitation.

## 1. Vue d'ensemble

```text
 App Expo (iOS / Android / web)
   │  REST JSON (Bearer JWT)          WebSocket /ws (événements)
   ▼                                   ▼
 API Go (Gin) ── un seul serveur HTTP ─┬─ features : auth, profiles, photos, discovery, chat, safety, notifications
                                       ├─ platform : config, db, middleware, httpx, apperr, storage, media, geo, mailer, push, realtime
                                       ▼
                               PostgreSQL 16 (pool pgx partagé)      Disque (photos, UPLOAD_DIR)
```

## 2. Backend

### 2.1 Couches

- `cmd/api/main.go` : configuration, connexion avec retry, migrations, serveur HTTP avec arrêt gracieux.
- `cmd/api/app.go` : **racine de composition** (instanciation des services, middlewares, routes).
- `internal/features/<feature>/` : `routes.go` (déclaration des routes et middlewares), `handler.go` (binding et
  réponse HTTP, aucune règle métier), `service.go` (règles métier, autorisations), `repository.go` (SQL explicite),
  `model.go` (types).
- `internal/platform/` : briques transverses.

| Paquet | Rôle |
| --- | --- |
| `config` | Lecture et validation des variables d'environnement (secret JWT robuste, `APP_ENV`, SMTP…). |
| `db` | Pool pgx et migrations embarquées, appliquées une fois chacune (table `schema_migrations`, verrou consultatif). |
| `middleware` | Auth JWT (HS256 strict, expiration obligatoire, claims `uid`/`sid`/`typ`), CORS, en-têtes de sécurité, rate limiting (token bucket), logs, request id. |
| `httpx` | Réponses d'erreur uniformes `{error, code}`, validation des paramètres (UUID, limites), curseurs de pagination opaques. |
| `apperr` | Erreurs applicatives typées (statut, code, message) renvoyées par les services. Toute autre erreur devient un 500 générique, journalisé sans fuite d'information. |
| `storage` | Interface de stockage d'objets ; implémentation disque avec écriture atomique et clés validées (anti path traversal). |
| `media` | URLs de photos signées HMAC-SHA256, expiration alignée sur des fenêtres d'une heure (cacheables). |
| `geo` | Arrondi des coordonnées (~1 km), distance haversine, distance approximative affichée. |
| `mailer` | SMTP (envoi en arrière-plan, borné à 30 s), ou journalisation en développement, ou désactivé en production sans SMTP. |
| `push` | Envoi vers les téléphones par le service Expo (interface `Sender`), lots de 100, repérage des appareils disparus. |
| `realtime` | Hub WebSocket en mémoire, interface `Publisher`. |

### 2.2 Features

| Feature | Responsabilités |
| --- | --- |
| `auth` | Inscription, connexion (temps constant pour les emails inconnus), refresh token rotatif, déconnexion, codes de récupération (8 chiffres, 15 min, 5 essais, haché), suppression de compte. |
| `profiles` | Profil (prénom, date de naissance, genre, bio, métier, objectif, ville), préférences, centres d'intérêt, position approximative, réglages de confidentialité, vue publique d'un profil, enrichissement en lot (photos + intérêts) utilisé par les autres features. |
| `photos` | Upload, remplacement, suppression (positions compactées), ordre (photo principale = position 0), service des fichiers via URL signée. |
| `discovery` | Fil de découverte (candidats compatibles + classement), swipes, création des matchs, likes reçus, unmatch. |
| `chat` | Conversations (une par match), messages paginés, accusés de lecture, suppression locale (liste et historique effacés pour l'appelant seulement). |
| `safety` | Blocages, signalements (avec blocage automatique et masquage à 3 signalements), matchs terminés encore signalables (30 jours). |
| `notifications` | Notifications in-app créées uniquement par le serveur, lecture, compteur, regroupement des likes. Push en arrière-plan (jamais bloquant pour la requête). |

## 3. Modèle de données

Toutes les tables personnelles référencent `users(id) ON DELETE CASCADE` : supprimer un compte supprime toutes ses
données. Les signalements gardent une ligne avec références mises à `NULL`.

| Table | Clé / contraintes notables | Index principaux |
| --- | --- | --- |
| `users` | email unique, normalisé (`CHECK email = lower(btrim(email))`) | `users_email_key` |
| `sessions` | hash SHA-256 du refresh token (et du précédent) unique, révocation, expiration | `(user_id, created_at)`, actives par expiration |
| `password_reset_codes` | hash du code, tentatives, expiration, usage | `(user_id, created_at)` |
| `profiles` | PK `user_id` ; prénom 1–40, bio ≤ 500, genre ∈ {woman, man, nonbinary}, **majeur** (`CHECK birthdate <= today - 18 ans`), lat/lon ensemble ou nuls ; `is_visible` (pause choisie) distinct de `moderation_hidden_at` (retrait par la modération) | `(gender, birthdate) WHERE is_visible`, `(latitude, longitude)`, `last_active_at` |
| `preferences` | genres recherchés ⊂ valeurs autorisées, 18 ≤ âge min ≤ âge max ≤ 99, distance 1–500 km | PK |
| `interests` / `user_interests` | catalogue (slug unique) / PK `(user_id, interest_id)` | `(interest_id, user_id)` |
| `photos` | clé de stockage unique, JPEG uniquement, position 0–5, `UNIQUE (user_id, position)` différable | via l'unicité |
| `swipes` | PK `(swiper_id, target_id)` → un seul choix par profil ; pas d'auto-swipe | likes reçus `(target_id, created_at) WHERE action = 'like'` |
| `matches` | paire ordonnée `user_a_id < user_b_id`, `UNIQUE (user_a_id, user_b_id)` → aucun doublon possible ; `unmatched_at` | `(user_b_id, user_a_id)` |
| `conversations` | `match_id` unique (une conversation par match), `last_message_at` | — |
| `conversation_participants` | PK `(conversation_id, user_id)`, `last_read_at`, `hidden_at` | `(user_id, conversation_id)` |
| `messages` | corps 1–2000 caractères, `client_id` unique par expéditeur et conversation (renvoi sans doublon) | `(conversation_id, created_at DESC, id DESC)` |
| `blocks` | PK `(blocker_id, blocked_id)` | `(blocked_id, blocker_id)` |
| `reports` | raison ∈ liste fermée, statut, un rapport par paire auteur/cible | `(status, created_at)`, `(reported_id, created_at)` |
| `banned_emails` | empreinte SHA-256 de l'email (PK), vérifiée à l'inscription ; aucune référence au compte supprimé | PK |
| `push_tokens` | PK `session_id` (un appareil par session, supprimé avec elle), jeton unique | PK, `token` |
| `notifications` | type ∈ {match.new, like.received}, données JSON | `(user_id, created_at, id)`, non lues |

## 4. Flux critiques

### 4.1 Découverte

`GET /discover` exécute une seule requête SQL qui retient les profils :

1. visibles, avec au moins une photo, différents de soi ;
2. **mutuellement compatibles** : chacun correspond au genre et à la tranche d'âge recherchés par l'autre ;
3. jamais swipés par le demandeur, sans blocage dans un sens ou dans l'autre, absents de la liste `exclude` (profils
   déjà présents dans le deck du client) ;
4. dans la distance la plus restrictive des deux préférences (pré-filtre par boîte englobante sur la latitude, puis
   haversine) quand les deux positions sont connues.

Un lot de 60 candidats (les plus récemment actifs) est enrichi en deux requêtes groupées (photos, intérêts — pas de
N+1), classé par le `Ranker` (intérêts communs, activité récente, proximité), puis tronqué à la taille de page.
Remplacer `DefaultRanker` suffit pour faire évoluer l'algorithme.

### 4.2 Swipe et match

`POST /swipes` s'exécute dans une transaction :

1. `pg_advisory_xact_lock(hash(paire))` sérialise les swipes entre deux mêmes personnes ;
2. la cible doit exister, avoir une photo, ne pas être bloquée ; pour un like, elle doit aussi être visible et
   compatible ;
3. insertion du swipe (`ON CONFLICT DO NOTHING` → 409 si déjà répondu) ;
4. si c'est un like et que le like inverse existe : création du match (paire ordonnée unique), de la conversation et
   des deux participants.

Après validation : notification « like » regroupée pour la cible, ou notification + événement `match.new` pour les
deux personnes. Le test d'intégration `TestConcurrentMutualLikesCreateOneMatch` vérifie qu'avec deux likes simultanés
il y a exactement un match et une conversation.

`DELETE /swipes/:userId` annule sa propre réponse sous le même verrou de paire : refus (409) si la paire a déjà matché,
même si le match est terminé (sinon un unmatch pourrait être contourné), et 404 au-delà de 10 minutes. Pour un like, la
notification non lue de la cible est supprimée s'il ne lui reste aucun autre like, et l'événement `like.removed`
(sans identité) rafraîchit sa liste.

### 4.3 Chat temps réel

- Accès : `Access()` vérifie en une requête que l'appelant est participant, que le match est actif et qu'aucun
  blocage n'existe ; sinon 404 (impossible de sonder l'existence d'une conversation).
- Envoi : insertion du message, mise à jour de `last_message_at` et de la lecture de l'expéditeur, puis événement
  `message.new` aux deux participants.
- Lecture : `POST /conversations/:id/read` met à jour `last_read_at` et publie `conversation.read` ; le client affiche
  « Lu » sous son dernier message.
- WebSocket `/ws` : le client envoie `{"type":"auth","token":…}` dans les 10 s, reçoit `ready`, puis les événements.
  Le serveur ferme la connexion à l'expiration du token (code 4001) ; le client rafraîchit le token et se reconnecte
  avec backoff exponentiel, puis invalide ses caches pour rattraper les événements manqués.
- Après 25 s de silence, ou au retour au premier plan, le client envoie `{"type":"ping"}` et attend `pong` 10 s ; sans
  réponse il abandonne la connexion et se reconnecte. Les pings WebSocket du serveur ne sont pas visibles des apps.
- Le hub est local au processus : pour plusieurs instances, implémenter `realtime.Publisher` sur un bus partagé.

### 4.4 Photos

1. Le client recadre en 4:5, redimensionne (1440 px) et compresse (JPEG 82 %).
2. Le serveur lit au plus 10 Mo, détecte le type par le contenu, refuse tout sauf JPEG/PNG/WebP, vérifie les
   dimensions (200 px à 10 000 px, 40 Mpx max) avant décodage, limite le nombre de décodages simultanés, redimensionne
   à 1600 px, applique l'orientation EXIF et ré-encode en JPEG : aucune métadonnée (GPS compris) ni contenu ajouté ne
   survit.
3. Le fichier est écrit de façon atomique sous une clé aléatoire générée par le serveur ; en cas d'échec SQL il est
   supprimé.
4. Les URLs `/media/photos/:id?e=…&s=…` ne sont fournies que par des endpoints ayant déjà vérifié le droit de voir le
   profil ; elles expirent après 1 à 2 h. Le client utilise l'id de la photo comme clé de cache.

### 4.5 Push sur téléphone

- L'app envoie son jeton Expo à `PUT /me/push-token` à chaque lancement si la permission est accordée. Le jeton est lié à
  la **session** : déconnexion, récupération de mot de passe ou bannissement coupent les push sans code dédié. Un
  téléphone suit le dernier compte connecté.
- Le contenu est générique (ni nom, ni message) ; `data` ne porte que le type et l'id de conversation, que l'app
  valide avant de naviguer.
- Message : envoi différé de 3 s, puis `NeedsAlert` vérifie qu'il n'est toujours pas lu, que le match est actif et
  qu'aucun message non lu de l'heure précédente n'a déjà alerté.
- Un jeton refusé (`DeviceNotRegistered`) est supprimé. Les reçus différés d'Expo ne sont pas consultés : un jeton mort
  non signalé à l'envoi disparaît avec sa session (30 jours d'inactivité au plus).

## 5. Sécurité

| Sujet | Mesure |
| --- | --- |
| Authentification | bcrypt, politique de mot de passe (8–72 octets, lettre + chiffre), comparaison à temps constant pour les emails inconnus, access token HS256 de 15 min avec `exp` obligatoire et `typ=access`, session vérifiée en base à chaque requête (révocation immédiate), refresh token opaque (256 bits) stocké haché et tourné à chaque usage (l'ancien n'est refusé qu'une fois le nouveau utilisé, pour survivre à une réponse perdue). |
| Autorisation | Toutes les règles sont vérifiées côté serveur : propriété des photos/notifications, appartenance aux conversations, blocages, visibilité des profils, majorité, compatibilité des likes. |
| Validation | Binding strict, normalisation (emails, espaces, caractères de contrôle), longueurs en runes, listes fermées, UUID, pagination bornée. |
| Abus | Rate limiting par IP (auth, récupération, WebSocket) et par utilisateur (écritures, position, uploads, swipes, messages), corps JSON ≤ 1 Mo, proxies de confiance explicites. |
| Vie privée | Email et date de naissance jamais exposés ; coordonnées arrondies (~1 km) et jamais renvoyées ; distance affichée par paliers et masquable ; mode pause (ni découverte ni likes) ; métadonnées des photos supprimées. |
| En-têtes | `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, HSTS derrière HTTPS ; CSP restrictive sur les médias. |
| Données | Suppression en cascade à la suppression de compte, fichiers effacés, connexions temps réel fermées. |
| Secrets | Uniquement par variables d'environnement ; `EXPO_PUBLIC_*` est public et ne contient que l'URL de l'API. |

Limites connues (compromis assumés) : une URL de photo déjà obtenue reste valable jusqu'à son expiration (≤ 2 h) même après un blocage ; le rate limiting est par
instance.

## 6. Application mobile

- **Navigation** (`src/navigation/RootNavigator.tsx`) : non connecté → pile d'authentification ; connecté sans profil
  complet → onboarding ; sinon onglets *Découvrir*, *Likes*, *Messages*, *Moi* + écrans de pile (profil, chat,
  notifications, réglages) et modal de match globale.
- **Données** : React Query pour tout l'état serveur (clés dans `hooks/queryClient.ts`), pagination infinie par
  curseur, mises à jour optimistes (envoi de message), cache alimenté par les événements temps réel
  (`hooks/useRealtimeSync.ts`).
- **Session** (`api/session.ts`) : rafraîchissement proactif avant expiration et sur 401, en vol unique ; un échec de
  refresh déconnecte proprement et vide les caches.
- **Design system** (`src/theme`, `src/ui`) : palette originale (ivoire chaud, encre prune, terracotta, sauge), thèmes
  clair/sombre automatiques, typographie serif pour les titres, composants accessibles (`aria-*`, libellés, zones
  tactiles ≥ 44 px), toasts et dialogues compatibles web.
- **Performances** : images via `expo-image` (cache mémoire/disque, clé stable), listes virtualisées, prélecture du deck
  quand il reste moins de 3 profils, exclusion des profils déjà chargés, pas de polling (temps réel) hormis le
  compteur de notifications (60 s).

## 7. Étendre le projet

- Nouvelle feature backend : créer `internal/features/<nom>/` avec les cinq fichiers, l'enregistrer dans
  `cmd/api/app.go`, ajouter une migration `NNN_<nom>.sql` et des tests d'intégration dans `cmd/api`.
- Stockage S3 : implémenter `storage.Storage` et le brancher dans `app.go`.
- Recommandation : implémenter `discovery.Ranker`.
