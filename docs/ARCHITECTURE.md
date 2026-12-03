# Architecture de Lueur

## Vue d'ensemble

```text
 App Expo (iOS / Android / web)
   │  REST JSON (Bearer JWT)          WebSocket /ws (événements)
   ▼                                   ▼
 API Go (Gin) ── un seul serveur HTTP, un seul pool pgx ──► PostgreSQL 16
   │
   └─► Stockage des photos (disque local, interface storage.Store)
```

## API (`services/api`)

### Composition

`cmd/api/main.go` charge la configuration, ouvre le pool PostgreSQL, applique les migrations, crée le stockage, le mailer et le hub temps réel, puis `router.go` assemble les features et les middlewares. `cmd/seed` est un outil séparé de données de démonstration.

### Plateforme (`internal/platform`)

| Paquet | Rôle |
| --- | --- |
| `config` | Lecture et validation des variables d'environnement (secret JWT robuste obligatoire). |
| `db` | Connexion avec retry, migrations embarquées, versionnées, transactionnelles, sous verrou consultatif. |
| `authn` | Signature et vérification des JWT HS256 (algorithme, expiration, émetteur), vérification de la session en base. |
| `middleware` | `RequireUser`, en-têtes de sécurité, CORS sur liste blanche, rate limiting, request id, logs. |
| `httpx` | Format d'erreur unique `{error, code}`, validation de pagination et d'identifiants. |
| `storage` | Stockage des objets (clés aléatoires validées, écriture atomique) et URL signées HMAC. |
| `realtime` | Hub WebSocket en mémoire, interface `Publisher` utilisée par les features. |
| `geo` | Arrondi des coordonnées (~1 km), distance, paliers d'affichage. |
| `mailer` | SMTP ou journalisation (développement). |
| `logger` | Logs JSON avec masquage des secrets. |

### Features (`internal/features`)

| Feature | Responsabilités |
| --- | --- |
| `auth` | Inscription, connexion, refresh (rotation), déconnexion, récupération de compte par code, suppression de compte. |
| `profiles` | Profil privé (`GET /me`), profil, préférences, localisation, confidentialité, catalogue d'intérêts, **lecture groupée des profils publics** (2 requêtes pour N profils : pas de N+1) utilisée par les autres features. |
| `photos` | Upload, remplacement, suppression, ordre, service des médias signés. Validation et ré-encodage d'image. |
| `discovery` | File de découverte (classement v1, interface `CandidateSource`), like/pass, création du match, likes reçus. |
| `matches` | Liste des conversations, messages paginés, envoi, accusés de lecture, retrait du match. |
| `safety` | Blocage, déblocage, liste des bloqués, signalement. |
| `notifications` | Notifications in-app (like regroupé, match), non-lus, marquage lu. |

Règle de dépendance : `handler → service → repository`. Les services dépendent d'interfaces (`ProfileLoader`, `Notifier`, `realtime.Publisher`…), ce qui garde les features découplées et testables.

### Modèle de données

```text
users ─┬─< sessions
       ├─< password_reset_codes
       ├── profiles (1:1)           prénom, naissance, genre, bio, ville, lat/lng arrondies, visibilité
       ├── preferences (1:1)        interested_in[], âge min/max, rayon
       ├─< user_interests >── interests
       ├─< photos                   position 0..5 unique par membre (contrainte différable)
       ├─< swipes (swiper, target)  like | pass, PK (swiper_id, target_id)
       ├─< matches (a < b)          unique par couple, last_read_at par membre
       │      └─< messages
       ├─< blocks (blocker, blocked)
       ├─< reports                  conservés anonymisés (ON DELETE SET NULL)
       └─< notifications
```

Contraintes notables :

- `users.email` unique et normalisé (`CHECK email = lower(btrim(email))`).
- `profiles` : prénom 1–40, genre énuméré, bio ≤ 500, latitude/longitude bornées et présentes ensemble.
- `preferences` : âges 18–99 avec `min_age ≤ max_age`, rayon 1–500 km, genres valides.
- `swipes` : un seul choix par couple ordonné, pas de swipe sur soi.
- `matches` : `user_a_id < user_b_id` + unicité ⇒ un seul match possible par couple.
- `messages` : 1–2000 caractères. `reports` : motif énuméré, un seul signalement ouvert par couple.
- Suppression en cascade de toutes les données personnelles quand un compte est supprimé.

Index : `users(email)`, `sessions(token_hash)`, `profiles(gender, birthdate)` et `(latitude, longitude)` partiels sur les profils visibles, `swipes(target_id, created_at)` pour les likes reçus, `matches(user_b_id)` (+ unicité `(user_a_id, user_b_id)`), `messages(match_id, created_at, id)`, `notifications(user_id, created_at, id)` et index partiel des non-lus, `blocks(blocked_id)`, `reports(reported_id, created_at)`, `user_interests(interest_id)`.

### Découverte et matching

1. **Filtres stricts (SQL)** : profil visible avec au moins une photo, genre recherché par chacun des deux, âge dans la fourchette de chacun, distance ≤ rayon (si l'utilisateur a une position), pas de blocage dans un sens ou l'autre, jamais déjà liké/passé, jamais soi-même.
2. **Score v1** : +3 si la personne a déjà liké l'utilisateur, +2/+1 selon l'activité récente, +0,5 par intérêt commun, −(distance / rayon).
3. **Swipe** : dans une transaction, verrou consultatif sur la paire, insertion idempotente du swipe (`409 already_swiped` si déjà traité), puis création du match si le like est réciproque. Notifications et événements temps réel sont émis après validation.

### Temps réel

`GET /ws` → le client envoie `{"type":"auth","token":"<access token>"}` dans les 10 s ; le serveur répond `ready` puis pousse les événements destinés à ce membre. Ping toutes les 25 s, file d'envoi bornée (un client lent ne bloque jamais l'API : il se resynchronise via REST). Le jeton n'apparaît jamais dans l'URL.

## Application (`apps/mobile`)

- **Navigation** : pile d'authentification → onboarding (tant que le profil est incomplet, reprise à l'étape atteinte) → onglets *Découvrir / Likes / Messages / Profil* + écrans empilés (chat, profil, réglages, signalement).
- **Données** : TanStack Query pour l'état serveur ; le client HTTP ajoute le jeton, rafraîchit la session une seule fois en cas de 401 (requêtes concurrentes mutualisées) et convertit les erreurs en messages français.
- **Temps réel** : `RealtimeProvider` met à jour le cache (nouveau message ajouté à la conversation ouverte, accusés de lecture, match retiré, notifications) ; reconnexion exponentielle, reprise au retour au premier plan, rafraîchissement périodique de secours quand la connexion est coupée.
- **Découverte** : file locale réalimentée en arrière-plan quand il reste ≤ 3 cartes, exclusion des cartes déjà en file, swipe optimiste avec restauration en cas d'erreur.
- **Images** : `expo-image` avec cache mémoire/disque ; les URL signées restent stables plusieurs heures pour profiter du cache.
- **Design system** : thème clair/sombre automatique, composants accessibles (rôles, libellés, zones de toucher, alternatives aux gestes).
