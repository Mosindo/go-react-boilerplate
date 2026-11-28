# Braise

**Braise** est une application de rencontre moderne et **100 % gratuite** : pas d'abonnement, pas de paywall, pas de « boost » payant, likes illimités, aucune publicité.

Deux personnes peuvent créer un compte, compléter leur profil (photos, âge, centres d'intérêt, préférences), découvrir des profils proches, liker ou passer, matcher en cas d'intérêt réciproque, discuter en temps réel, et gérer leur confidentialité (blocage, signalement, pause du profil, suppression du compte).

- API : Go + Gin + PostgreSQL (`services/api`)
- Application : React Native / Expo, iOS, Android et web (`apps/mobile`)
- Infra : Docker / Docker Compose, GitHub Actions

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Stack technique](#stack-technique)
3. [Architecture](#architecture)
4. [Démarrage rapide (Docker)](#démarrage-rapide-docker)
5. [Variables d'environnement](#variables-denvironnement)
6. [Base de données et migrations](#base-de-données-et-migrations)
7. [Données de démonstration](#données-de-démonstration)
8. [Application mobile](#application-mobile)
9. [Développement sans Docker](#développement-sans-docker)
10. [Tests et qualité](#tests-et-qualité)
11. [Build](#build)
12. [Déploiement](#déploiement)
13. [Référence de l'API](#référence-de-lapi)
14. [Décisions techniques](#décisions-techniques)
15. [Limites connues et évolutions](#limites-connues-et-évolutions)

---

## Fonctionnalités

| Domaine | Ce qui est implémenté |
| --- | --- |
| Compte | Inscription, connexion, sessions avec rotation des refresh tokens, récupération de compte par code à 6 chiffres envoyé par e-mail, changement de mot de passe, suppression définitive du compte et de toutes les données associées |
| Onboarding | Prénom, date de naissance (18 ans minimum), genre, personnes recherchées, photos, bio, métier, ville, centres d'intérêt, localisation approximative — chaque étape est enregistrée côté serveur |
| Profil | Édition complète, 1 à 6 photos (ajout, remplacement, suppression, photo principale), aperçu public |
| Découverte | Pile de cartes avec swipe (et boutons équivalents pour l'accessibilité), carrousel de photos, profil complet, centres d'intérêt communs mis en avant, distance approximative |
| Matching | Like / passer, match uniquement si réciproque, aucun doublon même en cas de likes simultanés, un profil déjà traité ne réapparaît jamais |
| Chat | Conversation créée au match, messages texte, temps réel (WebSocket), heure d'envoi, accusé de lecture « Lu », compteurs de non-lus, pagination, envoi idempotent avec réessai, masquage local d'une conversation |
| Notifications | Notifications in-app (nouveau match, nouveau message — regroupées par conversation), badges, temps réel, « tout marquer comme lu » |
| Préférences | Genres recherchés, tranche d'âge, distance maximale, afficher ou non sa distance, mettre son profil en pause |
| Sécurité | Blocage (bidirectionnel, supprime le match), signalement (bloque aussi ; un profil signalé par 3 personnes est retiré de la découverte en attendant une modération), annulation de match |

---

## Stack technique

**Backend** — Go 1.24, Gin, PostgreSQL 16, `pgx/v5` (pool unique, SQL explicite, pas d'ORM), JWT HS256 (`golang-jwt/v5`), bcrypt, `gorilla/websocket`.

**Frontend** — Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 6 (native-stack + bottom-tabs), TanStack Query 5, `expo-secure-store` (tokens dans le trousseau), `expo-image-picker` + `expo-image-manipulator` (compression), `expo-location` (position approximative), `react-native-web` (build web utilisé pour les tests E2E).

**Qualité** — `go test` (unitaires + intégration sur PostgreSQL), `go vet`, `gofmt`, ESLint (`eslint-config-expo`), Prettier, tests unitaires `node:test`, scénario E2E API et scénario E2E UI Playwright, CI GitHub Actions.

---

## Architecture

```text
.
├─ apps/mobile/                 Application Expo (iOS, Android, web)
│  ├─ App.tsx                   Providers (safe area, React Query, auth, navigation, toasts)
│  ├─ src/
│  │  ├─ api/                   Client REST unique (refresh transparent) + modules par domaine
│  │  ├─ state/                 Session (SecureStore), auth, clés et hooks React Query
│  │  ├─ realtime/              Connexion WebSocket et synchronisation des caches
│  │  ├─ navigation/            Pile d'authentification, onboarding, onglets + écrans empilés
│  │  ├─ screens/               auth, onboarding, discover, matches, chat, profile, settings, activity
│  │  ├─ components/            Composants métier (photos, centres d'intérêt, signalement…)
│  │  ├─ ui/                    Design system (thème, typographie, boutons, champs, états)
│  │  └─ utils/                 Logique pure testée (format, validation, swipe)
│  ├─ tests/                    Tests unitaires (node --test)
│  └─ e2e/                      Scénarios E2E (API + Playwright web)
├─ services/api/                API Go
│  ├─ cmd/api/                  Point d'entrée (composition) + tests d'intégration HTTP
│  ├─ cmd/seed/                 Générateur de profils de démonstration
│  └─ internal/
│     ├─ platform/              config, db (migrations), middleware (auth, CORS, rate limit…),
│     │                         httpx, realtime (hub WebSocket), storage (fichiers + URLs signées),
│     │                         mailer, logger
│     └─ features/              auth, profiles, photos, matching, chat, safety, notifications
│                               (handler → service → repository, model, routes)
├─ docker-compose.yml
├─ .env.example
└─ docs/ARCHITECTURE.md         Détails : modèle de données, flux, sécurité
```

Chaque fonctionnalité backend suit `handler.go` (HTTP fin) → `service.go` (règles métier) → `repository.go` (SQL uniquement), avec `model.go` et `routes.go`. L'interface ne fait jamais d'appel réseau direct : tout passe par `src/api/client.ts`.

Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) pour le modèle de données et les flux détaillés.

---

## Démarrage rapide (Docker)

Prérequis : Docker (avec Compose v2), Node.js 20+ et npm pour l'application.

```bash
# 1. Configuration
cp .env.example .env
#    Renseignez au minimum JWT_SECRET et POSTGRES_PASSWORD :
#    JWT_SECRET=$(openssl rand -base64 48)
#    POSTGRES_PASSWORD=$(openssl rand -base64 24)

# 2. Base de données + API (migrations appliquées automatiquement)
docker compose up --build -d
curl http://localhost:18080/health          # {"status":"ok"}

# 3. (Optionnel) profils de démonstration autour de Paris
docker compose exec api ./seed -count 24 -lat 48.8566 -lng 2.3522

# 4. Application
cd apps/mobile
npm ci
npx expo start            # i = simulateur iOS, a = émulateur Android, w = navigateur
```

Sur un **téléphone physique**, n'utilisez jamais `localhost` : lancez `npm run start:phone` (détecte l'IP du réseau local) ou définissez `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080`. Si le port 18080 est déjà pris, changez `API_HOST_PORT` dans `.env` et l'URL de l'application en conséquence.

Pour tester seul un match complet : créez votre compte, terminez l'onboarding près de la zone de démo, puis relancez le seed avec `-like-email votre@email` — tous les profils de démo vous auront « liké » et chaque like de votre part créera un match.

---

## Variables d'environnement

Toutes sont documentées dans [`.env.example`](.env.example). Aucun secret n'est commité ; `.env` est ignoré par git.

| Variable | Requise | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | oui | — | Secret HMAC des JWT (≥ 32 caractères, valeurs d'exemple refusées). Sert aussi à dériver la clé de signature des URL de photos |
| `DATABASE_URL` | oui (hors compose) | — | Chaîne de connexion PostgreSQL |
| `PORT` | non | `8080` | Port d'écoute de l'API |
| `APP_ENV` | non | `development` | `development`, `test` ou `production` (désactive le mailer console et le seed) |
| `ALLOWED_ORIGINS` | non | vide | Origines CORS autorisées (build web uniquement) |
| `TRUSTED_PROXIES` | non | vide | Proxys autorisés à fournir `X-Forwarded-For` (sinon l'IP réelle est utilisée pour le rate limiting) |
| `UPLOAD_DIR` | non | `./data/uploads` | Dossier de stockage des photos (volume Docker en compose) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | Envoi des codes de récupération. Sans SMTP : codes affichés dans les logs en développement, récupération désactivée en production |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | compose | `braise` / — / `braise` | Base créée par docker compose |
| `API_HOST_PORT` | compose | `18080` | Port exposé sur la machine hôte |
| `EXPO_PUBLIC_API_URL` | app | `http://localhost:18080` (dev) | URL de l'API vue par l'application. Variable publique : jamais de secret |
| `SEED_DEMO_PASSWORD` | seed | aléatoire | Mot de passe commun des comptes de démo (sinon généré et affiché) |

---

## Base de données et migrations

- Les migrations SQL sont dans `services/api/internal/platform/db/migrations/`, embarquées dans le binaire et **appliquées automatiquement au démarrage**, une seule fois chacune (table `schema_migrations`), dans une transaction, sous verrou consultatif (plusieurs instances peuvent démarrer simultanément).
- Pour ajouter une migration : créer `003_description.sql` (ordre lexical). Ne jamais modifier une migration déjà appliquée.
- Schéma : `users`, `sessions`, `password_reset_codes`, `profiles`, `preferences`, `photos`, `interests`, `user_interests`, `swipes` (likes et « passer »), `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`, `reports`, `notifications`. Contraintes `CHECK`, clés étrangères, unicités et index sont détaillés dans [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
- Toutes les données d'un utilisateur sont en `ON DELETE CASCADE` sur `users` : supprimer le compte supprime tout (les signalements qu'il a émis sont conservés anonymisés pour la modération).
- Réinitialiser une base locale : `docker compose down -v` (supprime aussi les photos).
- Une base créée par l'ancien boilerplate générique est détectée et refusée avec un message explicite (repartir d'une base vide).

---

## Données de démonstration

```bash
# Docker
docker compose exec api ./seed -count 24 -lat 48.8566 -lng 2.3522 [-like-email moi@exemple.fr]
docker compose exec api ./seed -reset                # supprime toutes les données de démo

# Hors Docker
cd services/api && DATABASE_URL=... go run ./cmd/seed -count 24
```

Les profils de démonstration sont **clairement séparés** des vrais comptes : drapeau `users.is_demo`, domaine e-mail réservé `@demo.braise.invalid` (RFC 2606, ne peut recevoir aucun e-mail), illustrations abstraites générées (jamais de photos de personnes réelles), badge « Profil de démonstration » dans l'application. Le seed refuse de s'exécuter avec `APP_ENV=production` et `-reset` ne touche que les comptes portant à la fois le drapeau et le domaine réservé.

---

## Application mobile

```bash
cd apps/mobile
npm ci
npx expo start                  # simulateur / émulateur / Expo Go
npm run start:phone             # téléphone physique : utilise l'IP LAN automatiquement
npm run web                     # navigateur (développement et tests)
```

- Émulateur Android : l'URL par défaut est `http://10.0.2.2:18080`. Simulateur iOS et web : `http://localhost:18080`.
- Le build web nécessite `ALLOWED_ORIGINS` côté API (ex. `http://localhost:8081`).
- Les tokens sont stockés dans le trousseau (iOS) / Keystore (Android) via `expo-secure-store`. Sur le web, ils restent en mémoire (jamais dans `localStorage`) : recharger la page déconnecte.
- Permissions demandées uniquement au moment utile : photos (ajout d'une photo), localisation approximative (dernière étape de l'onboarding ou mise à jour volontaire). Android : permission `ACCESS_COARSE_LOCATION` uniquement.

---

## Développement sans Docker

```bash
# PostgreSQL 16 local, base vide
createdb braise

cd services/api
export DATABASE_URL='postgres://<user>:<password>@localhost:5432/braise?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
export PORT=18080 ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api
```

---

## Tests et qualité

```bash
# Backend (depuis services/api)
gofmt -l .                      # doit être vide
go vet ./...
DATABASE_URL_TEST='postgres://.../braise_test?sslmode=disable' go test ./...
go build ./cmd/api ./cmd/seed

# Frontend (depuis apps/mobile)
npm run typecheck
npm run lint
npm run format:check
npm test                        # tests unitaires (node:test)

# End-to-end (API lancée sur :18080 avec ALLOWED_ORIGINS=http://localhost:8081)
npm run e2e:api                 # scénario complet via l'API
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
npm run e2e:web                 # scénario UI Playwright (Chromium)
```

- **Tests unitaires Go** : âge et règle des 18 ans, arrondi de position et distance affichée, boîte englobante, validation des profils et préférences, classement de la découverte, traitement d'image (suppression EXIF/GPS, rejet des fichiers dangereux et des « bombes de décompression »), URLs signées, stockage, rate limiter, JWT (refus de `alg=none` et des mauvaises signatures), curseurs de pagination.
- **Tests d'intégration Go** (`cmd/api/*_test.go`, ignorés si aucune base n'est configurée) : authentification complète (rotation et révocation immédiate des sessions), rate limiting, récupération de compte, onboarding et photos, URLs signées, découverte (filtres mutuels genre / âge / distance), likes, doublons, matchs, **likes simultanés → un seul match**, chat (permissions, idempotence, pagination, non-lus, accusés de lecture, masquage), temps réel WebSocket, blocage, signalement et seuil de modération, suppression de compte (données et fichiers).
- **E2E API** (`e2e/api-smoke.mjs`) et **E2E UI** (`e2e/web/critical-flow.mjs`) : inscription → onboarding (upload de photo, géolocalisation) → découverte → like → match → conversation en temps réel dans les deux sens → accusé de lecture → blocage → suppression du compte.

La CI (`.github/workflows/ci.yml`) exécute tout cela, plus la construction et le healthcheck de l'image Docker.

---

## Build

- **Image API** : `docker build -t braise-api ./services/api` (multi-stage, binaire statique, utilisateur non root, contient `api` et `seed`).
- **Web** : `EXPO_PUBLIC_API_URL=https://api.example.com npm run build:web` → `apps/mobile/dist/` (fichiers statiques).
- **iOS / Android** : via [EAS Build](https://docs.expo.dev/build/introduction/) (`npx eas build`), avec `EXPO_PUBLIC_API_URL` défini pour le profil de build. Les identifiants `app.braise.mobile` sont à adapter.

---

## Déploiement

1. Une base PostgreSQL 16 managée ou un conteneur avec volume et sauvegardes.
2. L'image API derrière un reverse proxy TLS (Caddy, Nginx, Traefik…) ; configurer `TRUSTED_PROXIES` avec l'adresse du proxy, et transmettre les en-têtes `Upgrade`/`Connection` pour `/ws`.
3. `APP_ENV=production`, `JWT_SECRET` fort et unique, SMTP configuré pour la récupération de compte, `ALLOWED_ORIGINS` limité au domaine du site web s'il existe.
4. Un volume persistant (et sauvegardé) pour `UPLOAD_DIR`.
5. Une seule instance d'API : le hub temps réel et le rate limiter sont en mémoire (voir ci-dessous pour passer à plusieurs instances).

---

## Référence de l'API

Toutes les routes, sauf indication, exigent `Authorization: Bearer <accessToken>`. Erreurs : `{"error": "...", "code": "..."}` (+ `field` pour les validations, HTTP 422).

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (public) |
| POST | `/auth/register`, `/auth/login` | Création de compte / connexion (public, limité par IP) |
| POST | `/auth/refresh`, `/auth/logout` | Rotation / révocation du refresh token (public) |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Récupération de compte par code (public, limité) |
| GET / DELETE | `/me` | Compte courant / suppression (mot de passe requis) |
| PUT | `/me/password` | Changement de mot de passe |
| GET / PATCH | `/profile/me` | Profil complet (avec champs manquants) / mise à jour partielle |
| PUT | `/profile/me/preferences` | Préférences et confidentialité |
| PUT | `/profile/me/location` | Position (arrondie à ~1 km, limitée à 20/h) |
| GET / POST | `/profile/me/photos` | Photos / ajout (multipart `photo`, 10 Mo max) |
| PUT / DELETE | `/profile/me/photos/:photoId` | Remplacement / suppression |
| PUT | `/profile/me/photos/order` | Réordonner (la première est la principale) |
| GET | `/media/:key?exp=&sig=` | Photo via URL signée et expirante |
| GET | `/interests` | Catalogue des centres d'intérêt |
| GET | `/discovery?limit=` | Profils suivants à découvrir (classés) |
| GET | `/profiles/:userId` | Profil public (si éligible ou matché) |
| POST | `/swipes` | `{targetUserId, action: like\|pass}` → `{matched, match?}` |
| GET | `/matches?cursor=` | Matchs et conversations (pagination par curseur) |
| DELETE | `/matches/:matchId` | Annuler un match |
| GET / POST | `/conversations/:id/messages` | Messages (curseur) / envoi `{body, clientId}` |
| POST | `/conversations/:id/read` | Marquer comme lu |
| DELETE | `/conversations/:id` | Masquer localement |
| GET / POST | `/blocks` · DELETE `/blocks/:userId` | Personnes bloquées / bloquer / débloquer |
| POST | `/reports` | Signaler (bloque aussi) |
| GET | `/notifications`, `/notifications/unread-count` | Notifications / compteur |
| POST | `/notifications/:id/read`, `/notifications/read-all` | Lecture |
| GET | `/ws` | WebSocket ; premier message `{"type":"auth","token":"..."}`. Événements : `message.created`, `conversation.read`, `match.created`, `match.removed`, `notification.created` |

---

## Décisions techniques

- **Conserver la base existante** (Go/Gin/pgx, Expo/React Query) et la spécialiser plutôt que réécrire. Supprimés car contraires au produit ou inutilisés : facturation Stripe et abonnements (l'app est gratuite), organisations multi-tenant, posts/commentaires/votes, listing des utilisateurs (fuite d'e-mails), métadonnées de fichiers sans stockage réel, Tamagui (non utilisé), scripts QA PowerShell obsolètes.
- **Migrations suivies** au lieu de scripts rejoués à chaque démarrage.
- **Règles métier côté serveur** : un like n'est accepté que si la cible est éligible pour l'utilisateur (mêmes filtres que la découverte) ; le client ne peut pas cibler un identifiant arbitraire.
- **Matching sans course** : verrou consultatif transactionnel sur la paire ; paire stockée ordonnée (`user_a_id < user_b_id`) avec contrainte d'unicité.
- **Algorithme de recommandation évolutif** : les filtres stricts (préférences mutuelles, blocages, déjà vu, modération) sont en SQL ; l'ordre est délégué à une interface `Ranker` (implémentation actuelle : centres d'intérêt communs, proximité, activité récente, intérêt réciproque).
- **Vie privée de la localisation** : coordonnées arrondies à 0,01° (~1 km) avant stockage, jamais renvoyées ; distance affichée arrondie (au km jusqu'à 10 km, puis par paliers de 5 km) et masquable ; mises à jour limitées en fréquence (anti-trilatération).
- **Photos** : type détecté sur le contenu, dimensions vérifiées avant décodage, ré-encodage JPEG (supprime EXIF/GPS et toute charge cachée), redimensionnement, noms aléatoires, URLs signées HMAC expirant par fenêtres de 6 h (cache-friendly).
- **Sessions** : access token 15 min + refresh token rotatif à usage unique (haché en base) ; chaque requête vérifie que la session n'est pas révoquée (déconnexion, réinitialisation, suppression immédiates).
- **Temps réel** : WebSocket authentifié par le premier message (le token n'apparaît jamais dans une URL ni dans les logs) ; le client se resynchronise via REST à chaque reconnexion et repasse en polling si la connexion tombe.
- **Notifications** : uniquement créées par le serveur ; un seul « nouveau message » non lu par conversation.
- **Modération** : signaler bloque automatiquement ; 3 signalements ouverts de personnes distinctes retirent le profil de la découverte jusqu'à revue.
- **Thème sombre unique**, chaleureux et sobre, adapté à un usage le soir ; libellés en français.

Plus de détails dans [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## Limites connues et évolutions

- **Une instance d'API** : le hub WebSocket et le rate limiter sont en mémoire. Pour plusieurs instances, diffuser les événements via PostgreSQL `LISTEN/NOTIFY` ou Redis et partager le rate limiting.
- **Notifications push** (APNs/FCM via Expo) non incluses : les notifications sont in-app et temps réel. Ajout possible avec `expo-notifications` et une table de jetons d'appareil.
- **Outil de modération** : les signalements sont stockés (`reports`, statut `open`) mais il n'existe pas encore d'interface d'administration ; la revue se fait en SQL.
- **Stockage des photos** sur disque local (volume) ; l'interface `storage.Storage` permet de brancher un stockage objet (S3, GCS).
- **Vérification de l'âge** déclarative (date de naissance) ; une vérification d'identité nécessiterait un prestataire dédié.
