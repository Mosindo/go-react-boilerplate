# Lueur

**Lueur** est une application de rencontre **100 % gratuite** : pas d'abonnement, pas de paywall, pas de « boost »
payant, pas de limite artificielle de likes, pas de publicité. Elle permet de créer un compte, construire son profil
avec photos, découvrir des personnes compatibles à proximité, liker ou passer, obtenir un match quand l'intérêt est
réciproque, discuter en temps réel, recevoir des notifications, gérer sa confidentialité, bloquer ou signaler
quelqu'un, et supprimer son compte.

- `services/api` — API Go (Gin, PostgreSQL via pgx, sans ORM), WebSocket temps réel
- `apps/mobile` — application Expo / React Native (iOS, Android, Web), TypeScript

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Stack technique](#stack-technique)
3. [Architecture](#architecture)
4. [Installation et lancement local](#installation-et-lancement-local)
5. [Variables d'environnement](#variables-denvironnement)
6. [Base de données et migrations](#base-de-données-et-migrations)
7. [Données de démonstration (seed)](#données-de-démonstration-seed)
8. [Tests et qualité](#tests-et-qualité)
9. [Build et déploiement](#build-et-déploiement)
10. [Référence API](#référence-api)
11. [Décisions techniques et produit](#décisions-techniques-et-produit)

---

## Fonctionnalités

| Domaine | Détails |
| --- | --- |
| Compte | Inscription, connexion, sessions avec refresh token à rotation, récupération par code e-mail (8 caractères, 30 min, 5 essais), changement de mot de passe, suppression définitive du compte |
| Onboarding | Prénom, date de naissance (18 ans minimum, vérifié côté serveur), genre, personnes recherchées, photos, bio, centres d'intérêt, position approximative (facultative) |
| Profil | Édition, 1 à 6 photos (ajout, remplacement, ordre, photo principale, suppression), préférences (genres, âge, distance), confidentialité (profil masqué, distance affichée ou non) |
| Découverte | Cartes à swiper (glisser ou boutons), carrousel de photos, profil complet, centres d'intérêt communs mis en avant, distance arrondie |
| Matching | Like / passer ; match quand le like est réciproque ; aucun doublon, aucun like répété, aucun profil déjà traité qui réapparaît |
| Messagerie | Conversation après match, temps réel (WebSocket), heure d'envoi, lu / non lu, pagination, effacement local de l'historique, annulation du match |
| Notifications | Nouveau match, nouveau message (regroupés par conversation), badges non lus, temps réel |
| Sécurité | Blocage (ferme le match), signalement (bloque automatiquement), autorisations vérifiées côté serveur, rate limiting |
| Thème | Clair / sombre automatique, identité visuelle originale (prune et abricot) |

## Stack technique

**API** — Go 1.24, Gin, PostgreSQL 16, `pgxpool`, JWT HS256 (`golang-jwt/v5`), bcrypt, `gorilla/websocket`,
`golang.org/x/image` (décodage WebP et redimensionnement). Pas d'ORM, SQL explicite.

**Mobile** — Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 7 (stack + onglets),
TanStack Query 5, `expo-image` (cache), `expo-image-picker` + `expo-image-manipulator` (compression),
`expo-location` (position approximative), `expo-secure-store` (jetons). ESLint (config Expo) + Prettier, Jest
(`jest-expo`, Testing Library).

**Infra** — Docker, Docker Compose, GitHub Actions.

## Architecture

```text
.
├─ apps/mobile/
│  ├─ App.tsx                     providers : thème, React Query, session, temps réel
│  ├─ e2e/web/run.js              E2E navigateur (Playwright) du parcours critique
│  ├─ scripts/                    e2e-api.js (smoke API), start-phone.js
│  └─ src/
│     ├─ api/                     client HTTP unique (refresh automatique), types, erreurs → messages FR
│     ├─ session/                 SessionProvider, stockage sécurisé des jetons, QueryClient
│     ├─ realtime/                WebSocket + intégration au cache React Query
│     ├─ hooks/                   requêtes et helpers de cache
│     ├─ navigation/              Auth → Onboarding → Onglets + écrans empilés
│     ├─ screens/                 auth, onboarding, discover, matches, notifications, profile
│     ├─ components/              carrousel, grille photos, sélecteurs, carte de localisation
│     ├─ ui/                      design system (Text, Button, Input, Chip, Screen, états, toasts, dialogues)
│     ├─ theme/                   palettes clair / sombre, tokens
│     └─ lib/                     validation et formatage (testés)
├─ services/api/
│  ├─ cmd/api                     serveur HTTP (arrêt gracieux)
│  ├─ cmd/seed                    données de démonstration
│  └─ internal/
│     ├─ app/                     composition root + tests d'intégration
│     ├─ platform/                config, db (migrations), middleware (auth, rate limit, sécurité), httpx,
│     │                           authtoken (JWT), media (URLs signées), storage, imaging, mailer, realtime, logger
│     └─ features/                auth, profiles, photos, discovery, matches, safety, notifications
│                                 (chacune : model, repository, service, handler, routes)
├─ docker-compose.yml
└─ .github/workflows/ci.yml
```

Règles : handlers minces → services (règles métier) → repositories (SQL). Les dépendances entre features passent
par de petites interfaces (ex. `discovery` dépend d'un `ProfileService` et d'un `MatchNotifier`). Détails dans
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Installation et lancement local

Prérequis : Docker, Node.js 20+, npm. (Go 1.24+ seulement pour lancer l'API hors Docker.)

```bash
git clone <repo> && cd <repo>
cp .env.example .env
# Renseignez JWT_SECRET (aléatoire, ≥ 32 caractères) :
#   openssl rand -hex 32
```

### 1. API + PostgreSQL

```bash
docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}
```

Les migrations s'appliquent automatiquement au démarrage. Les photos sont stockées dans le volume `uploads`.

### 2. Application

```bash
cd apps/mobile
npm ci
npm run start          # puis i (iOS), a (Android) ou w (Web)
```

- Simulateur iOS / Web : l'API par défaut est `http://localhost:18080`.
- Émulateur Android : `http://10.0.2.2:18080` est utilisé automatiquement.
- **Téléphone physique** : jamais `localhost`. Utilisez l'IP LAN de votre machine :
  `EXPO_PUBLIC_API_URL=http://192.168.x.y:18080 npm run start`, ou `npm run start:phone` qui la détecte.
- Web : ajoutez l'origine (ex. `http://localhost:8081`) à `ALLOWED_ORIGINS`. Sur le Web, la session reste en
  mémoire (un rechargement demande de se reconnecter) : les jetons ne sont jamais écrits dans `localStorage`.

Si le port 18080 est déjà pris, changez le mapping dans `docker-compose.yml` (ex. `28080:8080`) et
`EXPO_PUBLIC_API_URL`.

### API sans Docker

```bash
cd services/api
export DATABASE_URL=postgres://app:app@localhost:5432/app?sslmode=disable
export JWT_SECRET=$(openssl rand -hex 32)
go run ./cmd/api
```

### Récupération de mot de passe en local

Sans `SMTP_HOST`, en `APP_ENV=development`, le code est écrit dans les logs de l'API (`docker compose logs api`,
événement `dev_mail`). En production, configurez un relais SMTP.

## Variables d'environnement

Toutes sont documentées dans [.env.example](.env.example).

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | oui | — | Secret HS256 (≥ 32 caractères, valeurs « placeholder » refusées). Sert aussi à dériver la clé des URLs de photos signées |
| `DATABASE_URL` | oui | — | Chaîne PostgreSQL |
| `APP_ENV` | non | `development` | `development`, `test` ou `production` |
| `PORT` | non | `8080` | Port HTTP de l'API |
| `UPLOAD_DIR` | non | `./data/uploads` | Stockage des photos |
| `ALLOWED_ORIGINS` | non | vide | Origines navigateur autorisées (CORS, WebSocket) |
| `TRUSTED_PROXIES` | non | vide | Proxys dont `X-Forwarded-For` est fiable (sinon l'IP réelle de connexion est utilisée) |
| `SHOW_DEMO_PROFILES` | non | `false` | Affiche les profils de démo aux vrais comptes (refusé en production) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | `587` pour le port | Envoi des codes de réinitialisation |
| `EXPO_PUBLIC_API_URL` | non | voir plus haut | URL de l'API pour l'app (publique : aucun secret) |

## Base de données et migrations

Migrations SQL embarquées dans le binaire (`services/api/internal/platform/db/migrations`), appliquées une seule
fois chacune au démarrage (table `schema_migrations`, verrou consultatif pour plusieurs instances, une transaction
par migration). Pour en ajouter une : créez `00N_description.sql`, ne modifiez jamais une migration déjà livrée.

Tables : `users`, `sessions`, `password_resets`, `profiles`, `preferences`, `interests` (catalogue), `user_interests`,
`photos`, `swipes`, `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`, `reports`,
`notifications`. Contraintes `CHECK` (âge, genre, longueurs, coordonnées), clés étrangères avec suppression en
cascade (suppression de compte = effacement complet ; les signalements sont conservés anonymisés), unicité
(`swipes` par paire orientée, `matches` par paire ordonnée `user_a_id < user_b_id`, position des photos) et index
pour chaque requête chaude.

> L'ancien schéma du boilerplate n'est pas migré : l'API refuse de démarrer sur une base contenant les anciennes
> tables. Repartez d'une base vide (`docker compose down -v`).

## Données de démonstration (seed)

```bash
# Avec Docker
docker compose exec api ./seed -like vous@exemple.com
# Sans Docker
cd services/api && go run ./cmd/seed -like vous@exemple.com
```

- Crée jusqu'à 20 profils marqués `is_demo`, avec des e-mails `@demo.lueur.invalid` (domaine réservé, jamais
  délivrable), des photos abstraites générées (jamais de vrais visages) et un badge « Démo » dans l'app.
- `-like <email>` : tous les profils de démo likent ce compte, pour obtenir un match dès que vous likez.
- `-lat/-lng` : zone géographique (Paris par défaut), `-reset` : supprime les comptes de démo existants.
- Les vrais comptes ne voient les profils de démo qu'avec `SHOW_DEMO_PROFILES=true`. Le seed et cette option sont
  refusés en `APP_ENV=production`.

## Tests et qualité

```bash
# API : format, analyse statique, tests unitaires + intégration
cd services/api
gofmt -l .
go vet ./...
DATABASE_URL_TEST=postgres://app:app@localhost:5432/app_test?sslmode=disable go test ./...
go build ./cmd/api ./cmd/seed
```

Les tests d'intégration (`internal/app/app_integration_test.go`) démarrent l'API complète sur une vraie base
PostgreSQL et couvrent : authentification (rotation, révocation immédiate, reset), profils et photos (validation,
fichiers dangereux, limites), découverte et matching (préférences réciproques, distance, doublons, likes
concurrents → un seul match), chat et permissions (un tiers ne lit ni n'écrit jamais), temps réel (WebSocket,
tickets), blocages et signalements, notifications, suppression de compte, accès aux photos signées. Sans
`DATABASE_URL_TEST`, ils sont ignorés.

```bash
# Mobile : typecheck, lint, format, tests unitaires et composants
cd apps/mobile
npm run typecheck && npm run lint && npm run format:check && npm test
```

**Smoke API** (parcours complet, utile aussi pour vérifier un téléphone sur le LAN) :

```bash
MOBILE_E2E_API_URL=http://localhost:18080 npm run e2e:api
```

**E2E navigateur** : deux sessions réelles (inscription → onboarding avec photo → découverte → like → match →
conversation temps réel avec accusé de lecture → notifications). Nécessite Playwright (`npm i -g playwright`) et
une API dont `ALLOWED_ORIGINS` contient l'origine du build web :

```bash
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
npx serve dist -l 8090        # ou tout serveur statique
E2E_WEB_URL=http://localhost:8090 E2E_API_URL=http://localhost:18080 npm run e2e:web
```

La CI (`.github/workflows/ci.yml`) exécute gofmt, vet, tests Go avec PostgreSQL et `-race`, build, typecheck,
lint, Prettier, Jest, build web, puis démarre la stack Docker et vérifie `/health`.

## Build et déploiement

**API** : l'image Docker (`services/api/Dockerfile`, multi-stage, utilisateur non root) contient `api` et `seed`.
En production :

- `APP_ENV=production`, `JWT_SECRET` fort et propre à l'environnement, PostgreSQL managé avec sauvegardes,
  `DATABASE_URL` en `sslmode=require`.
- HTTPS obligatoire via un reverse proxy (WebSocket : relayer `Upgrade`), `TRUSTED_PROXIES` réglé sur ce proxy.
- Volume persistant pour `UPLOAD_DIR` (ou une implémentation S3 de l'interface `storage.Storage`).
- SMTP configuré pour la récupération de compte.
- Plusieurs instances possibles : la diffusion temps réel passe par PostgreSQL `LISTEN/NOTIFY`. Le rate limiting
  est en mémoire par instance : placez un limiteur partagé (proxy, Redis) devant si vous scalez horizontalement.

**Mobile** : `EXPO_PUBLIC_API_URL=https://api.votre-domaine` puis EAS Build (`npx eas build -p ios|android`) ;
`npm run build:web` produit un site statique dans `dist/`.

## Référence API

Toutes les routes (sauf auth, santé et médias) exigent `Authorization: Bearer <accessToken>`. Erreurs :
`{"error": "<message>", "code": "<code>"}` ; l'app traduit les codes en français.

| Méthode | Route | Rôle |
| --- | --- | --- |
| GET | `/health` | Santé (API + base) |
| POST | `/auth/register`, `/auth/login` | Création de compte, connexion → jetons |
| POST | `/auth/refresh`, `/auth/logout` | Rotation / révocation du refresh token |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Code par e-mail, nouveau mot de passe |
| GET / PUT / DELETE | `/me`, `/me/password`, `/me` | Compte, mot de passe, suppression |
| GET / PATCH | `/profile/me` | Profil complet de l'utilisateur |
| PUT / DELETE | `/profile/me/location` | Position approximative |
| PUT | `/profile/me/preferences`, `/profile/me/settings` | Préférences, confidentialité |
| GET / POST | `/profile/me/photos` | Liste, ajout (multipart `photo`) |
| PUT / DELETE | `/profile/me/photos/:id`, `/profile/me/photos/order` | Remplacement, suppression, ordre |
| GET | `/media/photos/:id?exp&sig` | Photo via URL signée expirante |
| GET | `/interests`, `/profiles/:userId` | Catalogue, profil public autorisé |
| GET | `/discovery?limit=` | Profils éligibles classés |
| POST | `/swipes` | `{targetUserId, direction: like|pass}` → `{matched, match?}` |
| GET / DELETE | `/matches`, `/matches/:id` | Conversations ; annuler un match |
| GET / POST / DELETE | `/matches/:id/messages` | Messages paginés (`before`), envoi, effacement local |
| POST | `/matches/:id/read` | Accusé de lecture |
| GET / POST / DELETE | `/blocks`, `/blocks/:userId` | Blocages |
| POST | `/reports` | Signalement (+ blocage) |
| GET / POST | `/notifications`, `/notifications/:id/read`, `/notifications/read-all`, `/badges` | Notifications |
| POST / GET | `/realtime/ticket`, `/realtime?ticket=` | Ticket 60 s puis WebSocket |

Événements temps réel : `message.new`, `message.read`, `match.new`, `match.ended`, `notification.new`.

## Décisions techniques et produit

- **Conserver le socle existant** (Go/Gin/pgx, Expo, React Query) : il était sain. Supprimés car contraires au
  produit ou inutilisés : facturation Stripe (l'app est gratuite), multi-tenant, posts/commentaires/votes,
  annuaire `/users` (exposait les e-mails), Tamagui (non utilisé), scripts PowerShell obsolètes, doublon
  `infra/docker-compose.yml`.
- **Sécurité des sessions** : access token 15 min + vérification de la session à chaque requête, donc
  déconnexion, changement de mot de passe et suppression de compte prennent effet immédiatement. Refresh token
  à usage unique (rotation atomique). Validation JWT stricte (HS256 uniquement, `exp`/`iat`/`iss`/`aud`, usage).
- **Temps réel** : WebSocket authentifié par ticket à courte durée (le navigateur ne peut pas envoyer
  d'en-tête), fan-out via PostgreSQL `LISTEN/NOTIFY`, repli automatique en polling côté app si la connexion tombe.
- **Matching** : un swipe est une décision définitive (clé primaire), les deux likes d'une paire sont sérialisés
  par un verrou consultatif ; un match est créé une seule fois. L'éligibilité (genre, âge et distance réciproques,
  profils complets et visibles, blocages, déjà vus) est la même pour le fil et pour les swipes. Le classement
  (`discovery/ranking.go`) est isolé : like reçu, intérêts communs, activité récente, proximité, nouveaux profils.
- **Annuler un match ou bloquer** est définitif pour la paire (pas de réapparition).
- **Signaler** bloque automatiquement, pour protéger tout de suite. Les signalements sont stockés pour la
  modération (outil d'administration non inclus : à traiter via SQL dans la table `reports`).
- **Vie privée** : coordonnées arrondies à ~1 km avant stockage, jamais renvoyées ; distance affichée arrondie
  (« à moins de 2 km ») ; e-mail et date de naissance jamais exposés ; photos ré-encodées en JPEG côté serveur
  (métadonnées EXIF, dont le GPS, supprimées) et servies par URL signée expirante seulement à qui peut voir le profil.
- **Uploads** : 10 Mo maximum, type détecté sur le contenu (JPEG / PNG / WebP), 40 MP maximum (anti
  « decompression bomb »), 200 px minimum, clés de stockage aléatoires (pas de traversée de chemin).
- **Âge** : 18 ans minimum, vérifié côté serveur sur la date de naissance ; seul l'âge est affiché.
- **Notifications push natives** : non incluses (elles nécessitent un projet Expo/EAS et des certificats). Les
  notifications sont en temps réel dans l'app, avec badges. `expo-notifications` peut se brancher sur les mêmes
  événements.
- **Vérification d'e-mail** : non bloquante pour l'instant (la récupération de compte valide la possession de
  l'adresse au besoin).
