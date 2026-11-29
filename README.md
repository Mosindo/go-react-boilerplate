# Hearth — application de rencontre 100 % gratuite

**Hearth** est une application de rencontre complète (mobile iOS/Android + web) construite sur ce monorepo Go + React Native.
Tout est gratuit, pour tout le monde : likes illimités, voir qui vous a aimé, messagerie, aucun abonnement,
aucun boost payant, aucune publicité.

| Parcours | Fonctionnalités |
| --- | --- |
| Compte | inscription, connexion, récupération du mot de passe par code à 6 chiffres, déconnexion, suppression définitive du compte |
| Profil | prénom, âge (18+ uniquement), genre, bio, métier, études, ville, taille, intention, centres d'intérêt (10 max), jusqu'à 6 photos ordonnables |
| Découverte | cartes à faire glisser **ou** boutons J'aime / Passer, fiche complète, distance approximative, centres d'intérêt communs |
| Matching | match quand le like est réciproque, sans doublon possible, profils déjà traités jamais reproposés, onglet « J'aime » gratuit |
| Messagerie | conversations après match, temps réel (WebSocket), heure d'envoi, lu/non lu (« Vu »), pagination, « Ne plus matcher » |
| Notifications | nouveau like, nouveau match (in-app, temps réel), tout marquer comme lu |
| Préférences | genres recherchés, tranche d'âge, distance maximale (appliqués **dans les deux sens**) |
| Confidentialité | pause de visibilité, masquer la distance, mettre à jour / supprimer sa position |
| Sécurité | blocage, signalement (bloque automatiquement), liste des personnes bloquées, rate limiting, validations serveur |

---

## Sommaire

