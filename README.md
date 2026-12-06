# Lueur — application de rencontre 100 % gratuite

Lueur est une application de rencontre complète, moderne et **entièrement gratuite** : pas d'abonnement, pas de paywall, pas de « boost » payant, pas de likes limités, pas de publicité. Elle couvre tout le parcours : inscription, profil, photos, découverte, likes, matchs, discussion en temps réel, notifications, confidentialité, blocage, signalement et suppression de compte.

- **API** : Go + Gin + PostgreSQL (`services/api`)
- **Application** : React Native / Expo, iOS, Android et web (`apps/mobile`)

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
10. [Décisions techniques et produit](#décisions-techniques-et-produit)

---

## Fonctionnalités

| Domaine | Ce qui est livré |
| --- | --- |
| Compte | Inscription, connexion, sessions avec rotation des refresh tokens, déconnexion, récupération de compte par code e-mail, changement de mot de passe, suppression définitive du compte |
| Onboarding | Assistant en 6 étapes : prénom et date de naissance (18+), genre, qui rencontrer, type de relation, bio, métier, ville, centres d'intérêt, position approximative, photos |
| Profil | Édition, 1 à 6 photos (ajout, remplacement, suppression, ordre, photo principale), préférences (genres, tranche d'âge, distance), mise en pause du profil |
| Découverte | Pile de cartes avec swipe **et** boutons accessibles, carrousel de photos, profil complet, distance approximative, badges centres d'intérêt |
| Matching | Like / passer, match quand l'intérêt est réciproque, jamais de doublon ni de profil déjà traité, création de match sans condition de course |
| Chat | Liste des conversations, messages texte en temps réel (WebSocket), heure d'envoi, non-lus, accusé « Lu », pagination, suppression locale, annulation du match |
| Notifications | Fil d'activité (nouveaux matchs), compteurs non lus sur les onglets, toasts en temps réel |
| Sécurité | Blocage (bidirectionnel, supprime le match), signalement (stocké pour modération + blocage automatique), liste des personnes bloquées |
| Confidentialité | Position arrondie à ~1 km, distances arrondies (jamais < 1 km), photos ré-encodées sans métadonnées EXIF/GPS, URLs de photos signées et expirantes |

## Stack technique

**Backend** — Go 1.24, Gin, PostgreSQL 16, `pgx/pgxpool` (pas d'ORM, SQL explicite), JWT HS256, bcrypt, `gorilla/websocket` (temps réel), `golang.org/x/image` (décodage WebP et redimensionnement des photos).

**Application** — Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 6 (stack + onglets), TanStack Query (cache serveur), `expo-secure-store` (jetons), `expo-image-picker` + `expo-image-manipulator` (photos), `expo-location` (position approximative), `expo-linear-gradient`, `@expo/vector-icons`.

**Outillage** — Docker / Docker Compose, GitHub Actions, ESLint (`eslint-config-expo`), Prettier, Jest (`jest-expo`, Testing Library), Playwright (E2E navigateur).

## Architecture

```text
.
├─ apps/mobile/                 Application Expo (iOS, Android, web)
│  ├─ App.tsx                   Providers : thème, cache, auth, temps réel, toasts
│  ├─ src/
│  │  ├─ api/                   Client REST (refresh automatique), endpoints typés, types
│  │  ├─ auth/                  Session (AuthProvider), stockage sécurisé des jetons
│  │  ├─ realtime/              Client WebSocket + mise à jour du cache
│  │  ├─ hooks/queries.ts       Requêtes TanStack Query et helpers de cache
│  │  ├─ navigation/            Pile d'auth, onboarding, onglets, écrans
│  │  ├─ features/              auth, onboarding, discover, profile, matches,
│  │  │                         chat, notifications, settings, safety
│  │  ├─ ui/                    Design system (Text, Button, TextField, Chip, Photo…)
│  │  ├─ theme/                 Palettes sombre/claire, espacements, rayons
│  │  └─ utils/                 Validation, formatage, libellés (+ tests)
│  ├─ e2e/web-flow.js           E2E navigateur (Playwright)
│  └─ scripts/                  Smoke test API, lancement sur téléphone
├─ services/api/
│  ├─ cmd/api/                  Serveur HTTP (arrêt propre)
│  ├─ cmd/seed/                 Données de démonstration (refuse la production)
│  └─ internal/
│     ├─ app/                   Composition (services + routeur) et tests d'intégration
│     ├─ platform/              config, db (+ migrations), middleware (auth, rate limit,
│     │                         sécurité), httpx, media (URLs signées), storage,
│     │                         mailer, realtime (hub WebSocket), logger
│     └─ features/              auth, profiles, photos, matching, chat,
│                               notifications, moderation
│                               (handler.go → service.go → repository.go)
├─ docker-compose.yml           PostgreSQL + API
├─ scripts/qa.sh / qa.ps1       Porte qualité complète
└─ docs/ARCHITECTURE.md         Détails d'architecture
```

Règles : handlers fins, logique métier dans les services, SQL uniquement dans les repositories, un seul serveur HTTP Gin, un seul pool PostgreSQL partagé. Le détail est dans [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Installation et lancement local

### Prérequis

- Docker + Docker Compose (ou PostgreSQL 16 local et Go 1.24+)
- Node.js 20.19+ et npm
- Expo Go sur votre téléphone, ou un émulateur Android / simulateur iOS, ou simplement un navigateur

### 1. Configurer

```bash
cp .env.example .env
# Générez un secret fort et collez-le dans JWT_SECRET :
openssl rand -hex 32
```

### 2. Démarrer PostgreSQL et l'API

```bash
docker compose up --build -d
curl http://localhost:18080/health   # {"status":"ok"}
```

Les migrations s'appliquent automatiquement au démarrage.

### 3. (Optionnel) Ajouter des profils de démonstration

```bash
docker compose exec api ./seed
# Une fois votre inscription terminée dans l'app (profil + photo), faites-vous « liker » par les profils démo :
docker compose exec api ./seed -likes votre@email.fr
```

### 4. Lancer l'application

```bash
cd apps/mobile
npm ci
cp .env.example .env        # puis renseignez EXPO_PUBLIC_API_URL
npm run web                 # navigateur (ajoutez http://localhost:8081 à ALLOWED_ORIGINS)
npm start                   # Expo Go / émulateurs
npm run start:phone         # détecte votre IP locale et l'injecte automatiquement
```

`EXPO_PUBLIC_API_URL` selon la cible :

| Cible | Valeur |
| --- | --- |
| Navigateur, simulateur iOS | `http://localhost:18080` |
| Émulateur Android | `http://10.0.2.2:18080` |
| Téléphone physique | `http://<IP_LAN>:18080` (**jamais** `localhost`) |

Si le port 18080 est déjà pris (`netstat -ano | findstr :18080` sous Windows, `lsof -i :18080` ailleurs), changez le port hôte dans `docker-compose.yml` et alignez `EXPO_PUBLIC_API_URL`.

### Lancer l'API sans Docker

```bash
cd services/api
export DATABASE_URL='postgres://app:app@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export ALLOWED_ORIGINS='http://localhost:8081'
go run ./cmd/api
go run ./cmd/seed            # données de démonstration
```

## Variables d'environnement

### API (`services/api`)

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `DATABASE_URL` | oui | — | Connexion PostgreSQL |
| `JWT_SECRET` | oui | — | Secret HS256, ≥ 32 caractères aléatoires (les valeurs « placeholder » sont refusées). Sert aussi à dériver la clé de signature des URLs de photos |
| `APP_ENV` | non | `development` | `development`, `test` ou `production`. En production : profils démo masqués, seed interdit, mode release |
| `PORT` | non | `8080` | Port HTTP |
| `UPLOAD_DIR` | non | `./data/uploads` | Stockage des photos (volume Docker `uploads`) |
| `ALLOWED_ORIGINS` | non | vide | Origines CORS autorisées (build web uniquement), séparées par des virgules |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | Envoi des codes de récupération. Sans SMTP : en développement les codes sont écrits dans les logs de l'API ; en production ils ne sont pas envoyés (avertissement au démarrage) |
| `POSTGRES_PASSWORD` | non | `app` | Mot de passe PostgreSQL utilisé par Docker Compose |

### Application (`apps/mobile`)

| Variable | Rôle |
| --- | --- |
| `EXPO_PUBLIC_API_URL` | URL publique de l'API. Elle est intégrée au bundle : **n'y mettez jamais de secret** |

Aucun secret n'est commité : `.env` est ignoré par git, seuls les `.env.example` sont versionnés.

## Base de données, migrations et seed

Schéma (migrations SQL dans `services/api/internal/platform/db/migrations`) :

| Table | Contenu |
| --- | --- |
| `users`, `sessions`, `password_reset_tokens` | Comptes (e-mail normalisé unique, hash bcrypt, drapeau `is_demo`), refresh tokens hachés, codes de récupération hachés |
| `profiles` | Prénom, date de naissance, genre, bio, métier, ville, type de relation, coordonnées arrondies, préférences (`interested_in`, âge, distance), visibilité, activité |
| `interests`, `user_interests` | Catalogue de 40 centres d'intérêt, sélection par membre (10 max) |
| `photos` | Clé de stockage, position 0–5 (unique par membre, 0 = principale), dimensions |
| `swipes` | Like / pass, clé primaire `(swiper, cible)` : aucun like répété possible |
| `matches` | Une ligne par paire, ordonnée (`user_a < user_b`) et unique |
| `conversations`, `conversation_participants`, `messages` | Conversation 1:1 par match, lecture (`last_read_at`), suppression locale (`hidden_at`) |
| `blocks`, `reports` | Blocages, signalements (motif, détails, statut de modération) |
| `notifications` | Notifications in-app |

Contraintes `CHECK` (âge ≥ 18, genres, distances, longueurs), clés étrangères `ON DELETE CASCADE` (la suppression d'un compte efface tout ce qui lui appartient) et index sur tous les chemins chauds (découverte, swipes, conversations, messages, notifications).

**Migrations** : appliquées au démarrage, une seule fois chacune, dans une transaction, enregistrées dans `schema_migrations`, protégées par un verrou consultatif (plusieurs instances peuvent démarrer en même temps). Pour en ajouter une, créez `005_xxx.sql` ; ne modifiez jamais une migration déjà déployée.

> Une base créée par l'ancien boilerplate générique est détectée et refusée : réinitialisez-la (`docker compose down -v`).

**Seed** : `go run ./cmd/seed` (ou `./seed` dans le conteneur) crée 14 membres de démonstration autour de Paris (`-lat`/`-lon` pour un autre lieu), avec des photos abstraites générées. Ils utilisent le domaine réservé `@demo.invalid`, le mot de passe `DemoPassword1`, sont marqués `is_demo`, affichent un badge « DÉMO » et sont **invisibles en production**. `-likes <email>` fait liker votre compte par les membres démo ; `-purge` les supprime.

## Tests et qualité

```bash
./scripts/qa.sh                    # tout : gofmt, vet, tests Go, build, tsc, ESLint, Prettier, Jest
# Windows : powershell -ExecutionPolicy Bypass -File .\scripts\qa.ps1
```

### API

```bash
cd services/api
go test ./...                                     # tests unitaires
DATABASE_URL_TEST='postgres://…/app_test?sslmode=disable' go test -race ./...
```

`DATABASE_URL_TEST` doit pointer vers une base **jetable** (elle est vidée à chaque test). Les tests d'intégration HTTP couvrent : santé, cycle d'authentification (rotation, révocation immédiate au logout), récupération de compte (usage unique, verrouillage après 5 essais), validation du profil (mineurs refusés, position arrondie), photos (types dangereux refusés, limite de 6, ordre, remplacement, URLs signées), découverte (préférences mutuelles, distance, pause, historique), likes (doublons refusés), match (y compris 2 likes simultanés → 1 seul match), chat (permissions : un tiers ne peut ni lire ni écrire, pagination, accusés de lecture, suppression locale), temps réel WebSocket, blocage, signalement, suppression de compte (données et fichiers).

### Application

```bash
cd apps/mobile
npm run typecheck && npm run lint && npm run format:check && npm test
```

### Bout en bout

```bash
# API démarrée (et APP_ENV != production) :
cd apps/mobile && npm run e2e:api                 # parcours complet via l'API
# Application web servie sur :8081 + Playwright installé :
npm run e2e:web                                   # inscription → onboarding (photo, position) → découverte
                                                  # → like → match → chat temps réel + « Lu » → suppression du compte
```

La CI GitHub Actions exécute tout cela : tests Go avec PostgreSQL et détecteur de courses, vérifications de l'app, build web, puis l'API Docker avec le smoke test et l'E2E navigateur.

## Build et déploiement

**API** : l'image `services/api/Dockerfile` (multi-étapes, utilisateur non root) contient `api` et `seed`. En production :

- `APP_ENV=production`, un `JWT_SECRET` unique et fort, SMTP configuré ;
- un volume persistant pour `UPLOAD_DIR` (ou une implémentation S3 de l'interface `storage.Storage`) ;
- TLS terminé par un reverse proxy qui transmet `X-Forwarded-Proto` (HSTS activé automatiquement) et supporte les WebSockets sur `/ws` ;
- le hub temps réel et le rate limiting sont en mémoire : pour plusieurs instances, ajoutez un bus partagé (Postgres `LISTEN/NOTIFY` ou Redis) derrière l'interface `realtime.Publisher`, et un limiteur partagé.

**Application** :

```bash
cd apps/mobile
npm run build:web                                 # export statique dans dist/
npx eas build --platform android|ios              # binaires natifs (compte Expo/EAS requis)
```

Définissez `EXPO_PUBLIC_API_URL` (HTTPS) au moment du build.

## Référence de l'API

Toutes les routes sauf `/health`, `/auth/*` et `/media/*` exigent `Authorization: Bearer <accessToken>`. Erreurs : `{"error": "message lisible", "code": "code_machine"}`.

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (base incluse) |
| POST | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | Session |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Récupération par code e-mail |
| GET / DELETE | `/me` | Compte courant / suppression (mot de passe requis) |
| POST | `/me/password` | Changement de mot de passe (révoque les autres sessions) |
| GET | `/interests` | Catalogue des centres d'intérêt |
| GET / PUT | `/profile` | Mon profil / création-modification |
| PUT / DELETE | `/profile/location` | Position approximative |
| PUT | `/profile/visibility` | Pause du profil |
| GET | `/profiles/:userId` | Profil public (si autorisé) |
| GET / POST | `/photos` | Mes photos / ajout (multipart `file`) |
| PUT / DELETE | `/photos/:id` | Remplacement / suppression |
| PUT | `/photos/order` | Ordre (le premier devient la photo principale) |
| GET | `/media/photos/:id?exp&sig` | Image (URL signée, expirante) |
| GET | `/discovery?limit=` | Prochains profils |
| POST | `/discovery/:userId/like`, `/discovery/:userId/pass` | Swipe (renvoie le match éventuel) |
| DELETE | `/matches/:matchId` | Annuler un match |
| GET | `/conversations`, `/conversations/:id` | Conversations (dernier message, non-lus) |
| GET / POST | `/conversations/:id/messages` | Messages (`before`, `limit`) / envoi |
| POST | `/conversations/:id/read` | Marquer comme lu |
| DELETE | `/conversations/:id` | Suppression locale |
| GET | `/notifications`; POST `/notifications/:id/read`, `/notifications/read-all` | Notifications |
| GET / POST | `/blocks`; DELETE `/blocks/:userId` | Blocages |
| POST | `/reports` | Signalement (bloque aussi) |
| GET | `/ws` | WebSocket : premier message `{"type":"auth","token":"…"}`, puis événements `message.new`, `conversation.read`, `match.new`, `match.removed`, `notification.new` |

## Décisions techniques et produit

- **On garde le socle existant** (Go/Gin/pgx/JWT, Expo/React Navigation/React Query) : il était sain. Les modules génériques sans rapport ou contraires au produit (posts, commentaires, fichiers génériques, facturation Stripe, multi-tenant, annuaire d'utilisateurs) ont été supprimés ; Tamagui, inutilisé, aussi.
- **Gratuité réelle** : aucune limite de likes. Les rate limits existent uniquement contre les abus, avec des plafonds très au-dessus d'un usage humain (120 swipes/min, 60 messages/min).
- **18 ans minimum**, vérifié côté serveur (et contraint en base). Les préférences d'âge sont **mutuelles** : chacun doit entrer dans la tranche de l'autre, tout comme le genre.
- **Position** : uniquement avec permission « au premier plan », arrondie à 0,01° (~1 km) avant stockage ; les autres ne voient qu'une distance arrondie, jamais inférieure à 1 km. Sans position, le filtre de distance ne s'applique pas. Sur Android, seule la localisation approximative est demandée.
- **Photos** : type réel détecté (pas l'extension), garde-fou contre les « bombes de décompression », redimensionnement à 1440 px, ré-encodage JPEG (supprime EXIF/GPS, neutralise les fichiers polyglottes). Elles sont servies via des URLs signées HMAC qui expirent (stables par tranche d'une heure pour profiter du cache) : l'autorisation se fait quand l'URL est émise.
- **Matching** : swipe et création du match dans une même transaction avec verrou consultatif par paire, donc deux likes simultanés donnent exactement un match. Les swipes sont conservés après un « unmatch » pour que les profils ne réapparaissent jamais. Le classement est isolé derrière l'interface `Ranker` (aujourd'hui : intérêt reçu, centres d'intérêt communs, proximité, activité récente) pour pouvoir le faire évoluer.
- **Chat** : une conversation n'existe qu'après un match ; toutes les requêtes passent par l'appartenance à la conversation (un non-membre reçoit 404, l'existence n'est pas divulguée). La suppression est **locale** (masquage pour soi) ; l'annulation du match et le blocage suppriment la conversation pour les deux.
- **Temps réel** : WebSocket natif côté client (fonctionne sur iOS, Android et web) ; le jeton est envoyé dans le premier message, jamais dans l'URL.
- **Signalement** : enregistré pour modération et bloque automatiquement la personne signalée. Il n'y a pas encore d'interface d'administration : la modération se fait sur la table `reports` (`status` : `open` → `reviewed`/`dismissed`).
- **Sessions** : jeton d'accès de 15 min vérifié contre la session à chaque requête (logout, reset et suppression sont immédiats), refresh token haché, rotation à usage unique, rafraîchissement transparent côté client.
- **Récupération de compte** : code de 8 caractères (30 min, usage unique, 5 essais), même réponse que l'e-mail existe ou non.
- **Notifications** : in-app et temps réel. Les notifications push natives (Expo Push) ne sont pas incluses : elles nécessitent un projet EAS et des identifiants propres à chaque déploiement.
- **Interface** : identité originale « Lueur » (lueur ambrée sur fond prune-encre, typographie système), mode sombre et clair automatiques, libellés accessibles, swipe doublé de boutons, textes en français.
