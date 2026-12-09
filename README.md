# Lueur — application de rencontre gratuite

Lueur est une application de rencontre **100 % gratuite** : likes illimités, aucune option payante, aucun boost, aucune
publicité. Deux personnes créent leur profil, se découvrent, se likent, matchent quand l'intérêt est réciproque, puis
discutent en temps réel — avec une protection de la vie privée et des outils de sécurité intégrés dès le départ.

| Parcours | Fonctionnalités |
| --- | --- |
| Compte | inscription, connexion, sessions avec rotation des jetons, mot de passe oublié (code par email), suppression du compte et des données |
| Profil | prénom, âge (18 ans minimum), genre, bio, métier, ville, centres d'intérêt (10 max), 1 à 6 photos ordonnables |
| Découverte | cartes à glisser (ou boutons accessibles), profil complet, distance approximative, classement par affinités |
| Matching | like / passer, match uniquement si réciproque, aucun doublon, profils déjà traités jamais reproposés |
| Chat | conversation après match, temps réel (WebSocket), heure d'envoi, lu / non lu, suppression locale, pagination |
| Notifications | nouveaux matchs et messages, en temps réel, badge de non-lus, tout marquer comme lu |
| Confidentialité | pause du profil, masquer la distance, position arrondie à ~1 km et jamais exposée, effacement de la position |
| Sécurité | blocage, signalement (bloque automatiquement), annulation de match, limitation de débit |

## Sommaire