1. [Stack](#stack)
2. [Architecture](#architecture)
3. [Démarrage rapide (Docker)](#démarrage-rapide-docker)
4. [Lancer sans Docker](#lancer-sans-docker)
5. [Variables d'environnement](#variables-denvironnement)
6. [Base de données et migrations](#base-de-données-et-migrations)
7. [Données de démonstration](#données-de-démonstration)
8. [Application mobile](#application-mobile)
9. [Tests et qualité](#tests-et-qualité)
10. [Build et déploiement](#build-et-déploiement)
11. [API](#api)
12. [Décisions techniques](#décisions-techniques)
13. [Sécurité et vie privée](#sécurité-et-vie-privée)
14. [Limites connues et évolutions](#limites-connues-et-évolutions)

---

## Stack

| Couche | Technologies |
| --- | --- |
| API | Go 1.24, Gin, PostgreSQL 16, `pgxpool` (pool unique), SQL explicite sans ORM, JWT HS256 + refresh tokens rotatifs, bcrypt, `gorilla/websocket`, `golang.org/x/image` |
| Mobile / web | Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 7, TanStack Query 5, expo-image, expo-image-picker / manipulator, expo-location, expo-secure-store |
| Infra | Docker (image non-root), Docker Compose, GitHub Actions |
| Qualité | `gofmt`, `go vet`, tests Go (unitaires + intégration Postgres), ESLint (`eslint-config-expo`), Jest + Testing Library, Playwright (E2E web), Maestro (E2E appareil) |

## Architecture

```text
.
├─ apps/mobile/                  Client Expo (iOS, Android, web)
│  ├─ App.tsx                    Providers : thème, React Query, navigation, temps réel, toasts
│  ├─ src/api/                   Client HTTP (refresh token transparent), endpoints typés, React Query
│  ├─ src/store/session.ts       Session (Keychain/Keystore via SecureStore)
│  ├─ src/state/                 Hooks métier (profil, matching, chat, session, célébration de match)
│  ├─ src/realtime/              Connexion WebSocket (backoff, reconnexion, refresh)
│  ├─ src/navigation/            Auth → Onboarding → Onglets + écrans empilés
│  ├─ src/features/              auth, onboarding, discover, likes, matches, chat, profile, settings, notifications, safety
│  ├─ src/ui/ + src/theme/       Design system « Hearth » clair/sombre
│  ├─ src/lib/                   Validation, formatage, photos, localisation
│  ├─ scripts/                   E2E API, démarrage téléphone
│  └─ e2e/                       E2E web (Playwright) et appareil (Maestro)
├─ services/api/
│  ├─ cmd/api/                   Point d'entrée (composition) + tests d'intégration HTTP
│  ├─ cmd/seed/                  Données de démonstration
│  └─ internal/
│     ├─ platform/               config, db (+ migrations embarquées), middleware (auth, CORS, rate limit…),
│     │                          httpx, logger, storage, media (URLs signées), realtime (hub WebSocket), mailer
│     └─ features/               auth, profiles, photos, matching, chat, safety, notifications
├─ docker-compose.yml
├─ scripts/qa.sh, scripts/qa-lite.ps1
└─ docs/ARCHITECTURE.md
```

Chaque feature Go suit `handler.go → service.go → repository.go` (+ `model.go`, `routes.go`) : handlers fins,
règles métier dans les services, SQL uniquement dans les repositories. Le détail est dans
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Démarrage rapide (Docker)

Prérequis : Docker, Node.js 20.19+.

```bash
cp .env.example .env
# Générez un secret fort et collez-le dans JWT_SECRET :
openssl rand -hex 32

docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}
```

L'API écoute sur `http://localhost:18080`, PostgreSQL sur `127.0.0.1:5432`, les photos sont dans le volume `uploads`.

Puis l'application :

```bash
cd apps/mobile
npm ci
npm run web          # navigateur (http://localhost:8081)
npm start            # Expo Go / simulateurs (touches i / a)
```

Pour avoir tout de suite des profils à découvrir, créez votre compte dans l'app puis lancez le
[seed de démonstration](#données-de-démonstration).

## Lancer sans Docker

```bash
# PostgreSQL 16 local avec une base "app"
cd services/api
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export ALLOWED_ORIGINS='http://localhost:8081'
go run ./cmd/api            # écoute sur :8080 par défaut (PORT)
```

Pensez alors à `EXPO_PUBLIC_API_URL=http://localhost:8080` côté mobile.

## Variables d'environnement

Toutes sont documentées dans [`.env.example`](.env.example). Aucun secret n'est commité ; `.env` est ignoré par git.

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | oui | – | Secret HS256, ≥ 32 caractères, refuse les valeurs « placeholder ». Sert aussi à dériver la clé de signature des URLs de photos et des codes de récupération. |
| `DATABASE_URL` | oui | – | Chaîne de connexion PostgreSQL. |
| `PORT` | non | `8080` | Port HTTP de l'API (Docker l'expose sur `18080`). |
| `UPLOAD_DIR` | non | `./data/uploads` | Stockage disque des photos (volume `uploads` en Docker). |
| `ALLOWED_ORIGINS` | non | vide | Origines navigateur autorisées par CORS (ex. `http://localhost:8081`). Les apps natives n'en ont pas besoin. |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies dont `X-Forwarded-For` est fiable (sinon l'IP réelle de la connexion est utilisée, ce qui empêche de contourner le rate limiting). |
| `APP_ENV` | non | `development` | `production` interdit le seed de démonstration. |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | – | Envoi des codes de récupération. Sans `SMTP_HOST`, le code est écrit dans les logs de l'API (**développement uniquement**). |
| `POSTGRES_PASSWORD` | non | `postgres` | Mot de passe Postgres du `docker-compose.yml`. |
| `EXPO_PUBLIC_API_URL` | mobile | `http://localhost:18080` en dev (`10.0.2.2` sur émulateur Android) | URL publique de l'API compilée dans l'app. Ne jamais y mettre de secret. |

## Base de données et migrations

- Les migrations SQL sont dans `services/api/internal/platform/db/migrations/`, embarquées dans le binaire et
  appliquées **automatiquement au démarrage** (API et seed), dans l'ordre, chacune dans une transaction.
- Elles sont tracées dans `schema_migrations` et protégées par un `pg_advisory_lock` (plusieurs instances peuvent
  démarrer en même temps sans conflit).
- Pour ajouter une migration : créer `NNN_description.sql` avec un numéro supérieur ; ne jamais modifier une
  migration déjà appliquée.

Schéma principal :

| Table | Contenu | Contraintes / index notables |
| --- | --- | --- |
| `users` | email unique, hash bcrypt, `is_demo` | `users.email` unique |
| `sessions` | refresh tokens hachés (SHA-256), rotation, révocation | `token_hash` unique |
| `password_resets` | HMAC du code, tentatives, expiration | 5 tentatives max, 15 min |
| `profiles` | identité publique, position **arrondie**, visibilité | 18+ (CHECK), longueurs, enums, index découverte |
| `preferences` | genres recherchés, âges, distance | CHECK sur bornes |
| `photos` | 6 max, position 0 = principale | `UNIQUE (user_id, position)` différable |
| `interests`, `user_interests` | catalogue (42 entrées) et liaison | PK composite |
| `likes` | une décision (`like`/`pass`) par paire orientée | PK `(liker, liked)` → aucun doublon |
| `matches` | une ligne par paire, `user_a < user_b` | `UNIQUE (user_a, user_b)` + CHECK d'ordre |
| `conversations`, `conversation_participants`, `messages` | un fil par match, `last_read_at` pour le lu/non lu | index `(conversation_id, created_at)` |
| `blocks`, `reports` | blocages, signalements (conservés anonymisés après suppression de compte) | index par statut |
| `notifications` | in-app, JSON `data` | index `(user_id, created_at)` |

Toutes les relations utilisateur sont en `ON DELETE CASCADE` (sauf `reports` : `SET NULL`), ce qui rend la
suppression de compte complète et cohérente.

> Note : les anciennes tables du boilerplate (`posts`, `comments`, `votes`, `subscriptions`, `files`) ne sont plus
> créées sur une base neuve. Sur une base existante elles restent en place, inutilisées, et peuvent être supprimées
> manuellement.

## Données de démonstration

Le seed crée des comptes **clairement identifiés** : domaine réservé `@demo.hearth.invalid`, drapeau
`users.is_demo`, badge « Profil de démonstration » dans l'app, photos abstraites générées (aucun visage réel).
Il refuse de s'exécuter si `APP_ENV=production`.

```bash
# Avec Docker (après avoir créé VOTRE compte dans l'app, idéalement avec une position à Paris) :
docker compose exec api ./seed -count 24 -like-email vous@exemple.fr

# Sans Docker :
cd services/api && go run ./cmd/seed -count 24 -lat 48.8566 -lon 2.3522 -like-email vous@exemple.fr

# Tout supprimer :
docker compose exec api ./seed -purge
```

`-like-email` fait liker votre compte par la moitié des profils : likez-les en retour pour obtenir des matchs
immédiatement. Options : `-lat`, `-lon`, `-radius` (km), `-password` (défaut `DemoPassword1`).

## Application mobile

```bash
cd apps/mobile
npm ci
npm start                 # QR code pour Expo Go, ou i / a pour les simulateurs
npm run web               # version navigateur
npm run start:phone       # détecte l'IP LAN et règle EXPO_PUBLIC_API_URL automatiquement
```

Téléphone physique : n'utilisez jamais `localhost`. Utilisez `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080`
(ou `npm run start:phone`), vérifiez que `curl http://<IP_LAN>:18080/health` répond depuis le réseau, et que
le port n'est pas déjà pris (`docker compose ps`).

Permissions demandées : photos (ajout au profil) et localisation **approximative** au premier plan uniquement
(Android : `ACCESS_COARSE_LOCATION`, la localisation précise et en arrière-plan sont bloquées).

## Tests et qualité

| Commande | Contenu |
| --- | --- |
| `cd services/api && go test ./...` | Tests unitaires (validation profil, ranking, traitement d'images/EXIF, rate limiter, stockage, URLs signées, config…) et **intégration** HTTP complète si `DATABASE_URL_TEST` est défini : inscription → profil → photos → découverte → like → match (y compris likes simultanés) → chat temps réel → permissions → notifications → blocage/signalement → suppression de compte. |
| `cd apps/mobile && npm run typecheck` | TypeScript strict |
| `npm run lint` | ESLint (config Expo, `no-explicit-any`) |
| `npm test` | Jest : validation, formatage, client HTTP (refresh unique et concurrent), composants UI |
| `npm run e2e:api` | Parcours critique contre une API qui tourne (`E2E_API_URL`) |
| `npm run e2e:web` | Parcours critique **dans un vrai navigateur** avec deux utilisateurs : inscription, onboarding (upload photo, géolocalisation), like, match en temps réel, chat, « Vu », signalement, suppression de compte. Nécessite l'API + `npm run build:web` servi sur `E2E_WEB_URL` (défaut `http://localhost:8081`) et Playwright. |
| `node e2e/maestro/setup.mjs` puis `npm run e2e:maestro` | Parcours sur simulateur/émulateur avec [Maestro](https://maestro.mobile.dev) |
| `./scripts/qa.sh` (ou `scripts/qa-lite.ps1` sous Windows) | Toute la chaîne qualité locale |

Exemple complet en local :

```bash
createdb app_test
export DATABASE_URL_TEST='postgres://postgres:postgres@localhost:5432/app_test?sslmode=disable'
./scripts/qa.sh
```

La CI GitHub Actions (`.github/workflows/ci.yml`) exécute : backend (gofmt, vet, tests avec Postgres, build),
mobile (typecheck, lint, Jest, build web), E2E (API + Playwright) et l'image Docker avec health check.

## Build et déploiement

**API**

1. Construire l'image : `docker build -t hearth-api services/api` (binaires `api` et `seed`, utilisateur non-root).
2. Fournir `DATABASE_URL`, `JWT_SECRET` (secret manager), `APP_ENV=production`, SMTP, et monter un volume
   persistant sur `UPLOAD_DIR` (`/data/uploads`).
3. Exposer derrière un reverse proxy TLS (Caddy, Nginx, load balancer) qui transmet aussi les WebSockets (`/ws`),
   et renseigner `TRUSTED_PROXIES` avec l'IP du proxy. HSTS est envoyé automatiquement en HTTPS.
4. Les migrations s'appliquent au démarrage. `GET /health` sert de sonde.

**Application**

- Web : `EXPO_PUBLIC_API_URL=https://api.exemple.fr npm run build:web` puis servir `apps/mobile/dist` (et ajouter
  l'origine à `ALLOWED_ORIGINS`).
- iOS / Android : [EAS Build](https://docs.expo.dev/build/introduction/) (`npx eas build`) avec
  `EXPO_PUBLIC_API_URL` défini dans le profil de build. Identifiants : `app.hearth.dating`.

## API

Toutes les routes (sauf auth, `/health` et `/media`) exigent `Authorization: Bearer <access token>`.
Erreurs : `{"error": "...", "code": "..."}`. Listes paginées par `limit` (borné) et `offset`, messages par curseur
`before`.

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (ping DB) |
| POST | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout` | Session (access 15 min, refresh 30 j rotatif) |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Récupération de compte (réponse identique que l'email existe ou non) |
| GET / DELETE | `/me` | Compte courant / suppression définitive (mot de passe requis) |
| GET | `/interests` | Catalogue de centres d'intérêt |
| GET / PUT | `/me/profile` | Profil + préférences + photos + état de complétion |
| PUT | `/me/preferences` | Critères |
| PUT / DELETE | `/me/location` | Position (arrondie à ~1 km) / suppression |
| PATCH | `/me/privacy` | `discoverable`, `showDistance` |
| GET / POST | `/me/photos` | Lister / ajouter (multipart `photo`, 10 Mo max) |
| PUT / DELETE | `/me/photos/:id` | Remplacer / supprimer |
| PUT | `/me/photos/order` | Réordonner (la première est la principale) |
| GET | `/media/photos/:id?exp&sig` | Photo via URL signée à durée limitée |
| GET | `/discover?limit=` | Prochains profils classés + état de préparation |
| POST | `/likes` | `{userId, action: like\|pass}` → `{matched, match}` (idempotent) |
| GET | `/likes/received` | Personnes qui vous ont aimé (gratuit) |
| GET | `/profiles/:userId` | Fiche complète si autorisée |
| GET | `/matches`, `/matches/:id` | Matchs avec dernier message et non-lus |
| DELETE | `/matches/:id` | Ne plus matcher (supprime la conversation pour les deux) |
| GET / POST | `/conversations/:id/messages` | Messages (curseur `before`) / envoi |
| POST | `/conversations/:id/read` | Marquer comme lu |
| GET / POST / DELETE | `/blocks`, `/blocks/:userId` | Blocages |
| POST | `/reports` | Signalement (bloque automatiquement) |
| GET / POST | `/notifications`, `/notifications/:id/read`, `/notifications/read-all` | Notifications |
| GET | `/ws` | WebSocket ; premier message `{"type":"auth","token":"..."}` ; événements `message.created`, `conversation.read`, `match.created`, `match.ended`, `notification.created` |

## Décisions techniques

- **On garde la stack existante** (Go/Gin/pgx, Expo/React Query) : elle est saine. Les modules SaaS génériques
  incompatibles avec le produit ont été retirés : Stripe/billing (contraire au « 100 % gratuit »), posts, commentaires,
  votes, `files` (métadonnées sans upload réel), `/users` (exposait les emails de tous). Tamagui, installé mais
  inutilisé, a été supprimé.
- **Matching sans course** : un like et sa réciproque sont traités sous un verrou transactionnel
  (`pg_advisory_xact_lock`) sur la paire ; la paire est stockée ordonnée avec contrainte d'unicité → un seul match,
  même si les deux likent à la même milliseconde (testé).
- **Découverte** : SQL filtre la compatibilité dans les deux sens (genres, âges, distance, profils visibles, avec photo,
  non bloqués, non déjà traités), puis un `Ranker` Go remplaçable classe les candidats (centres d'intérêt communs,
  activité récente, proximité, « vous a liké »). Les profils traités disparaissent : pas de curseur nécessaire.
- **Pass définitif** : un profil passé ne revient pas (choix le plus simple et respectueux). « Ne plus matcher »
  et le blocage suppriment la conversation pour les deux personnes.
- **Temps réel** : WebSocket natif (supporté par React Native sans dépendance), authentification par premier
  message (jamais de token dans l'URL), hub en mémoire derrière une interface `Publisher`. Les écrans se
  resynchronisent à la reconnexion.
- **Notifications** : in-app + temps réel. Pas de push natif (APNs/FCM) pour l'instant : cela nécessite des
  comptes développeur et un service tiers ; l'architecture (`notifications.Service.Notify`) est prête à l'ajouter.
- **Photos** : compressées sur l'appareil, puis **ré-encodées** côté serveur (JPEG, 1440 px max) : suppression de
  toutes les métadonnées EXIF (dont le GPS), correction de l'orientation, neutralisation des fichiers piégés, contrôle
  des dimensions avant décodage (anti « decompression bomb »). Servies via URLs HMAC signées et expirantes.
- **Localisation** : arrondie à 2 décimales (~1,1 km) **avant stockage**, distances arrondies au km supérieur
  (minimum « moins de 1 km »), coordonnées jamais renvoyées par l'API.
- **Âge** : 18+ vérifié côté client, côté service et par une contrainte SQL.
- **Récupération de compte** par code à 6 chiffres (HMAC en base, 15 min, 5 essais, usage unique, révocation de
  toutes les sessions).
- **Onboarding reprenable** : chaque étape est enregistrée côté serveur.
- **Gratuité réelle** : aucune fonctionnalité verrouillée ; le rate limiting (120 décisions/min, 60 messages/min…)
  sert uniquement contre les robots.
- **Web** : cible de développement et de tests E2E ; la session y est stockée en `localStorage` (Keychain/Keystore
  sur mobile).

## Sécurité et vie privée

- JWT HS256 strict (algorithme, type de méthode, expiration obligatoire, claims non vides) **et session vérifiée à
  chaque requête et connexion WebSocket** : déconnexion, réinitialisation du mot de passe ou suppression du compte
  coupent l'accès immédiatement. Refresh tokens hachés, rotatifs, utilisables une seule fois (même en concurrence).
- bcrypt, politique de mot de passe identique client/serveur ; codes de récupération limités à 5 essais de façon
  atomique.
- Like et blocage d'une même paire sont sérialisés : un match ne peut pas survivre à un blocage simultané ; le
  blocage efface aussi les notifications qui mentionnent l'autre personne.
- Autorisations vérifiées côté serveur sur chaque ressource : un non-membre reçoit 404 sur une conversation,
  une photo, une notification ou un match qui ne lui appartient pas (pas de fuite d'existence).
- Validation stricte de toutes les entrées (bindings + validation métier + contraintes SQL), corps JSON limités à
  1 Mo, uploads à 10 Mo, pagination bornée.
- Rate limiting par IP (auth) et par utilisateur (likes, messages, signalements, uploads) ; `TRUSTED_PROXIES` pour
  ne pas faire confiance à un `X-Forwarded-For` arbitraire.
- En-têtes de sécurité, CORS restreint, logs sans secrets (tokens et mots de passe masqués).
- Aucun email ni date de naissance ni coordonnée dans les profils publics.
- Suppression de compte en cascade (profil, photos sur disque, likes, matchs, conversations, messages, sessions,
  notifications, blocages), y compris les notifications d'autres membres qui la mentionnaient.

## Limites connues et évolutions

- Le hub temps réel et le rate limiter sont en mémoire : pour plusieurs instances d'API, brancher le `Publisher`
  sur Postgres `LISTEN/NOTIFY` ou Redis et partager le rate limiting.
- Le stockage des photos est local (interface `storage.Storage`) : une implémentation S3 compatible s'ajoute sans
  toucher aux features.
- Les URLs de photos signées restent valides jusqu'à leur expiration (6 à 12 h) même après un blocage ; elles ne
  sont plus émises ensuite.
- Les signalements sont enregistrés (`reports`, statut `open`) mais il n'existe pas encore d'interface de modération.
- Notifications push natives à ajouter (Expo Notifications) pour prévenir hors de l'application.
