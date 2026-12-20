# Meetsme

Meetsme est une application de rencontre **100 % gratuite** : pas d'abonnement, pas de paywall, pas de
« boost » payant, likes illimités, et la liste des personnes qui vous ont liké est visible sans payer.

Deux personnes peuvent : créer un compte, créer leur profil, ajouter des photos, régler leurs préférences,
découvrir des profils proches, liker ou passer, obtenir un match quand l'intérêt est réciproque, discuter en
temps réel, recevoir des notifications, gérer leur confidentialité, bloquer ou signaler quelqu'un, et
supprimer leur compte avec toutes leurs données.

## Stack

| Couche | Technologies |
| --- | --- |
| API | Go 1.24, Gin, PostgreSQL 16 (pgxpool, SQL explicite, pas d'ORM), JWT HS256 + refresh tokens rotatifs, WebSocket (gorilla/websocket), golang.org/x/image |
| App | Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 6, TanStack Query 5, expo-image, expo-image-picker/manipulator, expo-location, expo-secure-store |
| Infra | Docker, Docker Compose, GitHub Actions |

## Architecture

```text
apps/mobile/          application Expo (iOS, Android, web)
  src/api/            client HTTP typé (refresh auto), modules par domaine, client WebSocket
  src/hooks/          React Query (clés, hooks), session, temps réel, modale de match
  src/navigation/     piles auth / onboarding / onglets + écrans empilés
  src/screens/        auth, onboarding, discover, likes, chats, profile, shared
  src/components/     gestion des photos, formulaires profil/préférences, carrousel, dialogues sécurité
  src/ui/ src/theme/  composants de base, thèmes clair/sombre
  e2e/                scénario Playwright (web) et Maestro (mobile)
services/api/
  cmd/api/            point d'entrée de l'API
  cmd/seed/           données de démonstration
  internal/features/  auth, profiles, photos, discovery, chat, safety, notifications
  internal/platform/  config, db+migrations, httpx, middleware, authtoken, ratelimit,
                      storage, media (URLs signées), imageproc, realtime, mailer, logger
  internal/app/       assemblage du routeur + tests d'intégration
docs/API.md           contrat de l'API (source de vérité)
docs/ARCHITECTURE.md  architecture et décisions détaillées
```

Chaque feature backend suit `handler → service → repository` (`model.go`, `routes.go`) : les handlers ne
contiennent pas de SQL, toutes les règles métier sont vérifiées côté serveur.

## Installation

Prérequis : Docker, Node.js 20+, Go 1.24 (pour lancer l'API hors Docker).

```bash
git clone <repo> && cd <repo>
cp .env.example .env
# Renseigner au minimum JWT_SECRET (32 caractères aléatoires) :
#   openssl rand -base64 48
```

### Variables d'environnement

| Variable | Obligatoire | Rôle |
| --- | --- | --- |
| `JWT_SECRET` | oui | Secret HS256 (≥ 32 caractères, les valeurs « placeholder » sont refusées) |
| `DATABASE_URL` | oui (hors Compose) | URL PostgreSQL |
| `APP_ENV` | non | `development` (défaut), `test`, `production` |
| `PORT` | non | Port HTTP (défaut `8080`) |
| `UPLOAD_DIR` | non | Dossier des photos (défaut `./data/uploads`, `/data/uploads` dans Docker) |
| `PUBLIC_BASE_URL` | prod | URL publique de l'API, utilisée pour construire les URLs signées des photos |
| `MEDIA_SIGNING_SECRET` | non | Clé dédiée aux URLs de photos (dérivée de `JWT_SECRET` sinon) |
| `ALLOWED_ORIGINS` | web | Origines CORS autorisées (client web), séparées par des virgules |
| `TRUSTED_PROXIES` | prod | IP/CIDR du reverse proxy dont `X-Forwarded-For` est fiable |
| `AUTH_RATE_LIMIT_PER_MINUTE` | non | Limite par IP des endpoints d'identifiants (défaut 20) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | prod | Envoi des codes de récupération. En développement sans SMTP, le code est écrit dans les logs de l'API |
| `EXPO_PUBLIC_API_URL` | app | URL de l'API vue par l'app (IP LAN pour un téléphone physique). Publique : jamais de secret ici |

Aucun secret n'est commité ; `.env` est ignoré par git.

## Base de données et migrations

Le schéma est dans `services/api/internal/platform/db/migrations/`. Les migrations sont embarquées dans le
binaire et appliquées automatiquement au démarrage (une seule fois chacune, suivies dans
`schema_migrations`, sous verrou consultatif). Pour faire évoluer le schéma, ajouter un nouveau fichier
`00N_description.sql` ; ne jamais modifier une migration déjà appliquée.

> Une base créée avec l'ancien boilerplate (`go-react-saas`) n'est pas compatible : repartir d'un volume vide
> (`docker compose down -v`).

## Lancement local

```bash
# 1. Postgres + API (http://localhost:18080)
docker compose up --build -d
curl http://localhost:18080/health

# 2. Données de démonstration (facultatif)
docker compose exec api ./seed            # 12 profils autour de Paris
docker compose exec api ./seed -purge     # tout supprimer

# 3. Application
cd apps/mobile
npm install
npm run start          # Expo : i (iOS), a (Android), w (web)
npm run start:phone    # téléphone physique : détecte l'IP LAN et règle EXPO_PUBLIC_API_URL
```

Les comptes de démonstration sont clairement séparés des vrais comptes : drapeau `users.is_demo`, adresses
`<prénom>@demo.meetsme.invalid` (domaine réservé qui ne peut pas exister), bio « Profil de démonstration »,
photos abstraites générées (aucune photo de personne réelle), mot de passe `Demo12345`. Le seed refuse de
tourner avec `APP_ENV=production`.

API sans Docker :

```bash
cd services/api
export DATABASE_URL='postgres://meetsme:meetsme@localhost:5432/meetsme?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
go run ./cmd/api            # et go run ./cmd/seed pour les données de démo
```

Pour le client web (`npm run web`, port 8081), ajouter `ALLOWED_ORIGINS=http://localhost:8081`.
Sur téléphone physique, ne jamais utiliser `localhost` : `EXPO_PUBLIC_API_URL=http://<IP_LAN>:18080`.

## Tests et qualité

```bash
# API
cd services/api
gofmt -l .                  # doit être vide
go vet ./...
DATABASE_URL_TEST='postgres://…/meetsme_test?sslmode=disable' go test -race ./...
go build ./cmd/api ./cmd/seed

# App
cd apps/mobile
npm run typecheck
npm run lint

# End-to-end (API démarrée sur :18080)
MOBILE_E2E_API_URL=http://localhost:18080 npm run e2e:api          # scénario API complet
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run export:web
# ALLOWED_ORIGINS de l API doit contenir http://localhost:4173
npm run e2e:web                                                    # Playwright : inscription → onboarding → like → match → chat
```

Couverture :
- **Unitaires Go** : validation profil/préférences, âge 18+, arrondi de position et de distance, politique de
  mot de passe, rejet des JWT invalides (alg none, HS512, sans expiration…), URLs signées, traitement d'image,
  rate limiter, construction de la requête de découverte, validation des messages.
- **Intégration Go** (vrai PostgreSQL, vrai routeur) : auth et récupération de compte, profil et photos,
  filtres de découverte, like → match → chat → lu → masquage → unmatch, likes simultanés (un seul match),
  blocage et signalement, suppression de compte (données + fichiers), WebSocket, rate limiting.
- **E2E** : scénario API en 12 étapes et parcours UI Playwright avec deux navigateurs (temps réel inclus).
  Un flow Maestro (`e2e/maestro/critical-flow.yaml`) couvre la navigation sur appareil.

La CI (`.github/workflows/ci.yml`) exécute tout cela : gofmt, vet, tests avec Postgres, build, typecheck,
lint, export web, puis le scénario E2E API contre la stack Docker.

## Build et déploiement

- **API** : `docker build -t meetsme-api services/api` produit une image Alpine non-root (binaires `api` et
  `seed`). En production : `APP_ENV=production`, `JWT_SECRET`, `DATABASE_URL`, `PUBLIC_BASE_URL` (HTTPS),
  `SMTP_*`, `TRUSTED_PROXIES` ; monter un volume persistant sur `/data/uploads` ; placer l'API derrière un
  reverse proxy TLS qui transmet les upgrades WebSocket (`/ws`). Une seule instance tant que le hub temps
  réel et le rate limiting sont en mémoire (voir ARCHITECTURE pour passer à plusieurs instances).
- **App** : EAS Build (`npx eas-cli build`, compte Expo requis) pour iOS/Android avec `EXPO_PUBLIC_API_URL` pointant vers l'API publique, ou
  `npm run export:web` pour un hébergement statique (ajouter son origine à `ALLOWED_ORIGINS`).

## Principales décisions

- **Gratuité réelle** : suppression complète du module de facturation Stripe hérité du boilerplate ; aucune
  limite artificielle, les likes reçus sont visibles gratuitement.
- **Confidentialité** : position arrondie à ~1 km avant stockage et jamais renvoyée, distance affichée
  arrondie au km (« à moins de 1 km ») ; photos ré-encodées (métadonnées EXIF/GPS supprimées) et servies
  uniquement via des URLs signées qui expirent ; demande de localisation uniquement sur action de
  l'utilisateur, localisation supprimable, profil « en pause ».
- **Matching fiable** : une ligne par paire (swipeur, cible) ; verrou par paire pendant la transaction de like
  pour qu'un double like simultané crée exactement un match ; filtres de préférences **mutuels** (genre, âge,
  distance) ; classement isolé dans `discovery/ranking.go` pour faire évoluer la recommandation.
- **Sécurité** : contrôle d'appartenance à chaque accès à une conversation (404 sinon), blocage effectif dans
  toutes les directions, signalement = blocage + revue automatique à 3 signalements distincts, rate limiting,
  JSON strict, limites de taille, tokens de refresh à usage unique, suppression de compte complète.
- **Simplicité** : stockage des photos sur disque derrière une interface (`storage.Store`) remplaçable par un
  stockage objet ; hub WebSocket en mémoire derrière `realtime.Publisher` ; notifications in-app et temps réel
  (les notifications push natives ne sont pas encore branchées).

## Documentation complémentaire

- [docs/API.md](docs/API.md) – contrat HTTP et WebSocket
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) – architecture et décisions détaillées
- [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md), [AGENTS.md](AGENTS.md)
