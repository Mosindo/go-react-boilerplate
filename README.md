# Meetsme

Meetsme est une application de rencontre **100 % gratuite** : pas d'abonnement, pas de « boost » payant, pas de limite de likes, pas de publicité, aucune fonctionnalité verrouillée.

Deux personnes peuvent : créer un compte, construire leur profil (photos, bio, centres d'intérêt, préférences), découvrir des profils compatibles près de chez elles, liker ou passer, obtenir un match quand l'intérêt est réciproque, discuter en temps réel, recevoir des notifications, gérer leur confidentialité, bloquer ou signaler quelqu'un, et supprimer leur compte et leurs données.

- **API** : Go (Gin, pgx, PostgreSQL, JWT HS256, WebSocket) — `services/api`
- **App** : React Native / Expo (iOS, Android, Web), TypeScript, React Navigation, React Query — `apps/mobile`

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Stack technique](#stack-technique)
3. [Architecture](#architecture)
4. [Installation et lancement local](#installation-et-lancement-local)
5. [Variables d'environnement](#variables-denvironnement)
6. [Base de données, migrations et seed](#base-de-données-migrations-et-seed)
7. [Tests et qualité](#tests-et-qualité)
8. [Build et déploiement](#build-et-déploiement)
9. [Référence de l'API](#référence-de-lapi)
10. [Sécurité et vie privée](#sécurité-et-vie-privée)
11. [Décisions techniques et produit](#décisions-techniques-et-produit)

---

## Fonctionnalités

| Domaine | Ce qui est livré |
| --- | --- |
| Compte | Inscription, connexion, session persistante (refresh token rotatif), déconnexion, récupération de mot de passe par code e-mail, suppression définitive du compte |
| Onboarding | Prénom, date de naissance (18+ obligatoire), genre, bio, métier, ville, centres d'intérêt, préférences, localisation approximative (facultative), photos |
| Photos | Jusqu'à 6 photos, compression sur l'appareil, ré-encodage serveur (métadonnées/GPS supprimés), photo principale, réorganisation, remplacement, suppression |
| Découverte | Pile de cartes « swipe » (geste ou boutons), carrousel photo, distance approximative, centres d'intérêt, profil complet |
| Matching | Like / passer, match uniquement si réciproque, aucun doublon, profils déjà traités jamais reproposés, algorithme de classement remplaçable |
| Chat | Conversation dès le match, temps réel (WebSocket), heure d'envoi, lu/non-lu, accusés de lecture, historique paginé, envoi optimiste avec ré-essai, suppression locale, annulation du match |
| Notifications | Nouveau match, premier message non lu ; liste, badge, temps réel, « tout marquer lu » |
| Confidentialité | Mettre son profil en pause, masquer sa distance, supprimer sa position, liste des personnes bloquées |
| Sécurité / modération | Blocage (supprime le match et la conversation), signalement (bloque aussi), masquage automatique d'un profil signalé par 3 personnes, rate limiting |
| Thème | Identité visuelle originale, mode clair / sombre automatique, états de chargement, vides et d'erreur, retours (toasts), libellés d'accessibilité |

## Stack technique

### Backend (`services/api`)
- Go 1.24, **Gin**, **pgx/pgxpool** (SQL explicite, pas d'ORM), PostgreSQL 16
- JWT **HS256** (algorithme vérifié, expiration obligatoire) + refresh tokens opaques hachés en base, rotation à chaque usage
- bcrypt pour les mots de passe
- `github.com/coder/websocket` pour le temps réel (seule dépendance ajoutée, sans dépendances transitives)
- Traitement d'image en bibliothèque standard (`image/jpeg`, `image/png`)

### Mobile (`apps/mobile`)
- Expo SDK 54, React Native 0.81, React 19, TypeScript strict
- React Navigation (tabs + native stack), **@tanstack/react-query** (cache, pagination, synchronisation)
- `expo-secure-store` (jetons), `expo-image-picker` + `expo-image-manipulator` (photos), `expo-location` (position approximative)
- Gestes de swipe avec `Animated` + `PanResponder` (aucune dépendance native supplémentaire)
- ESLint (`eslint-config-expo`), Prettier, tests unitaires `node:test`, E2E Playwright sur le build web

### Infra
- Docker (image API non-root, binaires `api` et `seed`), Docker Compose (Postgres + API + volumes)
- GitHub Actions : tests Go (dont intégration sur Postgres réel, `-race`), lint/typecheck/tests/build web, E2E web, démarrage du conteneur

## Architecture

```text
.
├─ apps/mobile/                 # App Expo (iOS / Android / Web)
│  ├─ App.tsx                   # Providers : thème, session, toasts, navigation
│  ├─ e2e/web-critical-flow.mjs # Parcours critique E2E (Playwright)
│  └─ src/
│     ├─ api/                   # Client HTTP (refresh auto), endpoints typés, queries
│     ├─ components/            # Design system (Button, TextField, Dialog, Chip…)
│     ├─ domain/                # Règles pures (validation, formatage) + tests
│     ├─ features/              # auth, onboarding, discovery, matches, chat, notifications, profile
│     ├─ navigation/            # Navigateurs et types de routes
│     ├─ realtime/              # WebSocket → cache React Query
│     ├─ session/               # État d'authentification
│     ├─ store/                 # Stockage sécurisé des jetons
│     └─ theme/                 # Tokens clair/sombre, typographie
├─ services/api/
│  ├─ cmd/api/                  # Composition root + tests d'intégration HTTP
│  ├─ cmd/seed/                 # Données de démonstration (hors production)
│  └─ internal/
│     ├─ platform/              # config, db (+migrations), middleware, httpx, ratelimit,
│     │                         # storage, media (URLs signées), imaging, realtime, mailer, logger
│     └─ features/              # auth, profiles, photos, matching, chat, safety,
│                               # notifications, realtime
├─ docs/ARCHITECTURE.md
└─ docker-compose.yml
```

Règles respectées : un seul serveur Gin, `handler → service → repository`, aucune requête SQL dans les handlers, logique métier dans les services, préoccupations transverses dans `platform`. L'application mobile n'accède jamais au réseau en dehors de `src/api`. Détails : [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Installation et lancement local

### Prérequis
- Docker + Docker Compose **ou** Go 1.24+ et PostgreSQL 16
- Node.js 22+ et npm

### 1. Configurer l'environnement

```bash
cp .env.example .env
# Générez un secret fort et collez-le dans JWT_SECRET :
openssl rand -base64 48
```

### 2a. Lancer l'API avec Docker (recommandé)

```bash
docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}
```

Les migrations s'appliquent automatiquement au démarrage. L'API écoute sur le port hôte **18080**.

### 2b. … ou lancer l'API sans Docker

```bash
cd services/api
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
export ALLOWED_ORIGINS='http://localhost:8081'
PORT=18080 go run ./cmd/api
```

### 3. (Facultatif) Ajouter des profils de démonstration

```bash
docker compose exec api ./seed                     # avec Docker
# ou : cd services/api && go run ./cmd/seed        # sans Docker (mêmes variables)
```

Voir [Seed](#seed-données-de-démonstration) pour faire en sorte que des profils démo vous aient déjà liké.

### 4. Lancer l'application

```bash
cd apps/mobile
npm ci
npm run web          # navigateur  → http://localhost:8081
npm run ios          # simulateur iOS (localhost fonctionne)
npm run android      # émulateur Android (10.0.2.2 utilisé automatiquement)
npm run start:phone  # téléphone physique : détecte l'IP LAN et la passe à l'app
```

> **Téléphone physique** : n'utilisez jamais `localhost`. Définissez `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080` (voir `apps/mobile/.env.example`) ou utilisez `npm run start:phone`. Vérifiez qu'aucun autre service n'occupe le port : `docker compose ps`, puis `curl http://<IP_LAN>:18080/health`. En cas de conflit, changez le port hôte (ex. `28080:8080`) dans `docker-compose.yml`, dans `scripts/start-phone.js` et dans votre `EXPO_PUBLIC_API_URL`.

### Récupération de mot de passe en local
Sans `SMTP_HOST`, l'API (hors production) écrit l'e-mail et son code dans ses logs : `docker compose logs api | grep dev_mail`.

## Variables d'environnement

### API (`.env.example` à la racine)

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | **oui** | — | Clé HS256 (≥ 32 caractères, valeurs « placeholder » refusées). Sert aussi à dériver les clés des URLs médias et des codes de récupération |
| `DATABASE_URL` | **oui** | — | Connexion PostgreSQL (un seul pool partagé) |
| `PORT` | non | `8080` | Port d'écoute dans le conteneur |
| `APP_ENV` | non | `development` | `development`, `test` ou `production` |
| `UPLOAD_DIR` | non | `./data/uploads` | Stockage des photos (volume persistant en prod) |
| `ALLOWED_ORIGINS` | non | vide | Origines navigateur autorisées (CORS + WebSocket), séparées par des virgules |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies autorisés à fournir `X-Forwarded-For` |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | Envoi des codes de récupération (`SMTP_FROM` requis si `SMTP_HOST`) |
| `POSTGRES_PASSWORD` | non | `postgres` | Mot de passe Postgres pour Docker Compose |
| `SEED_DEMO_PASSWORD` | non | `DemoPassword1` | Mot de passe des comptes démo (seed, dev uniquement) |

### Mobile (`apps/mobile/.env.example`)

| Variable | Rôle |
| --- | --- |
| `EXPO_PUBLIC_API_URL` | URL de l'API. En dev, défaut `http://localhost:18080` (iOS/web) ou `http://10.0.2.2:18080` (émulateur Android). **Obligatoire pour un build de production.** Aucune valeur secrète ne doit être placée côté app. |

## Base de données, migrations et seed

### Schéma
`users`, `sessions`, `password_reset_tokens`, `profiles`, `preferences`, `photos`, `interests`, `user_interests`, `swipes`, `matches`, `match_members`, `messages`, `blocks`, `reports`, `notifications`.

- Un **match est la conversation** (relation 1–1) : `match_members` porte l'état par participant (curseur de lecture, masquage local), ce qui évite une table `conversations` redondante.
- Contraintes : unicité `(swiper_id, target_id)` sur les swipes, paire canonique `user_a_id < user_b_id` unique sur les matchs, `CHECK` sur les genres, âges (18–99), distances, longueurs de texte, cohérence lat/lng, ordre des photos `UNIQUE (user_id, position) DEFERRABLE`.
- Suppression cohérente : toutes les données personnelles sont en `ON DELETE CASCADE` ; les signalements émis par un compte supprimé sont conservés anonymisés (`SET NULL`) pour la modération.
- Index : `users.email`, recherche de découverte `(gender, birthdate)` partiel, position, `swipes (target_id) WHERE like`, `messages (match_id, created_at DESC, id DESC)`, `notifications (user_id, created_at DESC)`, `match_members (user_id)`, `blocks (blocked_id)`, `reports (reported_id, status)`…

### Migrations
Fichiers SQL embarqués dans `services/api/internal/platform/db/migrations`, appliqués au démarrage de l'API, chacun dans une transaction, suivis dans `schema_migrations`, sérialisés par un verrou consultatif (plusieurs réplicas peuvent démarrer en même temps). Pour en ajouter une : créer `003_ma_migration.sql` — ne jamais modifier une migration déjà déployée.

> Ce schéma remplace celui de l'ancien boilerplate : utilisez une base neuve (`docker compose down -v` supprime l'ancien volume local).

### Seed (données de démonstration)

```bash
cd services/api
go run ./cmd/seed                          # 24 profils démo autour de Paris
go run ./cmd/seed -like vous@exemple.com   # la moitié d'entre eux vous ont déjà liké → matchs immédiats
go run ./cmd/seed -purge                   # supprime tous les profils démo
SEED_LAT=45.76 SEED_LNG=4.83 go run ./cmd/seed   # autour d'une autre ville
```

Garde-fous : refus d'exécution si `APP_ENV=production`, e-mails en `@meetsme.invalid` (domaine réservé), comptes marqués `is_demo` affichés avec un badge **« Profil démo »**, photos synthétiques (formes abstraites, aucun visage réel). Ré-exécuter le seed remplace les profils démo précédents.

## Tests et qualité

| Commande | Couverture |
| --- | --- |
| `cd services/api && gofmt -l . && go vet ./...` | Formatage et analyse statique Go |
| `cd services/api && go test ./...` | Tests unitaires : règles de profil (âge, validation, arrondi de position, distance approximative), classement de la découverte, mots de passe / e-mails / codes, traitement d'image, URLs signées, rate limiter, hub temps réel |
| `DATABASE_URL_TEST=postgres://…/app_test go test ./...` | **+ intégration HTTP sur Postgres réel** : auth complète, récupération de compte, profils/confidentialité, photos (types dangereux, limites, ordre, URLs signées), parcours critique inscription → découverte → like → match → chat temps réel → lu → notifications, blocage/signalement/auto-masquage, suppression de compte et de toutes les données, likes mutuels simultanés (exactement un match), rate limiting. ⚠️ La suite **supprime et recrée** le schéma de cette base : base jetable uniquement |
| `cd apps/mobile && npm run typecheck` | TypeScript strict |
| `npm run lint` / `npm run format:check` | ESLint (0 avertissement) / Prettier |
| `npm test` | Tests unitaires des règles front (validation, âge, formats, accusés de lecture) |
| `npm run e2e:web` | **E2E Playwright** sur le build web : inscription → onboarding complet (upload photo, géolocalisation) → découverte → like → match → message → réponse reçue en temps réel → listes matchs/notifications → suppression du compte |

Lancer l'E2E en local :

```bash
# API sur :18080 avec ALLOWED_ORIGINS=http://localhost:8081, puis :
cd apps/mobile
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
python3 -m http.server 8081 --directory dist &
npm run e2e:web        # captures d'écran dans e2e/artifacts/
```

## Build et déploiement

- **API** : `docker build -t meetsme-api ./services/api`. L'image contient `./api` (serveur) et `./seed`, tourne en utilisateur non-root et attend un volume sur `/app/data` pour les photos. Arrêt gracieux sur `SIGTERM`.
- **Production** : `APP_ENV=production`, `JWT_SECRET` fort et unique, Postgres managé avec sauvegardes, `UPLOAD_DIR` sur un volume persistant (ou implémentation S3 de l'interface `storage.Storage`), TLS terminé par un reverse proxy déclaré dans `TRUSTED_PROXIES`, `ALLOWED_ORIGINS` limité au domaine du client web, SMTP configuré pour la récupération de compte.
- **Mobile** : `EXPO_PUBLIC_API_URL=https://api.votre-domaine npx eas build` (iOS/Android, après `eas init`) ; web : `npm run build:web` puis servir `dist/` en statique.
- **Mise à l'échelle** : l'API est sans état sauf (1) le hub WebSocket et (2) les compteurs de rate limiting, tous deux en mémoire par instance. Avec plusieurs réplicas : sessions collantes pour `/realtime` ou broker partagé (Postgres `LISTEN/NOTIFY`, Redis) derrière l'interface `realtime.Publisher` ; les clients se resynchronisent en REST à chaque reconnexion, aucun message n'est perdu.

## Référence de l'API

Toutes les routes (sauf mention) exigent `Authorization: Bearer <accessToken>`. Erreurs : `{"error": "...", "code": "..."}` avec un code stable.

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (public) |
| POST | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | Session (public) |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Récupération par code e-mail (public) |
| GET / DELETE | `/me` | Compte courant / suppression (mot de passe requis) |
| GET | `/interests` | Catalogue des centres d'intérêt |
| GET / PUT | `/me/profile` | Mon profil (404 tant qu'il n'est pas créé) / création-modification |
| PUT | `/me/preferences`, `/me/privacy` | Préférences de rencontre, confidentialité |
| PUT / DELETE | `/me/location` | Position (arrondie ~1 km) / suppression |
| GET / POST | `/me/photos` | Liste / ajout (multipart, champ `photo`) |
| PUT / DELETE | `/me/photos/:id` | Remplacement / suppression |
| PUT | `/me/photos/order` | Réordonner (`photoIds`) — la première est la principale |
| GET | `/media/photos/:file?exp&sig` | Photo via URL signée (publique mais non devinable, expirante) |
| GET | `/profiles/:userId` | Profil public (si visible ou matché, jamais si bloqué) |
| GET | `/discovery?limit=` | Prochains profils compatibles, classés |
| POST | `/swipes` | `{targetUserId, action: like\|pass}` → `{matched, match}` |
| GET / DELETE | `/matches`, `/matches/:id` | Conversations (pagination `limit/offset`) / annuler le match |
| GET / POST | `/matches/:id/messages` | Historique (`before=<messageId>`) / envoi |
| POST | `/matches/:id/read`, `/matches/:id/hide` | Marquer lu / supprimer la conversation de son côté |
| GET / POST / DELETE | `/blocks`, `/blocks/:userId` | Personnes bloquées |
| POST | `/reports` | Signalement (`fake_profile`, `inappropriate_content`, `harassment`, `spam`, `underage`, `other`) |
| GET / POST | `/notifications`, `/notifications/:id/read`, `/notifications/read-all` | Notifications |
| POST / GET | `/realtime/ticket`, `/realtime?ticket=` | Ticket WebSocket à usage unique (30 s) / connexion |

Événements temps réel : `message.created`, `match.read`, `match.created`, `match.removed`, `notification.created`.

## Sécurité et vie privée

- **Authentification** : JWT HS256 de 15 min (algorithme et expiration vérifiés), session vérifiée en base à chaque requête (déconnexion, réinitialisation et suppression effectives immédiatement), refresh tokens de 30 jours hachés (SHA-256) et rotatifs, protection contre la réutilisation concurrente, comparaison bcrypt à temps constant même pour un e-mail inconnu (pas d'énumération).
- **Récupération** : code de 8 caractères (~40 bits) haché par HMAC, valable 30 min, usage unique, invalidé après 5 essais, toutes les sessions révoquées après changement ; réponse identique que le compte existe ou non.
- **Autorisations côté serveur** : un message n'est lisible/écrivable que par les deux membres du match (sinon 404) ; un like n'est accepté que vers un profil réellement éligible (préférences mutuelles, visibilité, non bloqué) ; les matchs ne sont créés que par le serveur, dans une transaction verrouillée par paire.
- **Localisation** : coordonnées arrondies à ~1 km avant stockage, jamais renvoyées ; distance affichée arrondie (minimum « moins de 2 km », puis paliers de 5 km au-delà de 10 km) après un décalage stable propre à chaque paire de membres (±0,9 km) ; mises à jour de position limitées (4 puis 1 toutes les 30 min) pour empêcher la trilatération ; option pour masquer la distance ; suppression possible.
- **Photos** : type déterminé par le contenu (JPEG/PNG 8 bits uniquement), 10 Mo max, 16 mégapixels max contrôlés avant décodage (anti « decompression bomb »), décodages simultanés limités, quota vérifié avant traitement, ré-encodage complet en JPEG (EXIF/GPS supprimés, fichiers polyglottes neutralisés), noms de fichiers aléatoires, chemins validés (aucune traversée), accès uniquement par URL signée HMAC expirante.
- **Abus** : rate limiting par IP (inscription/connexion/récupération) et par utilisateur (swipes, messages, uploads, signalements, écritures), taille des requêtes limitée (1 Mo, seules les routes d'upload photo acceptent davantage), `X-Forwarded-For` accepté seulement depuis des proxies déclarés, en-têtes de sécurité HTTP.
- **Modération** : blocage bidirectionnel immédiat (match et conversation supprimés, sérialisé avec les likes pour qu'aucun match ne survive à un blocage), signalement confidentiel qui bloque aussi, masquage automatique de la découverte après 3 signalements de membres crédibles (profil complet et interaction réelle avec la personne : des comptes jetables ne peuvent pas faire disparaître quelqu'un) ; la table `reports` est prête pour une revue humaine.
- **Temps réel** : un WebSocket est rattaché à sa session ; il est fermé à la déconnexion (vérification périodique), immédiatement à la réinitialisation du mot de passe et à la suppression du compte.
- **Données** : suppression de compte = suppression de toutes les données personnelles et des fichiers photo ; mots de passe jamais stockés en clair ; aucun secret dans l'app ; jetons dans le trousseau sécurisé (iOS/Android), en mémoire uniquement sur le web.

## Décisions techniques et produit

- **Conserver la stack du boilerplate** (Go/Gin/pgx, Expo/React Query) : elle était saine. Les modules génériques sans rapport (posts, commentaires, facturation Stripe, organisations, métadonnées de fichiers) ont été retirés — l'application est gratuite, la facturation n'avait plus de raison d'être.
- **Gratuité sans compromis** : aucune limite de likes, la liste « qui m'a liké » n'est pas un levier payant ; les personnes qui vous ont déjà liké sont simplement proposées en priorité, ce qui crée des matchs.
- **Classement transparent** (`matching/ranking.go`) : like reçu > centres d'intérêt communs > activité récente > proximité. Derrière l'interface `Ranker`, il peut être remplacé sans toucher au SQL ni à l'API.
- **Date de naissance non modifiable** après création (évite de contourner la majorité) ; seul l'âge est affiché.
- **Genres** : femme, homme, non-binaire ; préférences multiples ; compatibilité vérifiée dans les deux sens (genre et âge).
- **Localisation facultative** : sans position, les profils restent proposés (sans distance) ; avec position des deux côtés, la distance maximale s'applique.
- **Passer est définitif** et l'annulation d'un match aussi : un profil traité n'est jamais reproposé (exigence produit), ce qui protège aussi contre l'insistance.
- **Notifications** : en base + temps réel (in-app). Pour les messages, seule la première non lue génère une notification (anti-spam). Les notifications push système (APNs/FCM via Expo) ne sont pas activées : elles nécessitent des identifiants de projet EAS ; le flux d'événements serveur est prêt à les alimenter.
- **WebSocket avec ticket** à usage unique plutôt que le JWT dans l'URL (qui finirait dans les logs).
- **Swipe sans dépendance native** (Animated + PanResponder) : fonctionne sur iOS, Android et web ; boutons équivalents pour l'accessibilité.
- **E2E sur le build web** : exécutable en CI sans émulateur, il couvre le vrai code de l'app (mêmes écrans, même client API).