- [Stack technique](#stack-technique)
- [Architecture](#architecture)
- [Démarrage rapide (Docker)](#démarrage-rapide-docker)
- [Lancement local sans Docker](#lancement-local-sans-docker)
- [Variables d'environnement](#variables-denvironnement)
- [Base de données et migrations](#base-de-données-et-migrations)
- [Données de démonstration](#données-de-démonstration)
- [Application mobile / web](#application-mobile--web)
- [Tests et qualité](#tests-et-qualité)
- [Build et déploiement](#build-et-déploiement)
- [API](#api)
- [Décisions techniques](#décisions-techniques)

## Stack technique

| Couche | Choix |
| --- | --- |
| API | Go 1.24, Gin, PostgreSQL 16 via `pgxpool` (SQL explicite, sans ORM), JWT HS256, bcrypt, WebSocket (`coder/websocket`) |
| Client | Expo SDK 54 / React Native 0.81 (iOS, Android, web), TypeScript strict, React Navigation, TanStack Query |
| Médias | stockage disque privé, ré-encodage JPEG côté serveur, URLs signées HMAC à durée limitée |
| Infra | Docker (image non-root), Docker Compose, GitHub Actions |
| Qualité | `go test` (unitaires + intégration PostgreSQL), `node --test`, ESLint, Prettier, Playwright (E2E navigateur) |

## Architecture

```text
.
├─ apps/mobile/                 Client Expo (iOS / Android / web)
│  ├─ App.tsx                   Providers : thème, React Query, session, temps réel
│  ├─ src/api/                  Seul point d'accès réseau : client HTTP, endpoints, WebSocket, stockage des jetons
│  ├─ src/state/                Session, cache React Query, pont temps réel → cache
│  ├─ src/navigation/           Pile non connectée / onboarding / onglets + écrans modaux
│  ├─ src/screens/              auth, onboarding, discover, matches, chat, notifications, profile, settings
│  ├─ src/components/           Composants métier (gestion photos, préférences, menu sécurité…)
│  ├─ src/ui/                   Kit UI thémé (clair / sombre)
│  ├─ src/lib/                  Logique pure testée (validation, formatage)
│  ├─ e2e/                      Test navigateur Playwright + fixture
│  └─ scripts/                  Smoke test API, lancement sur téléphone
├─ services/api/
│  ├─ cmd/api/                  Point d'entrée + composition (app.go) + tests d'intégration HTTP
│  ├─ cmd/seed/                 Jeu de données de démonstration (refusé en production)
│  └─ internal/
│     ├─ platform/              config, db (+ migrations), middleware, authtoken, httpx, errors,
│     │                         storage, realtime, geo, mailer, logger
│     └─ features/              auth, profiles, photos, matching, chat, safety, notifications, realtime
├─ scripts/qa.sh                Toutes les vérifications locales
├─ docker-compose.yml           PostgreSQL + API
└─ docs/ARCHITECTURE.md         Détails : modèle de données, sécurité, temps réel, algorithme
```

Chaque feature backend suit `handler → service → repository` (`handler.go`, `service.go`, `repository.go`,
`model.go`, `routes.go`) : handlers minces, règles métier dans les services, SQL uniquement dans les repositories.
Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Démarrage rapide (Docker)

Prérequis : Docker + Docker Compose, Node.js 20+ pour le client.

```bash
cp .env.example .env
# Renseignez JWT_SECRET (obligatoire), par exemple :
sed -i "s/^JWT_SECRET=.*/JWT_SECRET=$(openssl rand -hex 32)/" .env

docker compose up --build -d
curl http://localhost:18080/health          # {"status":"ok"}

# (optionnel) profils de démonstration
docker compose exec api ./seed
```

Puis lancez le client (voir [Application mobile / web](#application-mobile--web)).

## Lancement local sans Docker

Prérequis : Go 1.24+, PostgreSQL 16, Node.js 20+.

```bash
createdb app   # ou toute base PostgreSQL accessible
cd services/api
export DATABASE_URL='postgres://app:app@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export PORT=18080 ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api            # applique les migrations au démarrage
go run ./cmd/seed           # (optionnel) données de démonstration
```

## Variables d'environnement

API (fichier racine [.env.example](.env.example)) :

| Variable | Obligatoire | Description |
| --- | --- | --- |
| `JWT_SECRET` | oui | Clé HS256 (≥ 32 caractères, aléatoire). Sert aussi à dériver la clé de signature des URLs de photos. |
| `DATABASE_URL` | oui | Chaîne de connexion PostgreSQL (construite automatiquement par Docker Compose). |
| `APP_ENV` | non | `development` (défaut), `test` ou `production`. En production : SMTP obligatoire, seed refusé. |
| `PORT` | non | Port HTTP (défaut `8080`). |
| `UPLOAD_DIR` | non | Dossier privé des photos (défaut `./data/uploads`, `/data/uploads` dans Docker). |
| `ALLOWED_ORIGINS` | non | Origines web autorisées par CORS, séparées par des virgules. Inutile pour les apps natives. |
| `TRUSTED_PROXIES` | non | IP/CIDR des reverse proxies autorisés à fournir `X-Forwarded-For` (sinon aucun : le rate limiting utilise l'IP réelle). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | prod | Envoi des codes de réinitialisation. Sans `SMTP_HOST` (hors production), le code est écrit dans les logs de l'API. |
| `SEED_DEMO_PASSWORD`, `SEED_CENTER_LAT`, `SEED_CENTER_LNG` | non | Options du seed de démonstration. |

Client ([apps/mobile/.env.example](apps/mobile/.env.example)) : `EXPO_PUBLIC_API_URL` — URL publique de l'API.
Elle est intégrée au bundle : **n'y mettez jamais de secret**.

## Base de données et migrations

Les migrations SQL sont embarquées dans le binaire (`services/api/internal/platform/db/migrations`) et appliquées
automatiquement au démarrage de l'API (et du seed). Chaque fichier est exécuté **une seule fois**, dans sa propre
transaction, sous un verrou consultatif PostgreSQL (plusieurs instances peuvent démarrer en même temps) ; les versions
appliquées sont enregistrées dans `schema_migrations`.

Pour faire évoluer le schéma : ajoutez `NNN_description.sql` avec un numéro supérieur ; ne modifiez jamais une
migration déjà déployée. `000_legacy_cleanup.sql` supprime uniquement les tables de l'ancien boilerplate s'il en reste.

Tables : `users`, `sessions`, `password_reset_tokens`, `profiles`, `preferences`, `interests`, `user_interests`,
`photos`, `swipes` (likes et passes), `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`,
`reports`, `notifications`. Contraintes, clés étrangères (`ON DELETE CASCADE` cohérentes), unicités et index sont
décrits dans [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#modèle-de-données).

## Données de démonstration

```bash
cd services/api && go run ./cmd/seed          # (re)crée le jeu de démonstration
cd services/api && go run ./cmd/seed -purge   # supprime uniquement les membres de démonstration
```

- 22 membres répartis autour de Paris (configurable), photos abstraites générées (aucune vraie personne).
- Comptes prêts à l'emploi : `alex@demo.lueur.invalid` et `sam@demo.lueur.invalid`, mot de passe `DemoPassword1`.
  Plusieurs membres ont déjà liké ces comptes : liker en retour produit un match immédiat.
- Séparation stricte : drapeau `users.is_demo`, domaine réservé `.invalid`, badge « Profil de démonstration » dans
  l'app, purge en une commande, et **refus d'exécution si `APP_ENV=production`**.

## Application mobile / web

```bash
cd apps/mobile
npm ci
cp .env.example .env     # ajustez EXPO_PUBLIC_API_URL
npm run start            # puis i (iOS), a (Android) ou w (web)
```

- **Téléphone physique** : n'utilisez jamais `localhost`. `npm run start:phone` détecte l'IP LAN et configure
  `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080`. Vérifiez `curl http://<IP_LAN>:18080/health` depuis le réseau local.
- **Émulateur Android** : `http://10.0.2.2:18080` est utilisé par défaut en développement.
- **Web** : ajoutez l'origine du serveur web à `ALLOWED_ORIGINS` (ex. `http://localhost:8081`).

Le thème suit le mode clair / sombre du système. Les permissions (photos, localisation approximative) ne sont demandées
qu'au moment où l'utilisateur en a besoin.

## Tests et qualité

```bash
./scripts/qa.sh                                   # tout : gofmt, vet, tests Go, build, typecheck, lint, format, tests JS
DATABASE_URL_TEST=postgres://app:app@localhost:5432/app_test?sslmode=disable ./scripts/qa.sh   # + intégration PostgreSQL
API_URL=http://localhost:18080 ./scripts/qa.sh    # + smoke test de l'API en marche
```

| Niveau | Contenu | Commande |
| --- | --- | --- |
| Unitaires Go | validation profil/âge, mot de passe, codes de reset, JWT strict, classement, géo, rate limiter, stockage et signatures, traitement d'images, hub temps réel | `cd services/api && go test ./...` |
| Intégration Go | flux HTTP complet sur une vraie base : auth, reset, profils, photos, découverte, likes, match, chat, permissions, blocage, signalement, suppression de compte, WebSocket, **course de likes simultanés (un seul match)** | `DATABASE_URL_TEST=… go test ./cmd/api` |
| Unitaires client | validation, formatage, utilitaires | `cd apps/mobile && npm test` |
| Smoke API | parcours critique contre n'importe quel environnement | `API_URL=… npm run e2e:smoke` |
| E2E navigateur | Inscription → création du profil (photo incluse) → découverte → like → match → conversation (temps réel, accusé de lecture) → notifications → suppression du compte | voir ci-dessous |

E2E navigateur (Playwright) :

```bash
# API démarrée avec ALLOWED_ORIGINS=http://localhost:8099
cd apps/mobile
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
python3 -m http.server 8099 --directory dist &
WEB_URL=http://localhost:8099 API_URL=http://localhost:18080 npm run e2e:web
```

La CI GitHub Actions ([.github/workflows/ci.yml](.github/workflows/ci.yml)) exécute tout cela, plus la construction et
le démarrage de l'image Docker.

## Build et déploiement

- **API** : `docker build -t lueur-api services/api` produit une image Alpine minimale, utilisateur non-root,
  healthcheck `/health`, binaires `api` et `seed`. Montez un volume persistant sur `/data/uploads`.
- **Production** : `APP_ENV=production`, `JWT_SECRET` fort, SMTP configuré, PostgreSQL managé avec sauvegardes,
  TLS terminé par un reverse proxy déclaré dans `TRUSTED_PROXIES`, `ALLOWED_ORIGINS` limité au domaine du client web.
- **Client web** : `npm run build:web` génère `apps/mobile/dist`, à servir par n'importe quel hébergement statique.
- **Applications natives** : `npx eas build -p ios|android` (EAS, compte Expo requis) avec
  `EXPO_PUBLIC_API_URL` pointant vers l'API publique en HTTPS.
- **Montée en charge** : l'API est sans état hormis deux composants en mémoire, interchangeables :
  le hub temps réel (`platform/realtime`, à remplacer par PostgreSQL `LISTEN/NOTIFY` ou Redis) et le rate limiter
  (`platform/middleware/ratelimit.go`). Avec plusieurs instances, le stockage photo doit être partagé (volume réseau
  ou implémentation objet de l'interface `Store`).

## API

Toutes les routes, sauf mention, exigent `Authorization: Bearer <accessToken>`. Erreurs : `{"error": "message", "code": "code_stable"}`.

| Méthode | Route | Rôle |
| --- | --- | --- |
| GET | `/health` | Santé (public) |
| POST | `/auth/register`, `/auth/login` | Création de compte / connexion (public, limité) |
| POST | `/auth/refresh`, `/auth/logout` | Rotation / révocation du refresh token (public) |
| POST | `/auth/password/forgot`, `/auth/password/reset` | Code de réinitialisation par email (public, limité) |
| GET / DELETE | `/me` | Compte courant / suppression définitive (mot de passe requis) |
| GET | `/interests` | Catalogue des centres d'intérêt |
| GET / PUT | `/profile` | Mon profil complet (+ état de complétion) / mise à jour |
| PUT | `/profile/preferences` | Préférences de rencontre et de confidentialité |
| PUT / DELETE | `/profile/location` | Enregistrer (arrondie) / effacer ma position |
| GET | `/profiles/:userId` | Profil public (si visible : pas de blocage, match ou profil découvrable) |
| GET / POST | `/photos` | Mes photos / ajout (multipart `photo`, limité) |
| PUT | `/photos/order` | Réordonner (la première est la principale) |
| PUT / DELETE | `/photos/:photoId` | Remplacer / supprimer |
| GET | `/media/photos/:photoId?exp=&sig=` | Fichier photo via URL signée (public mais non devinable, expirant) |
| GET | `/discovery?limit=` | Profils suivants à découvrir |
| POST | `/discovery/:userId/like`, `/discovery/:userId/pass` | Décision (renvoie le match éventuel) |
| DELETE | `/matches/:matchId` | Annuler un match (supprime la conversation) |
| GET | `/conversations`, `/conversations/:id` | Conversations (dernier message, non-lus, accusé de lecture) |
| GET / POST | `/conversations/:id/messages` | Messages paginés (`before=` curseur) / envoi |
| POST | `/conversations/:id/read` | Marquer comme lu |
| DELETE | `/conversations/:id` | Supprimer la conversation pour moi |
| GET / POST / DELETE | `/blocks`, `/blocks/:userId` | Membres bloqués / bloquer / débloquer |
| POST | `/reports` | Signaler (bloque aussi) |
| GET / POST | `/notifications`, `/notifications/:id/read`, `/notifications/read-all` | Notifications |
| GET (WS) | `/realtime` | WebSocket : premier message `{"type":"auth","token":…}`, puis événements `message.created`, `conversation.read`, `match.created`, `match.removed`, `notification.created` |

## Décisions techniques

- **Conserver le boilerplate Go/Gin/pgx et Expo** : architecture saine, réutilisée telle quelle ; suppression de ce qui
  contredisait le produit (facturation Stripe, multi-tenant, posts/commentaires, annuaire `/users` qui exposait les emails).
- **Gratuit par conception** : aucune notion d'abonnement dans le code ni le schéma. Les limites de débit (300 décisions/min,
  60 messages/min…) ne servent qu'à bloquer les scripts abusifs, très au-dessus d'un usage humain.
- **Âge** : la date de naissance est obligatoire, vérifiée côté serveur (≥ 18 ans) et jamais exposée ; seul l'âge l'est.
- **Localisation minimale** : demandée seulement sur action explicite, précision « équilibrée », arrondie à 0,01° (~1 km)
  avant stockage, distance affichée arrondie (au km jusqu'à 10 km, par pas de 5 km au-delà) et masquable. La position
  est facultative : sans elle, la distance n'est simplement pas utilisée.
- **Photos** : JPEG/PNG uniquement (détection du contenu réel, pas de l'extension), dimensions contrôlées avant décodage
  (anti « bombe de décompression »), ré-encodage systématique (suppression EXIF/GPS, neutralisation des fichiers
  polyglottes), redimensionnement à 1600 px, stockage hors de toute racine web, accès par URL signée HMAC expirant.
- **Matching sans incohérence** : une seule décision par paire (`PRIMARY KEY (swiper_id, target_id)`), match stocké en
  paire ordonnée unique, verrou consultatif transactionnel par paire pour que deux likes simultanés produisent exactement
  un match (testé). L'éligibilité (orientation et âge réciproques, distance, blocages, profil complet) est définie en un
  seul endroit SQL et revérifiée à chaque like.
- **Recommandation évolutive** : la sélection (règles strictes, SQL) est séparée du classement (`Ranker`, Go). Le
  classement par défaut combine centres d'intérêt communs, activité récente, proximité et intérêt déjà exprimé — sans
  jamais révéler qui vous a liké.
- **Chat sécurisé** : toute requête est ancrée sur la ligne de participation du demandeur ; une conversation dont on
  n'est pas membre renvoie 404. Blocage ou annulation de match suppriment la conversation pour les deux.
- **Temps réel** : WebSocket authentifié par le premier message (le jeton n'apparaît pas dans les URLs/logs), fermé à
  l'expiration du jeton puis rouvert après rafraîchissement ; le client repasse en polling si la connexion tombe.
- **Notifications** : générées uniquement par le serveur ; une seule notification « message » non lue par conversation.
  Les notifications push natives (APNs/FCM via Expo) ne sont pas activées : elles nécessitent des identifiants EAS
  propres au projet. Le point d'extension est `notifications.Service.deliver`.
- **Signalement** : le signalement bloque immédiatement la personne signalée. Comme le blocage ferme la conversation,
  le signalement conserve un instantané des 200 derniers messages échangés (`reports.evidence`) pour la modération ;
  les signalements survivent à la suppression des comptes (identifiants mis à `NULL`). L'outil de modération (lecture de la table
  `reports`) reste à construire selon votre organisation.
- **Suppression de compte** : effacement transactionnel en cascade de toutes les données personnelles + fichiers photo.
- **Révocation immédiate** : chaque requête authentifiée (et la poignée de main WebSocket) vérifie que la session n'est
  pas révoquée : déconnexion, réinitialisation du mot de passe et suppression du compte coupent l'accès sur-le-champ.
- **Anti-abus** : décodage d'images limité à 12 Mpx et à 2 décodages simultanés, changements de position limités à
  10/heure (empêche la triangulation par distances), le fait d'avoir été liké n'influence que faiblement l'ordre des
  cartes, blocage et like sérialisés par le même verrou (aucun match possible avec une personne bloquée).
