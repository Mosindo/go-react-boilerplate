# Lueur

**Lueur** est une application de rencontre moderne, **100 % gratuite** : pas d'abonnement, pas de paywall, pas de « boost » payant, pas de likes limités, pas de publicité. Toutes les fonctionnalités sont accessibles à tout le monde.

Deux personnes peuvent : créer un compte, construire leur profil (photos, bio, centres d'intérêt, préférences), découvrir des profils proches, liker ou passer, matcher quand l'intérêt est réciproque, discuter en temps réel, recevoir des notifications, gérer leur confidentialité, bloquer ou signaler quelqu'un et supprimer leur compte.

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Stack technique](#stack-technique)
3. [Architecture](#architecture)
4. [Démarrage rapide (Docker)](#démarrage-rapide-docker)
5. [Lancement sans Docker](#lancement-sans-docker)
6. [Variables d'environnement](#variables-denvironnement)
7. [Base de données et migrations](#base-de-données-et-migrations)
8. [Données de démonstration](#données-de-démonstration)
9. [Application mobile](#application-mobile)
10. [Tests et qualité](#tests-et-qualité)
11. [Build et déploiement](#build-et-déploiement)
12. [Référence de l'API](#référence-de-lapi)
13. [Décisions techniques](#décisions-techniques)
14. [Sécurité et vie privée](#sécurité-et-vie-privée)
15. [Limites connues et évolutions](#limites-connues-et-évolutions)

---

## Fonctionnalités

| Domaine | Ce qui est livré |
| --- | --- |
| Compte | Inscription (consentement 18+), connexion, sessions avec rotation du refresh token, mot de passe oublié (code par email), changement de mot de passe (déconnecte les autres appareils), suppression définitive du compte |
| Onboarding | 6 étapes : prénom + date de naissance + genre, bio / métier / taille / objectif, centres d'intérêt (catalogue de 36), photos, localisation, préférences |
| Profil | Édition, 1 à 6 photos (ajout, remplacement, suppression, photo principale, réordonnancement), aperçu « comme les autres me voient » |
| Découverte | Pile de cartes animée (swipe ou boutons), navigation entre photos, profil complet, distance approximative, centres d'intérêt |
| Matching | Like / pass, match réciproque sans doublon ni course, profils déjà traités jamais reproposés, annulation de match |
| Chat | Conversations ouvertes uniquement après un match, temps réel (WebSocket), heure d'envoi, lu / non lu, accusés de lecture, pagination, envoi optimiste avec relance, suppression locale, idées pour briser la glace |
| Notifications | Nouveau match, nouveau message (dédupliqué par conversation), like reçu (anonyme), badges, « tout marquer comme lu », temps réel |
| Confidentialité | Masquer son profil (pause), masquer sa distance, position arrondie à ~1 km et jamais exposée, métadonnées photo (GPS EXIF) supprimées |
| Sécurité | Blocage, signalement (bloque automatiquement, masque le profil après 3 signalements distincts), liste des membres bloqués, déblocage |
| UI | Identité visuelle originale (terracotta sur crème / braise sur prune), mode sombre automatique, états de chargement / vides / erreurs, toasts, accessibilité (rôles, labels, contrôles ajustables) |

## Stack technique

- **API** : Go 1.24, Gin, PostgreSQL 16, `pgxpool`, JWT HS256, bcrypt, SQL explicite (pas d'ORM), `gorilla/websocket` pour le temps réel.
- **Mobile** : React Native 0.81 / Expo SDK 54, TypeScript strict, React Navigation 6 (stack + onglets), TanStack Query 5, `expo-image`, `expo-image-picker`, `expo-image-manipulator`, `expo-location`, `expo-secure-store`.
- **Infra** : Docker, Docker Compose, GitHub Actions.
- **Qualité** : `gofmt`, `go vet`, tests Go unitaires + intégration (Postgres réel, détecteur de courses), `tsc`, ESLint (`eslint-config-expo`), Prettier, `node:test`, smoke test API, E2E navigateur Playwright.

## Architecture

```text
.
├─ apps/mobile/                 Application Expo (iOS, Android, web)
│  ├─ App.tsx                   Providers (thème, React Query, session) + navigation
│  ├─ src/api/                  Client HTTP (refresh auto), endpoints typés, types
│  ├─ src/hooks/                Session, requêtes React Query, temps réel, photos, sécurité
│  ├─ src/features/             Écrans par domaine (auth, onboarding, discover, chat, …)
│  ├─ src/ui/                   Design system (Text, Button, TextField, Chip, …)
│  ├─ src/theme/                Palette claire/sombre, typographie, espacements
│  ├─ src/lib/                  Fonctions pures (formatage, validation, libellés)
│  ├─ test/                     Tests unitaires (node:test)
│  ├─ e2e/                      Parcours critique navigateur (Playwright)
│  └─ scripts/                  Smoke test API, serveur web statique, démarrage téléphone
├─ services/api/
│  ├─ cmd/api/                  Point d'entrée + composition (router.go) + tests d'intégration
│  ├─ cmd/seed/                 Générateur de profils de démo
│  └─ internal/
│     ├─ platform/              Transverse : config, db + migrations, middleware, httpx,
│     │                         ratelimit, realtime, storage, mailer, logger
│     └─ features/              auth, profiles, photos, discovery, matches, chat,
│                               moderation, notifications, realtime
├─ docs/ARCHITECTURE.md         Détails d'architecture
└─ docker-compose.yml           Postgres + API
```

Chaque fonctionnalité backend suit `handler → service → repository` (`handler.go`, `service.go`, `repository.go`, `model.go`, `routes.go`) : handlers fins, règles métier dans les services, SQL uniquement dans les repositories. Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Démarrage rapide (Docker)

Prérequis : Docker, Node.js 22+, npm.

```bash
cp .env.example .env
# Renseigner JWT_SECRET (32 caractères minimum), par exemple :
#   echo "JWT_SECRET=$(openssl rand -base64 48)" >> .env
docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}
```

Ajouter des profils de démo (facultatif, voir plus bas) :

```bash
docker compose exec api ./seed -likes-for ton.email@exemple.fr
```

Lancer l'application :

```bash
cd apps/mobile
cp .env.example .env          # EXPO_PUBLIC_API_URL
npm ci
npm start                     # puis « i » (iOS), « a » (Android) ou « w » (web)
```

## Lancement sans Docker

```bash
# 1. PostgreSQL 16 local avec une base « app »
# 2. API
cd services/api
export APP_ENV=development
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/app?sslmode=disable"
export JWT_SECRET="$(openssl rand -base64 48)"
export PORT=18080 ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api
```

Les migrations s'appliquent automatiquement au démarrage.

## Variables d'environnement

API (`.env.example` à la racine) :

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `DATABASE_URL` | oui | — | Chaîne de connexion PostgreSQL |
| `JWT_SECRET` | oui | — | Clé HS256, ≥ 32 caractères, valeurs « placeholder » refusées |
| `APP_ENV` | non | `production` | `development`, `production` ou `test` |
| `PORT` | non | `8080` | Port HTTP (Docker expose `18080`) |
| `MEDIA_SIGNING_SECRET` | non | dérivé de `JWT_SECRET` | Clé des URLs de médias signées |
| `UPLOAD_DIR` | non | `./data/uploads` | Stockage des photos (`/data/uploads` dans Docker, volume dédié) |
| `ALLOWED_ORIGINS` | non | vide | Origines CORS autorisées (web uniquement) |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies autorisés à fournir `X-Forwarded-For` |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | Envoi des codes de réinitialisation. Sans SMTP, le code est affiché dans les logs **en développement uniquement** |
| `DATABASE_URL_TEST` | tests | — | Base **dédiée** aux tests d'intégration (elle est vidée) |

Mobile (`apps/mobile/.env.example`) :

| Variable | Rôle |
| --- | --- |
| `EXPO_PUBLIC_API_URL` | URL de l'API. Sur téléphone physique, utiliser l'IP LAN (`http://192.168.x.x:18080`), jamais `localhost` |

Aucun secret n'est présent dans l'application : seules les variables `EXPO_PUBLIC_*` sont embarquées.

## Base de données et migrations

- Migrations SQL embarquées dans le binaire : `services/api/internal/platform/db/migrations/`.
- Appliquées au démarrage, **une seule fois chacune**, dans l'ordre, chacune dans une transaction, suivies dans `schema_migrations`, protégées par un verrou consultatif (plusieurs instances peuvent démarrer en même temps).
- Ajouter une migration : créer `003_description.sql` (ne jamais modifier une migration déjà appliquée).
- Une base créée par l'ancien boilerplate SaaS est détectée et refusée avec un message explicite (repartir d'une base vide : `docker compose down -v`).

Tables : `users`, `sessions`, `password_resets`, `profiles`, `preferences`, `interests`, `user_interests`, `photos`, `swipes`, `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`, `reports`, `notifications`. Toutes les données personnelles sont reliées à `users` par des clés étrangères `ON DELETE CASCADE` ; les signalements conservent une trace (`ON DELETE SET NULL`). Contraintes `CHECK` sur les valeurs métier (âge, genres, distances, longueurs), unicité des paires (swipes, matchs, blocages), index sur tous les chemins chauds (découverte, listes de conversations, messages, notifications).

## Données de démonstration

```bash
cd services/api
APP_ENV=development DATABASE_URL=... JWT_SECRET=... go run ./cmd/seed \
  -count 20 -lat 48.8566 -lng 2.3522 -radius-km 15 -likes-for ton.email@exemple.fr
```

- Refusé si `APP_ENV=production`.
- Chaque compte de démo a `users.is_demo = TRUE`, un email en `@demo.lueur.invalid` (domaine réservé) et un badge **« Profil démo »** visible dans l'app.
- Les photos sont des visuels abstraits générés, jamais des photos de personnes.
- Relancer le seed remplace uniquement les comptes de démo. `-likes-for` fait liker ton compte par les profils de démo pour obtenir des matchs immédiatement (mot de passe des comptes démo : `DemoPassword1`).

## Application mobile

```bash
cd apps/mobile
npm ci
npm start             # Expo Go / simulateurs / web
npm run start:phone   # détecte l'IP LAN et configure EXPO_PUBLIC_API_URL
```

Sur téléphone physique : le téléphone et l'ordinateur doivent être sur le même réseau ; vérifier `curl http://<IP_LAN>:18080/health` depuis un autre appareil et qu'aucun service local n'occupe déjà le port. Si le port est pris, changer le port hôte dans `docker-compose.yml` (ex. `18081:8080`) et `EXPO_PUBLIC_API_URL`.

## Tests et qualité

| Commande | Où | Vérifie |
| --- | --- | --- |
| `gofmt -l .` / `go vet ./...` | `services/api` | Format et analyse statique |
| `go test ./...` | `services/api` | Tests unitaires (validation, images, ranking, rate limit, signatures, tickets temps réel) |
| `DATABASE_URL_TEST=postgres://…/app_test go test -race ./...` | `services/api` | + intégration sur Postgres réel : auth, réinitialisation, onboarding, photos, filtres de découverte, like/match, **likes mutuels simultanés**, chat et permissions, WebSocket, blocage/signalement, suppression de compte |
| `go build ./cmd/api ./cmd/seed` | `services/api` | Build |
| `npm run typecheck` / `npm run lint` / `npm run format:check` | `apps/mobile` | TypeScript strict, ESLint, Prettier |
| `npm test` | `apps/mobile` | Tests unitaires (formatage, validation) |
| `npm run build:web` | `apps/mobile` | Bundle web |
| `npm run e2e:smoke` | `apps/mobile` | Parcours API complet contre une API en marche |
| `npm run e2e:web` | `apps/mobile` | Parcours navigateur : inscription → onboarding (upload photo, géolocalisation) → découverte → like → match → chat temps réel → accusé de lecture → notifications |

Pour l'E2E navigateur en local : API démarrée avec `ALLOWED_ORIGINS=http://localhost:8081`, puis `npm run build:web && npm run serve:web` et `npm run e2e:web` (Playwright + Chromium requis : `npm install --no-save playwright && npx playwright install chromium`).

La CI GitHub Actions (`.github/workflows/ci.yml`) exécute tout cela : API (Postgres en service), mobile, E2E (smoke + navigateur) et image Docker (`/health`).

## Build et déploiement

**API**
1. Construire l'image : `docker build -t lueur-api services/api` (multi-stage, utilisateur non-root, healthcheck, binaires `api` et `seed`).
2. Fournir un PostgreSQL managé (`DATABASE_URL` avec `sslmode=require`), `APP_ENV=production`, `JWT_SECRET` (et idéalement `MEDIA_SIGNING_SECRET`) depuis un gestionnaire de secrets, SMTP pour les réinitialisations.
3. Monter un volume persistant sur `/data/uploads` (ou remplacer `storage.LocalStore` par un stockage objet, voir l'interface `storage.Store`).
4. Placer l'API derrière un reverse proxy TLS (WebSocket activé sur `/realtime`) et déclarer son IP dans `TRUSTED_PROXIES`.

**Mobile**
- Builds natifs avec EAS (`eas build -p ios|android`) en définissant `EXPO_PUBLIC_API_URL` vers l'URL HTTPS publique de l'API.
- Version web : `npm run build:web`, puis servir `apps/mobile/dist` derrière un serveur statique et ajouter son origine à `ALLOWED_ORIGINS`.

## Référence de l'API

Toutes les routes (sauf mention) exigent `Authorization: Bearer <accessToken>`. Erreurs : `{"error": "message", "code": "code_stable"}`.

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (base incluse), public |
| POST | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | Session (public, limité en débit) |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Réinitialisation par code (public, limité) |
| GET / DELETE | `/me` | Compte / suppression définitive (mot de passe requis) |
| POST | `/me/password` | Changement de mot de passe |
| GET / PUT | `/me/profile` | Profil complet + préférences + photos + complétude / mise à jour |
| PUT | `/me/location`, `/me/preferences` | Position (arrondie), critères |
| PATCH | `/me/privacy` | `discoverable`, `showDistance` |
| GET / POST | `/me/photos` | Liste / ajout (multipart, champ `photo`) |
| PUT / DELETE | `/me/photos/:id` | Remplacement / suppression |
| PUT | `/me/photos/order` | Réordonnancement |
| GET | `/media/:key?exp&sig` | Image via URL signée expirante |
| GET | `/interests` | Catalogue des centres d'intérêt |
| GET | `/profiles/:userId` | Profil public (si visible) |
| GET | `/discovery?limit=` | Prochains profils |
| POST | `/swipes` | `{targetUserId, action: like|pass}` → `{matched, match}` |
| DELETE | `/matches/:matchId` | Annuler un match |
| GET | `/conversations`, `/conversations/:id` | Conversations (pagination par curseur) |
| GET / POST | `/conversations/:id/messages` | Messages (curseur) / envoi |
| POST | `/conversations/:id/read` | Marquer comme lu |
| DELETE | `/conversations/:id` | Suppression locale de l'historique |
| GET / POST / DELETE | `/blocks`, `/blocks/:userId` | Blocages |
| POST | `/reports` | Signalement |
| GET / POST | `/notifications`, `/notifications/:id/read`, `/notifications/read-all` | Notifications |
| POST | `/realtime/ticket` | Ticket WebSocket à usage unique (30 s) |
| GET | `/realtime?ticket=` | WebSocket : `message.new`, `conversation.read`, `match.new`, `match.removed`, `notification.new` |

## Décisions techniques

- **Construire sur l'existant** : la base Go/Gin/pgx et Expo/React Navigation/React Query était saine ; elle a été conservée. Les modules SaaS sans rapport (Stripe, organisations multi-tenant, posts/commentaires/votes, liste publique des utilisateurs, métadonnées de fichiers) ont été retirés, ainsi que Tamagui (installé mais inutilisé).
- **Migrations suivies** plutôt que rejouées à chaque démarrage : permet des migrations non idempotentes et évite les effets de bord.
- **Matching sans course** : chaque swipe se fait dans une transaction protégée par un verrou consultatif par paire ; deux likes simultanés créent exactement un match (testé).
- **Une conversation par match** : supprimer le match (annulation, blocage, signalement, suppression de compte) supprime la conversation en cascade ; impossible de discuter sans match.
- **Découverte** : filtres durs en SQL (préférences de genre et d'âge **réciproques**, distance maximale des deux côtés via bounding box puis haversine, profils visibles avec photo, jamais déjà vus, jamais bloqués), puis classement par un `Ranker` remplaçable (réciprocité, centres d'intérêt communs, activité récente, proximité, nouveaux membres).
- **Temps réel** : WebSocket via un hub en mémoire derrière une interface `Publisher` ; ticket à usage unique pour ne jamais mettre le jeton d'accès dans une URL ; repli automatique en polling côté app.
- **Photos** : redimensionnées/compressées côté client puis **revalidées et réencodées côté serveur** (type détecté par contenu, garde anti-bombe de décompression, redimensionnement ≤ 1600 px, JPEG sans métadonnées), clés aléatoires, URLs signées expirantes.
- **Âge** : 18 ans minimum vérifié côté serveur ; la date de naissance est figée après création (anti-contournement) et seul l'âge est affiché.
- **Localisation** : demandée uniquement sur action explicite, arrondie à ~1 km avant stockage, jamais renvoyée par l'API ; seules des distances arrondies sont affichées (désactivables).
- **Gratuit sans limites** : les limites de débit visent uniquement les abus automatisés (ex. 120 swipes/min), jamais l'usage normal.
- **Notifications** : in-app et temps réel. Les notifications push natives ne sont pas incluses (voir limites).

## Sécurité et vie privée

- JWT HS256 strict (méthode HMAC vérifiée, expiration obligatoire, `iat` validé) de 15 min, refresh token aléatoire haché en base avec rotation ; chaque requête vérifie que la session n'est pas révoquée (déconnexion, changement/réinitialisation de mot de passe, suppression de compte).
- bcrypt pour les mots de passe, politique minimale (8–72 caractères, lettre + chiffre), comparaison à temps constant et temps de réponse égalisé pour les emails inconnus (anti-énumération) ; la réinitialisation répond toujours de la même façon.
- Codes de réinitialisation aléatoires (8 caractères), hachés, 30 min, 5 tentatives maximum, usage unique.
- Autorisations systématiques côté serveur : appartenance aux conversations, propriété des photos, visibilité des profils, blocages dans les deux sens ; les ressources inaccessibles répondent 404 (pas de fuite d'existence).
- Validation stricte de toutes les entrées (UUID, longueurs, énumérations, plages), messages d'erreur génériques pour les erreurs internes, logs expurgés des secrets.
- Limitation de débit par IP et par utilisateur, `X-Forwarded-For` ignoré sauf proxy déclaré, en-têtes de sécurité, CORS par liste blanche, timeouts HTTP.
- Jetons stockés dans le trousseau du système (`expo-secure-store`) ; en mémoire seulement sur le web.
- Suppression de compte : toutes les données personnelles et les fichiers photo sont effacés.

## Limites connues et évolutions

- **Notifications push** (APNs/FCM via Expo) : non incluses ; les notifications sont in-app et temps réel quand l'app est ouverte.
- **Modération** : les signalements sont stockés et un profil signalé par 3 personnes est masqué automatiquement, mais il n'existe pas encore de console d'administration (revue via SQL sur la table `reports`).
- **Mise à l'échelle horizontale** : le hub temps réel et le limiteur de débit sont en mémoire (une instance). Pour plusieurs instances, implémenter `realtime.Publisher` avec Postgres `LISTEN/NOTIFY` ou Redis et un limiteur partagé.
- **Stockage** : disque local par défaut ; l'interface `storage.Store` permet de brancher un stockage objet (S3, GCS).
- **Vérification d'identité/photo** et détection automatique de contenus inappropriés : non incluses.
