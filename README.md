# Lueur — application de rencontre 100 % gratuite

Lueur est une application de rencontre complète, mobile (iOS / Android via Expo) et web, adossée à une API Go.
Tout y est gratuit et le restera : likes illimités, voir qui vous a liké, messagerie en temps réel,
aucun abonnement, aucun « boost », aucune publicité.

Parcours couverts :

1. créer un compte, récupérer son compte par e-mail ;
2. créer son profil (prénom, date de naissance — 18 ans minimum —, genre, bio, métier, ville, centres d'intérêt) ;
3. ajouter, ordonner, remplacer et supprimer jusqu'à 6 photos ;
4. définir ses préférences (qui, tranche d'âge, distance) et partager une position **approximative** ;
5. découvrir des profils (cartes à glisser ou boutons), consulter le profil complet ;
6. liker / passer ; match quand l'intérêt est réciproque ;
7. discuter en temps réel (heure d'envoi, lu / non lu, pagination, effacement local, annulation du match) ;
8. recevoir des notifications in-app en temps réel (likes, matchs) ;
9. modifier ses préférences et sa confidentialité (profil en pause, distance masquée) ;
10. bloquer ou signaler un membre ;
11. supprimer son compte et toutes ses données.

---

## Sommaire

- [Stack technique](#stack-technique)
- [Architecture](#architecture)
- [Démarrage rapide (Docker)](#démarrage-rapide-docker)
- [Variables d'environnement](#variables-denvironnement)
- [Base de données et migrations](#base-de-données-et-migrations)
- [Données de démonstration](#données-de-démonstration)
- [Lancer l'API sans Docker](#lancer-lapi-sans-docker)
- [Lancer l'application mobile / web](#lancer-lapplication-mobile--web)
- [Tests et qualité](#tests-et-qualité)
- [Build et déploiement](#build-et-déploiement)
- [API](#api)
- [Sécurité et vie privée](#sécurité-et-vie-privée)
- [Principales décisions techniques](#principales-décisions-techniques)
- [Limites connues et pistes](#limites-connues-et-pistes)

---

## Stack technique

| Couche | Technologies |
| --- | --- |
| Mobile / web | React Native 0.81, Expo SDK 54, TypeScript strict, React Navigation 7, TanStack Query 5, expo-image, expo-image-picker / manipulator, expo-location, expo-secure-store |
| API | Go 1.23+, Gin, PostgreSQL 16 via `pgxpool` (SQL explicite, sans ORM), JWT HS256, bcrypt, WebSocket (`coder/websocket`), traitement d'image (`golang.org/x/image`) |
| Infra | Docker (image non-root), Docker Compose, GitHub Actions (tests Go + Postgres, typecheck, lint, format, build web, stack Docker + E2E navigateur) |

## Architecture

```text
.
├─ apps/mobile/                 # application Expo (iOS, Android, web)
│  ├─ App.tsx                   # providers : thème, feedback, auth, temps réel
│  ├─ e2e/run-e2e.mjs           # E2E navigateur (Playwright) du parcours critique
│  └─ src/
│     ├─ api/                   # client HTTP (refresh transparent), endpoints typés, types
│     ├─ auth/                  # session, stockage sécurisé des jetons
│     ├─ realtime/              # WebSocket + synchronisation du cache React Query
│     ├─ navigation/            # pile racine (auth → onboarding → onglets)
│     ├─ features/              # auth, onboarding, discover, likes, chat, profile, notifications, settings, safety
│     ├─ ui/                    # design system (Button, TextField, Chip, Photo, Screen, toasts, dialogues…)
│     ├─ theme/                 # palettes clair / sombre, typographie
│     └─ lib/                   # validation, formatage, messages d'erreur (testés unitairement)
├─ services/api/
│  ├─ cmd/api/                  # point d'entrée + tests d'intégration
│  ├─ cmd/seed/                 # générateur de profils de démonstration
│  └─ internal/
│     ├─ platform/              # config, db + migrations, middleware, httpx, apperr, ratelimit,
│     │                         # storage, imaging, media (URL signées), mailer, realtime, logger
│     └─ features/              # auth, profiles, photos, discovery, chat, notifications, safety
├─ scripts/smoke-api.mjs        # smoke test HTTP de bout en bout (sans dépendance)
├─ docker-compose.yml
└─ .env.example
```

Chaque fonctionnalité backend suit `handler → service → repository` (`handler.go`, `service.go`,
`repository.go`, `model.go`, `routes.go`) : les handlers ne font que du HTTP, les règles métier sont
dans les services, le SQL uniquement dans les repositories. Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Démarrage rapide (Docker)

Prérequis : Docker, Node.js 20+ (22 recommandé).

```bash
cp .env.example .env
# Renseignez JWT_SECRET (32 caractères aléatoires minimum) :
#   openssl rand -base64 48
docker compose up --build -d
curl http://localhost:18080/health          # {"status":"ok"}
```

L'API écoute sur `http://localhost:18080`, PostgreSQL sur `127.0.0.1:5432`, les photos sont stockées
dans le volume Docker `uploads`.

Profils de démonstration (optionnel, voir plus bas) :

```bash
docker compose run --rm api ./seed -count 30 -lat 48.8566 -lng 2.3522
```

Puis l'application :

```bash
cd apps/mobile
npm ci
npm run web           # navigateur
npm run start         # Expo Go / simulateurs
```

## Variables d'environnement

Toutes sont documentées dans [.env.example](.env.example). Aucun secret n'est commité ; `.env` est ignoré par git.

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | oui | — | Clé HMAC des jetons (≥ 32 caractères, valeurs « placeholder » refusées). Une sous-clé dérivée signe les URL des photos. |
| `DATABASE_URL` | oui (hors Compose) | — | Chaîne de connexion PostgreSQL. |
| `APP_ENV` | non | `development` | `development`, `production` ou `test`. |
| `PORT` | non | `8080` | Port HTTP de l'API. |
| `UPLOAD_DIR` | non | `./data/uploads` | Répertoire de stockage des photos. |
| `ALLOWED_ORIGINS` | non | vide | Origines CORS autorisées (client web), séparées par des virgules. |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies autorisés à fournir `X-Forwarded-For` (sinon l'IP de connexion est utilisée pour le rate limiting). |
| `SHOW_DEMO_PROFILES` | non | `false` | Affiche les profils de démo dans la découverte. Refusé si `APP_ENV=production`. |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | Envoi des codes de récupération. Sans SMTP, en développement, l'e-mail est écrit dans les logs de l'API. |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Compose | — | Identifiants de la base créée par Docker Compose. |
| `EXPO_PUBLIC_API_URL` | client | `http://localhost:18080` (dev) | URL publique de l'API vue par l'appareil. Sur un téléphone physique, utilisez l'IP LAN (jamais `localhost`). |

## Base de données et migrations

Les migrations SQL sont dans `services/api/internal/platform/db/migrations`, embarquées dans le binaire et
appliquées **automatiquement au démarrage** de l'API (et du seed) : chaque fichier est exécuté une seule fois,
dans une transaction, et enregistré dans `schema_migrations`. Un verrou consultatif PostgreSQL empêche deux
instances de migrer en même temps.

Tables : `users`, `sessions`, `password_reset_codes`, `profiles`, `preferences`, `interests`, `user_interests`,
`photos`, `swipes` (likes et passes), `matches` (qui servent aussi de conversations), `match_members`
(état lu / effacé par membre), `messages`, `blocks`, `reports`, `notifications`.

Contraintes notables : e-mail unique et normalisé, une seule action par paire (`swipes` PK), un seul match par
paire non ordonnée (`user_a_id < user_b_id` + unicité), 6 photos max par position unique, âge ≥ 18 via la
validation métier, suppression en cascade de toutes les données personnelles à la suppression du compte
(les signalements sont conservés mais détachés : `ON DELETE SET NULL`).

Pour ajouter une migration : créez `003_xxx.sql` (ordre lexicographique), redémarrez l'API.

> Une base créée avec l'ancien boilerplate est détectée et refusée avec un message explicite : utilisez une base vide.

## Données de démonstration

```bash
cd services/api
DATABASE_URL=... UPLOAD_DIR=./data/uploads go run ./cmd/seed -count 30 -lat 45.76 -lng 4.83
# options : -reset (supprime les anciens comptes de démo), -like-email vous@exemple.fr
#           (la moitié des profils de démo vous likent : idéal pour tester les matchs)
```

Les comptes de démo sont **clairement séparés des vrais membres** : drapeau `users.is_demo`, domaine réservé
`@demo.invalid`, bio « Profil de démonstration », photos synthétiques marquées « DEMO », badge « Démo » dans
l'application, invisibles des vrais membres sauf si `SHOW_DEMO_PROFILES=true`, et le seed refuse de
s'exécuter si `APP_ENV=production`.

## Lancer l'API sans Docker

```bash
cd services/api
export DATABASE_URL='postgres://lueur:lueur-local-password@localhost:5432/lueur?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
export SHOW_DEMO_PROFILES=true ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api
```

## Lancer l'application mobile / web

```bash
cd apps/mobile
npm ci
npm run web                     # http://localhost:8081
npm run start                   # QR code pour Expo Go
npm run start:phone             # détecte l'IP LAN et configure EXPO_PUBLIC_API_URL
```

Émulateur Android : l'URL par défaut est `http://10.0.2.2:18080`. Téléphone physique :
`EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080 npm run start`, et vérifiez `curl http://<IP_LAN>:18080/health`.

## Tests et qualité

| Commande | Contenu |
| --- | --- |
| `cd services/api && go test ./...` | Tests unitaires (validation profil, âge, arrondi de position, classement, rate limiter, URL signées, traitement d'image et EXIF, stockage, JWT, tickets temps réel…). |
| `DATABASE_URL_TEST=postgres://…/app_test go test ./cmd/api` | **Tests d'intégration** sur une vraie base (tronquée : utilisez une base dédiée) : auth complète (refresh à usage unique, logout immédiat, récupération), profils, photos (types dangereux refusés, limite, URL signées, réordonnancement), découverte avec préférences mutuelles, like/pass/match, **likes simultanés → un seul match**, permissions du chat, pagination, lu/non lu, effacement, annulation, WebSocket, blocage, signalement, suppression de compte en cascade, notifications. |
| `cd apps/mobile && npm run typecheck` | TypeScript strict, aucun `any`. |
| `npm run lint` / `npm run format:check` | ESLint (config Expo) et Prettier. |
| `npm test` | Tests unitaires de la logique client (validation, formatage, erreurs) avec le runner Node. |
| `node scripts/smoke-api.mjs` | Smoke test HTTP du parcours complet contre une API qui tourne. |
| `npm run e2e` (apps/mobile) | **E2E navigateur** : deux membres s'inscrivent, complètent l'onboarding avec upload de photo, se likent, matchent, échangent en temps réel (accusé de lecture), consultent les notifications puis suppriment leur compte. Prérequis : API lancée avec `ALLOWED_ORIGINS=http://localhost:8081`, `EXPO_PUBLIC_API_URL=… npm run build:web`, `npm i --no-save playwright && npx playwright install chromium`. |

La CI (`.github/workflows/ci.yml`) exécute tout cela, y compris la stack Docker complète et l'E2E.

## Build et déploiement

- **API** : `docker build -t lueur-api services/api` produit une image Alpine non-root contenant `api` et `seed`.
  Montez un volume persistant sur `/data/uploads`, fournissez `DATABASE_URL`, `JWT_SECRET`, `APP_ENV=production`,
  `SMTP_*`, `ALLOWED_ORIGINS` (si client web) et `TRUSTED_PROXIES` (derrière un load balancer). Terminez TLS
  au reverse proxy (HSTS est ajouté automatiquement quand la requête arrive en HTTPS).
- **Web** : `EXPO_PUBLIC_API_URL=https://api.exemple.fr npm run build:web` → fichiers statiques dans `apps/mobile/dist`.
- **Mobile** : builds natifs via EAS (`npx eas build`) avec `EXPO_PUBLIC_API_URL` défini dans le profil de build.
- L'API est sans état hormis le hub WebSocket et le rate limiter (en mémoire) : pour plusieurs instances,
  voir [Limites connues](#limites-connues-et-pistes).

## API

Toutes les réponses d'erreur ont la forme `{"error": "message", "code": "code_stable"}`. Les routes marquées 🔒
exigent `Authorization: Bearer <accessToken>`.

| Méthode | Route | Description |
| --- | --- | --- |
| GET | `/health` | Santé (base incluse). |
| POST | `/auth/register`, `/auth/login` | Inscription / connexion → `accessToken` (15 min), `refreshToken` (30 j, rotation). |
| POST | `/auth/refresh`, `/auth/logout` | Rotation à usage unique / révocation de session. |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Code de récupération par e-mail (réponse identique que le compte existe ou non). |
| GET / DELETE 🔒 | `/me` | Compte courant (`onboardingComplete`) / suppression définitive (mot de passe requis). |
| GET / PUT 🔒 | `/profile` | Mon profil complet (préférences, réglages) / création-mise à jour. |
| PUT / DELETE 🔒 | `/profile/location` | Position (arrondie à ~1 km côté serveur) / suppression. |
| GET 🔒 | `/interests`, `/profiles/:userId` | Catalogue d'intérêts / profil public d'un membre (si visible et non bloqué). |
| GET / POST 🔒 | `/photos` | Liste / upload multipart (`photo`, JPEG-PNG-WebP, 10 Mo). |
| PUT / DELETE 🔒 | `/photos/:id`, `/photos/order` | Remplacement, suppression, ordre (premier = photo principale). |
| GET | `/media/photos/:file?exp&sig` | Fichier photo via URL signée à durée limitée. |
| GET 🔒 | `/discover?limit=` | Profils compatibles classés. |
| POST / DELETE 🔒 | `/swipes`, `/swipes/passes` | `{"targetUserId","action":"like"|"pass"}` → `{matched, match}` / revoir les profils passés. |
| GET 🔒 | `/likes` | Personnes qui m'ont liké (gratuit). |
| GET 🔒 | `/conversations`, `/conversations/:matchId` | Matchs et conversations (dernier message, non lus, accusé de lecture). |
| GET / POST 🔒 | `/conversations/:matchId/messages` | Messages paginés (`before`, curseur) / envoi. |
| POST 🔒 | `/conversations/:matchId/read`, `/clear` | Marquer comme lu / effacer l'historique pour soi. |
| DELETE 🔒 | `/matches/:matchId` | Annuler le match (supprime la conversation pour les deux). |
| GET / POST 🔒 | `/notifications`, `/notifications/unread-count`, `/notifications/:id/read`, `/notifications/read-all` | Notifications in-app. |
| GET / POST / DELETE 🔒 | `/blocks`, `/blocks/:userId` | Blocages. |
| POST 🔒 | `/reports` | Signalement (`fake_profile`, `inappropriate_content`, `harassment`, `scam`, `underage`, `other`) + blocage par défaut. |
| POST 🔒 / GET | `/realtime/ticket`, `/realtime?ticket=` | Ticket à usage unique (30 s) puis WebSocket d'événements (`message.new`, `conversation.read`, `match.new`, `match.removed`, `notification.new`). |

## Sécurité et vie privée

- **Authentification** : JWT HS256 uniquement (algorithme vérifié), expiration obligatoire, claims stricts,
  et vérification à chaque requête que la session n'est pas révoquée (déconnexion, réinitialisation du mot de
  passe et suppression de compte prennent effet immédiatement). Refresh tokens stockés hachés (SHA-256),
  rotation à usage unique. Mots de passe bcrypt (8–72 caractères, lettre + chiffre). Comparaison à temps
  constant pour les e-mails inconnus (pas d'énumération par la durée).
- **Autorisations côté serveur** : un non-membre d'une conversation reçoit `404` (l'existence ne fuit pas) ;
  likes validés selon les préférences mutuelles et les blocages ; les notifications ne peuvent pas être créées
  par les clients ; toutes les règles (âge ≥ 18, limites, formats) sont revérifiées côté serveur.
- **Localisation** : arrondie à 2 décimales (~1 km) sur l'appareil **et** sur le serveur, jamais renvoyée par
  l'API ; seule une distance approximative (paliers de 5 km au-delà de 10 km) est affichée, masquable.
  Android ne demande que la localisation approximative ; la localisation exacte et en arrière-plan sont bloquées.
- **Photos** : détection du type réel par signature, refus des formats autres que JPEG/PNG/WebP, contrôle des
  dimensions avant décodage (anti « decompression bomb »), décodage complet puis **réencodage JPEG qui supprime
  toutes les métadonnées EXIF (dont le GPS)**, orientation EXIF appliquée, noms de fichiers aléatoires générés
  par le serveur, protection contre la traversée de chemin, fichiers servis uniquement via des URL signées HMAC
  expirantes.
- **Abus** : rate limiting par IP sur l'authentification et la récupération, par membre sur les swipes
  (anti-automatisation, pas de quota produit), messages, uploads et signalements ; un seul signalement ouvert
  par paire ; tickets WebSocket à usage unique (le jeton d'accès n'apparaît jamais dans une URL).
- **Transport / en-têtes** : `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`,
  `Permissions-Policy`, `Cache-Control: no-store` par défaut, HSTS en HTTPS, CORS sur liste blanche,
  proxys de confiance explicites. Les logs masquent jetons et mots de passe.
- **Client** : jetons dans le trousseau / keystore (expo-secure-store) ; sur le web, en mémoire uniquement
  (pas de `localStorage`). Aucun secret dans le frontend.
- **Suppression de compte** : suppression en cascade de toutes les données personnelles et des fichiers photo.

## Principales décisions techniques

- **Conserver la stack du boilerplate** (Go/Gin/pgx/JWT, Expo/React Query) qui était saine, et supprimer ce qui
  contredisait le produit : facturation Stripe (l'application est gratuite), posts/commentaires/votes,
  multi-tenant par organisation, annuaire `/users` qui exposait les e-mails, module `files` qui faisait confiance
  à une clé de stockage fournie par le client, Tamagui non utilisé, scripts PowerShell.
- **Un match est la conversation** : la table `matches` porte les messages (relation 1-1), ce qui évite une table
  `conversations` redondante ; l'état par membre (lu, effacé) vit dans `match_members`.
- **`swipes` unique** pour likes et passes (clé primaire sur la paire) : impossible de liker deux fois ;
  la création du match se fait dans une transaction protégée par un **verrou consultatif sur la paire**, testée
  avec des likes simultanés.
- **Algorithme de recommandation découplé** : la requête SQL filtre la compatibilité mutuelle (genres, âges,
  distance, blocages, profils déjà vus) sur un échantillon borné (200), puis un `Ranker` Go (interface) classe
  selon la réciprocité, les intérêts communs, l'activité, la proximité et la nouveauté. Remplaçable sans toucher
  au reste.
- **Gratuit sans compromis** : voir qui vous a liké est inclus ; les seules limites sont des protections
  anti-abus.
- **Temps réel par WebSocket** avec hub en mémoire derrière une interface `Publisher`, reconnexion avec backoff
  côté client, resynchronisation REST à la reconnexion et polling lent en secours.
- **Pas de librairie d'animation ni de slider** : swipe avec `Animated` + `PanResponder` (fonctionne aussi sur
  le web) et steppers accessibles plutôt que sliders.
- **Identité visuelle originale** (« Lueur ») : ivoire chaud et terracotta en clair, prune profonde en sombre,
  titres à empattement ; mode sombre automatique ; interface en français.
- **Récupération de compte par code** (8 caractères sans caractères ambigus, 30 min, usage unique, révoque toutes
  les sessions) : fonctionne sans lien profond ni site web.
- **Notifications in-app + temps réel** ; les notifications push natives (Expo Push) nécessitent un projet EAS
  et sont listées dans les pistes.

## Limites connues et pistes

- Hub WebSocket et rate limiter en mémoire : en multi-instances, ajouter un fan-out (PostgreSQL `LISTEN/NOTIFY`
  ou Redis) derrière `realtime.Publisher` et un rate limiting partagé (proxy ou Redis).
- Stockage des photos sur disque local : implémenter `storage.Store` pour S3/GCS en production multi-instances.
- Modération : les signalements sont stockés (`reports`, statut `open/reviewed/dismissed`) ; une console de
  modération reste à construire.
- Notifications push natives (Expo Push) et vérification de profil (selfie) sont des évolutions naturelles.
- La version web conserve la session en mémoire : un rechargement de page demande de se reconnecter.
