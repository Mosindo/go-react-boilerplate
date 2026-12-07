# Lueur — application de rencontre 100 % gratuite

Lueur est une application de rencontre complète (mobile iOS/Android + web) : inscription, profil avec photos, découverte de profils, likes, matchs réciproques, messagerie en temps réel, notifications, blocage, signalement et suppression de compte.

**Tout est gratuit, pour tout le monde** : aucun abonnement, aucun paywall, aucun « boost », aucun like limité, aucune publicité. Le seul plafond (120 swipes/minute) est une protection anti-robots, invisible pour un humain.

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Stack technique](#stack-technique)
3. [Architecture](#architecture)
4. [Installation](#installation)
5. [Variables d'environnement](#variables-denvironnement)
6. [Base de données et migrations](#base-de-données-et-migrations)
7. [Données de démonstration (seed)](#données-de-démonstration-seed)
8. [Lancement local](#lancement-local)
9. [Tests et qualité](#tests-et-qualité)
10. [Build et déploiement](#build-et-déploiement)
11. [Sécurité et vie privée](#sécurité-et-vie-privée)
12. [Principales décisions techniques](#principales-décisions-techniques)
13. [Référence de l'API](#référence-de-lapi)

---

## Fonctionnalités

| Domaine | Ce qui est livré |
| --- | --- |
| Compte | Inscription, connexion, sessions avec refresh token rotatif, déconnexion, récupération par code envoyé par e-mail, changement de mot de passe, suppression définitive du compte |
| Onboarding | 5 étapes : prénom / date de naissance (18+) / genre → qui rencontrer, âge, distance → photos → bio, métier, ville, objectif, centres d'intérêt → localisation (facultative) |
| Profil | Édition, aperçu « tel que les autres le voient », jusqu'à 6 photos (ajout, remplacement, suppression, réordonnancement, photo principale) |
| Découverte | Pile de cartes avec swipe (droite = j'aime, gauche = passer) **et** boutons accessibles, carrousel de photos, profil complet, distance approximative, centres d'intérêt communs mis en évidence |
| Matching | Like + like réciproque = match, sans doublon même en cas de likes simultanés ; un profil traité ne réapparaît jamais ; annulation du match |
| Messagerie | Conversation créée au match, messages texte en temps réel (WebSocket), heure d'envoi, état lu / envoyé, compteurs non lus, pagination, suppression locale de la conversation |
| Notifications | Nouveaux matchs et nouveaux messages (dédupliqués par conversation), badges, « tout marquer comme lu », préférences d'activation |
| Confidentialité | Mettre son profil en pause, masquer sa distance, supprimer sa position |
| Sécurité | Blocage (coupe le match et la conversation), signalement (bloque automatiquement), liste des personnes bloquées |
| UI | Identité visuelle originale (terracotta / cacao, titres à empattements), mode sombre automatique, états de chargement, vides et d'erreur, toasts, accessibilité (rôles, libellés, alternatives aux gestes) |

## Stack technique

| Couche | Choix |
| --- | --- |
| API | Go 1.24, Gin, PostgreSQL 16, `pgxpool`, SQL explicite (pas d'ORM), JWT HS256 + refresh tokens, `gorilla/websocket`, `golang.org/x/image` |
| Mobile / web | Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 6, TanStack Query 5, `expo-image`, `expo-image-picker`, `expo-image-manipulator`, `expo-location`, `expo-secure-store` |
| Qualité | `go test` (unitaires + intégration HTTP/DB), Jest (`jest-expo`), ESLint (`eslint-config-expo`), Prettier, test E2E API, test E2E navigateur (Playwright), flux Maestro natif |
| Infra | Docker (image non-root), Docker Compose, GitHub Actions |

## Architecture

```text
.
├─ apps/mobile/                 Application Expo (iOS, Android, web)
│  ├─ App.tsx                   Providers (thème, auth, navigation, toasts)
│  ├─ src/api/                  Client HTTP unique (refresh auto), endpoints typés, WebSocket
│  ├─ src/state/                Session, hooks React Query, temps réel, toasts
│  ├─ src/navigation/           Pile racine (auth / onboarding / app) + onglets
│  ├─ src/screens/              auth, onboarding, discover, chat, notifications, profile
│  ├─ src/components/           Éditeur de photos, sélecteurs, vue de profil
│  ├─ src/ui/                   Design system (Text, Button, TextField, Chip, Sheet…)
│  ├─ src/theme/                Palettes claire/sombre, ThemeProvider
│  ├─ src/lib/                  Validation, formatage, erreurs, image, localisation
│  ├─ e2e/web/                  Test E2E navigateur (Playwright)
│  ├─ e2e/maestro/              Flux E2E natif (Maestro)
│  └─ scripts/                  Test E2E API, lancement sur téléphone
├─ services/api/
│  ├─ cmd/api/                  Point d'entrée (composition) + tests d'intégration HTTP
│  ├─ cmd/seed/                 Données de démonstration
│  └─ internal/
│     ├─ platform/              config, db (+migrations), middleware (auth, rate limit,
│     │                         sécurité), httpx, storage, media (URLs signées),
│     │                         urlsign, mailer, realtime (hub WebSocket), logger
│     └─ features/              auth, profiles, photos, matching, chat,
│                               notifications, safety
├─ docker-compose.yml
└─ .env.example
```

Chaque fonctionnalité backend suit `handler → service → repository` (`handler.go`, `service.go`, `repository.go`, `model.go`, `routes.go`) : handlers fins, règles métier dans les services, SQL uniquement dans les repositories. Côté mobile, aucun écran n'appelle `fetch` : tout passe par `src/api`. Détails : [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Installation

Prérequis : Go 1.24+, Node.js 20+ (22 recommandé), npm, PostgreSQL 16 **ou** Docker.

```bash
git clone <repo> lueur && cd lueur
cp .env.example .env
# Générez un secret et collez-le dans JWT_SECRET :
openssl rand -hex 32

cd apps/mobile && npm ci && cd ../..
cd services/api && go mod download && cd ../..
```

## Variables d'environnement

Toutes sont documentées dans [.env.example](.env.example). Aucun secret n'est versionné ; `.env` est ignoré par git.

| Variable | Obligatoire | Description |
| --- | --- | --- |
| `JWT_SECRET` | oui | ≥ 32 caractères aléatoires (`openssl rand -hex 32`). Les valeurs d'exemple sont refusées au démarrage. |
| `DATABASE_URL` | oui (hors Compose) | URL PostgreSQL. |
| `APP_ENV` | non | `development` (défaut) ou `production`. En production, `SMTP_*` et `PUBLIC_API_URL` deviennent obligatoires. |
| `PORT` | non | Port HTTP de l'API (défaut `8080`). |
| `UPLOAD_DIR` | non | Dossier des photos (défaut `./data/uploads`, `/app/data/uploads` en Docker). |
| `PUBLIC_API_URL` | prod | URL publique de l'API, utilisée dans les URLs signées des photos. |
| `ALLOWED_ORIGINS` | non | Origines web autorisées par CORS (ex. `http://localhost:8081` pour Expo web). Inutile pour les applis natives. |
| `TRUSTED_PROXIES` | non | IP/CIDR des reverse proxies dont `X-Forwarded-For` est fiable (sinon ignoré). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | prod | Relais SMTP pour les codes de récupération. Sans `SMTP_HOST` (dev uniquement), le code est écrit dans les logs de l'API. |
| `POSTGRES_PASSWORD` | non | Mot de passe Postgres utilisé par Docker Compose. |
| `EXPO_PUBLIC_API_URL` | mobile | URL de l'API vue par l'application. **Public par nature** : n'y mettez jamais de secret. Sur un téléphone physique, utilisez l'IP LAN de votre ordinateur, jamais `localhost`. |

## Base de données et migrations

- Les migrations SQL sont dans `services/api/internal/platform/db/migrations` et embarquées dans le binaire.
- Elles s'appliquent **automatiquement au démarrage**, dans l'ordre, une seule fois chacune (table `schema_migrations`), dans une transaction, sous verrou consultatif (plusieurs instances peuvent démarrer en même temps).
- Pour ajouter une migration : créer `0NN_description.sql` (numéro suivant), ne jamais modifier une migration déjà livrée.

Tables principales : `users`, `sessions`, `password_reset_tokens`, `profiles`, `preferences`, `photos`, `interests`, `user_interests`, `swipes` (likes et « passer »), `matches`, `conversations`, `conversation_participants`, `messages`, `notifications`, `blocks`, `reports`.

Contraintes notables : un seul match par paire (`user_a_id < user_b_id` + `UNIQUE`), un seul swipe par paire orientée (clé primaire), positions de photos uniques et différées (réordonnancement atomique), `CHECK` sur les énumérations, âges, distances et longueurs, suppression en cascade des données personnelles (les signalements sont conservés avec la référence mise à `NULL`). Index dédiés à la découverte, aux likes reçus, aux conversations, messages et notifications.

## Données de démonstration (seed)

```bash
cd services/api
DATABASE_URL=postgres://postgres:postgres@localhost:5432/app?sslmode=disable \
  go run ./cmd/seed -count 24 -lat 48.8566 -lon 2.3522
# Pour obtenir des matchs immédiatement avec votre compte de test :
go run ./cmd/seed -like vous@exemple.com
# Tout supprimer :
go run ./cmd/seed -purge
```

Les comptes de démo sont clairement séparés : domaine réservé `@demo.lueur.invalid` (ne peut appartenir à personne), bio préfixée par `[Démo]`, photos abstraites générées (aucune photo de personne réelle), et la commande refuse de s'exécuter si `APP_ENV=production`. Mot de passe des comptes de démo : `Demo12345`. Avec Docker : `docker compose exec api ./seed -count 24`.

## Lancement local

### Option A — Docker Compose (API + PostgreSQL)

```bash
export JWT_SECRET=$(openssl rand -hex 32)
docker compose up --build -d
curl http://localhost:18080/health      # {"status":"ok"}
docker compose exec api ./seed -count 24
```

L'API écoute sur `http://localhost:18080` ; les photos sont dans le volume `uploads`.

### Option B — API en local

```bash
cd services/api
export DATABASE_URL=postgres://postgres:postgres@localhost:5432/app?sslmode=disable
export JWT_SECRET=$(openssl rand -hex 32)
export PORT=18080 ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api
```

### Application mobile

```bash
cd apps/mobile
npm run start          # puis i (iOS), a (Android) ou w (web)
npm run start:phone    # téléphone physique : détecte l'IP LAN et règle EXPO_PUBLIC_API_URL
```

Par défaut en développement, l'application vise `http://localhost:18080` (`http://10.0.2.2:18080` sur l'émulateur Android). Avant de déclarer l'app « prête » sur un téléphone : vérifiez `curl http://<IP_LAN>:18080/health` depuis le réseau du téléphone.

## Tests et qualité

```bash
# API
cd services/api
gofmt -l .                       # doit être vide
go vet ./...
DATABASE_URL=postgres://... go test -race ./...   # unitaires + intégration (base requise)
go build ./cmd/api ./cmd/seed

# Mobile
cd apps/mobile
npm run typecheck
npm run lint
npm run format:check
npm test

# E2E (API démarrée sur :18080 avec ALLOWED_ORIGINS=http://localhost:8099)
npm run e2e:api                                    # parcours complet via l'API
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
npm run e2e:web                                    # parcours complet dans un vrai navigateur (Playwright)
```

Couverture :

- **Unitaires Go** : validation de profil, âge, préférences, arrondi de position et flou de distance, règles de swipe/match, messages, signalements, mots de passe, e-mails, codes de récupération, pipeline photo (types dangereux, bombes de décompression, charge utile ajoutée, redimensionnement), JWT strict, rate limiter, URLs signées, stockage (traversée de chemin), hub WebSocket, configuration.
- **Intégration Go** (HTTP réel + PostgreSQL) : auth complète (rotation et révocation des refresh tokens), récupération et changement de mot de passe, profils, photos (limites, ordre, remplacement, URLs signées), découverte (filtres mutuels, distance, exclusion des profils traités, classement), likes/doublons/match, **likes simultanés → un seul match**, conversations (permissions, pagination, lu/non-lu, suppression locale), temps réel, notifications, blocage, signalement, annulation de match, suppression de compte (données et fichiers).
- **Unitaires mobile** (Jest) : validation des formulaires, formatage FR, messages d'erreur, refresh de session mutualisé.
- **E2E** : `e2e:api` (Node, sans dépendance) et `e2e:web` (Playwright : inscription → onboarding avec photo et géolocalisation → découverte → like → match → message → réponse reçue en temps réel → accusé de lecture → activité). Flux natif équivalent pour Maestro : `apps/mobile/e2e/maestro/critical-flow.yaml`.

La CI GitHub Actions (`.github/workflows/ci.yml`) exécute tout cela, plus un build Docker et un `docker compose up` avec contrôle de santé et seed.

## Build et déploiement

**API** — image Docker multi-étapes, binaire statique, utilisateur non-root, volume pour les photos :

```bash
docker build -t lueur-api ./services/api
docker run -p 8080:8080 \
  -e APP_ENV=production -e DATABASE_URL=... -e JWT_SECRET=... \
  -e PUBLIC_API_URL=https://api.example.com -e SMTP_HOST=... -e SMTP_FROM=... \
  -v lueur-uploads:/app/data/uploads lueur-api
```

En production : placez l'API derrière un reverse proxy TLS (et renseignez `TRUSTED_PROXIES`), sauvegardez PostgreSQL **et** le volume des photos. Le hub temps réel et le rate limiting sont en mémoire : pour plusieurs instances, ajoutez l'affinité de session (sticky sessions) ou faites évoluer `realtime.Hub.Publish` vers PostgreSQL `LISTEN/NOTIFY` ou Redis (l'interface `Publisher` est déjà isolée), et le stockage local vers S3 (interface `storage.Storage`).

**Mobile** — builds natifs avec EAS (`npx eas build -p ios|android`) en définissant `EXPO_PUBLIC_API_URL` vers l'URL HTTPS publique ; build web statique avec `npm run build:web` (dossier `dist/`, à servir avec une redirection SPA vers `index.html`, et l'origine ajoutée à `ALLOWED_ORIGINS`).

## Sécurité et vie privée

- **Authentification** : bcrypt, politique de mot de passe (8–72 octets, lettre + chiffre), e-mails normalisés, JWT HS256 de 15 min avec vérification stricte de l'algorithme, de l'expiration et des claims ; refresh tokens aléatoires stockés hachés, rotatifs, révocables ; changement/réinitialisation du mot de passe = révocation des autres sessions.
- **Autorisations côté serveur** sur chaque route : un membre ne lit/écrit que dans les conversations dont il est participant, d'un match actif, sans blocage ; sinon `404` (l'existence ne fuit pas). Les photos sont servies via des URLs signées (HMAC, ~1 h) émises uniquement aux personnes autorisées.
- **Uploads** : taille limitée, type détecté sur les octets, dimensions vérifiées avant décodage, ré-encodage JPEG qui supprime les métadonnées EXIF (dont le GPS) et toute charge utile ajoutée, noms de fichiers aléatoires, stockage hors racine web, clés validées contre la traversée de chemin. Le téléphone recompresse déjà l'image avant l'envoi.
- **Localisation** : demandée seulement si l'utilisateur l'active, précision faible, arrondie à ~1 km sur le téléphone **et** sur le serveur, jamais renvoyée ; seule une distance floutée (pas de 1 km jusqu'à 10 km, puis 5 km) est affichée, et peut être masquée.
- **Âge** : 18 ans minimum vérifié côté serveur ; la date de naissance n'est jamais exposée (seul l'âge) et ne peut plus être modifiée après création.
- **Abus** : rate limiting par IP (global, auth, récupération) et par utilisateur (swipes, messages, uploads, signalements) ; `X-Forwarded-For` ignoré hors proxies de confiance ; timeouts HTTP (anti-Slowloris) ; en-têtes de sécurité ; logs sans jetons ni mots de passe.
- **Récupération de compte** : code à 8 caractères, haché, 30 min, 5 essais max, à usage unique, anti-spam, sans révéler si un e-mail existe.
- **Suppression de compte** : confirmation par mot de passe, suppression en cascade de toutes les données personnelles, des messages et des fichiers photo, déconnexion temps réel immédiate.
- **Mobile** : jetons dans le trousseau (`expo-secure-store`) ; sur le web, jetons en mémoire uniquement (jamais dans `localStorage`).

## Principales décisions techniques

- **Conserver la base existante** (Go/Gin/pgx, Expo/React Query) : elle était saine ; le domaine générique (posts, commentaires, facturation Stripe, liste des utilisateurs) a été retiré car inutile ou contraire au produit (gratuité, vie privée). Les tables correspondantes sont supprimées par migration.
- **Matching atomique** : verrou consultatif PostgreSQL par paire + contrainte `UNIQUE` → jamais de match en double, même si deux personnes se likent à la même milliseconde ; le match crée sa conversation dans la même transaction.
- **Recommandation** : filtre SQL mutuel (genres, âges, distance), exclusion des profils déjà traités et des blocages, puis classement isolé dans une seule requête (`candidatesSQL`) : personnes qui vous ont déjà liké, intérêts communs, activité récente. Remplaçable sans toucher au reste.
- **Temps réel** : WebSocket avec authentification dans la première trame (le jeton n'apparaît jamais dans une URL ou un log), fermeture à l'expiration du jeton puis reconnexion après refresh ; toute écriture passe par l'API REST (validation et autorisation en un seul endroit) ; repli en polling si la connexion tombe.
- **Notifications** : in-app + temps réel. Les notifications push système (Expo Push / APNs / FCM) ne sont pas activées car elles exigent des comptes développeurs et identifiants propres au déploiement ; le module `notifications.Service.Notify` est le point unique où les brancher.
- **Signaler = bloquer** : le signalement bloque automatiquement pour protéger immédiatement la personne qui signale. Les signalements sont conservés (statut `open`) pour une future interface de modération.
- **Fin de match** : annuler un match ou bloquer rend la conversation inaccessible aux deux personnes ; les messages sont conservés tant que les comptes existent (preuves en cas de signalement) et supprimés avec le compte.
- **Date de naissance figée** après l'inscription pour empêcher la manipulation de l'âge.
- **Web** : servi par Expo/react-native-web pour le développement, la démo et les tests E2E automatisés en navigateur.

## Référence de l'API

Toutes les réponses d'erreur ont la forme `{"error": "message", "code": "code_stable"}`.

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (base incluse) |
| POST | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | Sessions |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Récupération de compte |
| GET / DELETE | `/me` | Compte courant / suppression (mot de passe requis) |
| PUT | `/me/password` | Changement de mot de passe |
| GET / PUT | `/me/profile` | Profil (création/mise à jour) |
| GET / PUT | `/me/preferences` | Préférences de recherche et de notifications |
| PUT | `/me/privacy` | Visibilité, masquage de la distance |
| PUT / DELETE | `/me/location` | Position approximative |
| GET | `/interests` | Centres d'intérêt disponibles |
| GET / POST | `/me/photos` | Photos (upload multipart, champ `photo`) |
| PUT / DELETE | `/me/photos/:photoId` | Remplacer / supprimer |
| PUT | `/me/photos/order` | Réordonner (`photoIds`) |
| GET | `/media/photos/:photoId?exp&sig` | Fichier photo (URL signée) |
| GET | `/profiles/:userId` | Profil public |
| GET | `/discover?limit=` | Profils recommandés |
| POST | `/swipes` | `{targetUserId, action: like|pass}` → `{matched, match}` |
| DELETE | `/matches/:matchId` | Annuler un match |
| GET | `/conversations` | Matchs et conversations |
| GET / POST | `/conversations/:id/messages?before=&limit=` | Messages (pagination par curseur) / envoi |
| POST | `/conversations/:id/read` | Marquer comme lu |
| DELETE | `/conversations/:id` | Supprimer l'historique pour soi |
| GET | `/notifications`, `/notifications/unread-count` | Notifications |
| POST | `/notifications/:id/read`, `/notifications/read-all` | Lecture |
| GET / POST | `/blocks` · DELETE `/blocks/:userId` | Blocages |
| POST | `/reports` | Signalement (`fake_profile`, `inappropriate_content`, `harassment`, `spam`, `underage`, `other`) |
| GET | `/ws` | WebSocket temps réel (`{"type":"auth","token":…}` en première trame) |

---

Voir aussi : [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) · [CONTRIBUTING.md](CONTRIBUTING.md) · [CHANGELOG.md](CHANGELOG.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
