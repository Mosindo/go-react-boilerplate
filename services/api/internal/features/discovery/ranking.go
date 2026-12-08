package discovery

// Recommendation ranking.
//
// Candidates are first filtered by hard, mutual rules (both genders/age ranges
// match each other's preferences, both distance limits, nobody blocked
// anybody, the viewer has not already decided on the profile). The remaining
// profiles are ordered by a transparent additive score computed in SQL:
//
//	score = LikedViewerWeight   * (candidate already liked the viewer)
//	      + SharedInterestWeight * (number of shared interests)
//	      + RecentlyActiveWeight * (active in the last 24h)
//	      + ActiveThisWeekWeight * (active in the last 7 days)
//	      - DistancePenaltyPerKm * distance_km    (unknown distance: UnknownDistancePenalty)
//	      + jitter in [0, JitterWeight)           (stable per viewer and day)
//
// Weights live here so the algorithm can evolve (or be replaced by a learned
// model behind the same Repository.Candidates contract) without touching
// handlers or the swipe flow.
const (
	LikedViewerWeight      = 3.0
	SharedInterestWeight   = 1.0
	RecentlyActiveWeight   = 2.0
	ActiveThisWeekWeight   = 1.0
	DistancePenaltyPerKm   = 0.04
	UnknownDistancePenalty = 1.0
	JitterWeight           = 1.5
)

// candidatesSQL returns ordered candidate ids for viewer $1, limited to $2.
// Distances use the haversine formula on the coarse (grid-snapped) coordinates
// with a bounding-box prefilter.
const candidatesSQL = `
WITH me AS (
	SELECT p.user_id, p.gender, p.birthdate, p.approx_lat AS lat, p.approx_lng AS lng,
	       pr.interested_in, pr.age_min, pr.age_max, pr.max_distance_km
	FROM profiles p
	JOIN preferences pr ON pr.user_id = p.user_id
	WHERE p.user_id = $1
),
my_interests AS (
	SELECT interest_id FROM user_interests WHERE user_id = $1
),
pool AS (
	SELECT
		c.user_id,
		u.last_active_at,
		CASE WHEN me.lat IS NOT NULL AND c.approx_lat IS NOT NULL THEN
			2 * 6371 * asin(least(1, sqrt(
				power(sin(radians(c.approx_lat - me.lat) / 2), 2) +
				cos(radians(me.lat)) * cos(radians(c.approx_lat)) *
				power(sin(radians(c.approx_lng - me.lng) / 2), 2)
			)))
		END AS distance_km,
		LEAST(me.max_distance_km, cp.max_distance_km) AS max_km
	FROM me
	JOIN profiles c ON c.user_id <> me.user_id
	JOIN preferences cp ON cp.user_id = c.user_id
	JOIN users u ON u.id = c.user_id
	WHERE c.is_visible
	  AND c.first_name <> '' AND c.birthdate IS NOT NULL AND c.gender IS NOT NULL
	  AND EXISTS (SELECT 1 FROM photos ph WHERE ph.user_id = c.user_id)
	  AND c.gender = ANY (me.interested_in)
	  AND me.gender = ANY (cp.interested_in)
	  AND date_part('year', age(CURRENT_DATE, c.birthdate)) BETWEEN me.age_min AND me.age_max
	  AND date_part('year', age(CURRENT_DATE, me.birthdate)) BETWEEN cp.age_min AND cp.age_max
	  AND (
		me.lat IS NULL OR c.approx_lat IS NULL OR (
			c.approx_lat BETWEEN me.lat - LEAST(me.max_distance_km, cp.max_distance_km) / 111.0
			                 AND me.lat + LEAST(me.max_distance_km, cp.max_distance_km) / 111.0
		)
	  )
	  AND NOT EXISTS (SELECT 1 FROM swipes s WHERE s.swiper_id = me.user_id AND s.target_id = c.user_id)
	  AND NOT EXISTS (
		SELECT 1 FROM blocks b
		WHERE (b.blocker_id = me.user_id AND b.blocked_id = c.user_id)
		   OR (b.blocker_id = c.user_id AND b.blocked_id = me.user_id)
	  )
)
SELECT pool.user_id
FROM pool
WHERE pool.distance_km IS NULL OR pool.distance_km <= pool.max_km
ORDER BY (
	CASE WHEN EXISTS (
		SELECT 1 FROM swipes s WHERE s.swiper_id = pool.user_id AND s.target_id = $1 AND s.action = 'like'
	) THEN $3::float8 ELSE 0 END
	+ $4::float8 * (SELECT COUNT(*) FROM user_interests ui WHERE ui.user_id = pool.user_id AND ui.interest_id IN (SELECT interest_id FROM my_interests))
	+ CASE WHEN pool.last_active_at > NOW() - INTERVAL '1 day' THEN $5::float8
	       WHEN pool.last_active_at > NOW() - INTERVAL '7 days' THEN $6::float8 ELSE 0 END
	- CASE WHEN pool.distance_km IS NULL THEN $8::float8 ELSE $7::float8 * pool.distance_km END
	+ $9::float8 * (('x' || substr(md5(pool.user_id::text || $1::text || CURRENT_DATE::text), 1, 8))::bit(32)::bigint / 4294967296.0)
) DESC, pool.user_id
LIMIT $2
`

func rankingArgs(viewerID string, limit int) []any {
	return []any{
		viewerID, limit,
		LikedViewerWeight, SharedInterestWeight, RecentlyActiveWeight, ActiveThisWeekWeight,
		DistancePenaltyPerKm, UnknownDistancePenalty, JitterWeight,
	}
}
