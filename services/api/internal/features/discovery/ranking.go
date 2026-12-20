package discovery

import "fmt"

// rankingExpr scores feed candidates that already passed every hard filter.
// It is deliberately simple and lives in one place so the recommendation
// strategy can evolve (or move to a dedicated service) without touching the
// filtering rules:
//
//   - +1.5 when the candidate already liked the viewer (likely match),
//   - +2 / +1 for activity in the last day / week (people who will answer),
//   - +0.5 per shared interest, capped at 2,
//   - up to -1 proportionally to distance relative to the viewer's maximum.
//
// Ties are broken by a per-viewer, per-day stable hash so the order feels
// varied without reshuffling on every request.
const rankingExpr = `(
	CASE WHEN EXISTS (SELECT 1 FROM swipes l WHERE l.swiper_id = p.user_id AND l.target_id = $1 AND l.action = 'like') THEN 1.5 ELSE 0 END
	+ CASE WHEN u.last_active_at > NOW() - INTERVAL '1 day' THEN 2
	       WHEN u.last_active_at > NOW() - INTERVAL '7 days' THEN 1
	       ELSE 0 END
	+ LEAST(2, 0.5 * (
	    SELECT COUNT(*) FROM user_interests a
	    JOIN user_interests b ON b.interest_id = a.interest_id AND b.user_id = $1
	    WHERE a.user_id = p.user_id))
	- COALESCE(d.km, 0) / GREATEST($13, 1)
)`

func sprintf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
