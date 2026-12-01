# Accord — application de rencontre 100 % gratuite

**Accord** est une application de rencontre moderne, mobile-first et entièrement gratuite :
pas d'abonnement, pas de paywall, pas de « boost » payant, pas de likes limités, pas de publicité.

Deux personnes peuvent : créer un compte, construire leur profil (photos, bio, centres d'intérêt,
préférences), découvrir des profils compatibles, liker ou passer, obtenir un **match** quand l'intérêt
est réciproque, **discuter en temps réel**, recevoir des notifications, gérer leur confidentialité,
**bloquer / signaler** quelqu'un et **supprimer leur compte**.

| | |
|---|---|
| Backend | Go 1.24 · Gin · PostgreSQL 16 · pgx (sans ORM) · JWT HS256 + refresh tokens · WebSocket |
| Mobile | Expo SDK 54 · React Native 0.81 · TypeScript strict · React Navigation · TanStack Query |
| Infra | Docker · Docker Compose · GitHub Actions (tests, lint, E2E navigateur, image Docker) |

---

## Sommaire

1. [Fonctionnalités](#fonctionnalités)
2. [Architecture](#architecture)
3. [Démarrage rapide](#démarrage-rapide)
4. [Variables d'environnement](#variables-denvironnement)
5. [Base de données & migrations](#base-de-données--migrations)
6. [Données de démonstration](#données-de-démonstration)
7. [Lancer l'application mobile](#lancer-lapplication-mobile)
8. [Tests & qualité](#tests--qualité)
9. [Build & déploiement](#build--déploiement)
10. [API](#api)
11. [Décisions techniques](#décisions-techniques)
12. [Limites connues & évolutions](#limites-connues--évolutions)

---

## Fonctionnalités

**Compte** — inscription (confirmation 18+), connexion, sessions persistées dans le trousseau du
téléphone (SecureStore), rafraîchissement transparent du jeton, récupération de compte par code envoyé
par e-mail, déconnexion, suppression définitive du compte (mot de passe requis).

**Onboarding guidé** — prénom, date de naissance (âge ≥ 18 vérifié côté serveur, date non modifiable
ensuite), genre, qui rencontrer, objectif (relation sérieuse, léger, amitié, indécis), bio, métier,
ville, jusqu'à 8 centres d'intérêt, 1 à 6 photos, partage facultatif d'une position approximative.

**Découverte** — pile de cartes avec glisser (droite = j'aime, gauche = passer) **et** boutons
équivalents (accessibilité, web) ; navigation dans les photos par tapotement ; distance approximative ;
centres d'intérêt en commun ; profil complet ; « revoir les profils passés ».
Filtres côté serveur : préférences de genre **mutuelles**, tranches d'âge **mutuelles**, distance,
profils visibles et complets, exclusion des profils déjà traités et des blocages dans les deux sens.

**Matching** — `A aime B` + `B aime A` ⇒ match unique, conversation créée, notification et événement
temps réel pour les deux. Aucun doublon possible (contraintes d'unicité + verrou transactionnel sur la
paire, testé en concurrence).

**Messagerie** — disponible uniquement entre personnes matchées, temps réel (WebSocket) avec repli en
polling, heure d'envoi, séparateurs de jours, accusés « Envoyé / Vu », compteurs de non-lus,
pagination par curseur, envoi optimiste avec relance en cas d'échec, retrait du match (supprime la
conversation pour les deux).

**Sécurité & modération** — blocage (masque les deux membres partout et ferme la conversation, sans
prévenir la personne bloquée), liste des membres bloqués / déblocage, signalement motivé (bloque
automatiquement), mise en pause du profil, masquage de la distance.

**Notifications** — notifications in-app persistées (nouveau match), toasts temps réel pour les
messages et matchs, badges sur les onglets.

---

## Architecture

```text
.
├─ apps/mobile/                 # Application Expo (iOS, Android, web)
│  ├─ App.tsx                   # Providers : thème, React Query, auth, temps réel
│  ├─ src/
│  │  ├─ api/                   # Seul point d'accès réseau (client, session, modules par domaine)
│  │  ├─ state/                 # Auth, temps réel (WebSocket), requêtes partagées
│  │  ├─ navigation/            # Stack racine + onglets, garde d'onboarding
│  │  ├─ features/              # auth, onboarding, discover, profile, matches, chat,
│  │  │                         # notifications, settings, safety
│  │  ├─ ui/                    # Kit UI réutilisable (Button, TextField, Dialog, Toast…)
│  │  ├─ theme/                 # Identité visuelle claire/sombre (tokens sémantiques)
│  │  └─ lib/                   # Logique pure testée (validation, formatage, libellés)
│  ├─ e2e/                      # Parcours Playwright (web) + fixtures
│  └─ scripts/                  # Smoke test API, lancement sur téléphone
├─ services/api/
│  ├─ cmd/api/                  # Racine de composition (main.go) + tests d'intégration HTTP
│  ├─ cmd/seed/                 # Données de démonstration (refusé en production)
│  └─ internal/
│     ├─ platform/              # Transverse : config, db (+migrations), middleware, httpx,
│     │                         # media (images, stockage, URLs signées), realtime (WebSocket),
│     │                         # ratelimit, mailer, logger
│     └─ features/              # Domaine, chacun en handler → service → repository
│        ├─ auth/               # Comptes, sessions, récupération, suppression
│        ├─ profiles/           # Profil, préférences, centres d'intérêt, localisation, cartes publiques
│        ├─ photos/             # Upload, remplacement, ordre, suppression, diffusion signée
│        ├─ matching/           # Découverte, classement, swipes, matchs
│        ├─ chat/               # Messages des conversations de match
│        ├─ safety/             # Blocages et signalements
│        └─ notifications/      # Notifications in-app
├─ docs/ARCHITECTURE.md
└─ docker-compose.yml
```

Règles : handlers minces, logique métier dans les services, SQL uniquement dans les repositories,
un seul serveur HTTP (Gin), un seul pool PostgreSQL partagé, aucune requête N+1 (les cartes de profil
sont chargées par lots en 3 requêtes, quel que soit leur nombre). Détails dans
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## Démarrage rapide

Prérequis : Docker, Node.js 20+, (optionnel) Go 1.24+ pour lancer l'API hors Docker.

```bash
# 1. Configuration
cp .env.example .env
# Renseignez JWT_SECRET avec une valeur aléatoire (32+ caractères) :
#   openssl rand -base64 48

# 2. Base + API (http://localhost:18080)
docker compose up --build -d
curl http://localhost:18080/health     # {"status":"ok"}

# 3. (Facultatif) Profils de démonstration autour de Paris
docker compose exec api ./seed -count 30

# 4. Application mobile
cd apps/mobile
npm ci
npx expo start          # puis i (iOS), a (Android), w (web) ou scannez le QR code
```

Sans SMTP configuré (développement), les codes de récupération de compte sont écrits dans les logs
de l'API : `docker compose logs api | grep dev_mail`.

### Lancer l'API sans Docker

```bash
cd services/api
export DATABASE_URL=postgres://postgres:postgres@localhost:5432/app?sslmode=disable
export JWT_SECRET="$(openssl rand -base64 48)"
export PORT=18080
go run ./cmd/api
```

---

## Variables d'environnement

Toutes sont documentées dans [`.env.example`](.env.example). Aucun secret n'est versionné ; aucun
secret n'est présent dans l'application mobile.

| Variable | Requis | Défaut | Rôle |
|---|---|---|---|
| `JWT_SECRET` | oui | — | Signature des jetons d'accès (HS256) et, via une clé dérivée, des URLs de photos. ≥ 32 caractères, valeurs « placeholder » refusées. |
| `DATABASE_URL` | oui | — | Connexion PostgreSQL. |
| `PORT` | non | `8080` | Port HTTP de l'API. |
| `APP_ENV` | non | `development` | `production` exige SMTP et active le mode release. |
| `ALLOWED_ORIGINS` | non | vide | Origines navigateur autorisées (CORS), séparées par des virgules. |
| `TRUSTED_PROXIES` | non | vide | Proxys dont `X-Forwarded-For` est fiable (limitation par IP). |
| `UPLOAD_DIR` | non | `./data/uploads` | Stockage des photos (volume persistant en production). |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | en production | — | E-mails de récupération de compte. |
| `SEED_PASSWORD` | non | `Demo12345` | Mot de passe des comptes de démonstration. |
| `EXPO_PUBLIC_API_URL` | mobile | `localhost:18080` en dev | URL publique de l'API pour l'app. Sur un téléphone physique : IP LAN de la machine. |

---

## Base de données & migrations

Les migrations SQL sont dans `services/api/internal/platform/db/migrations/`, embarquées dans le
binaire et **appliquées automatiquement au démarrage**, une seule fois chacune (table
`schema_migrations`, verrou consultatif contre les démarrages concurrents).

Modèle principal :

| Table | Contenu | Points clés |
|---|---|---|
| `users` | e-mail, hash bcrypt, `is_demo` | e-mail unique normalisé |
| `sessions` | refresh tokens (hash SHA-256), révocation | rotation à chaque rafraîchissement |
| `password_reset_tokens` | codes de récupération (hash) | usage unique, 30 min |
| `profiles` | prénom, date de naissance, genre, bio, objectif, ville, coordonnées **arrondies** | contraintes CHECK, index (genre, naissance), (lat, lng) |
| `preferences` | genres recherchés, âges, distance, visibilité, affichage distance | contraintes CHECK |
| `interests`, `user_interests` | catalogue (données de référence) et choix | PK composite |
| `photos` | clé de stockage, position 0–5, dimensions | unicité (user, position) différable |
| `swipes` | like/pass | PK (swiper, cible), index (cible, action) |
| `matches` | paire ordonnée, conversation | unicité de la paire, `user_low < user_high` |
| `conversations`, `conversation_participants`, `messages` | messagerie | `last_read_at` pour les accusés de lecture, index (conversation, date) |
| `blocks` | blocages | PK (bloqueur, bloqué), index inverse |
| `reports` | signalements | motif contrôlé, un signalement ouvert par paire, conservés (anonymisés) après suppression de compte |
| `notifications` | notifications in-app | index (user, date) et non-lues |

La suppression d'un compte supprime en cascade profil, photos (fichiers compris), swipes, matchs,
conversations, messages, notifications et sessions.

---

## Données de démonstration

```bash
cd services/api
DATABASE_URL=... go run ./cmd/seed -count 30 -lat 45.76 -lng 4.84   # autour de Lyon
DATABASE_URL=... go run ./cmd/seed -likes-for vous@exemple.fr        # la moitié vous a déjà liké
DATABASE_URL=... go run ./cmd/seed -reset                            # supprime toutes les données de démo
```

Les comptes de démonstration sont clairement séparés : colonne `users.is_demo = TRUE`, e-mails en
`@demo.accord.invalid` (domaine réservé, non routable), bio préfixée par « [Démo] », photos générées
(aucune photo de personne réelle). La commande **refuse de s'exécuter si `APP_ENV=production`**.

---

## Lancer l'application mobile

```bash
cd apps/mobile
cp .env.example .env          # ajustez EXPO_PUBLIC_API_URL
npm ci
npx expo start
```

- Simulateur iOS / web : `http://localhost:18080`
- Émulateur Android : `http://10.0.2.2:18080` (valeur par défaut en développement)
- **Téléphone physique** : jamais `localhost` ; utilisez l'IP LAN de votre machine
  (`npm run start:phone` la détecte et lance Expo avec la bonne URL). Vérifiez que le port est
  libre et accessible : `docker compose ps`, puis `curl http://<IP_LAN>:18080/health`.

L'application suit automatiquement le thème clair/sombre du système.

---

## Tests & qualité

| Commande | Contenu |
|---|---|
| `cd services/api && gofmt -l . && go vet ./...` | Format et analyse statique |
| `cd services/api && DATABASE_URL_TEST=postgres://… go test -race ./...` | Tests unitaires (validation, âge, distance floue, classement, images, URLs signées, rate limit, tickets temps réel…) **et** tests d'intégration HTTP sur une vraie base (voir ci-dessous) |
| `cd apps/mobile && npm run typecheck` | TypeScript strict |
| `cd apps/mobile && npm run lint` | ESLint (config Expo), 0 avertissement toléré |
| `cd apps/mobile && npm run format:check` | Prettier |
| `cd apps/mobile && npm test` | Jest (logique pure, cache temps réel, composants) |
| `cd apps/mobile && npm run e2e:smoke` | Parcours critique contre une API lancée |
| `cd apps/mobile && npm run build:web && npm run e2e:web` | Parcours UI complet dans Chromium (Playwright) |

Sans `DATABASE_URL_TEST`, les tests d'intégration sont ignorés (les tests unitaires tournent).

Les tests d'intégration couvrent notamment : cycle d'authentification et révocation immédiate des
sessions, récupération de compte, validation du profil (refus des mineurs, date immuable,
coordonnées arrondies), photos (types dangereux refusés, limite de 6, URL signée falsifiée refusée,
réordonnancement, dernière photo protégée), découverte (préférences mutuelles, aucune fuite
d'e-mail/coordonnées), like → match → notifications → chat paginé → accusé de lecture,
**permissions** (un tiers ne peut ni lire ni écrire dans une conversation), désappariement, blocage,
signalement, **likes simultanés ⇒ exactement un match**, livraison WebSocket, suppression de compte
en cascade, limitation de débit, corps de requête trop volumineux.

Le parcours E2E navigateur (`apps/mobile/e2e/web-journey.js`) enchaîne : inscription →
onboarding (dont refus d'un âge < 18 ans et upload réel d'une photo) → découverte → profil complet →
like → match → envoi de message → réception en temps réel → « Vu » → liste des matchs →
notifications → suppression du compte.

La CI (`.github/workflows/ci.yml`) exécute tout cela, plus la construction et le démarrage de l'image
Docker.

---

## Build & déploiement

**API** — image Docker multi-étapes (`services/api/Dockerfile`), utilisateur non-root, binaires `api`
et `seed`, volume `/data/uploads`. En production :

1. PostgreSQL managé, `DATABASE_URL` avec `sslmode=require`.
2. `APP_ENV=production`, `JWT_SECRET` fort, `SMTP_*` renseignés.
3. Volume persistant pour `UPLOAD_DIR` (ou implémentation `media.Storage` vers un stockage objet).
4. Reverse proxy TLS (WebSocket activé sur `/realtime/ws`), `TRUSTED_PROXIES` réglé sur son IP.
5. Une seule instance tant que le hub temps réel et le rate limiter sont en mémoire (voir limites).

**Mobile** — builds natifs via EAS (`eas build`) avec `EXPO_PUBLIC_API_URL` pointant vers l'API
HTTPS publique ; version web statique via `npm run build:web` (dossier `dist/`).

---

## API

Toutes les routes, sauf mention, exigent `Authorization: Bearer <accessToken>`. Erreurs au format
`{"error": "...", "code": "..."}`.

| Méthode & route | Rôle |
|---|---|
| `GET /health` | Santé (DB incluse) |
| `POST /auth/register` · `/auth/login` · `/auth/refresh` · `/auth/logout` | Authentification (publiques, limitées par IP) |
| `POST /auth/password/forgot` · `/auth/password/reset` | Récupération de compte (publiques) |
| `GET /me` · `DELETE /me` | Compte courant · suppression définitive (`{password}`) |
| `GET/PUT /me/profile` | Profil complet de l'utilisateur |
| `PUT/DELETE /me/location` | Position approximative |
| `PUT /me/preferences` | Préférences de découverte et confidentialité |
| `GET /interests` | Catalogue des centres d'intérêt |
| `GET /me/photos` · `POST /me/photos` · `PUT /me/photos/order` · `PUT/DELETE /me/photos/:id` | Photos (multipart `photo`) |
| `GET /media/photos/:id?exp&sig` | Diffusion d'une photo via URL signée expirante (sans en-tête) |
| `GET /profiles/:userId` | Profil public d'un membre (si visible ou matché, non bloqué) |
| `GET /discovery?limit=` | Prochains profils, classés |
| `POST /swipes` `{targetUserId, action: like\|pass}` · `DELETE /swipes/passes` | Décision · revoir les profils passés |
| `GET /matches` · `GET/DELETE /matches/:id` | Matchs et conversations · retrait du match |
| `GET/POST /conversations/:id/messages` · `POST /conversations/:id/read` | Messages (curseur `before`) · lecture |
| `GET /blocks` · `POST /blocks` · `DELETE /blocks/:userId` · `POST /reports` | Blocages et signalements |
| `GET /notifications` · `GET /notifications/unread-count` · `POST /notifications/:id/read` · `POST /notifications/read-all` | Notifications |
| `POST /realtime/ticket` puis `GET /realtime/ws?ticket=` | Connexion temps réel (ticket à usage unique, 30 s) |

Événements temps réel : `message.created`, `conversation.read`, `match.created`, `match.removed`,
`notification.created`.

---

## Décisions techniques

- **Conserver la stack existante** (Go/Gin/pgx/PostgreSQL, Expo/React Query) : elle était saine et
  correspond au besoin ; aucune réécriture inutile.
- **Gratuité** : le module de facturation Stripe et la table `subscriptions` ont été retirés. Les
  limitations de débit servent uniquement à bloquer les abus (120 swipes/min, 60 messages/min…),
  jamais à restreindre l'usage normal.
- **Modules retirés** car sans usage dans le produit et source de surface d'attaque : `posts`,
  `comments`, `votes`, annuaire `users` (exposait les e-mails), `files` (métadonnées sans upload),
  `billing`. Tamagui (installé mais inutilisé) a été retiré.
- **Confidentialité de la localisation** : permission « au premier plan » demandée seulement si la
  personne le souhaite, précision faible, coordonnées arrondies à ~1 km avant stockage, jamais
  renvoyées ; seule une distance **floutée** (≥ 1 km, arrondie à 5/10 km au-delà) est exposée,
  désactivable.
- **Photos** : type réel détecté (le type annoncé par le client est ignoré), protection contre les
  bombes de décompression, orientation EXIF appliquée puis **ré-encodage JPEG** qui supprime toutes
  les métadonnées (dont la position GPS) et neutralise les fichiers polyglottes ; clés de stockage
  aléatoires ; diffusion par URL signée HMAC expirante (stable par tranche d'heure pour le cache).
  Compression aussi côté appareil avant envoi.
- **Âge** : 18 ans minimum vérifié côté serveur ; la date de naissance n'est plus modifiable après
  création pour empêcher le contournement des filtres d'âge.
- **Matching sans course** : verrou consultatif transactionnel par paire + contraintes d'unicité ;
  le classement est isolé derrière l'interface `matching.Ranker` (heuristique transparente : intérêts
  communs, proximité, activité récente, léger bonus si la personne vous a déjà liké) pour pouvoir
  évoluer vers un algorithme plus riche.
- **Sessions** : jeton d'accès court (15 min) vérifié contre la session en base à chaque requête,
  donc déconnexion, réinitialisation de mot de passe et suppression de compte prennent effet
  immédiatement ; refresh token en rotation, stocké haché.
- **Temps réel** : WebSocket natif (pris en charge par React Native sans dépendance), authentifié par
  ticket à usage unique pour ne jamais mettre le jeton dans une URL ; reconnexion exponentielle et
  polling de secours.
- **Blocage silencieux** : la personne bloquée reçoit le même événement qu'un retrait de match.
- **Signalement ⇒ blocage automatique** pour protéger immédiatement la personne qui signale ; les
  signalements sont conservés (anonymisés) pour la modération.
- **Récupération de compte par code** (10 caractères, 30 min, usage unique, haché) plutôt que lien
  profond : fonctionne sur toutes les plateformes sans configuration de domaine.
- **Pas de notifications push natives** : elles nécessitent un projet EAS et des identifiants de
  service ; les notifications sont in-app et temps réel (voir évolutions).

---

## Limites connues & évolutions

- Le hub WebSocket et le rate limiter sont en mémoire : pour plusieurs instances, ajouter un
  courtier (PostgreSQL `LISTEN/NOTIFY` ou Redis) derrière `realtime.Publisher` et un limiteur partagé.
- Le stockage des photos est local (`media.LocalStorage`) ; une implémentation S3/GCS ne demande que
  les 3 méthodes de l'interface `media.Storage`.
- Pas d'interface de modération : les signalements sont dans la table `reports` (statut `open`).
- Notifications push (Expo Notifications) et vérification de profil (selfie) sont des évolutions
  naturelles.
- Une URL de photo déjà émise reste valable jusqu'à 2 h même après un blocage.
