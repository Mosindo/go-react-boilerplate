# Braise

**Braise est une application de rencontre 100 % gratuite.** Pas d'abonnement, pas de paywall, pas de « boost » payant, pas de likes limités, pas de publicité. Toutes les fonctionnalités sont accessibles à tout le monde.

Deux personnes peuvent : créer un compte, construire leur profil (photos, bio, centres d'intérêt), découvrir des profils compatibles près de chez elles, liker ou passer, matcher quand l'intérêt est réciproque, discuter en temps réel, recevoir des notifications, régler leurs préférences et leur confidentialité, bloquer ou signaler quelqu'un, et supprimer leur compte avec toutes leurs données.

| Couche | Technologies |
| --- | --- |
| Mobile (iOS, Android, web) | Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 6, TanStack Query 5, expo-image, expo-image-picker, expo-image-manipulator, expo-location |
| API | Go 1.24, Gin, PostgreSQL 16, pgx/pgxpool (pas d'ORM), JWT HS256, bcrypt, gorilla/websocket, golang.org/x/image |
| Infra | Docker, Docker Compose, GitHub Actions |

---

## Sommaire

1. [Démarrage rapide](#démarrage-rapide)
2. [Variables d'environnement](#variables-denvironnement)
3. [Base de données et migrations](#base-de-données-et-migrations)
4. [Données de démonstration](#données-de-démonstration)
5. [Lancer l'application mobile](#lancer-lapplication-mobile)
6. [Tests et qualité](#tests-et-qualité)
7. [Build et déploiement](#build-et-déploiement)
8. [Architecture](#architecture)
9. [API](#api)
10. [Sécurité et vie privée](#sécurité-et-vie-privée)
11. [Décisions techniques et produit](#décisions-techniques-et-produit)
12. [Limites connues](#limites-connues)

---

## Démarrage rapide

Prérequis : Docker, Node.js 20+ et npm. Go 1.24+ uniquement pour lancer l'API hors Docker.

```bash
# 1. Configuration
cp .env.example .env
# Renseignez JWT_SECRET avec une valeur aléatoire :
#   openssl rand -hex 32

# 2. API + PostgreSQL (les migrations s'appliquent au démarrage)
docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}

# 3. (Facultatif) profils de démonstration
docker compose run --rm api ./seed

# 4. Application mobile
cd apps/mobile
npm ci
npm run start          # puis "a" (Android), "i" (iOS) ou "w" (web)
```

Sur un **téléphone physique**, `localhost` désigne le téléphone : lancez `npm run start:phone`, qui détecte l'IP LAN de votre machine et définit `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080`. Vérifiez qu'aucun autre service n'occupe le port 18080 (`docker compose ps`, puis `curl http://<IP_LAN>:18080/health`).

### Lancer l'API sans Docker

```bash
# PostgreSQL local requis
cd services/api
export DATABASE_URL='postgresql://app:app@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export PORT=18080
go run ./cmd/api
```

---

## Variables d'environnement

Toutes les variables sont documentées dans [`.env.example`](.env.example). Ne commitez jamais `.env`.

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | oui | — | Clé HS256 des access tokens, ≥ 32 caractères aléatoires. Sert aussi à dériver la clé de signature des URL de photos. Les valeurs « placeholder » sont refusées. |
| `DATABASE_URL` | oui | — | Chaîne de connexion PostgreSQL. |
| `PORT` | non | `8080` | Port HTTP de l'API (exposé en `18080` par Docker Compose). |
| `APP_ENV` | non | `development` | `development`, `production` ou `test`. En production : mode release, seed refusé, codes de récupération jamais écrits dans les logs. |
| `UPLOAD_DIR` | non | `./data/uploads` | Dossier de stockage des photos (volume `uploads` en Docker). |
| `ALLOWED_ORIGINS` | non | vide | Origines navigateur autorisées (CORS + WebSocket), séparées par des virgules. Les apps natives n'envoient pas d'en-tête Origin. |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies autorisés à fournir `X-Forwarded-For`. Vide = IP de la socket (anti-usurpation pour le rate limiting). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | en production | — | Envoi des codes de récupération de compte. Sans `SMTP_HOST`, le code est écrit dans les logs en développement et n'est pas envoyé en production. |
| `SEED_LATITUDE`, `SEED_LONGITUDE`, `SEED_PASSWORD` | non | Paris, `DemoPassword1` | Paramètres du seed de démonstration. |
| `EXPO_PUBLIC_API_URL` | build mobile | `http://10.0.2.2:18080` (émulateur Android) / `http://localhost:18080` en dev | URL de l'API embarquée dans l'app. Publique : n'y mettez jamais de secret. |

---

## Base de données et migrations

Les migrations SQL sont dans `services/api/internal/platform/db/migrations/`, embarquées dans le binaire et appliquées **au démarrage de l'API** (ou du seed). Chaque migration s'exécute une seule fois, dans une transaction, et est enregistrée dans la table `schema_migrations`. Un verrou consultatif PostgreSQL empêche deux instances de migrer en même temps.

| Migration | Contenu |
| --- | --- |
| `001_users_sessions` | `users` (e-mail normalisé unique, `is_demo`), `sessions` (refresh tokens hachés), `password_reset_tokens` |
| `002_profiles` | `profiles` (prénom, date de naissance, genre, bio, ville, position arrondie, visibilité), `preferences`, `interests` (catalogue de 36 centres d'intérêt), `user_interests`, fonction SQL `haversine_km` |
| `003_photos` | `photos` (6 max, position unique par utilisateur, contrainte différable pour le réordonnancement) |
| `004_matching` | `swipes` (like/pass, clé primaire sur la paire), `matches` (paire ordonnée unique) |
| `005_chat` | `conversations` (1 par match), `conversation_participants` (lu/non lu, suppression locale), `messages` (idempotence par `client_message_id`) |
| `006_safety` | `blocks`, `reports` (conservés pour modération) |
| `007_notifications` | `notifications` |

Toutes les tables ont clés étrangères, contraintes `CHECK`, timestamps et index adaptés aux requêtes chaudes (découverte, liste de conversations, messages paginés, notifications). La suppression d'un utilisateur supprime en cascade toutes ses données personnelles ; les signalements sont conservés avec des références anonymisées (`ON DELETE SET NULL`).

> **Ancienne base du boilerplate** : le schéma précédent (organisations, Stripe, posts…) est incompatible. L'API refuse de démarrer si elle le détecte : utilisez une base neuve (`docker compose down -v` supprime le volume local).

---

## Données de démonstration

```bash
docker compose run --rm api ./seed           # avec Docker
cd services/api && go run ./cmd/seed         # sans Docker (mêmes variables que l'API)
```

Le seed crée 12 profils autour de `SEED_LATITUDE`/`SEED_LONGITUDE` (Paris par défaut), avec deux photos abstraites générées (aucune vraie personne). Il est idempotent et **refuse de s'exécuter si `APP_ENV=production`**. Les comptes de démonstration sont clairement séparés des vrais :

- e-mails sur le domaine réservé `@demo.braise.invalid` (RFC 2606, ne peut pas exister) ;
- colonne `users.is_demo = true` et badge « PROFIL DÉMO » dans l'application ;
- mot de passe : `SEED_PASSWORD` ou `DemoPassword1` par défaut.

Pour tester un match immédiatement, connectez-vous avec `camille@demo.braise.invalid` : tous les autres profils de démo l'ont déjà likée, donc chaque like produit un match. Pour un test à deux humains, créez deux comptes compatibles et rapprochez-les (même ville ou position partagée).

---

## Lancer l'application mobile

```bash
cd apps/mobile
npm ci
npm run start         # Expo Dev Server (Expo Go ou dev build)
npm run start:phone   # téléphone physique sur le même réseau
npm run web           # version web (Chrome)
```

Parcours : accueil → inscription (18+) → onboarding en 5 étapes (identité, à propos et centres d'intérêt, préférences, position facultative, photos) → découverte → match → conversation. Les onglets sont **Découvrir**, **Matchs**, **Activité** (notifications) et **Profil** (modification, photos, préférences, confidentialité, membres bloqués, mot de passe, suppression du compte).

---

## Tests et qualité

### API (`services/api`)

```bash
gofmt -l .                       # doit être vide
go vet ./...
DATABASE_URL_TEST='postgresql://app:app@localhost:5432/app_test?sslmode=disable' go test -race ./...
go build ./cmd/api ./cmd/seed
```

- **Tests unitaires** : validation (mots de passe, e-mails, profils, messages), géolocalisation (arrondi, distance, âge), traitement d'image (formats, tailles, orientation EXIF), URL signées et anti-traversée de chemin, rate limiter, hub temps réel, tickets WebSocket, configuration.
- **Tests d'intégration** (`cmd/api/main_integration_test.go`, PostgreSQL réel, ignorés si `DATABASE_URL_TEST` n'est pas défini) : cycle d'authentification complet (rotation et révocation immédiate des sessions), récupération de compte, onboarding et validations, photos (limite, ordre, remplacement, URL signées), filtres de découverte mutuels et classement, like → match, **likes simultanés → un seul match**, chat (pagination, idempotence, accusés de lecture, suppression locale, permissions d'un tiers), blocage, signalement, notifications, temps réel WebSocket, suppression de compte sans données résiduelles.

### Mobile (`apps/mobile`)

```bash
npm run typecheck      # tsc --noEmit (strict)
npm run lint           # ESLint (config Expo), any explicite interdit
npm run format:check   # Prettier
npm test               # Jest (validation, formatage, cache des messages)
npm run build:web      # export web
```

### Parcours critiques de bout en bout

API démarrée sur `http://localhost:18080` :

```bash
cd apps/mobile
npm run e2e:smoke      # API : inscription → profil → découverte → like → match → chat → lu → notifications → blocage

# Navigateur réel (Playwright) sur le build web : inscription → onboarding avec upload de photo
# → découverte → profil complet → like → match → chat temps réel → notifications → déconnexion/reconnexion
#   (l'API doit autoriser l'origine : ALLOWED_ORIGINS=http://localhost:4173)
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
npm install --no-save playwright && npx playwright install chromium   # une fois
npm run e2e:web        # captures d'écran dans e2e/web/report/

# Natif (Maestro, nécessite le seed) : connexion → like → match → message
APP_ID=host.exp.exponent npm run e2e:ui:run
```

La CI GitHub Actions (`.github/workflows/ci.yml`) exécute tout cela : tests Go avec PostgreSQL, qualité mobile, smoke API, E2E navigateur et vérification de l'image Docker.

---

## Build et déploiement

### API

L'image Docker (`services/api/Dockerfile`) est multi-étapes, tourne sous un utilisateur non-root et contient deux binaires : `api` et `seed`.

Checklist de production :

1. `APP_ENV=production`, `JWT_SECRET` aléatoire (≥ 32 caractères) géré par votre gestionnaire de secrets.
2. PostgreSQL managé avec sauvegardes ; `DATABASE_URL` avec `sslmode=require`.
3. Volume persistant pour `UPLOAD_DIR` (ou remplacement de `platform/storage` par un stockage objet, voir [Limites](#limites-connues)).
4. TLS terminé par un reverse proxy ; renseignez `TRUSTED_PROXIES` avec son adresse. Le proxy doit laisser passer les WebSockets sur `/realtime`.
5. SMTP configuré pour la récupération de compte.
6. `ALLOWED_ORIGINS` limité à vos domaines web, si vous publiez la version web.
7. **Une seule instance d'API** tant que le bus temps réel est en mémoire (voir Limites).

### Application mobile

Avec [EAS Build](https://docs.expo.dev/build/introduction/) :

```bash
cd apps/mobile
npx eas-cli build --platform android   # ou ios, après `eas init`
```

Définissez `EXPO_PUBLIC_API_URL` (URL HTTPS publique de l'API) dans l'environnement EAS. Les permissions sont minimales : localisation **approximative** uniquement (`ACCESS_COARSE_LOCATION`, localisation précise et en arrière-plan bloquées), galerie photo, pas de caméra ni de micro.

---

## Architecture

```text
.
├─ apps/mobile/                  Application Expo (iOS, Android, web)
│  ├─ App.tsx                    Providers (safe area, auth/React Query, feedback)
│  ├─ e2e/                       Maestro (natif), Playwright (web), helpers API
│  ├─ scripts/                   start-phone, e2e-smoke
│  └─ src/
│     ├─ api/                    Client HTTP (refresh automatique), endpoints typés, session
│     ├─ components/             Formulaires partagés (profil, préférences, photos, position)
│     ├─ hooks/                  Auth, requêtes React Query, mise à jour du cache
│     ├─ navigation/             Pile racine, onglets, garde d'onboarding
│     ├─ realtime/               WebSocket + application des événements au cache
│     ├─ screens/                auth, onboarding, discover, chat, notifications, profile, safety
│     ├─ theme/                  Design tokens
│     ├─ ui/                     Composants de base (Text, Button, Screen, toasts, dialogues…)
│     └─ utils/                  Formatage, validation, médias, identifiants
├─ services/api/
│  ├─ cmd/api/                   Point d'entrée + tests d'intégration HTTP
│  ├─ cmd/seed/                  Données de démonstration
│  └─ internal/
│     ├─ platform/               config, db (migrations), errors, httpx, middleware (auth, CORS,
│     │                          rate limit, sécurité), logger, storage, imaging, geo, mailer, realtime
│     └─ features/               auth, profiles, photos, discovery, matching, chat, safety,
│                                notifications, realtime (handler → service → repository)
├─ docs/ARCHITECTURE.md          Architecture détaillée
├─ docker-compose.yml            PostgreSQL + API
└─ .github/workflows/ci.yml      CI complète
```

Principes : un seul serveur HTTP (Gin), un seul pool PostgreSQL partagé, SQL explicite uniquement dans les repositories, logique métier dans les services, handlers fins. Les services renvoient des erreurs typées (`platform/errors`) que `platform/httpx` traduit en une enveloppe JSON unique `{"error": "...", "code": "..."}` ; l'application traduit les `code` en messages français. Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## API

Toutes les routes sauf `/health`, `/auth/*` et `/media/*` exigent `Authorization: Bearer <accessToken>`.

| Domaine | Routes |
| --- | --- |
| Santé | `GET /health` |
| Auth | `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`, `/auth/password/forgot`, `/auth/password/reset` ; `GET /me` ; `PUT /me/password` ; `DELETE /me` (mot de passe requis) |
| Profil | `GET /interests` ; `GET`/`PUT /me/profile` ; `PUT /me/preferences` ; `PUT`/`DELETE /me/location` ; `PUT /me/settings` ; `GET /profiles/:userId` |
| Photos | `GET`/`POST /me/photos` (multipart `photo`) ; `PUT /me/photos/order` ; `PUT`/`DELETE /me/photos/:photoId` ; `GET /media/*` (URL signée) |
| Découverte | `GET /discovery/candidates?limit=&exclude=` |
| Matching | `POST /swipes` `{targetUserId, action: like\|pass}` ; `DELETE /matches/:matchId` |
| Chat | `GET /conversations` ; `GET`/`DELETE /conversations/:id` ; `GET`/`POST /conversations/:id/messages` ; `POST /conversations/:id/read` |
| Sécurité | `GET`/`POST /blocks` ; `DELETE /blocks/:userId` ; `POST /reports` |
| Notifications | `GET /notifications` ; `POST /notifications/:id/read` ; `POST /notifications/read-all` |
| Temps réel | `POST /realtime/ticket` puis `GET /realtime?ticket=` (WebSocket) — événements `message.new`, `conversation.read`, `match.new`, `match.removed`, `notification.new` |

Les listes sont paginées par curseur (`before=<id>`, `limit` borné et validé strictement).

---

## Sécurité et vie privée

- **Authentification** : bcrypt ; politique de mot de passe identique côté client et serveur (8–72 caractères, lettre + chiffre ; bcrypt ignorant les octets au-delà de 72, ils sont refusés). Access token JWT HS256 de 15 min (algorithme, `exp`, `iat`, `iss` et `sub` vérifiés strictement) ; refresh token aléatoire de 30 jours stocké haché et **tourné à chaque usage**. Chaque requête vérifie que la session est toujours active : déconnexion, réinitialisation du mot de passe et suppression de compte prennent effet immédiatement, y compris sur les WebSockets ouverts (fermés à la révocation et revérifiés à chaque ping). Temps de réponse égalisé à la connexion pour ne pas révéler l'existence d'un e-mail.
- **Récupération de compte** : code de 8 caractères (alphabet sans ambiguïté), haché par HMAC, valable 30 min, 5 essais maximum, usage unique, anti-énumération (réponse identique que le compte existe ou non), délai minimal entre deux envois, rate limit par IP. Toutes les sessions sont révoquées après réinitialisation.
- **Autorisations côté serveur** : chaque opération de conversation passe par un contrôle d'appartenance (un non-membre reçoit 404, jamais 403, pour ne pas révéler l'existence d'un identifiant) ; un profil n'est visible que sans blocage et s'il est actif ou matché ; on ne peut liker qu'un profil visible, complet et non bloqué ; l'onboarding complet est exigé pour découvrir et liker.
- **Géolocalisation** : demandée seulement à l'étape dédiée ou dans les réglages, en précision faible. Les coordonnées sont **arrondies à ~1 km avant stockage**, jamais renvoyées par l'API ; seule une distance approximative est affichée (« À moins de 2 km », paliers de 5 km au-delà de 10 km), et chacun peut la masquer ou retirer sa position. Les changements de position sont limités (20 par heure) pour empêcher la triangulation d'un autre membre à partir des distances affichées.
- **Photos** : taille limitée (10 Mo), type détecté sur le contenu (jamais sur l'extension ni le Content-Type client), dimensions vérifiées avant décodage (24 mégapixels max, anti-bombe de décompression), au plus 3 décodages simultanés, redimensionnement avant rotation, image **entièrement ré-encodée en JPEG** (suppression de toutes les métadonnées, dont le GPS EXIF, et neutralisation des fichiers polyglottes), orientation EXIF appliquée, redimensionnement à 1440 px. Fichiers servis uniquement via des **URL signées HMAC à durée limitée**, clés de stockage aléatoires au format strict (pas de traversée de chemin), `nosniff` et CSP restrictive.
- **Modération** : blocage (dissout le match et la conversation, invisibilité mutuelle), signalement (motif + détails, conservé pour modération et accompagné d'un blocage automatique). Les signalements ouverts se consultent en SQL : `SELECT * FROM reports WHERE status = 'open' ORDER BY created_at;`.
- **Concurrence** : un verrou par paire d'utilisateurs sérialise likes et blocages (deux likes simultanés ne créent qu'un match ; un blocage ne peut pas être contourné par un match créé au même instant) ; le chat refuse aussi tout échange entre membres bloqués.
- **Abus** : rate limiting (connexion/inscription, récupération, upload, likes, messages, signalements) ; `TRUSTED_PROXIES` empêche l'usurpation d'IP ; WebSocket authentifié par ticket à usage unique de 30 s (le token n'apparaît jamais dans une URL).
- **Données** : suppression de compte en cascade (profil, photos et fichiers, likes, matchs, conversations, messages, blocages, notifications, sessions) ; jetons stockés dans le trousseau sécurisé du téléphone (en mémoire uniquement sur le web) ; en-têtes de sécurité HTTP ; logs expurgés des secrets.

---

## Décisions techniques et produit

- **Conserver la stack existante** (Go/Gin/pgx, Expo/React Query) : elle était saine ; seul le domaine a changé. Tamagui, installé mais inutilisé, a été retiré.
- **Suppression du socle SaaS** (organisations, abonnements Stripe, posts, commentaires, annuaire public des utilisateurs exposant les e-mails) : incompatible avec une application gratuite et inutile pour le produit.
- **Migrations versionnées** plutôt que la ré-exécution de tous les scripts à chaque démarrage.
- **Swipe sans dépendance** (Animated + PanResponder), doublé de boutons pour l'accessibilité et la fiabilité.
- **Classement de la découverte** : filtres stricts et mutuels (genres recherchés, tranches d'âge et distances des deux côtés), puis score — intérêt déjà exprimé par l'autre personne, centres d'intérêt communs, activité récente, proximité. Le score est isolé dans `features/discovery/repository.go` pour pouvoir évoluer sans changer l'API. Les profils déjà traités ne reviennent jamais ; une file locale côté client évite les doublons sans pagination par offset.
- **Âge** : 18 ans minimum, vérifié côté client et serveur ; la date de naissance n'est **pas modifiable** après création (évite le contournement des filtres d'âge) et n'est jamais montrée, seul l'âge l'est.
- **Annuler un match** supprime la conversation pour les deux personnes et le profil ne réapparaît pas. **Supprimer une conversation** est local (masquée pour soi jusqu'au prochain message), le match est conservé.
- **Notifications** in-app et temps réel pour les matchs et messages (une seule notification non lue par conversation pour éviter le spam). Les notifications push système ne sont pas incluses (voir Limites).
- **Récupération par code** (plutôt que lien) : fonctionne dans l'app sans deep link.
- **Interface en français**, codes d'erreur stables en anglais côté API.
- **Identité visuelle originale** « Braise » : sombre et chaleureuse (accent braise sur charbon, texte crème, titres en serif), sans reprendre l'interface d'une application existante.

---

## Limites connues

- **Temps réel mono-instance** : le hub WebSocket est en mémoire. Pour plusieurs instances, implémenter `realtime.Publisher` avec PostgreSQL `LISTEN/NOTIFY` ou Redis. Les rate limiters sont aussi par instance.
- **Stockage local des photos** : adapté à une instance avec volume persistant. Pour un déploiement distribué, implémenter `storage.Storage` sur un stockage objet (S3, GCS…).
- **Pas de notifications push système** (APNs/FCM) : les notifications sont in-app et temps réel quand l'application est ouverte. L'ajout passerait par `expo-notifications` et une table de jetons d'appareil.
- **URL de photos signées valables 6 à 12 h** : une personne bloquée qui a déjà chargé une URL peut encore l'afficher pendant cette fenêtre (compromis pour permettre le cache d'images).
- **Pas d'interface d'administration** : la modération des signalements se fait en SQL.
- **Pas de vérification d'identité ou d'âge par document** : l'âge est déclaratif (18+ contrôlé, date verrouillée).
- La version web sert surtout au développement et aux tests E2E ; la session n'y survit pas à un rechargement (jetons en mémoire, par choix de sécurité).
