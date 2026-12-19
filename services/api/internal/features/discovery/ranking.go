package discovery

// rankingScoreSQL orders eligible candidates. It is deliberately isolated so
// the recommendation strategy can evolve (new signals, A/B tests, an offline
// model writing a score table) without touching eligibility rules.
//
// Available aliases: me (viewer), c (candidate profile), cu (candidate user).
// Signals:
//   - the candidate already liked the viewer (a like is likely to match)
//   - shared interests (capped)
//   - recent activity
//   - proximity relative to the viewer's maximum distance
//   - a small boost for new profiles so they get initial visibility
const rankingScoreSQL = `
	(CASE WHEN EXISTS (
		SELECT 1 FROM swipes l WHERE l.swiper_id = c.user_id AND l.target_id = me.user_id AND l.direction = 'like'
	) THEN 3.0 ELSE 0 END)
	+ LEAST(5, (
		SELECT count(*) FROM user_interests a
		JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = me.user_id
		WHERE a.user_id = c.user_id
	))::float8 * 0.6
	+ (CASE
		WHEN cu.last_active_at > NOW() - INTERVAL '1 day' THEN 2.0
		WHEN cu.last_active_at > NOW() - INTERVAL '7 days' THEN 1.0
		ELSE 0 END)
	+ (CASE WHEN me.latitude IS NOT NULL AND c.latitude IS NOT NULL
		THEN 2.0 * (1 - LEAST(1, distance_km(me.latitude, me.longitude, c.latitude, c.longitude) / me.max_distance_km))
		ELSE 0 END)
	+ (CASE WHEN cu.created_at > NOW() - INTERVAL '7 days' THEN 0.5 ELSE 0 END)
`
