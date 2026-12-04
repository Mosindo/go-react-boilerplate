# Lueur — application de rencontre 100 % gratuite

Lueur est une application de rencontre complète (mobile iOS/Android et web) : inscription, profil avec photos,
découverte de profils proches, likes, matchs réciproques, messagerie en temps réel, notifications, blocage,
signalement et suppression de compte.

**Tout est gratuit** : aucun abonnement, aucun paywall, aucun « boost », aucun like limité, aucune publicité.

| Découvrir | Match | Messagerie |
| --- | --- | --- |
| Cartes à glisser (ou boutons accessibles), distance approximative, centres d'intérêt | Match uniquement si le like est réciproque, annoncé en temps réel aux deux personnes | Messages instantanés (WebSocket), accusés de lecture, pagination |

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Stack technique](#stack-technique)
3. [Architecture](#architecture)
4. [Démarrage rapide (Docker)](#démarrage-rapide-docker)
5. [Variables d'environnement](#variables-denvironnement)
6. [Base de données, migrations et seed](#base-de-données-migrations-et-seed)
7. [Lancer l'application mobile / web](#lancer-lapplication-mobile--web)
8. [Tests et qualité](#tests-et-qualité)
9. [Build et déploiement](#build-et-déploiement)
10. [Référence de l'API](#référence-de-lapi)
11. [Sécurité et vie privée](#sécurité-et-vie-privée)
12. [Décisions techniques](#décisions-techniques)

---

## Fonctionnalités

- **Compte** : inscription (e-mail + mot de passe, 18 ans et plus), connexion, sessions avec rotation du refresh
  token, récupération de compte par code à 6 chiffres envoyé par e-mail, déconnexion, suppression définitive.
- **Onboarding guidé** en 5 étapes : prénom, date de naissance (seul l'âge est affiché), genre, bio, métier,
  ville, centres d'intérêt (36 au catalogue, 10 max), photos (1 à 6), préférences, position approximative.
- **Photos** : ajout, remplacement, suppression, choix de la photo principale, redimensionnement/compression sur
  l'appareil puis validation et ré-encodage côté serveur (métadonnées EXIF/GPS supprimées).
- **Découverte** : profils filtrés selon les préférences **mutuelles** (genre, âge, distance), classés par un
  algorithme explicable (likes reçus, intérêts communs, activité récente, proximité). Un profil liké ou passé ne
  réapparaît jamais.
- **Matching** : like / passer, match uniquement si réciproque, sans doublon même en cas de likes simultanés.
- **Messagerie temps réel** : conversations après match, messages texte, heure d'envoi, non-lus, accusé « Lu »,
  effacement local de l'historique, suppression du match.
- **Notifications** in-app (nouveau match) en temps réel + badges de non-lus.
- **Confidentialité** : mettre son profil en pause, masquer sa distance, liste des membres bloqués.
- **Sécurité** : blocage (supprime le match et la conversation, invisible réciproquement), signalement
  (bloque aussi ; mise en revue automatique après 3 signalements distincts).
- **Thème clair/sombre** automatique, interface en français, états de chargement/erreur/vides, accessibilité
  (rôles, libellés, alternatives aux gestes).

## Stack technique

| Couche | Choix |
| --- | --- |
| API | Go 1.24, Gin, PostgreSQL 16, pgx/pgxpool (SQL explicite, pas d'ORM), JWT HS256, bcrypt, gorilla/websocket, golang.org/x/image |
| Client | React Native 0.81 + Expo SDK 54, TypeScript strict, React Navigation 6, TanStack Query 5, expo-image, expo-image-picker/manipulator, expo-location, expo-secure-store, react-native-web |
| Qualité | `go test` (unitaires + intégration Postgres, `-race`), Jest (jest-expo), ESLint (eslint-config-expo), Prettier, Playwright (E2E web) |
| Infra | Docker (image non-root), Docker Compose, GitHub Actions |

## Architecture

```text
.
├─ apps/mobile/                 Application Expo (iOS, Android, web)
│  ├─ App.tsx                   Providers : thème, React Query, auth, temps réel, toasts
│  ├─ e2e/                      Tests de bout en bout (API + navigateur)
│  └─ src/
│     ├─ api/                   Client HTTP (refresh automatique) + un module par domaine
│     ├─ auth/                  AuthProvider (session, refresh single-flight)
│     ├─ realtime/              Client WebSocket (reconnexion, mise à jour du cache)
│     ├─ features/              Logique réutilisable : profil, photos, découverte, chat
│     ├─ screens/               Écrans (auth, onboarding, discover, chat, notifications, me)
│     ├─ navigation/            Pile auth / onboarding / application + onglets
│     ├─ theme/  ui/            Identité visuelle et composants
│     └─ utils/                 Formatage et validation (testés)
├─ services/api/                API Go
│  ├─ cmd/api/                  Point d'entrée + tests d'intégration
│  ├─ cmd/seed/                 Données de démonstration
│  └─ internal/
│     ├─ platform/              Transverse : config, db + migrations, middleware, httpx,
│     │                         ratelimit, storage (+ URLs signées), realtime (hub), mailer, geo
│     └─ features/              Domaines : auth, profiles, photos, matching, chat,
│                               safety, notifications, realtime
├─ docker-compose.yml
└─ .github/workflows/ci.yml
```

Chaque feature backend suit `handler.go` (HTTP mince) → `service.go` (règles métier) → `repository.go` (SQL),
avec `model.go` et `routes.go`. Les features communiquent par interfaces (`realtime.Publisher`,
`notifications.Service.Notify`…), jamais par des appels HTTP internes. Détails : [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Démarrage rapide (Docker)

Prérequis : Docker, Node.js 20+ (pour l'app), Go 1.24+ (seulement pour développer l'API hors Docker).

```bash
cp .env.example .env
# Générez un secret et collez-le dans .env (JWT_SECRET=...)
openssl rand -hex 32

docker compose --env-file .env up --build -d
curl http://localhost:18080/health        # {"status":"ok"}

# Profils de démonstration autour de Paris (facultatif)
docker compose exec api ./seed
```

Puis lancez le client (voir plus bas) et créez un compte. Pour obtenir des matchs immédiatement avec les profils
de démo, une fois votre compte créé : `docker compose exec api ./seed -like votre@email.fr` (la moitié des profils
de démo vous auront déjà liké).

> Base créée par l'ancienne version du boilerplate ? L'API refuse de démarrer sur ce schéma incompatible :
> `docker compose down -v` puis relancez.

## Variables d'environnement

Toutes sont documentées dans [`.env.example`](.env.example). Aucun secret n'est commité ; `.env` est ignoré par git.

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | oui | — | Secret aléatoire ≥ 32 caractères (signature des tokens et, par dérivation, des URLs de photos). Les valeurs d'exemple sont refusées. |
| `DATABASE_URL` | oui (hors Compose) | — | Chaîne de connexion PostgreSQL. |
| `APP_ENV` | non | `development` | `development`, `test` ou `production` (mode release Gin, pas de mailer console). |
| `PORT` | non | `8080` | Port HTTP de l'API (Compose l'expose sur `18080`). |
| `ALLOWED_ORIGINS` | non | vide | Origines CORS autorisées pour le client web (les apps natives n'envoient pas d'origine). |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies autorisés à fournir `X-Forwarded-For` (anti-contournement du rate limiting). |
| `STORAGE_DIR` | non | `./data/uploads` | Répertoire des photos (volume `uploads` en Docker). |
| `MAX_UPLOAD_MB` | non | `8` | Taille max d'une photo envoyée (1–25). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | E-mails de récupération. Sans SMTP : en développement les e-mails sont affichés dans les logs de l'API ; en production ils ne peuvent pas être envoyés (jamais loggés). |
| `EXPO_PUBLIC_API_URL` | client | `http://localhost:18080` (dev) | URL publique de l'API embarquée dans l'app. Ne jamais y mettre de secret. |

## Base de données, migrations et seed

- Schéma : [`services/api/internal/platform/db/migrations`](services/api/internal/platform/db/migrations)
  — `users`, `sessions`, `password_resets`, `profiles`, `preferences`, `interests`, `user_interests`, `photos`,
  `swipes` (likes et passes), `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`,
  `reports`, `notifications`. Contraintes `CHECK`, clés étrangères avec `ON DELETE` explicite, unicités et index sur
  les chemins chauds.
- **Migrations** : appliquées automatiquement au démarrage de l'API (et du seed), une seule fois chacune
  (table `schema_migrations`), dans une transaction, sous verrou consultatif (plusieurs instances peuvent démarrer
  en même temps). Pour en ajouter une : créez `NNN_description.sql` avec un numéro supérieur.
- **Seed de démonstration** (`services/api/cmd/seed`) : 24 profils variés, clairement séparés des vrais comptes —
  domaine e-mail réservé `demo.lueur.invalid`, colonne `users.is_demo`, badge « Profil de démonstration » dans
  l'interface, visuels abstraits générés (aucune photo de personne réelle). Refuse de s'exécuter avec
  `APP_ENV=production`.

```bash
cd services/api
DATABASE_URL=postgres://postgres:postgres@localhost:5432/app?sslmode=disable go run ./cmd/seed \
  [-count 24] [-lat 48.8566 -lon 2.3522] [-radius 15] [-like vous@exemple.fr]
go run ./cmd/seed -purge   # supprime tous les comptes de démo (et leurs photos)
```

Mot de passe des comptes de démo : `Demo12345` (modifiable via `SEED_PASSWORD`).

## Lancer l'application mobile / web

```bash
cd apps/mobile
npm ci
npm run web                     # navigateur (http://localhost:8081)
npm start                       # QR code Expo Go (iOS / Android)
npm run start:phone             # téléphone physique : détecte l'IP LAN et configure EXPO_PUBLIC_API_URL
```

- Émulateur Android : l'API est jointe via `10.0.2.2:18080` automatiquement.
- Téléphone physique : **n'utilisez jamais `localhost`** ; `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080`
  (c'est ce que fait `npm run start:phone`). Vérifiez `curl http://<IP_LAN>:18080/health`.
- Web : ajoutez l'origine du client à `ALLOWED_ORIGINS` (par défaut `http://localhost:8081` et `:19006`).

## Tests et qualité

```bash
# API — unitaires + intégration (Postgres requis pour l'intégration, sinon ignorés proprement)
cd services/api
gofmt -l .                      # doit être vide
go vet ./...
DATABASE_URL_TEST=postgres://postgres:postgres@localhost:5432/app_test?sslmode=disable go test -race ./...
go build ./cmd/api

# Client
cd apps/mobile
npm run typecheck && npm run lint && npm run format:check && npm test

# Bout en bout (API lancée, ALLOWED_ORIGINS=http://localhost:8099)
npm run e2e:api                                           # parcours complet via l'API
npm i --no-save playwright && npx playwright install chromium
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
npm run e2e:web                                           # parcours complet dans le navigateur
```

Couverture des tests :

- **Unitaires Go** : validation de profil (18+, prénom, intérêts), préférences, mot de passe, e-mail, ranking,
  limiter, géo (arrondi, distance approximative), URLs signées et stockage (anti path-traversal), traitement
  d'image (type réel, dimensions, EXIF/orientation), hub temps réel, curseurs.
- **Intégration Go** (vraie base) : cycle d'auth complet (refresh, logout révoquant l'access token),
  récupération de compte (code à usage unique, 5 essais), profil/confidentialité (coordonnées arrondies jamais
  exposées), photos (upload, limite, ordre, remplacement, URLs signées), découverte (préférences mutuelles,
  distance, âge, pause), likes/passes/doublons, **likes simultanés → un seul match**, chat (pagination,
  non-lus, accusés de lecture, effacement local, permissions des non-participants), unmatch, blocage,
  signalements et mise en revue, WebSocket, suppression de compte (purge base + fichiers).
- **Jest** : validation et formatage côté client, fusion du cache temps réel.
- **E2E** : `e2e/api-flow.js` (API) et `e2e/web-flow.js` (Playwright : inscription → onboarding avec photo et
  géolocalisation → découverte → like → match en temps réel → message envoyé et reçu en temps réel → déconnexion).

La CI (`.github/workflows/ci.yml`) exécute tout cela, plus un build et un test de santé de l'image Docker.

## Build et déploiement

- **API** : `docker build services/api` produit une image Alpine minimale, utilisateur non-root, binaires `api`
  et `seed`, volume `/data/uploads`. Arrêt gracieux sur `SIGTERM`.
- En production : `APP_ENV=production`, un `JWT_SECRET` fort, PostgreSQL managé, `TRUSTED_PROXIES` réglé sur votre
  reverse proxy (TLS terminé en amont ; HSTS est envoyé quand `X-Forwarded-Proto=https`), SMTP configuré,
  volume persistant (ou implémentation `storage.Store` objet type S3) pour les photos, `ALLOWED_ORIGINS` limité à
  votre domaine web.
- Le hub temps réel et le rate limiting sont en mémoire : pour plusieurs réplicas, utilisez l'affinité de session
  ou remplacez le hub par une implémentation Postgres `LISTEN/NOTIFY`/Redis (l'interface `realtime.Publisher` ne
  change pas) et ajoutez un rate limiting partagé au niveau du proxy.
- **Client** : `npm run build:web` (export statique dans `dist/`), et pour les stores `eas build` (configurez
  `EXPO_PUBLIC_API_URL` en HTTPS ; identifiants `app.lueur.mobile` dans `app.json`).

## Référence de l'API

Toutes les routes (sauf mention) exigent `Authorization: Bearer <accessToken>`. Erreurs : `{"error": "message lisible", "code": "code_stable"}`.

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (public) |
| POST | `/auth/register`, `/auth/login` | Inscription / connexion (public, limité) |
| POST | `/auth/refresh`, `/auth/logout` | Rotation / révocation de session (public) |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Récupération par code e-mail (public, limité) |
| GET / DELETE | `/me` | Compte courant / suppression définitive (mot de passe requis) |
| GET | `/interests` | Catalogue des centres d'intérêt |
| GET / PUT | `/me/profile` | Profil, préférences et complétude / création-modification |
| PUT | `/me/preferences`, `/me/location`, `/me/privacy` | Préférences, position (arrondie), confidentialité |
| GET / POST | `/me/photos` | Liste / ajout (multipart `photo`) |
| PUT / DELETE | `/me/photos/:id` | Remplacement / suppression |
| PUT | `/me/photos/order` | Réordonner (la 1re est la principale) |
| GET | `/media/*key?exp&sig` | Photo via URL signée expirante (public) |
| GET | `/profiles/:userId` | Profil public (si visible ou matché, jamais si bloqué) |
| GET | `/discovery?limit=` | Prochains profils classés |
| POST | `/swipes` | `{targetUserId, action: like\|pass}` → `{matched, match?}` |
| DELETE | `/matches/:matchId` | Supprimer un match (et la conversation) |
| GET | `/conversations?cursor=` | Conversations (pagination par curseur) |
| GET / DELETE | `/conversations/:id` | Détail / effacement local de l'historique |
| GET / POST | `/conversations/:id/messages` | Messages (plus récents d'abord, `cursor`) / envoi |
| POST | `/conversations/:id/read` | Marquer comme lu (accusé de lecture) |
| GET / POST | `/blocks` · DELETE `/blocks/:userId` | Membres bloqués / bloquer / débloquer |
| POST | `/reports` | Signaler (bloque aussi) |
| GET | `/notifications` · POST `/notifications/:id/read`, `/notifications/read-all` | Notifications |
| GET | `/badges` | Compteurs de non-lus |
| GET | `/realtime` | WebSocket ; 1er message `{"type":"auth","token":"..."}` puis événements `message.created`, `conversation.read`, `match.created`, `match.removed`, `notification.created` |

## Sécurité et vie privée

- Mots de passe bcrypt (coût 12), politique lettre + chiffre, comparaison à temps constant même pour un e-mail
  inconnu ; e-mails normalisés (trim + minuscules). Limite par compte (10 essais / 15 min) en plus de la limite par
  IP (IPv6 regroupée par /64). Récupération : code à 6 chiffres, 5 essais réservés atomiquement, e-mail envoyé en
  arrière-plan (temps de réponse identique que le compte existe ou non). L'inscription indique en revanche qu'un
  e-mail est déjà pris (choix d'ergonomie assumé).
- Access tokens JWT HS256 de 15 min (algorithme et expiration vérifiés strictement), refresh tokens opaques
  hachés en base et tournants ; **chaque requête vérifie que la session n'est pas révoquée** (logout,
  réinitialisation, suppression, suspension).
- Autorisation côté serveur partout : un non-participant reçoit 404 sur une conversation ; les likes sont
  revalidés (préférences, blocages, visibilité) — le client n'est jamais cru.
- Position : arrondie à une grille d'environ 1 km avant stockage, jamais renvoyée ; distance affichée par paliers
  de 5 km (« moins de 5 km » au minimum), masquée au-delà du rayon de recherche de l'observateur, changements de
  position limités (10/heure) pour freiner la trilatération ; option pour masquer sa distance.
- Photos : type détecté sur le contenu, JPEG/PNG/WebP uniquement, dimensions bornées (24 Mpx, 2 décodages
  simultanés max — anti « decompression bomb »), ré-encodage JPEG (supprime EXIF/GPS et tout contenu caché), noms de fichiers générés côté serveur,
  servies via URLs HMAC expirantes.
- Rate limiting par IP (auth, récupération) et par utilisateur (swipes, messages, uploads, signalements),
  proxies de confiance explicites, limite de taille des requêtes, en-têtes de sécurité, CORS restreint, réponses
  `Cache-Control: no-store`.
- Suppression de compte : cascade sur toutes les données personnelles + purge des fichiers ; les signalements
  sont conservés anonymisés pour la modération.

## Décisions techniques

- **Conserver la stack existante** (Go/Gin/pgx, Expo/React Query) : saine et adaptée. Retirés car hors sujet
  pour une app gratuite de rencontre : facturation Stripe, organisations multi-tenant, posts, commentaires,
  votes, métadonnées de fichiers génériques, Tamagui (installé mais inutilisé).
- **Schéma neuf** avec migrations suivies plutôt que de greffer le domaine sur l'ancien schéma générique.
- **Une ligne par paire dans `swipes`** : interdit les likes répétés et garantit qu'un profil traité ne revient
  jamais ; **verrou consultatif par paire** pour que deux likes simultanés créent exactement un match.
- **Conversation créée avec le match**, supprimée à l'unmatch/au blocage : personne ne peut écrire à quelqu'un
  qui ne l'a pas (ou plus) choisi. « Supprimer la conversation » est local (efface l'historique pour soi).
- **WebSocket authentifié par message** (pas de token dans l'URL/les logs) avec revalidation périodique de la
  session ; le client repasse en polling si la connexion tombe.
- **Ranking séparé du filtrage** : le SQL garantit l'éligibilité, l'interface `Ranker` décide de l'ordre (score
  transparent) — l'algorithme peut évoluer sans toucher aux règles.
- **Notifications in-app** (pas de push natif) : pas de service tiers ni de token à gérer ; les messages sont
  signalés par les badges de non-lus. Les notifications push Expo peuvent être ajoutées via `notifications.Notify`.
- **Blocage et swipe sérialisés** par le même verrou de paire : un like concurrent d'un blocage ne peut pas
  recréer de match ; la messagerie revérifie aussi l'absence de blocage.
- **Signalement = blocage** + mise en revue automatique (masqué de la découverte) à 3 signalements distincts
  sur 30 jours ; la modération humaine se fait sur la table `reports`.
- **Interface en français**, thème clair/sombre suivant le système, gestes toujours doublés de boutons.

## Licence et contributions

Voir [CONTRIBUTING.md](CONTRIBUTING.md) et [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
