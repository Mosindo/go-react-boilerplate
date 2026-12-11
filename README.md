# Lueur — application de rencontre 100 % gratuite

Lueur est une application de rencontre complète, moderne et **entièrement gratuite** : pas d'abonnement, pas de paywall, pas de « boost » payant, pas de likes limités, pas de publicité. Deux personnes peuvent créer un compte, construire leur profil, se découvrir, se liker, matcher, discuter en temps réel, et gérer leur confidentialité et leur sécurité (blocage, signalement, suppression de compte).

- **Mobile** : React Native (Expo SDK 54), TypeScript, React Navigation, React Query — iOS, Android et Web.
- **API** : Go, Gin, PostgreSQL (pgx, SQL explicite, sans ORM), WebSocket (gorilla/websocket).
- **Infra** : Docker, Docker Compose, GitHub Actions.

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Architecture](#architecture)
3. [Installation et lancement local](#installation-et-lancement-local)
4. [Variables d'environnement](#variables-denvironnement)
5. [Base de données, migrations et seed](#base-de-données-migrations-et-seed)
6. [Tests et qualité](#tests-et-qualité)
7. [Build et déploiement](#build-et-déploiement)
8. [Référence de l'API](#référence-de-lapi)
9. [Principales décisions techniques et produit](#principales-décisions-techniques-et-produit)

---

## Fonctionnalités

| Domaine | Ce qui est livré |
| --- | --- |
| Compte | Inscription (confirmation 18+), connexion, sessions avec rotation des refresh tokens, récupération de compte par code à 6 chiffres envoyé par email, changement de mot de passe, déconnexion, **suppression définitive du compte et de toutes les données** (fichiers photo compris). |
| Onboarding | 5 étapes : prénom / date de naissance / genre → bio, métier, taille, ville, centres d'intérêt → photos → préférences de rencontre → position approximative. |
| Profil | Prénom, âge (jamais la date de naissance), genre, bio (500 car.), métier, taille, ville, jusqu'à 10 centres d'intérêt (36 au catalogue), 1 à 6 photos. |
| Photos | Upload, compression côté appareil, revalidation et ré-encodage côté serveur, ordre, photo principale, remplacement, suppression, URLs signées à durée de vie courte. |
| Découverte | Pile de cartes avec swipe (ou boutons), carrousel photos, distance approximative, centres d'intérêt communs mis en avant, profil complet. Filtrage **mutuel** (genre, âge, distance), jamais de profil déjà traité, bloqué ou masqué. |
| Matching | Like / passer ; like réciproque = match, sans doublon possible, y compris pour deux likes simultanés. Modale « C'est réciproque ». Suppression du match (unmatch). |
| Chat | Liste des conversations (nouveaux matchs + conversations), messages texte en temps réel (WebSocket), heure d'envoi, non-lus, accusés de lecture (désactivables), pagination, blocage et signalement depuis la conversation. |
| Notifications | Centre d'activité (nouveau match, message reçu hors ligne), badges, toasts temps réel, « tout marquer comme lu ». |
| Confidentialité | Mettre son profil en pause, masquer sa distance, désactiver les confirmations de lecture, gérer les membres bloqués. |
| Sécurité | Blocage bidirectionnel, signalement (avec capture des derniers messages comme preuve et blocage automatique), rate limiting, validation stricte côté serveur. |

---

## Architecture

```text
.
├─ apps/mobile/                 # Application Expo (iOS / Android / Web)
│  ├─ App.tsx                   # Racine : providers, navigation, bannières
│  ├─ e2e/                      # Test E2E UI (Playwright) + helpers
│  ├─ scripts/                  # Smoke test API, démarrage sur téléphone
│  └─ src/
│     ├─ api/                   # Client REST unique (refresh auto), types, endpoints
│     ├─ features/              # Logique et composants métier (profil, découverte, chat…)
│     ├─ hooks/                 # Auth et requêtes React Query
│     ├─ navigation/            # Pile auth / onboarding / app + onglets
│     ├─ realtime/              # Client WebSocket + synchronisation du cache
│     ├─ screens/               # Écrans
│     ├─ shared/                # Design system, layout, feedback, formatage
│     └─ store/                 # Stockage sécurisé des jetons
├─ services/api/                # API Go
│  ├─ cmd/api/                  # Point d'entrée + tests d'intégration HTTP
│  ├─ cmd/seed/                 # Données de démonstration (hors production)
│  └─ internal/
│     ├─ platform/              # Transverse : config, db+migrations, authn, httpx,
│     │                         # middleware (sécurité, CORS, rate limit), realtime,
│     │                         # storage, media (URLs signées), mailer, logger
│     └─ features/              # Domaines : auth, profiles, photos, discovery,
│                               # matching, chat, safety, notifications
├─ docs/ARCHITECTURE.md         # Détails d'architecture
├─ docker-compose.yml           # PostgreSQL + API
└─ .env.example                 # Variables documentées
```

Chaque feature backend suit `handler.go → service.go → repository.go` (+ `model.go`, `routes.go`) : les handlers sont fins, les règles métier sont dans les services, le SQL uniquement dans les repositories. Les features communiquent via de petites interfaces (`Notifier`, `Publisher`, `ProfileCards`…). Côté mobile, aucun écran n'appelle `fetch` directement : tout passe par `src/api`.

Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) pour le modèle de données, le temps réel et les flux de sécurité.

---

## Installation et lancement local

### Prérequis

- Go 1.24+
- Node.js 22+ et npm
- Docker + Docker Compose (ou un PostgreSQL 14+ local)
- Pour mobile : l'app Expo Go ou un émulateur ; pour le web : un navigateur

### 1. Configuration

```bash
cp .env.example .env
# Générer un secret fort et le reporter dans .env (JWT_SECRET=...)
openssl rand -hex 32
```

### 2. Démarrer PostgreSQL et l'API avec Docker

```bash
docker compose up --build -d
curl http://localhost:18080/health   # {"status":"ok"}
```

Les migrations s'appliquent automatiquement au démarrage de l'API.

### 2 bis. Ou lancer l'API sans Docker

```bash
docker compose up -d postgres         # ou votre propre PostgreSQL
cd services/api
export $(grep -v '^#' ../../.env | xargs)   # charge .env
export PORT=18080
go run ./cmd/api
```

### 3. (Optionnel) Données de démonstration

```bash
# Avec Docker :
docker compose exec api ./seed
# Sans Docker :
cd services/api && go run ./cmd/seed            # options : -lat 45.76 -lng 4.83 -count 30
```

Connectez-vous ensuite avec `demo@lueur.invalid` / `Demo12345` (ou `demo2@lueur.invalid` pour tester le chat à deux). La moitié des profils de démo ont déjà liké le compte principal : likez-les pour obtenir un match. Les profils sont placés autour de Paris : utilisez `-lat/-lng` pour votre ville.

### 4. Lancer l'application

```bash
cd apps/mobile
npm install
npm run web          # navigateur : http://localhost:8081
npm start            # QR code pour Expo Go / émulateurs
```

- Émulateur Android : l'URL par défaut `http://10.0.2.2:18080` fonctionne.
- Simulateur iOS / web : `http://localhost:18080`.
- **Téléphone physique** : ne jamais utiliser `localhost`. Définissez `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080` (ou utilisez `npm run start:phone`, qui détecte l'IP LAN) et vérifiez avec `curl http://<IP_LAN>:18080/health`.
- Pour le web, l'origine `http://localhost:8081` doit figurer dans `ALLOWED_ORIGINS` (valeur par défaut de `.env.example`).

Sans SMTP configuré, en développement, le code de récupération de mot de passe est affiché dans les logs de l'API (`docker compose logs api`).

---

## Variables d'environnement

Toutes sont documentées dans [`.env.example`](.env.example).

| Variable | Obligatoire | Rôle |
| --- | --- | --- |
| `JWT_SECRET` | oui | Secret HMAC (≥ 32 caractères, aléatoire) pour les jetons d'accès et la signature des URLs photo. |
| `DATABASE_URL` | oui (hors Compose) | Chaîne de connexion PostgreSQL. |
| `APP_ENV` | non (`development`) | `development`, `test` ou `production`. En production : profils de démo masqués, seed refusé, codes de récupération jamais journalisés. |
| `PORT` | non (`8080`) | Port d'écoute de l'API. |
| `ALLOWED_ORIGINS` | non | Origines navigateur autorisées (CORS + WebSocket), séparées par des virgules. |
| `TRUSTED_PROXIES` | non | Proxys dont `X-Forwarded-For` est fiable (IP client pour le rate limiting). Vide = aucun. |
| `UPLOAD_DIR` | non (`./data/uploads`) | Dossier de stockage des photos. |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` | non | Envoi des emails de récupération. `MAIL_FROM` requis si `SMTP_HOST` est défini. |
| `POSTGRES_*`, `API_HOST_PORT` | non | Paramètres Docker Compose. |
| `EXPO_PUBLIC_API_URL` | non en dev | URL de l'API pour l'app mobile. **Publique** (incluse dans le bundle) : n'y mettez jamais de secret. Obligatoire pour un build de production. |

---

## Base de données, migrations et seed

- **Migrations** : fichiers SQL dans `services/api/internal/platform/db/migrations`, embarqués dans le binaire et appliqués au démarrage, **une seule fois chacun** (table `schema_migrations`, verrou consultatif pour plusieurs instances, une transaction par fichier). Pour une évolution de schéma, ajoutez `005_xxx.sql`.
- **Tables** : `users`, `sessions`, `password_resets`, `profiles`, `preferences`, `interests`, `user_interests`, `photos`, `swipes`, `matches`, `messages`, `blocks`, `reports`, `notifications`.
- **Intégrité** : clés étrangères avec `ON DELETE CASCADE` (suppression de compte complète) ou `SET NULL` (historique de modération), contraintes `CHECK` (âge des préférences, genres, longueurs, coordonnées), unicités (`swipes` par paire orientée, `matches` par paire ordonnée `user_a_id < user_b_id`, photos par position).
- **Index** sur tous les chemins chauds : email, position géographique, swipes reçus, matchs par membre, messages `(match_id, created_at)`, messages non lus, notifications `(user_id, created_at)`, etc.
- **Ancienne base du boilerplate** : l'API refuse de démarrer sur un schéma non suivi de l'ancien boilerplate. Réinitialisez-la : `docker compose down -v`.
- **Seed** : `go run ./cmd/seed` crée des membres marqués `is_demo = true` avec des emails en `.invalid` et des photos abstraites générées (aucun visage réel). Il est relançable (il supprime d'abord les anciens comptes de démo) et refuse de s'exécuter avec `APP_ENV=production`, où l'API masque de toute façon les profils de démo.

---

## Tests et qualité

```bash
# API (Go) — formatage, analyse statique, tests unitaires + intégration, build
docker compose exec postgres createdb -U lueur lueur_test   # base dédiée aux tests, une fois
cd services/api
gofmt -l .                     # doit être vide
go vet ./...
DATABASE_URL_TEST=postgres://lueur:lueur@localhost:5432/lueur_test?sslmode=disable go test -race ./...
go build ./cmd/api ./cmd/seed

# Mobile — typecheck, lint, tests unitaires, build web
cd apps/mobile
npm ci
npm run typecheck
npm run lint
npm test
npm run build:web
```

Les tests d'intégration Go (`cmd/api/integration_test.go`) démarrent le vrai routeur sur une vraie base (ils sont ignorés si `DATABASE_URL_TEST` n'est pas défini) et couvrent : santé, cycle de vie de l'authentification (refresh, rejeu, logout, récupération), validation du profil, photos (upload, SVG refusé, URL signée, ordre, remplacement, suppression, accès d'un tiers), découverte (filtres mutuels, pas de fuite d'email ni de coordonnées), likes, match, likes simultanés → un seul match, chat temps réel, permissions des conversations, signalement + blocage, unmatch, pause de profil, suppression de compte.

**Tests de bout en bout** (API lancée sur `:18080`, build web servi sur `:8081`) :

```bash
cd apps/mobile
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
npx serve -s dist -l 8081 &          # ou tout serveur statique
npx playwright install chromium      # une fois
npm run e2e:smoke                    # parcours critique via l'API
npm run e2e:ui                       # parcours critique dans l'interface
```

`e2e:ui` pilote un vrai navigateur : inscription → onboarding complet (upload de photo, géolocalisation) → découverte → like d'un partenaire qui a déjà liké → match → envoi d'un message → réception de la réponse en temps réel. Des captures sont enregistrées dans `apps/mobile/.e2e/`. La CI GitHub Actions exécute toutes ces étapes, plus un build Docker vérifié par `/health`.

---

## Build et déploiement

**API**

```bash
docker build -t lueur-api ./services/api
docker run -p 8080:8080 -e APP_ENV=production -e JWT_SECRET=... -e DATABASE_URL=... \
  -e ALLOWED_ORIGINS=https://app.example.com -e TRUSTED_PROXIES=10.0.0.0/8 \
  -e SMTP_HOST=... -e MAIL_FROM=... -v lueur_uploads:/data/uploads lueur-api
```

Checklist de production :
- `APP_ENV=production`, `JWT_SECRET` aléatoire géré par un gestionnaire de secrets, PostgreSQL managé avec sauvegardes, `sslmode=require`.
- HTTPS obligatoire (terminaison TLS au proxy) : `TRUSTED_PROXIES` doit lister ce proxy ; la WebSocket passe alors en `wss://`.
- Volume persistant (ou stockage objet, voir `platform/storage`) pour `UPLOAD_DIR`.
- SMTP configuré pour la récupération de compte.
- Une seule instance d'API tant que le hub temps réel et le rate limiter sont en mémoire (voir décisions ci-dessous).

**Mobile** : builds natifs avec [EAS Build](https://docs.expo.dev/build/introduction/) (`eas build -p ios|android`) en définissant `EXPO_PUBLIC_API_URL=https://api.example.com`. Le web se publie avec `npm run build:web` (dossier `dist/`, à servir en statique).

---

## Référence de l'API

Toutes les routes, sauf mention contraire, exigent `Authorization: Bearer <accessToken>`. Les erreurs ont la forme `{"error": "...", "code": "..."}`.

| Méthode & route | Description |
| --- | --- |
| `GET /health` | Santé (public). |
| `POST /auth/register`, `POST /auth/login` | Création / connexion (public, limité par IP). |
| `POST /auth/refresh`, `POST /auth/logout` | Rotation / révocation du refresh token (public). |
| `POST /auth/password/forgot`, `POST /auth/password/reset` | Récupération par code email (public, limité). |
| `POST /auth/password/change` | Changement de mot de passe (révoque les autres sessions). |
| `GET /me`, `DELETE /me` | Compte courant / suppression définitive (mot de passe requis). |
| `GET /me/profile`, `PUT /me/profile` | Profil complet + état de l'onboarding / création-mise à jour. |
| `PUT /me/preferences`, `PUT /me/location` | Préférences et confidentialité / position approximative. |
| `GET /interests` | Catalogue des centres d'intérêt. |
| `GET /me/photos`, `POST /me/photos`, `PUT /me/photos/order`, `PUT /me/photos/:id`, `DELETE /me/photos/:id` | Gestion des photos (multipart, champ `photo`). |
| `GET /media/:key?exp=&sig=` | Fichier photo via URL signée (public, signé HMAC, expire). |
| `GET /profiles/:userId` | Profil public (si visible et non bloqué). |
| `GET /discovery?limit=&exclude=` | Prochains profils recommandés. |
| `POST /swipes` | `{targetUserId, action: like|pass}` → `{match}` éventuel. |
| `DELETE /matches/:matchId` | Unmatch. |
| `GET /conversations` | Matchs et conversations (dernier message, non-lus). |
| `GET/POST /conversations/:matchId/messages`, `POST /conversations/:matchId/read` | Messages paginés (`before`), envoi, lecture. |
| `GET /blocks`, `POST /blocks`, `DELETE /blocks/:userId`, `POST /reports` | Blocage et signalement. |
| `GET /notifications`, `POST /notifications/:id/read`, `POST /notifications/read-all` | Centre d'activité. |
| `GET /ws` | WebSocket : premier message `{"type":"auth","token":"..."}`, puis événements `message.created`, `message.read`, `match.created`, `match.removed`, `notification.created`. |

---

## Principales décisions techniques et produit

- **Construire sur l'existant** : la structure Go feature-first, l'auth à sessions et le client Expo ont été conservés. Retirés car contraires au produit ou inutilisés : facturation Stripe (l'app est gratuite), posts/commentaires/votes, multi-tenant, annuaire `/users` (qui exposait les emails de tous les membres), Tamagui (non utilisé), scripts PowerShell et Maestro.
- **Gratuité réelle** : aucune limite de likes, aucune fonctionnalité réservée. Le rate limiting (120 swipes/min, 40 messages/min…) ne sert qu'à bloquer les abus automatisés.
- **Révocation immédiate** : chaque requête vérifie que la session du jeton est active (1 lecture indexée). Déconnexion, récupération de compte et suppression coupent l'accès aussitôt, WebSocket compris.
- **Localisation minimale** : position demandée uniquement à l'étape dédiée (ou via « Mettre à jour ma position »), arrondie à ~1 km sur l'appareil puis à nouveau côté serveur. Seule une distance approximative (≥ 1 km, pas de 5 km au-delà de 10 km) est exposée ; les coordonnées ne sortent jamais de l'API. Android ne demande que `ACCESS_COARSE_LOCATION`.
- **Photos** : type détecté sur les octets (jamais sur le nom ou l'en-tête), protection contre les « bombes » de décompression, redimensionnement et ré-encodage JPEG qui suppriment les métadonnées EXIF/GPS et tout contenu caché. Fichiers nommés aléatoirement, servis uniquement via URLs signées (1 à 2 h) ; le chemin disque n'est jamais dérivé d'une entrée utilisateur.
- **Découverte** : l'éligibilité (préférences mutuelles, distance, blocages, profils déjà vus, profils en pause) est garantie en SQL ; le classement est un `Ranker` Go interchangeable et testé (intérêts communs, proximité, activité récente, complétude, bonus nouveaux profils). Pour changer d'algorithme, implémentez l'interface `discovery.Ranker`.
- **Matchs sans incohérence** : clé primaire sur `swipes`, paire canonique `user_a_id < user_b_id` unique sur `matches`, et verrou consultatif par paire pour que deux likes simultanés produisent exactement un match.
- **Unmatch / blocage** : suppriment le match et la conversation pour les deux personnes ; les swipes restent pour éviter toute réapparition. « Supprimer la conversation » = unmatch (pas de suppression unilatérale qui laisserait l'autre écrire dans le vide).
- **Limites connues assumées** : les preuves d'un signalement (derniers messages) sont conservées après suppression d'un compte, au titre de la modération ; les URLs photo déjà émises restent valides 1 à 2 h après un blocage ; la distance (arrondie, et changements de position limités à 10/h) reste une information approximative par nature.
- **Signalement** : enregistre motif, détails et les 50 derniers messages comme preuve (conservés même si un compte est supprimé), puis bloque automatiquement. La revue des signalements se fait en base (`reports.status`) ; une interface de modération est la prochaine étape naturelle.
- **Temps réel** : WebSocket authentifiée par le premier message (le jeton n'apparaît jamais dans une URL ni dans les logs), reconnexion avec backoff, resynchronisation REST à la reconnexion. Le hub est en mémoire : pour plusieurs instances, remplacez `realtime.Hub` par un broker partagé (PostgreSQL `LISTEN/NOTIFY`, Redis).
- **Notifications** : centre d'activité et événements temps réel. Pour éviter le spam, un message ne crée une notification que si le destinataire est hors ligne et uniquement pour le premier message non lu d'une série. Les notifications push natives (APNs/FCM via Expo) ne sont pas incluses : elles nécessitent des identifiants de projet propres à chaque déploiement.
- **Données de démonstration** : clairement séparées (`is_demo`, domaine `.invalid`, badge « Profil de démonstration », bio préfixée « [Démo] »), invisibles en production.
- **Identité visuelle** : « Lueur », thème sombre chaleureux (nuit aubergine, accent braise), typographie système, interface en français, composants accessibles (rôles, labels, cibles tactiles ≥ 36 px).
