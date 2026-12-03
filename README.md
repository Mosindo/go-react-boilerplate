# Lueur — application de rencontre 100 % gratuite

Lueur est une application de rencontre moderne, **entièrement gratuite** : likes illimités, possibilité de voir qui vous a liké, aucun abonnement, aucun « boost » payant, aucune publicité.

Deux personnes peuvent : créer un compte, construire leur profil (photos, bio, centres d'intérêt), découvrir des profils compatibles près de chez elles, liker ou passer, obtenir un match quand l'intérêt est réciproque, discuter en temps réel, recevoir des notifications, régler leurs critères et leur confidentialité, bloquer ou signaler quelqu'un, et supprimer leur compte.

| Découverte | Conversation | Profil |
| --- | --- | --- |
| Pile de profils (glisser à droite / à gauche, ou boutons), profil complet, distance approximative | Temps réel (WebSocket), heure d'envoi, accusé « Lu », non-lus, retrait du match | Photos (1 à 6), critères, confidentialité, personnes bloquées, suppression du compte |

---

## Sommaire

- [Stack technique](#stack-technique)
- [Architecture](#architecture)
- [Démarrage rapide (Docker)](#démarrage-rapide-docker)
- [Variables d'environnement](#variables-denvironnement)
- [Base de données et migrations](#base-de-données-et-migrations)
- [Données de démonstration](#données-de-démonstration)
- [Lancer l'application mobile](#lancer-lapplication-mobile)
- [Développement sans Docker](#développement-sans-docker)
- [Tests et qualité](#tests-et-qualité)
- [Build et déploiement](#build-et-déploiement)
- [Référence de l'API](#référence-de-lapi)
- [Sécurité et vie privée](#sécurité-et-vie-privée)
- [Principales décisions techniques](#principales-décisions-techniques)
- [Limites connues et évolutions](#limites-connues-et-évolutions)

---

## Stack technique

| Couche | Technologies |
| --- | --- |
| Application | React Native 0.81 + Expo SDK 54, TypeScript strict, React Navigation 7, TanStack Query 5, expo-image, expo-image-picker / image-manipulator, expo-location, expo-secure-store |
| API | Go 1.24, Gin, PostgreSQL 16 via `pgxpool` (SQL explicite, pas d'ORM), JWT HS256, bcrypt, WebSocket (`gorilla/websocket`) |
| Infra | Docker, Docker Compose, GitHub Actions |
| Qualité | `go test` (unitaires + intégration sur vraie base), `go vet`, `gofmt`, `tsc`, ESLint (config Expo), Prettier, tests unitaires `node --test`, E2E Playwright sur le build web |

## Architecture

```text
.
├─ apps/mobile/                 Application Expo (iOS, Android, web)
│  ├─ App.tsx                   Providers : thème, session, navigation, toasts
│  ├─ e2e/web-critical-flow.mjs Test E2E du parcours critique (Playwright)
│  └─ src/
│     ├─ api/                   Client HTTP typé, refresh de session, endpoints, types
│     ├─ auth/                  Session (jetons en stockage sécurisé) + requête /me
│     ├─ realtime/              Client WebSocket (reconnexion, mise à jour du cache)
│     ├─ features/              Écrans par domaine : auth, onboarding, discover, likes,
│     │                         matches (chat), notifications, profile, safety
│     ├─ navigation/            Pile d'auth, onboarding, onglets + écrans empilés
│     ├─ theme/                 Identité « Lueur » (clair/sombre), tokens
│     ├─ ui/                    Composants réutilisables (Button, TextField, Chip…)
│     └─ lib/                   Logique pure testée (format, validation, erreurs)
├─ services/api/                API Go
│  ├─ cmd/api/                  Point d'entrée + routeur + tests d'intégration HTTP
│  ├─ cmd/seed/                 Données de démonstration (jamais en production)
│  └─ internal/
│     ├─ platform/              Transverse : config, db (migrations), authn (JWT),
│     │                         middleware (sécurité, CORS, rate limit), httpx,
│     │                         storage (fichiers + URL signées), realtime (hub WS),
│     │                         geo, mailer, logger
│     └─ features/              Domaines : auth, profiles, photos, discovery,
│                               matches, safety, notifications
├─ scripts/smoke-api.mjs        Smoke test de l'API en marche
├─ docker-compose.yml           PostgreSQL + API
└─ docs/ARCHITECTURE.md         Détails d'architecture et modèle de données
```

Chaque domaine de l'API suit `handler → service → repository` (`handler.go`, `service.go`, `repository.go`, `model.go`, `routes.go`) : les handlers sont fins, les règles métier vivent dans les services, le SQL uniquement dans les repositories. Voir [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Démarrage rapide (Docker)

Prérequis : Docker (Compose v2), Node.js 20+ et npm.

```bash
cp .env.example .env
# Générez un secret et collez-le dans JWT_SECRET (.env)
openssl rand -hex 32

docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}

# (optionnel) profils de démonstration autour de Paris
docker compose exec api ./seed
```

L'API écoute sur `http://localhost:18080` (`API_HOST_PORT`). Les migrations s'appliquent automatiquement au démarrage. Les photos sont stockées dans le volume Docker `uploads`.

Puis lancez l'application : voir [Lancer l'application mobile](#lancer-lapplication-mobile).

## Variables d'environnement

### API (`.env` à la racine, lu par Docker Compose)

| Variable | Obligatoire | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | **oui** | — | Secret aléatoire ≥ 32 caractères (`openssl rand -hex 32`). Les valeurs d'exemple sont refusées. Sert aussi à dériver la clé de signature des URL de photos. |
| `DATABASE_URL` | oui hors Docker | — | URL PostgreSQL. Fournie automatiquement par Compose. |
| `APP_ENV` | non | `development` | `development`, `production` ou `test`. En développement sans SMTP, les codes de récupération s'affichent dans les logs de l'API. |
| `PORT` | non | `8080` | Port d'écoute de l'API. |
| `API_HOST_PORT` | non | `18080` | Port publié sur la machine par Compose. |
| `UPLOAD_DIR` | non | `./data/uploads` | Dossier de stockage des photos. |
| `ALLOWED_ORIGINS` | non | vide | Origines web autorisées par CORS (build web uniquement), ex. `http://localhost:8081`. |
| `TRUSTED_PROXIES` | non | vide | IP/CIDR des reverse proxies dont `X-Forwarded-For` est fiable (sinon ignoré, ce qui protège le rate limiting). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non (recommandé en prod) | `587` pour le port | Envoi des e-mails de récupération de compte. `SMTP_FROM` est requis si `SMTP_HOST` est défini. |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | non | `app` | Identifiants du conteneur PostgreSQL. **Changez-les en production.** |

### Application (`apps/mobile/.env`)

| Variable | Rôle |
| --- | --- |
| `EXPO_PUBLIC_API_URL` | URL de l'API vue depuis l'appareil. Sur un téléphone physique, utilisez l'IP LAN de l'ordinateur (`http://192.168.x.y:18080`), jamais `localhost`. En développement, à défaut : `http://10.0.2.2:18080` (émulateur Android) ou `http://localhost:18080` (simulateur iOS / web). |

Aucun secret n'est présent dans l'application : seules des variables `EXPO_PUBLIC_*` publiques sont utilisées. Ne commitez jamais de fichier `.env`.

## Base de données et migrations

- PostgreSQL 16, accès via un **pool unique** `pgxpool`.
- Migrations SQL embarquées dans le binaire (`services/api/internal/platform/db/migrations`), appliquées **une seule fois chacune**, dans l'ordre, chacune dans une transaction, et tracées dans `schema_migrations`. Un verrou consultatif empêche deux instances de migrer en même temps.
- Ajouter une migration : créer `000N_description.sql` (numéro suivant) ; elle sera appliquée au prochain démarrage.
- Une base issue de l'ancien boilerplate générique est détectée et refusée avec un message explicite : réinitialisez-la (`docker compose down -v`).

Tables principales : `users`, `sessions`, `password_reset_codes`, `profiles`, `preferences`, `interests`, `user_interests`, `photos`, `swipes` (likes **et** passes), `matches` (la conversation d'un match), `messages`, `blocks`, `reports`, `notifications`. Contraintes (CHECK, unicité, clés étrangères avec suppression en cascade) et index détaillés dans [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Données de démonstration

```bash
docker compose exec api ./seed                 # 18 profils démo autour de Paris
docker compose exec api ./seed -lat 45.76 -lng 4.84   # autour de Lyon
docker compose exec api ./seed -reset          # supprime puis recrée les comptes démo
```

Hors Docker : `cd services/api && DATABASE_URL=... go run ./cmd/seed`.

Les comptes démo sont **clairement séparés** des vrais membres : `users.is_demo = true`, e-mails `demo+N@demo.lueur.invalid` (domaine réservé `.invalid`), bio préfixée `[Démo]`, badge « Profil démo » dans l'app, photos abstraites (jamais de vraies personnes). La commande **refuse de s'exécuter si `APP_ENV=production`**. Mot de passe : `DemoLueur2026`. `demo+1` (Camille) et `demo+9` (Lucas) ont déjà un match et une conversation.

## Lancer l'application mobile

```bash
cd apps/mobile
npm ci
cp .env.example .env          # puis renseignez EXPO_PUBLIC_API_URL
npm run start                 # QR code pour Expo Go, ou :
npm run android | npm run ios | npm run web
npm run start:phone           # détecte l'IP LAN et configure l'URL de l'API
```

Pour le **web**, ajoutez l'origine du serveur de dev à `ALLOWED_ORIGINS` (ex. `http://localhost:8081`). Sur le web, la session est gardée en mémoire seulement (un rechargement demande de se reconnecter) ; sur mobile, elle est stockée dans le trousseau sécurisé du système.

Avant de considérer l'app « prête » sur un téléphone physique : vérifiez qu'aucun autre service n'occupe le port (`docker compose ps`), que `curl http://<IP_LAN>:18080/health` répond, puis faites le parcours complet (inscription, profil, découverte, like, match, chat, notifications).

## Développement sans Docker

```bash
# PostgreSQL local (exemple)
createdb app && createdb app_test

cd services/api
export DATABASE_URL='postgresql://app:app@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -hex 32)"
export ALLOWED_ORIGINS='http://localhost:8081'
go run ./cmd/api
```

## Tests et qualité

```bash
# API
cd services/api
gofmt -l .                      # doit être vide
go vet ./...
DATABASE_URL_TEST='postgresql://app:app@localhost:5432/app_test?sslmode=disable' go test -race ./...
go build ./cmd/api && go build ./cmd/seed

# Application
cd apps/mobile
npm run typecheck && npm run lint && npm run format:check && npm test
npm run build:web               # vérifie que le bundle se construit

# Parcours complet (API lancée avec ALLOWED_ORIGINS=http://localhost:8081)
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
npx playwright install chromium # une seule fois
E2E_API_URL=http://localhost:18080 npm run e2e:web

# Smoke test d'une API en marche
node scripts/smoke-api.mjs http://localhost:18080
```

⚠️ `DATABASE_URL_TEST` doit pointer vers une base **jetable** : son schéma est supprimé puis recréé. Sans cette variable, les tests d'intégration sont ignorés.

Ce qui est couvert :

- **Unitaires (Go)** : validation (âge ≥ 18, prénom, préférences, e-mail, mot de passe), JWT (algorithme, expiration, signature, `alg=none`, session révoquée), rate limiting, arrondi et affichage des distances, traitement d'image (formats refusés, suppression des métadonnées EXIF/GPS, redimensionnement), clés de stockage (traversée de chemin) et URL signées, hub temps réel.
- **Intégration (Go, vraie base)** : inscription/connexion/refresh/déconnexion, récupération de compte (code à usage unique, blocage après 5 essais), profils et confidentialité (coordonnées jamais exposées), photos (limites, ordre, remplacement, suppression, URL signées), découverte (préférences mutuelles, distance, exclusion des profils traités), like/pass/match, **likes simultanés → un seul match**, chat (pagination, non-lus, accusé de lecture, événements WebSocket), **permissions** (un non-membre ne peut ni lire ni écrire une conversation), blocage/signalement, suppression de compte (données et fichiers effacés, notification temps réel au match), rate limiting.
- **Unitaires (app)** : formatage (distance, dates relatives), validation (majorité, mot de passe, e-mail).
- **E2E (Playwright, build web + vraie API)** : inscription → onboarding complet (refus d'un âge < 18, photo, géolocalisation) → découverte → profil complet → like → like en retour depuis l'onglet Likes → match → message → réponse reçue en temps réel avec accusé « Lu » → suppression de compte → la conversation disparaît chez l'autre en temps réel.

La CI GitHub Actions (`.github/workflows/ci.yml`) exécute tout cela à chaque push : API (gofmt, vet, tests avec PostgreSQL, build, image Docker), application (typecheck, lint, format, tests, build web) et E2E.

## Build et déploiement

**API** — image Docker multi-étapes (`services/api/Dockerfile`) : binaires `api` et `seed` statiques, exécution en utilisateur non-root, volume `/app/data/uploads`.

Checklist de production :

1. `APP_ENV=production`, `JWT_SECRET` fort et unique, identifiants PostgreSQL forts, `sslmode=require` dans `DATABASE_URL` si la base est distante.
2. Placer l'API derrière un reverse proxy HTTPS (TLS obligatoire, WebSocket `/ws` autorisé) et renseigner `TRUSTED_PROXIES`.
3. Configurer SMTP pour la récupération de compte.
4. Sauvegarder la base **et** le volume de photos.
5. Ne jamais lancer `seed` en production (il refuse de toute façon).

**Application** — via EAS Build : `npx eas build -p android|ios` avec `EXPO_PUBLIC_API_URL` pointant vers l'API HTTPS publique. Version web : `npm run build:web` puis servir `dist/` en statique (ajouter son origine à `ALLOWED_ORIGINS`).

## Référence de l'API

Toutes les réponses d'erreur ont la forme `{"error": "message", "code": "code_stable"}` ; l'application traduit les codes en messages français.

| Domaine | Endpoints |
| --- | --- |
| Santé | `GET /health` |
| Auth | `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `POST /auth/password/forgot`, `POST /auth/password/reset`, `DELETE /me` (mot de passe requis) |
| Profil | `GET /me`, `PUT /me/profile`, `PUT /me/preferences`, `PUT /me/location`, `PUT /me/privacy`, `GET /interests`, `GET /profiles/:userId` |
| Photos | `POST /me/photos` (multipart `photo`), `PUT /me/photos/:photoId`, `DELETE /me/photos/:photoId`, `PUT /me/photos/order`, `GET /media/:key?exp=&sig=` |
| Découverte | `GET /discover?limit=&exclude=`, `POST /swipes` `{targetId, direction: like\|pass}`, `GET /likes?before=` |
| Matchs & chat | `GET /matches?before=`, `GET /matches/unread-count`, `GET /matches/:id`, `DELETE /matches/:id`, `GET /matches/:id/messages?before=`, `POST /matches/:id/messages`, `POST /matches/:id/read` |
| Sécurité | `GET /blocks`, `POST /blocks`, `DELETE /blocks/:userId`, `POST /reports` |
| Notifications | `GET /notifications?before=`, `GET /notifications/unread-count`, `POST /notifications/:id/read`, `POST /notifications/read-all` |
| Temps réel | `GET /ws` (WebSocket ; premier message `{"type":"auth","token":"…"}`) — événements `message.created`, `match.created`, `match.read`, `match.removed`, `notification.created` |

Toutes les listes sont paginées (pagination par curseur, `limit` borné et validé).

## Sécurité et vie privée

- **Authentification** : mots de passe bcrypt (coût 12, 8 à 72 octets), JWT HS256 de 15 min avec expiration, émetteur et algorithme vérifiés strictement, liés à une session serveur vérifiée à chaque requête (déconnexion, réinitialisation et suppression de compte effectives immédiatement). Refresh tokens opaques, hachés en base, à usage unique (rotation) ; la réutilisation d'un ancien jeton (vol) révoque la session. La connexion temps réel est fermée à la déconnexion et à l'expiration du jeton. À la connexion, le temps de réponse est le même que le compte existe ou non.
- **Récupération de compte** : code de 8 caractères, haché, valable 30 min, à usage unique, invalidé après 5 essais ; toutes les sessions sont révoquées ; la réponse à une demande est toujours identique (202), qu'un compte existe ou non.
- **Autorisations côté serveur** : chaque requête SQL filtre sur l'appartenance (un membre ne peut lire ou écrire que ses conversations), règles métier (majorité, compatibilité, blocages, unicité des likes et matchs) vérifiées par l'API et par des contraintes en base.
- **Rate limiting** : connexion/inscription (20/min/IP), récupération (5/15 min/IP), swipes, messages, uploads et signalements par utilisateur. `X-Forwarded-For` n'est accepté que des proxies configurés.
- **Photos** : 10 Mo max, type détecté par contenu (JPEG/PNG uniquement), dimensions contrôlées avant décodage (anti « decompression bomb »), **ré-encodage systématique** qui supprime toutes les métadonnées (EXIF, position GPS) et neutralise les fichiers piégés, noms de fichiers aléatoires, servies uniquement via des URL signées HMAC à durée limitée, plus servies dès suppression.
- **Localisation** : demandée uniquement quand l'utilisateur la déclenche, coordonnées arrondies à ~1 km avant stockage, jamais renvoyées par l'API ; les autres voient une distance approximative (paliers 2, 5, 10 km puis plus larges), masquable ; mises à jour de position limitées (20/h) contre la triangulation. Le rayon de recherche s'applique dans les deux sens.
- **Données privées** : e-mail, date de naissance et coordonnées jamais exposées aux autres membres. Suppression de compte = effacement en cascade de toutes les données personnelles et des fichiers ; seuls les signalements sont conservés, anonymisés.
- **Modération** : blocage (bidirectionnel, retire le match et la conversation sans prévenir l'autre), signalement (motif + détails, bloque automatiquement, conservé pour modération dans `reports`).
- **En-têtes** : `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, HSTS derrière HTTPS, CORS sur liste blanche, `Cache-Control: no-store` sur les données personnelles.

## Principales décisions techniques

- **Construire sur l'existant** : l'architecture Go (Gin, pgx, `handler → service → repository`) et l'app Expo/TypeScript étaient saines et ont été conservées. Les modules génériques sans rapport avec une app de rencontre ont été retirés : facturation Stripe (incompatible avec la gratuité), posts, commentaires, annuaire d'utilisateurs (fuite d'e-mails), organisations multi-tenant, Tamagui (installé mais quasi inutilisé).
- **Migrations versionnées** : l'ancien système ré-exécutait tous les scripts à chaque démarrage ; les migrations sont désormais tracées et le schéma repart d'une base propre.
- **`swipes` unique pour likes et passes** : un seul enregistrement par couple (clé primaire), ce qui empêche les doublons et l'apparition répétée de profils déjà traités. Un match est créé quand les deux likes existent, sous **verrou consultatif par paire** pour que deux likes simultanés produisent exactement un match.
- **Un match = une conversation** : `messages` référence `matches` ; retirer un match, bloquer ou supprimer son compte supprime la conversation en cascade. Les états lu/non lu reposent sur `user_a_last_read_at` / `user_b_last_read_at`.
- **Classement v1 en SQL** derrière l'interface `CandidateSource` : filtres stricts (préférences mutuelles de genre et d'âge, rayon, blocages, profils déjà traités, profils en pause ou sans photo) puis score (a déjà liké l'utilisateur, activité récente, centres d'intérêt communs, distance). Un moteur de recommandation plus riche peut remplacer cette implémentation sans toucher à l'API.
- **Pas de PostGIS** : distance haversine en SQL avec pré-filtre sur la latitude ; suffisant pour le volume visé et sans dépendance supplémentaire.
- **Temps réel par WebSocket** (seule dépendance Go ajoutée) avec authentification par premier message (aucun jeton dans les URL ou les logs) ; l'app se reconnecte automatiquement et bascule sur un rafraîchissement périodique si la connexion tombe.
- **Date de naissance non modifiable** après création du profil (empêche le contournement de la règle des 18 ans).
- **« Qui m'a liké » gratuit** : fonctionnalité habituellement payante, ici ouverte à tous.
- **Notifications** : in-app et temps réel (likes regroupés, nouveaux matchs) ; les messages sont signalés en temps réel et par badge de non-lus.

## Limites connues et évolutions

- **Notifications push** (app fermée) non incluses : elles nécessitent un projet Expo/EAS et des identifiants APNs/FCM. L'architecture (`notifications.Service.Notify`) est prête à envoyer vers Expo Push.
- **Instance unique pour le temps réel** : le hub WebSocket est en mémoire. Pour plusieurs instances, implémenter `realtime.Publisher` sur PostgreSQL `LISTEN/NOTIFY` ou Redis. Idem pour le rate limiting (en mémoire par instance).
- **Stockage local des photos** : remplaçable par un stockage S3-compatible via l'interface `storage.Store`.
- **Modération** : les signalements sont enregistrés (`reports`, statut `open/reviewed/dismissed`) mais il n'y a pas encore d'interface d'administration.
- **Tests natifs** : le parcours E2E est automatisé sur le build web (même code que l'app native). Un test sur appareil (Maestro/Detox) reste à ajouter si besoin.
