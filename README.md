# Meetsme

**Meetsme** est une application de rencontre **100 % gratuite** : pas d'abonnement, pas de paywall, pas de « boost » payant, pas de likes limités, pas de publicité. Deux personnes peuvent créer un compte, compléter leur profil avec des photos, découvrir des profils proches, liker ou passer, matcher quand l'intérêt est réciproque, discuter en temps réel, et garder à tout moment le contrôle de leur confidentialité (masquer son profil, bloquer, signaler, supprimer son compte).

Le dépôt est un monorepo :

| Dossier | Contenu |
| --- | --- |
| `services/api` | API Go (Gin, PostgreSQL via pgxpool, JWT HS256, WebSocket) |
| `apps/mobile` | Application Expo / React Native (iOS, Android, web) en TypeScript |
| `docker-compose.yml` | PostgreSQL + API pour le développement local |
| `scripts/qa.sh` | Porte qualité complète (format, vet, tests, build, typecheck, lint) |
| `docs/` | Architecture détaillée et consignes pour agents |

---

## Fonctionnalités

- **Compte** : inscription, connexion, sessions avec rotation des refresh tokens, récupération de compte par code à usage unique envoyé par email, changement de mot de passe (déconnecte les autres appareils), suppression définitive du compte et des données.
- **Onboarding en 5 étapes** : prénom, date de naissance (18 ans minimum, vérifié côté serveur, non modifiable ensuite), genre, personnes recherchées, intention (relation sérieuse, légère, amitié…), bio, profession, centres d'intérêt (catalogue de 42), photos, position approximative.
- **Photos** : jusqu'à 6, ajout / remplacement / suppression / photo principale. Validation par contenu (JPEG, PNG, WebP), protection contre les « decompression bombs », redimensionnement et ré-encodage JPEG côté serveur (supprime les métadonnées EXIF dont le GPS), URLs signées à durée limitée.
- **Découverte** : cartes à swiper (geste ou boutons accessibles), navigation entre les photos, profil complet, centres d'intérêt en commun, distance approximative. Préférences **réciproques** (genre, tranche d'âge, distance), aucun profil déjà traité ne réapparaît, possibilité de « revoir les profils passés ».
- **Matching** : like + like réciproque = match, protégé contre les doublons et les courses (verrou transactionnel + contrainte d'unicité).
- **Chat temps réel** : conversations uniquement entre personnes qui ont matché, WebSocket, envoi optimiste avec reprise en cas d'échec, horodatage, accusés de lecture (« Vu à 21:04 »), pagination, suppression du match.
- **Notifications in-app** temps réel (nouveau match, nouveau message — regroupées par conversation), badge de non-lus.
- **Sécurité & modération** : blocage (supprime le match et la conversation, invisibilité mutuelle), signalement (motif + détails, bloque automatiquement), profil masqué de la découverte après 3 signalements ouverts distincts, limitation de débit.
- **Confidentialité** : position arrondie à ~1 km côté serveur, seule une distance approximative est affichée (et peut être masquée), email jamais exposé, profil masquable (pause).
- **UI** : identité originale (terracotta sur crème / aubergine profond), mode sombre automatique, états de chargement, vides et d'erreur, toasts, dialogues accessibles, responsive (mobile → desktop web).

---

## Stack technique

**API** : Go 1.24, Gin, PostgreSQL 16 (SQL explicite, sans ORM), `pgxpool`, `golang-jwt/jwt/v5` (HS256), `bcrypt`, `gorilla/websocket`, `golang.org/x/image` (décodage WebP + redimensionnement).

**Mobile** : Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 6 (stack + onglets), TanStack Query 5, expo-image, expo-image-picker, expo-image-manipulator, expo-location, expo-secure-store, expo-linear-gradient.

**Qualité** : `go test` (unitaires + intégration HTTP sur vraie base), Jest (`jest-expo`), ESLint (`eslint-config-expo`), `tsc --noEmit`, smoke test API et test E2E navigateur Playwright, GitHub Actions.

---

## Architecture

```
services/api
├─ cmd/api/main.go            # composition root (un seul serveur HTTP Gin)
├─ cmd/api/integration_test.go# parcours complet HTTP + WebSocket sur PostgreSQL
├─ cmd/seed/main.go           # données de démonstration
└─ internal
   ├─ platform/               # transverse
   │  ├─ config  db (+migrations)  middleware  logger  httpx
   │  ├─ ratelimit  geo  media (stockage, signature, traitement d'image)
   │  ├─ mailer  realtime (hub WebSocket + LISTEN/NOTIFY)  handlers (health)
   └─ features/               # domaine : handler → service → repository
      ├─ auth  profiles  photos  discovery  matching
      ├─ chat  safety  notifications  realtime

apps/mobile/src
├─ api/          # client HTTP unique (refresh transparent), endpoints typés, session
├─ state/        # AuthProvider, React Query, RealtimeProvider (WebSocket)
├─ navigation/   # Auth → Onboarding → Onglets + écrans empilés
├─ features/     # auth, onboarding, discovery, matches (chat), profile, notifications, safety
├─ ui/           # primitives thématisées (Button, TextField, Chip, Dialog, Toast…)
├─ theme/        # tokens clair/sombre
└─ lib/          # validation, formatage, libellés
```

Règles : handlers minces, logique métier dans les services, SQL uniquement dans les repositories, aucune requête réseau directe depuis l'UI (tout passe par `src/api`). Détails : [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

### Modèle de données

`users`, `sessions`, `password_resets`, `profiles` (préférences et confidentialité incluses), `photos`, `interests`, `user_interests`, `swipes` (like/pass, clé primaire `(swiper_id, target_id)`), `matches` (paire ordonnée unique), `messages`, `blocks`, `reports`, `notifications`. Clés étrangères en cascade pour toutes les données personnelles (suppression de compte complète) ; les signalements sont conservés pour la modération avec `ON DELETE SET NULL`. Index sur tous les chemins chauds (découverte, listes de matchs, messages par conversation, non-lus, notifications).

---

## Installation

Prérequis : Docker (ou PostgreSQL 14+), Go 1.24+, Node.js 20+, npm.

```bash
git clone <repo> && cd <repo>
cp .env.example .env
# Générez un secret fort :
echo "JWT_SECRET=$(openssl rand -hex 32)" >> .env
```

### Variables d'environnement

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | oui | – | Secret HS256 (≥ 32 caractères, valeurs « placeholder » refusées). Sert aussi à dériver les clés de signature des URLs photo et des codes de récupération. |
| `DATABASE_URL` | oui (hors compose) | – | URL PostgreSQL. |
| `APP_ENV` | non | `development` | `development`, `test` ou `production`. |
| `PORT` | non | `8080` | Port HTTP de l'API. |
| `ALLOWED_ORIGINS` | non | vide | Origines navigateur autorisées (CORS + WebSocket), séparées par des virgules. |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies de confiance (IP client pour le rate limiting). |
| `UPLOAD_DIR` | non | `./data/uploads` | Stockage des photos traitées. |
| `MAX_UPLOAD_MB` | non | `10` | Taille max d'un upload (1–25). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | – | Envoi des codes de récupération. Sans SMTP : codes affichés dans les logs en développement, non envoyés en production. |
| `EXPO_PUBLIC_API_URL` | non | `http://localhost:18080` (`10.0.2.2` sur émulateur Android) | URL de l'API pour l'app. Public par nature : n'y mettez jamais de secret. |

`.env` n'est jamais commité (voir `.gitignore`).

---

## Lancement local

### 1. Base de données et API (Docker)

```bash
docker compose up --build -d
curl http://localhost:18080/health   # {"status":"ok"}
```

Les migrations s'appliquent automatiquement au démarrage. Les photos sont stockées dans le volume `uploads`.

### 1 bis. Sans Docker

```bash
cd services/api
export DATABASE_URL=postgres://postgres:postgres@localhost:5432/app?sslmode=disable
export JWT_SECRET=$(openssl rand -hex 32)
export ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api            # écoute sur :8080 (PORT=18080 pour coller à l'app)
```

### 2. Migrations

Les fichiers SQL de `services/api/internal/platform/db/migrations` sont embarqués dans le binaire et appliqués **une seule fois chacun**, dans l'ordre, chacun dans sa transaction, sous verrou consultatif (plusieurs instances peuvent démarrer en même temps). L'état est suivi dans `schema_migrations`. Pour ajouter une migration : créez `005_xxx.sql`, elle sera appliquée au prochain démarrage.

> Une base créée par l'ancien boilerplate (`organizations`, `posts`…) est détectée et refusée : réinitialisez-la (`docker compose down -v`).

### 3. Données de démonstration

```bash
docker compose exec api ./seed                          # 24 profils autour de Paris
docker compose exec api ./seed -like vous@exemple.com   # …qui vous ont déjà liké (match immédiat)
docker compose exec api ./seed -purge                   # supprime tous les comptes de démo
# hors Docker : cd services/api && go run ./cmd/seed [-like email] [-purge]
```

Les comptes de démo sont impossibles à confondre avec de vrais membres : emails en `@demo.meetsme.invalid` (domaine réservé), bio préfixée `[Démo]`, photos abstraites générées. Le seed refuse de s'exécuter si `APP_ENV=production`.

### 4. Application

```bash
cd apps/mobile
npm ci
npm run web            # navigateur (http://localhost:8081)
npm start              # Expo Go / émulateurs
npm run start:phone    # téléphone physique : détecte l'IP LAN et la passe à l'app
```

Sur un téléphone physique, n'utilisez jamais `localhost` : `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080`. Vérifiez que l'API répond depuis le réseau (`curl http://<IP_LAN>:18080/health`) ; en cas de conflit de port, changez `API_HOST_PORT` dans `.env`.

Récupération de compte en local : sans SMTP, le code apparaît dans les logs (`docker compose logs api | grep dev-mailer`).

---

## Tests

```bash
# Tout d'un coup (format, vet, tests Go, build, npm ci, typecheck, lint, Jest)
DATABASE_URL_TEST=postgres://postgres:postgres@localhost:5432/app_test?sslmode=disable ./scripts/qa.sh
```

| Commande | Contenu |
| --- | --- |
| `cd services/api && go test ./...` | Tests unitaires (validation, âge, mots de passe, géo, images, signatures, rate limit, tickets temps réel…). |
| `DATABASE_URL_TEST=… go test ./cmd/api/` | Tests d'intégration HTTP sur une **base jetable (vidée par les tests)** : inscription → profil → photos → découverte → like → match → chat (+ permissions) → lecture → notifications → WebSocket → blocage → signalement → récupération de compte → suppression de compte ; likes mutuels concurrents. Ignorés sans `DATABASE_URL_TEST`. |
| `cd apps/mobile && npm test` | Jest : validation, formatage, cache du chat (réconciliation optimiste, accusés de lecture). |
| `npm run typecheck` / `npm run lint` | TypeScript strict / ESLint. |
| `npm run e2e:api` | Smoke test du parcours critique contre une API lancée. |
| `npm run e2e:web` | E2E navigateur (Playwright) : inscription → onboarding → photo → découverte → like → match temps réel → message → « Vu » → réponse temps réel. Nécessite `npm run build:web` (avec `EXPO_PUBLIC_API_URL`), l'API avec `ALLOWED_ORIGINS=http://localhost:8099` et Playwright/Chromium installés. |

La CI (`.github/workflows`) exécute `ci.yml` à chaque push (Go avec PostgreSQL de service, mobile, build web) et `qa-lite.yml` sur `main` (stack Docker + smoke API + E2E navigateur).

---

## Build et déploiement

- **API** : `docker build -t meetsme-api services/api` produit une image Alpine non-root contenant `api` et `seed`, avec healthcheck. Déployez-la derrière un reverse proxy HTTPS (qui doit laisser passer les WebSockets sur `/realtime`) avec `APP_ENV=production`, `JWT_SECRET`, `DATABASE_URL`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, SMTP, et un volume persistant monté sur `/app/data`.
- **Plusieurs instances** : le temps réel passe par PostgreSQL `LISTEN/NOTIFY`, donc chaque réplique reçoit tous les événements. Le stockage photo local doit alors être partagé (volume réseau) — ou remplacé par un stockage objet derrière `platform/media.Storage`. Le rate limiting est en mémoire par instance : ajoutez une limite en bordure (proxy/CDN).
- **Web** : `EXPO_PUBLIC_API_URL=https://api.exemple.com npm run build:web` puis servez `apps/mobile/dist` en statique (fallback SPA vers `index.html`).
- **iOS / Android** : `npx eas build --platform ios|android` (EAS Build, compte Expo requis) avec `EXPO_PUBLIC_API_URL` défini dans le profil de build. Les permissions déclarées sont minimales : localisation approximative au premier plan, bibliothèque photo.

---

## Principales décisions techniques

- **Construire sur le boilerplate** existant (Go/Gin feature-first, Expo/TypeScript) plutôt que réécrire. Modules sans rapport avec une app de rencontre gratuite supprimés : facturation Stripe (incompatible avec la gratuité), posts, commentaires, annuaire d'utilisateurs (fuite d'emails), métadonnées de fichiers génériques, multi-tenant, Tamagui (non utilisé).
- **Migrations suivies et consolidées** : l'ancien schéma générique (exécuté à chaque démarrage sans suivi) est remplacé par 4 migrations suivies.
- **Session vérifiée à chaque requête** : un access token (15 min) n'est valable que si sa session existe encore ; déconnexion, réinitialisation du mot de passe et suppression de compte prennent effet immédiatement.
- **Photos** : stockage disque derrière une interface, clés aléatoires générées serveur (aucun chemin dérivé d'une entrée utilisateur), URLs signées HMAC valables ~1 h (stables par tranche de 30 min pour le cache) au lieu d'un accès public ; l'autorisation est appliquée quand l'URL est émise.
- **Localisation** : coordonnées arrondies à 0,01° (~1 km) avant stockage, jamais renvoyées ; distance affichée arrondie au km (pas de 5 km au-delà de 10 km). Filtrage par boîte englobante puis haversine en SQL (pas de PostGIS nécessaire à cette échelle).
- **Découverte** derrière une interface `Recommender` : règles strictes en SQL (préférences réciproques, distance des deux côtés, exclusions) puis classement simple (personnes qui vous ont déjà liké, centres d'intérêt communs, activité récente, proximité). Remplaçable par un algorithme plus avancé sans toucher l'API.
- **Matching** : verrou consultatif transactionnel sur la paire + contrainte `UNIQUE` : deux likes simultanés produisent exactement un match. Les swipes sont idempotents.
- **Temps réel** : WebSocket authentifié par un ticket JWT dédié de 60 s (audience `realtime`, inutilisable comme access token), diffusion via `LISTEN/NOTIFY`. Le client se reconnecte avec backoff et resynchronise par REST.
- **Notifications** : uniquement générées par le serveur (la création par le client a été supprimée), messages regroupés par conversation via un index unique partiel. Pas de push natif pour l'instant (in-app + temps réel).
- **Blocage = protection forte** : supprime le match et la conversation, rend les deux profils mutuellement invisibles ; un signalement bloque automatiquement.
- **Date de naissance figée** après création pour empêcher le contournement de la règle des 18 ans.
- **Récupération de compte** par code à 8 caractères (alphabet sans ambiguïté), haché HMAC, 30 min, 5 essais, cooldown d'1 min, réponse identique que le compte existe ou non.

## Modération

Les signalements sont stockés dans `reports` (`status` : `open`, `reviewed`, `dismissed`, `actioned`). Exemple de revue :

```sql
SELECT r.created_at, r.reason, r.details, p.first_name, r.reported_id
FROM reports r LEFT JOIN profiles p ON p.user_id = r.reported_id
WHERE r.status = 'open' ORDER BY r.created_at;
```

Un profil ayant ≥ 3 signalements ouverts de personnes différentes est retiré de la découverte en attendant la revue. Pour sanctionner : supprimer le compte (`DELETE FROM users WHERE id = …`, cascade complète) puis passer les signalements en `actioned`. Une interface d'administration n'est pas incluse.

## Limites connues

- Pas de notifications push natives (Expo Push / APNs / FCM) : les notifications sont in-app et temps réel.
- Rate limiting en mémoire par instance.
- Stockage photo local (prévoir un stockage objet pour du multi-instance à grande échelle).
- Pas d'outil d'administration de la modération (revue en SQL).
