# Meetsme

**Meetsme** est une application de rencontre **100 % gratuite** : pas d'abonnement, pas de boost payant, pas de likes
limités, pas de publicité, et la liste des personnes qui vous ont liké est visible par tout le monde.

L'application permet de créer un compte, construire son profil (photos, bio, centres d'intérêt, préférences), découvrir
des profils compatibles près de chez soi, liker ou passer, matcher quand l'intérêt est réciproque, discuter en temps
réel, recevoir des notifications, gérer sa confidentialité, bloquer ou signaler quelqu'un, et supprimer son compte avec
toutes ses données.

| Découvrir | Profil | Likes (gratuit) | Chat temps réel |
| --- | --- | --- | --- |
| Swipe ou boutons, distance approximative, intérêts communs | Photos, infos, intérêts en commun, blocage/signalement | Qui vous a liké, sans flou | Accusés de lecture, pagination, mode sombre |

---

## Sommaire

1. [Stack technique](#stack-technique)
2. [Architecture](#architecture)
3. [Démarrage rapide (Docker)](#démarrage-rapide-docker)
4. [Variables d'environnement](#variables-denvironnement)
5. [Base de données et migrations](#base-de-données-et-migrations)
6. [Données de démonstration (seed)](#données-de-démonstration-seed)
7. [Lancement local sans Docker](#lancement-local-sans-docker)
8. [Application mobile / web](#application-mobile--web)
9. [Tests et qualité](#tests-et-qualité)
10. [Build et déploiement](#build-et-déploiement)
11. [Modération](#modération)
12. [API](#api)
13. [Décisions techniques et produit](#décisions-techniques-et-produit)

---

## Stack technique

| Couche | Choix |
| --- | --- |
| Mobile + web | React Native 0.81 / Expo SDK 54, TypeScript strict, React Navigation 7, TanStack Query 5, expo-image, expo-image-picker/manipulator, expo-location, expo-secure-store |
| API | Go 1.27, Gin, pgx/pgxpool (SQL explicite, pas d'ORM), JWT HS256, bcrypt, gorilla/websocket, golang.org/x/image |
| Base de données | PostgreSQL 16 |
| Stockage des photos | Disque local derrière une interface `storage.Storage` (remplaçable par S3) |
| Infra | Docker, Docker Compose, GitHub Actions |
| Qualité | `go test` (unitaires + intégration HTTP sur Postgres), Jest, ESLint, Prettier, `tsc`, smoke API, E2E Playwright (web), flow Maestro (natif) |

## Architecture

```text
.
├─ apps/mobile/                 Application Expo (iOS, Android, web)
│  ├─ App.tsx                   Providers (thème, React Query, auth) + navigation
│  ├─ src/api/                  Client REST unique, session/refresh, WebSocket, types
│  ├─ src/hooks/                Auth, requêtes React Query, synchro temps réel → cache
│  ├─ src/navigation/           Auth → Onboarding → App (onglets + écrans)
│  ├─ src/screens/              auth, onboarding, discover, likes, chat, notifications, me
│  ├─ src/components/           Grille photos, picker d'intérêts, modal de match, sécurité…
│  ├─ src/ui/ + src/theme/      Design system (clair/sombre), toasts, dialogues
│  ├─ src/utils/                Formatage, validation, images, localisation
│  ├─ src/__tests__/            Tests unitaires Jest
│  ├─ scripts/e2e-smoke.js      Smoke test API du parcours critique
│  └─ e2e/                      E2E web (Playwright) et natif (Maestro)
├─ services/api/
│  ├─ cmd/api/                  Point d'entrée + composition + tests d'intégration HTTP
│  ├─ cmd/seed/                 Données de démonstration
│  ├─ cmd/moderate/             Outil de modération (signalements)
│  └─ internal/
│     ├─ platform/              config, db + migrations, middleware (auth, CORS, rate limit…),
│     │                         httpx, apperr, storage, media (URLs signées), geo, mailer, realtime
│     └─ features/              auth, profiles, photos, discovery, chat, safety, notifications
├─ docker-compose.yml
├─ .env.example
└─ docs/ARCHITECTURE.md         Détails : modèle de données, sécurité, temps réel, matching
```

Chaque feature backend suit `handler → service → repository` (`handler.go`, `service.go`, `repository.go`,
`model.go`, `routes.go`) : handlers fins, règles métier dans les services, SQL uniquement dans les repositories.
Côté mobile, aucun écran n'appelle `fetch` directement : tout passe par `src/api`.

Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) pour le détail.

## Démarrage rapide (Docker)

Prérequis : Docker (Compose v2), Node.js 20+.

```bash
cp .env.example .env
# Renseignez JWT_SECRET avec une vraie valeur aléatoire :
echo "JWT_SECRET=$(openssl rand -hex 32)" >> .env

docker compose up --build -d
curl http://localhost:18080/health          # {"status":"ok"}

# Données de démo (24 profils autour de Paris)
docker compose exec api ./seed

# Application (web dans le navigateur, ou Expo Go sur téléphone)
cd apps/mobile
npm ci
npm run web            # http://localhost:8081
```

Les migrations s'appliquent automatiquement au démarrage de l'API.

## Variables d'environnement

Toutes les variables sont documentées dans [`.env.example`](.env.example). Aucun secret n'est versionné.

| Variable | Requis | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | **oui** | — | Secret HS256 (≥ 32 caractères, refusé s'il ressemble à un placeholder). Signe aussi les URLs des photos. |
| `DATABASE_URL` | **oui** (hors Compose) | — | URL PostgreSQL. |
| `APP_ENV` | non | `development` | `development`, `test` ou `production`. |
| `PORT` | non | `8080` | Port de l'API (publié sur `18080` par Compose). |
| `ALLOWED_ORIGINS` | non | vide | Origines web autorisées par CORS (les apps natives n'en ont pas besoin). |
| `TRUSTED_PROXIES` | non | vide | IPs/CIDR des reverse proxies de confiance pour `X-Forwarded-For`. Vide = aucun. |
| `UPLOAD_DIR` | non | `./data/uploads` | Dossier de stockage des photos (volume `uploads` sous Compose). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | Envoi des codes de récupération. Sans SMTP : code affiché dans les logs en développement, jamais en production. `SMTP_FROM` accepte `Meetsme <no-reply@exemple.fr>`. |
| `PUSH_ENABLED` | non | `false` | `true` active les notifications push (service Expo). |
| `EXPO_ACCESS_TOKEN` | non | — | Jeton Expo, requis seulement si « enhanced push security » est activé sur le compte. **Secret**, côté API uniquement. |
| `EXPO_PUBLIC_EAS_PROJECT_ID` | non | — | Identifiant du projet EAS, côté app. Sans lui, l'app ne propose pas les push. |
| `POSTGRES_PASSWORD` | non | `postgres` | Mot de passe Postgres du Compose local. |
| `EXPO_PUBLIC_API_URL` | non | `http://localhost:18080` (dev) | URL de l'API pour l'app. **Publique par nature** : n'y mettez jamais de secret. Sur un téléphone physique, utilisez l'IP LAN de votre machine. |
| `SEED_PASSWORD` | non | `DemoPassword1` | Mot de passe des comptes de démo. |

## Base de données et migrations

- Les migrations SQL sont dans `services/api/internal/platform/db/migrations/` et embarquées dans le binaire.
- Au démarrage, chaque fichier est appliqué **une seule fois**, dans l'ordre, dans une transaction, et enregistré dans
  `schema_migrations`. Un verrou consultatif PostgreSQL empêche deux instances de migrer en même temps.
- Pour ajouter une migration : créer le fichier du numéro suivant, par ex. `008_xxx.sql` (ne jamais modifier une migration déjà appliquée).
- Tables : `users`, `sessions`, `password_reset_codes`, `profiles`, `preferences`, `interests`, `user_interests`,
  `photos`, `swipes` (likes et passes), `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`,
  `reports`, `notifications`, `push_tokens`, `banned_emails`. Contraintes, clés étrangères, unicités et index sont détaillés dans
  [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

> Cette version remplace entièrement le schéma de l'ancien boilerplate SaaS. Sur une base de développement existante,
> repartez d'un volume vide : `docker compose down -v`.

## Données de démonstration (seed)

```bash
# Avec Docker
docker compose exec api ./seed                      # 24 profils autour de Paris
docker compose exec api ./seed -lat 45.76 -lon 4.84 # autour de Lyon
docker compose exec api ./seed -likes vous@exemple.fr  # la moitié des profils vous likent déjà
docker compose exec api ./seed -reset               # supprime uniquement les données de démo

# Sans Docker
cd services/api && go run ./cmd/seed
```

Les comptes de démo sont clairement séparés des vrais utilisateurs : emails `demoN@demo.meetsme.invalid` (domaine
réservé `.invalid`), drapeau `is_demo` affiché en badge **DÉMO** dans l'app, images abstraites (aucune photo de vraie
personne), et la commande **refuse de s'exécuter si `APP_ENV=production`**.

## Lancement local sans Docker

```bash
# PostgreSQL local avec une base "app"
cd services/api
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export PORT=18080 ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api
```

## Application mobile / web

```bash
cd apps/mobile
npm ci
npm run web              # navigateur
npm run start            # Expo Go (QR code), émulateurs : npm run android / npm run ios
npm run start:phone      # détecte l'IP LAN et la passe dans EXPO_PUBLIC_API_URL
```

Règles réseau :

- Émulateur Android : `http://10.0.2.2:18080` est utilisé automatiquement en développement.
- Simulateur iOS / web : `http://localhost:18080`.
- **Téléphone physique : jamais `localhost`.** Utilisez `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080` (ou
  `npm run start:phone`) et vérifiez `curl http://<IP_LAN>:18080/health` avant de tester.
- Si le port 18080 est déjà pris, changez le mapping dans `docker-compose.yml` et alignez `EXPO_PUBLIC_API_URL`.
- Pour l'app web, l'origine (ex. `http://localhost:8081`) doit figurer dans `ALLOWED_ORIGINS`.

Sur web, la session est volontairement gardée en mémoire (aucun token dans le stockage du navigateur) : recharger la
page déconnecte. Sur mobile, les tokens sont dans le trousseau sécurisé (`expo-secure-store`).

## Tests et qualité

```bash
# Backend
cd services/api
gofmt -l .                       # doit être vide
go vet ./...
DATABASE_URL_TEST='postgres://postgres:postgres@localhost:5432/app_test?sslmode=disable' go test -race ./...
go build ./cmd/api

# Mobile
cd apps/mobile
npm ci
npm run typecheck                # tsc --noEmit
npm run lint                     # ESLint (0 warning)
npm run format:check             # Prettier
npm test                         # Jest

# Parcours critique de bout en bout (API démarrée, voir plus haut)
API_URL=http://localhost:18080 npm run e2e:api
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
API_URL=http://localhost:18080 npm run e2e:web    # Playwright (npx playwright install chromium la 1re fois)
```

Ce qui est couvert :

- **Unitaires Go** : validation des profils et préférences, âge, mots de passe, emails, classement de la découverte,
  ordre des paires de match, traitement d'images (types refusés, EXIF/orientation, redimensionnement), URLs signées,
  rate limiter, JWT (algorithme, expiration, claims), stockage (path traversal), curseurs, hub WebSocket.
- **Intégration HTTP Go** (vraie base PostgreSQL) : santé, cycle d'authentification (rotation du refresh token, réponse perdue, logout),
  récupération de compte, changement de mot de passe, validation et confidentialité des profils, photos (limites, ordre, remplacement, URLs
  signées), découverte → like (et son annulation) → match → conversation → messages → lecture → notifications, **likes simultanés → un seul
  match**, permissions du chat, renvoi d'un message sans doublon, blocage, signalement (masquage automatique), suppression de compte (données et
  fichiers), rate limiting, regroupement des notifications de likes, push (contenu
  anonyme, une alerte par conversation non lue, appareil oublié, déconnexion) contre un faux service Expo.
- **Jest** : validation (âge 18+, dates), formatage (distance approximative, dates), logique du deck de swipe, mises à
  jour du cache du chat, connexion temps réel (reconnexion, connexion morte), lecture d'expiration JWT.
- **E2E** : `e2e:api` (smoke API du parcours complet) et `e2e:web` (deux navigateurs : inscription → onboarding avec
  upload photo et localisation → découverte → like → match reçu en temps réel → chat dans les deux sens → accusé de
  lecture → notifications → suppression de compte depuis l'app → disparition de la conversation chez l'autre →
  déconnexion). `e2e/maestro/critical-flow.yaml` rejoue un parcours sur émulateur natif.

La CI GitHub Actions (`.github/workflows/ci.yml`) exécute tout cela : backend, mobile, E2E et build Docker.

## Build et déploiement

- **API** : `docker build -t meetsme-api ./services/api` produit une image Alpine non-root contenant `api`, `seed` et `moderate`,
  avec healthcheck sur `/health`. Variables minimales en production : `APP_ENV=production`, `DATABASE_URL`,
  `JWT_SECRET`, `ALLOWED_ORIGINS` (si web), `TRUSTED_PROXIES` (derrière un proxy), `SMTP_*`, et un volume persistant
  pour `UPLOAD_DIR`.
- Placez l'API derrière un reverse proxy HTTPS (TLS obligatoire : tokens et photos transitent par l'API). Le WebSocket
  est servi sur `/ws` : le proxy doit autoriser l'upgrade.
- **Mise à l'échelle** : le hub temps réel et le rate limiter sont en mémoire, donc par instance. Pour plusieurs
  réplicas, utilisez un sticky routing ou remplacez `realtime.Publisher` par un bus partagé (PostgreSQL
  LISTEN/NOTIFY ou Redis) ; le stockage local doit alors devenir un stockage objet (S3) via `storage.Storage`.
- **Web** : `EXPO_PUBLIC_API_URL=https://api.exemple.fr npm run build:web` génère `apps/mobile/dist` (fichiers
  statiques).
- **Mobile** : builds natifs avec EAS (`npx eas build`) après avoir défini `EXPO_PUBLIC_API_URL`. Les permissions
  (localisation approximative uniquement, photothèque) sont déclarées dans `app.json`.

### Notifications push (facultatif)

Elles exigent un compte Expo et un build natif : elles n'existent ni sur le web, ni dans Expo Go sur Android.

1. `cd apps/mobile && npx eas init`, puis `EXPO_PUBLIC_EAS_PROJECT_ID=<id du projet>` pour les builds.
2. `npx eas credentials` : clé APNs pour iOS (compte Apple Developer), clé de compte de service FCM V1 pour Android. Android demande
   aussi le fichier `google-services.json` du projet Firebase, à déclarer dans `app.json` (`android.googleServicesFile`).
3. Côté API : `PUSH_ENABLED=true` ; elle doit pouvoir joindre `https://exp.host`.
4. Refaites un build (`npx eas build`) et testez sur un vrai téléphone : la livraison réelle par Apple et Google n'est pas couverte par
   les tests automatiques.

## Modération

Les signalements sont stockés (`reports`) et bloquent immédiatement la personne signalée pour l'auteur du
signalement. Un profil signalé par **3 membres distincts** est retiré automatiquement de la découverte en attendant
une revue. Cette mise en attente est indépendante du bouton « Apparaître dans la découverte » : seul un modérateur peut la
lever (`restore`), et la personne concernée est informée dans l'app. Outil d'exploitation :

```bash
docker compose exec api ./moderate reports                 # signalements ouverts
docker compose exec api ./moderate messages <reportId>     # derniers messages entre les deux personnes concernées
docker compose exec api ./moderate resolve <reportId> dismissed   # ou reviewed / actioned
docker compose exec api ./moderate restore <userId>        # rendre un profil visible après revue (classe ses signalements ouverts)
docker compose exec api ./moderate ban <userId>            # bannir : supprime le compte et refuse son email à l'inscription
docker compose exec api ./moderate unban <email>           # lever un bannissement
docker compose exec api ./moderate delete-user <userId>    # supprimer le compte et ses photos, sans bannir
# Sans Docker : cd services/api && go run ./cmd/moderate reports
```

## API

Toutes les routes (sauf auth, `/health`, `/interests`, `/media` et `/ws`) exigent `Authorization: Bearer <accessToken>`.
Les erreurs ont toujours la forme `{"error": "...", "code": "..."}`. Les listes sont paginées par curseur
(`?cursor=…&limit=…`).

| Domaine | Routes |
| --- | --- |
| Santé | `GET /health` |
| Auth | `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `POST /auth/password/forgot`, `POST /auth/password/reset`, `GET /me`, `PUT /me/password`, `DELETE /me` |
| Profil | `GET /interests`, `GET/PUT /me/profile`, `PUT /me/preferences`, `PUT/DELETE /me/location`, `PUT /me/interests`, `PUT /me/settings`, `GET /profiles/:userId` |
| Photos | `GET/POST /me/photos`, `PUT /me/photos/order`, `PUT/DELETE /me/photos/:photoId`, `GET /media/photos/:photoId?e=&s=` (URL signée) |
| Matching | `GET /discover?limit=&exclude=`, `POST /swipes`, `DELETE /swipes/:userId` (annuler), `GET /likes`, `DELETE /matches/:matchId` |
| Chat | `GET /conversations`, `GET/DELETE /conversations/:id`, `GET/POST /conversations/:id/messages`, `POST /conversations/:id/read` |
| Sécurité | `GET/POST /blocks`, `DELETE /blocks/:userId`, `POST /reports`, `GET /matches/ended` |
| Notifications | `GET /notifications`, `GET /notifications/unread-count`, `POST /notifications/:id/read`, `POST /notifications/read-all`, `PUT /me/push-token` |
| Temps réel | `GET /ws` (WebSocket : envoyer `{"type":"auth","token":"…"}` puis recevoir `message.new`, `conversation.read`, `match.new`, `match.removed`, `like.removed`, `notification.new`) |

## Décisions techniques et produit

- **Conserver la stack existante** (Go/Gin/pgx, Expo/React Query) : elle était saine. Supprimés car incompatibles avec
  une app gratuite et ciblée : facturation Stripe, organisations multi-tenant, posts/commentaires/votes, annuaire
  d'utilisateurs (qui exposait les emails), fichiers « métadonnées seules », Tamagui inutilisé, scripts PowerShell.
- **Gratuité réelle** : aucune fonctionnalité payante ; « qui m'a liké » est gratuit. Les seules limites sont
  anti-abus (rate limiting généreux : 120 swipes/min, 40 messages/min), jamais des quotas produit.
- **Âge** : 18 ans minimum, vérifié côté serveur (et par contrainte SQL) ; la date de naissance n'est jamais montrée,
  seul l'âge l'est.
- **Localisation** : demandée uniquement quand l'utilisateur appuie sur le bouton, arrondie sur l'appareil puis à
  ~1 km côté serveur avant stockage ; les autres voient une distance arrondie (« à moins de 2 km », puis par paliers de
  5 km au-delà de 10 km), jamais de coordonnées. Sans position, la distance n'est simplement pas utilisée.
  Les changements de position sont limités à 10 par heure, pour qu'on ne puisse pas localiser quelqu'un en se déplaçant
  virtuellement.
- **Matching** : un swipe par paire (clé primaire), match stocké en paire ordonnée unique, verrou consultatif par
  paire pour que deux likes simultanés créent exactement un match ; un profil déjà traité ne réapparaît jamais ; un
  unmatch ou un blocage est définitif pour la découverte. Compatibilité **mutuelle** (genre recherché, tranche d'âge,
  distance la plus restrictive des deux). Classement : intérêts communs, activité récente, proximité, derrière une
  interface `Ranker` pour faire évoluer l'algorithme.
- **Annuler une réponse** : gratuit, pour un like comme pour un « passer », pendant 10 minutes et tant qu'il n'y a pas eu
  de match (bouton de retour en haut de « Découvrir »). Un like annulé disparaît chez l'autre personne, notification
  comprise si elle n'a pas été lue. Limité à 30 annulations par heure pour éviter les notifications à répétition.
- **Pause et modération** : un profil en pause ou en cours de vérification ne peut ni découvrir ni liker (codes
  `profile_paused` et `profile_under_review`) ; sinon l'autre personne serait notifiée d'un like qu'elle ne verrait
  jamais. Matchs et conversations restent accessibles.
- **Règles et données** : écran lisible avant l'inscription et depuis « Moi ». Il décrit le fonctionnement réel de
  l'app ; les mentions légales et la politique de confidentialité de l'exploitant (identité, contact, durées) restent à
  fournir avant une mise en ligne publique.
- **Photos** : type détecté par le contenu (JPEG/PNG/WebP), 10 Mo et 40 Mpx max, ré-encodées en JPEG côté serveur
  (supprime EXIF/GPS et tout contenu caché, applique l'orientation), 1600 px max ; compression et recadrage 4:5 dès
  l'appareil. Servies via des URLs signées HMAC à durée limitée (cacheables), jamais listables.
- **Chat** : une conversation par match ; l'app donne un identifiant (`clientId`) à chaque message envoyé, donc renvoyer un
  message dont la réponse s'est perdue ne le délivre pas deux fois ; accès refusé (404) si l'on n'est pas participant, si le match est terminé ou
  en cas de blocage. Temps réel par WebSocket authentifié par un premier message (pas de token dans l'URL), resynchro
  automatique à la reconnexion. Un ping applicatif détecte les connexions mortes sans fermeture (passage du Wi-Fi à la
  4G). « Supprimer la conversation » l'efface pour soi seulement (liste et historique) ; si l'autre écrit à nouveau, seuls les nouveaux messages apparaissent.
- **Signalement** = blocage immédiat + rapport confidentiel ; masquage automatique à 3 signalements distincts. Un match
  terminé reste signalable 30 jours (« Moi » → « Anciens matchs ») : annuler le match ne protège pas un harceleur.
- **Bannissement** : seule l'empreinte SHA-256 de l'email est conservée. L'email n'étant pas vérifié à l'inscription, une
  personne bannie peut revenir avec une autre adresse : c'est un frein, pas une barrière.
- **Accusés de lecture** : un message reçu quand l'app est en arrière-plan ou l'onglet masqué reste « Envoyé » jusqu'au
  retour de la personne.
- **Suppression de compte** : mot de passe redemandé, suppression en cascade de toutes les données personnelles et
  des fichiers photos ; les signalements restent (anonymisés) pour l'historique de modération.
- **Notifications** : in-app + temps réel (match, likes regroupés), et push sur téléphone pour les matchs, likes et
  messages une fois [configurées](#notifications-push-facultatif). Les push ne contiennent ni nom ni texte de message :
  ils traversent des tiers et s'affichent sur l'écran verrouillé. Un message n'alerte que s'il n'est pas lu dans les 3 s,
  et une seule fois tant que la conversation reste non lue (à nouveau après une heure sans message). La permission est
  demandée après le premier message envoyé, jamais au lancement.
- **Session** : access token 15 min + refresh token rotatif (30 jours), révoqués à la récupération de
  mot de passe. Chaque requête vérifie que la session du jeton est toujours active : déconnexion, récupération et
  suppression de compte prennent effet immédiatement.
  Changer son mot de passe (« Moi ») garde l'appareil courant connecté et déconnecte tous les autres.
  Le refresh token remplacé reste accepté jusqu'à la première utilisation de son successeur : sans cela, perdre la
  réponse d'un renouvellement (coupure réseau, app tuée) déconnectait la personne.
  Une panne réseau ou serveur ne déconnecte jamais : seul un refus explicite du serveur met fin à la session.
