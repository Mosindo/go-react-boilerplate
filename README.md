# Lueur — application de rencontre 100 % gratuite

Lueur est une application de rencontre moderne, mobile (iOS, Android) et web, **entièrement gratuite** :
pas d'abonnement, pas de paywall, pas de boost payant, pas de likes limités, pas de publicité.

Deux personnes peuvent : créer un compte, créer leur profil (photos, âge, genre, bio, centres d'intérêt,
préférences), découvrir des profils compatibles, liker ou passer, obtenir un match quand l'intérêt est réciproque,
discuter en temps réel, recevoir des notifications, gérer leurs préférences et leur confidentialité, bloquer ou
signaler quelqu'un, et supprimer leur compte avec toutes leurs données.

---

## Sommaire

1. [Stack technique](#stack-technique)
2. [Architecture](#architecture)
3. [Installation rapide (Docker)](#installation-rapide-docker)
4. [Lancement local sans Docker](#lancement-local-sans-docker)
5. [Variables d'environnement](#variables-denvironnement)
6. [Base de données et migrations](#base-de-données-et-migrations)
7. [Données de démonstration (seed)](#données-de-démonstration-seed)
8. [Application mobile / web](#application-mobile--web)
9. [Tests et qualité](#tests-et-qualité)
10. [Build et déploiement](#build-et-déploiement)
11. [Sécurité et confidentialité](#sécurité-et-confidentialité)
12. [Principales décisions techniques et produit](#principales-décisions-techniques-et-produit)

---

## Stack technique

| Couche | Technologies |
| --- | --- |
| API | Go 1.24, Gin, PostgreSQL 16, `pgxpool`, SQL explicite (pas d'ORM), JWT HS256 + refresh tokens rotatifs, bcrypt, WebSocket (`gorilla/websocket`), `golang.org/x/image` (redimensionnement / WebP) |
| Client | Expo SDK 54, React Native 0.81, React 19, TypeScript strict, React Navigation 6, TanStack Query 5, `expo-image`, `expo-image-picker`, `expo-image-manipulator`, `expo-location`, `expo-secure-store` |
| Infra | Docker, Docker Compose, GitHub Actions |
| Qualité | `go test` (unitaires + intégration Postgres, `-race`), ESLint (`eslint-config-expo`), Prettier, Jest (`jest-expo`), smoke test API, E2E navigateur Playwright |

## Architecture

```text
.
├─ apps/mobile/                 # Client Expo (iOS, Android, web)
│  ├─ App.tsx                   # Providers : SafeArea, React Query, Auth, Toaster
│  ├─ e2e/                      # helpers E2E + test navigateur Playwright
│  ├─ scripts/e2e-smoke.js      # smoke test API du parcours critique
│  └─ src/
│     ├─ api/                   # Client REST (refresh automatique) + modules par domaine
│     ├─ components/            # Composants métier (cartes photo, match, signalement…)
│     ├─ hooks/                 # Auth, requêtes React Query, actions de sécurité
│     ├─ navigation/            # Auth → Onboarding → App (onglets + piles)
│     ├─ realtime/              # Provider WebSocket (reconnexion, cache, matchs)
│     ├─ screens/               # auth, onboarding, discover, chats, notifications, me, profile
│     ├─ shared/                # Design system (tokens, primitives) + toasts
│     ├─ store/                 # Jetons (SecureStore natif, mémoire sur le web)
│     └─ utils/                 # Formatage, validation, compression d'image (+ tests)
├─ services/api/
│  ├─ cmd/api/                  # Point d'entrée + tests d'intégration HTTP
│  ├─ cmd/seed/                 # Données de démonstration (jamais en production)
│  └─ internal/
│     ├─ platform/              # config, db (migrations), middleware, httpx, ratelimit,
│     │                         # storage, media (URLs signées), realtime, mailer, logger
│     └─ features/              # auth, profiles, photos, matching, safety, chat, notifications
├─ scripts/qa.sh | qa.ps1       # Porte qualité complète
├─ docker-compose.yml
└─ docs/                        # ARCHITECTURE.md, API.md
```

Chaque fonctionnalité backend suit `handler → service → repository` (`handler.go`, `service.go`,
`repository.go`, `model.go`, `routes.go`) : handlers fins, logique métier dans les services, SQL uniquement dans
les repositories. Détails : [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). Référence des endpoints :
[docs/API.md](docs/API.md).

## Installation rapide (Docker)

Prérequis : Docker, Node.js 20+.

```bash
cp .env.example .env
# Renseignez JWT_SECRET (32+ caractères aléatoires) :
#   openssl rand -base64 48
docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}

# Optionnel : profils de démonstration
docker compose exec -e APP_ENV=development api ./seed
```

L'API écoute sur `http://localhost:18080`. Les photos sont stockées dans le volume Docker `uploads`.

Puis lancez le client (voir [Application mobile / web](#application-mobile--web)).

## Lancement local sans Docker

Prérequis : Go 1.24+, PostgreSQL 15+, Node.js 20+.

```bash
# 1. Base de données
createuser -P app            # mot de passe : app
createdb -O app app

# 2. API (les migrations s'appliquent automatiquement au démarrage)
cd services/api
export DATABASE_URL='postgresql://app:app@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
export PORT=18080
export ALLOWED_ORIGINS=http://localhost:8081
go run ./cmd/api

# 3. Données de démo (optionnel, dans un autre terminal, mêmes variables)
go run ./cmd/seed

# 4. Client
cd apps/mobile
npm ci
npm run web            # ou : npm start (Expo Go), npm run android, npm run ios
```

PowerShell : remplacez `export X=...` par `$env:X='...'`.

## Variables d'environnement

Toutes les variables sont documentées dans [.env.example](.env.example). Aucun secret n'est versionné.

| Variable | Requis | Défaut | Rôle |
| --- | --- | --- | --- |
| `JWT_SECRET` | **oui** | — | Secret HMAC (≥ 32 caractères, valeurs « placeholder » refusées). Sert aussi à dériver la clé des URLs de photos signées. |
| `DATABASE_URL` | **oui** | — | Connexion PostgreSQL. |
| `APP_ENV` | non | `development` | `development`, `test` ou `production`. En production : codes de récupération jamais journalisés, seed refusé, Gin en mode release. |
| `PORT` | non | `8080` | Port HTTP de l'API (18080 côté hôte avec Docker). |
| `UPLOAD_DIR` | non | `./data/uploads` | Répertoire privé des photos. |
| `ALLOWED_ORIGINS` | non | vide | Origines web autorisées par CORS (liste séparée par des virgules). |
| `TRUSTED_PROXIES` | non | vide | Proxies autorisés à fournir `X-Forwarded-For`. **À renseigner derrière un reverse proxy**, sinon toutes les requêtes partagent l'IP du proxy pour le rate limiting. |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | non | — | Envoi des codes de récupération de compte. Sans SMTP en développement, le code est affiché dans les logs de l'API. |
| `EXPO_PUBLIC_API_URL` | client | `http://localhost:18080` (dev) | URL publique de l'API intégrée au client. Sur un téléphone physique : `http://<IP_LAN>:18080`, jamais `localhost`. Valeur publique : n'y mettez jamais de secret. |

## Base de données et migrations

- Migrations SQL embarquées dans le binaire (`services/api/internal/platform/db/migrations`), appliquées
  automatiquement au démarrage, **une seule fois chacune** (table `schema_migrations`) et protégées par un verrou
  consultatif PostgreSQL (plusieurs instances peuvent démarrer en même temps).
- Ajouter une migration : créer `0NN_description.sql` (numéro suivant) ; ne jamais modifier une migration déjà
  appliquée.

Modèle principal :

| Table | Rôle |
| --- | --- |
| `users` | Comptes (e-mail normalisé unique, hash bcrypt, `is_demo`, `last_active_at`) |
| `sessions` | Refresh tokens (hash SHA-256), rotation et révocation |
| `password_resets` | Codes de récupération (hash, expiration 30 min, 5 essais max, usage unique) |
| `profiles` | Prénom, date de naissance (18+), genre, bio, métier, ville, position **arrondie** (~1 km), visibilité |
| `preferences` | Genres recherchés, tranche d'âge, distance max |
| `interests`, `user_interests` | Catalogue de centres d'intérêt (données de référence) et choix (10 max) |
| `photos` | 1 à 6 photos ordonnées (`position` unique et différable), la position 0 est la photo principale |
| `swipes` | Décision finale like/pass, une seule par couple (PK `swiper_id, target_id`) |
| `matches` | Un seul match par paire (`user_a_id < user_b_id`, unique), fin de match (`ended_at`) |
| `conversations`, `conversation_participants`, `messages` | Messagerie 1-à-1 liée au match ; `last_read_at` (lu), `cleared_at` (effacement local) |
| `blocks`, `reports` | Blocages bidirectionnels, signalements conservés anonymisés après suppression de compte |
| `notifications` | Notifications in-app avec données structurées |

Index clés : `users.email`, `profiles` (visibilité/genre/naissance, position), `swipes` (likes reçus),
`matches` actifs par utilisateur, `messages (conversation_id, created_at)`, `notifications (user_id, created_at)`,
`photos (user_id, …)`, `blocks (blocked_id)`, `reports (status, created_at)`.

## Données de démonstration (seed)

```bash
cd services/api
go run ./cmd/seed                              # crée 16 profils de démo (région parisienne)
go run ./cmd/seed -likes-for vous@exemple.fr   # les profils compatibles vous likent : likez-les en retour pour matcher
go run ./cmd/seed -purge                       # supprime tous les profils de démo
```

Garde-fous : refus d'exécution si `APP_ENV=production` ; e-mails sur le domaine réservé `.invalid`
(`@demo.lueur.invalid`, impossible à attribuer à une vraie personne) ; `users.is_demo = true` affiché sous forme de
badge « Démo » ; bio préfixée « [Profil de démonstration] » ; photos abstraites générées (aucun visage réel).
Mot de passe des comptes de démo : `DemoLueur2026` (modifiable via `-password` ou `SEED_PASSWORD`).

## Application mobile / web

```bash
cd apps/mobile
npm ci
cp .env.example .env          # ajustez EXPO_PUBLIC_API_URL si besoin
npm start                     # QR code pour Expo Go (téléphone sur le même réseau)
npm run web                   # version web
npm run start:phone           # détecte l'IP LAN et configure EXPO_PUBLIC_API_URL
```

Téléphone physique : l'API doit être joignable sur `http://<IP_LAN>:18080` (vérifiez avec
`curl http://<IP_LAN>:18080/health`). Émulateur Android : `http://10.0.2.2:18080` est utilisé par défaut.
Sur le web, ajoutez l'origine du client à `ALLOWED_ORIGINS`.

Parcours : Bienvenue → Inscription/Connexion (récupération par code e-mail) → Onboarding (identité, préférences,
bio, centres d'intérêt, photos, localisation approximative optionnelle) → Découvrir (swipe ou boutons, profil
complet) → Match → Messages (temps réel, lu/non lu) → Activité (notifications) → Profil (édition, photos,
préférences, confidentialité, blocages, compte).

## Tests et qualité

Porte qualité complète (identique à la CI, hors E2E navigateur) :

```bash
DATABASE_URL='postgresql://app:app@localhost:5432/app?sslmode=disable' ./scripts/qa.sh
# Windows : powershell -ExecutionPolicy Bypass -File .\scripts\qa.ps1
```

Détail :

| Commande | Contenu |
| --- | --- |
| `cd services/api && go test -race ./...` | Unitaires (validation profil/âge, distances, images, URLs signées, rate limit, stockage, règles de matching, tickets temps réel, mots de passe) et intégration HTTP contre PostgreSQL (`DATABASE_URL` ou `DATABASE_URL_TEST`) : auth, profils, photos, découverte et filtres réciproques, likes, matchs (y compris concurrence), conversations, permissions, blocage, signalement, récupération de compte, suppression de compte, WebSocket. Sans base, les tests d'intégration sont ignorés. |
| `cd apps/mobile && npm run typecheck` | TypeScript strict |
| `npm run lint` | ESLint (0 avertissement toléré) |
| `npm run format:check` | Prettier |
| `npm test` | Jest (validation, formatage) |
| `E2E_API_URL=http://localhost:18080 npm run e2e:smoke` | Smoke test API : inscription → profil → photo → découverte → like → match → message → lu → notification → blocage → suppression |
| `npm run e2e:web` | E2E navigateur (Playwright) sur le build web : inscription → onboarding avec upload de photo → découverte → like → match → conversation temps réel avec accusé de lecture → signalement → suppression du compte |

Lancer l'E2E navigateur en local :

```bash
cd apps/mobile
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
python3 -m http.server 8081 --directory dist &      # ou tout serveur statique
npm install --no-save playwright && npx playwright install chromium
E2E_API_URL=http://localhost:18080 E2E_WEB_URL=http://localhost:8081 npm run e2e:web
```

(L'API doit autoriser l'origine : `ALLOWED_ORIGINS=http://localhost:8081`.)

## Build et déploiement

- **API** : `docker build -t lueur-api ./services/api` produit une image Alpine minimale, utilisateur non-root,
  healthcheck `/health`, volume `/data/uploads`, `APP_ENV=production` par défaut. Fournissez `DATABASE_URL`,
  `JWT_SECRET`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, et SMTP pour la récupération de compte. Placez l'API derrière
  un reverse proxy TLS (HTTPS + WSS). Le binaire `./seed` est présent mais refuse de tourner en production.
- **Stockage des photos** : disque local (volume persistant). L'interface `storage.Storage` permet de brancher un
  stockage objet (S3 compatible) sans toucher aux fonctionnalités.
- **Temps réel** : le hub WebSocket est en mémoire (une instance). Pour plusieurs instances, ajoutez un fan-out
  partagé (PostgreSQL LISTEN/NOTIFY ou Redis) derrière l'interface `realtime.Publisher`, ou utilisez l'affinité de
  session.
- **Client** : `npm run build:web` (site statique dans `dist/`), ou builds natifs avec EAS
  (`eas build -p ios|android`) en définissant `EXPO_PUBLIC_API_URL` vers l'URL HTTPS publique.

## Sécurité et confidentialité

- **Authentification** : JWT HS256 (algorithme et type HMAC vérifiés, expiration 15 min obligatoire), refresh
  tokens aléatoires stockés hachés avec rotation, **vérification de session à chaque requête** (déconnexion,
  changement/réinitialisation de mot de passe et suppression de compte effectifs immédiatement), bcrypt, politique
  de mot de passe, temps de réponse constant pour les e-mails inconnus, réponse identique à « mot de passe oublié ».
- **Autorisations côté serveur** : aucune règle métier n'est confiée au client. Chat uniquement avec un match actif
  et sans blocage ; profils visibles uniquement s'ils ne sont ni bloqués ni en pause (sauf match) ; un utilisateur ne
  peut lire que ses conversations, notifications et photos privées.
- **Validation** stricte de toutes les entrées (UUID, pagination bornée, textes nettoyés des caractères de contrôle,
  âge ≥ 18 ans, limites de longueur, centres d'intérêt existants).
- **Photos** : type détecté par le contenu (JPEG/PNG/WebP), 10 Mo max, dimensions bornées (anti « decompression
  bomb »), **ré-encodage JPEG** (suppression de toutes les métadonnées EXIF dont le GPS, neutralisation des fichiers
  polyglottes), noms de fichiers générés côté serveur, stockage hors racine web, diffusion via **URLs signées HMAC à
  durée limitée** émises uniquement aux personnes autorisées.
- **Localisation** : uniquement sur action de l'utilisateur, précision « faible », coordonnées **arrondies à ~1 km**
  avant stockage, jamais renvoyées par l'API ; seules des distances arrondies sont affichées (désactivables).
- **Anti-abus** : rate limiting (auth, swipes, messages, uploads, signalements, tickets temps réel) qui ne restreint
  jamais un usage humain normal ; `TRUSTED_PROXIES` contre l'usurpation d'IP.
- **Modération** : blocage bidirectionnel immédiat (fin du match, suppression de la conversation), signalement
  avec motif qui bloque automatiquement, signalements conservés (statut `open/reviewed/dismissed`) pour revue.
- **Suppression de compte** : confirmée par mot de passe ; supprime profil, photos (fichiers compris), likes,
  matchs, conversations, notifications et sessions ; ferme les connexions temps réel.
- **Temps réel** : tickets à usage unique valables 30 s (aucun jeton longue durée dans les URLs), 5 connexions max
  par utilisateur.
- En-têtes de sécurité HTTP, CORS restreint, jetons stockés dans le trousseau natif (SecureStore) et uniquement en
  mémoire sur le web.

## Principales décisions techniques et produit

| Décision | Raison |
| --- | --- |
| Conserver Go/Gin/pgx/Expo du boilerplate | Architecture saine et testée ; aucune réécriture inutile. |
| Suppression de Stripe/billing, posts, comments, liste publique des utilisateurs (avec e-mails) et du module « files » factice | Produit gratuit ; code mort ; la liste d'utilisateurs exposait des e-mails ; le module fichiers acceptait des métadonnées sans fichier réel. |
| Une table `swipes` (like/pass) plutôt que `likes` | Une décision par couple, définitive : empêche doublons et réapparition des profils. |
| Création du match transactionnelle avec verrou consultatif par paire | Deux likes simultanés produisent exactement un match (testé en concurrence). |
| Algorithme de recommandation SQL transparent derrière l'interface `Recommender` | Filtres réciproques (genre, âge, distance), puis score lisible (like reçu, intérêts communs, activité récente, distance, part d'aléatoire). Remplaçable plus tard sans toucher au reste. |
| Profils sans localisation inclus mais classés plus bas | Ne pas exclure les personnes qui refusent la géolocalisation. |
| « Supprimer la conversation » = effacement local de l'historique | La conversation reste un match ; pour la faire disparaître des deux côtés : annuler le match. |
| Annulation de match ou blocage = suppression de la conversation pour les deux | Protection et minimisation des données. |
| Signalement = blocage automatique | Protection immédiate sans attendre la modération. |
| Notifications in-app + temps réel, pas de push natif | Les push distants exigent des comptes/services tiers (APNs/FCM/EAS) ; l'architecture (`Notifier`) permet de les ajouter. |
| Récupération de compte par code e-mail | Code de 8 caractères, 30 min, 5 essais, usage unique ; révoque toutes les sessions. |
| Thème sombre unique « Lueur » (prune profonde, crème, accent braise) | Identité adulte, chaleureuse et lisible, contrastes AA ; évite de doubler le travail de thème. |
| Steppers plutôt que sliders, saisie de date en 3 champs | Accessibles, multiplateformes, sans dépendance native supplémentaire. |
| Jetons en mémoire sur le web | Limite l'exposition XSS ; la session web se termine à la fermeture de l'onglet. |
| Organisations (multi-tenant) conservées en interne | Héritées du boilerplate, transparentes pour le produit ; retrait possible ultérieurement. |

---

Voir aussi : [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [docs/API.md](docs/API.md).
