package matching

import (
	"context"
	"errors"
	"testing"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

type fakeRepo struct {
	ready   bool
	swipes  map[[2]string]string
	matches int
}

func (f *fakeRepo) ViewerReady(context.Context, string) (bool, error) { return f.ready, nil }
func (f *fakeRepo) Candidates(context.Context, string, int) ([]string, error) {
	return nil, nil
}
func (f *fakeRepo) TouchActivity(context.Context, string) error { return nil }
func (f *fakeRepo) Unmatch(context.Context, string, string) (Match, error) {
	return Match{}, ErrMatchNotFound
}
func (f *fakeRepo) Swipe(_ context.Context, from, to, action string) (*Match, error) {
	if _, ok := f.swipes[[2]string{from, to}]; ok {
		return nil, ErrAlreadySwiped
	}
	f.swipes[[2]string{from, to}] = action
	if action == ActionLike && f.swipes[[2]string{to, from}] == ActionLike {
		f.matches++
		return &Match{ID: "m", ConversationID: "c", OtherUserID: to}, nil
	}
	return nil, nil
}

type nopCards struct{}

func (nopCards) LoadCards(context.Context, string, []string) ([]profiles.Card, error) {
	return nil, nil
}

type recorder struct{ events []string }

func (r *recorder) Notify(_ context.Context, userID, kind, _, _ string, _ map[string]string) error {
	r.events = append(r.events, "notify:"+kind+":"+userID)
	return nil
}
func (r *recorder) Publish(userID string, e realtime.Event) {
	r.events = append(r.events, "publish:"+e["type"].(string)+":"+userID)
}

func TestSwipeRules(t *testing.T) {
	repo := &fakeRepo{ready: true, swipes: map[[2]string]string{}}
	rec := &recorder{}
	svc := NewService(repo, nopCards{}, rec, rec)
	ctx := context.Background()

	if _, err := svc.Swipe(ctx, "a", "a", ActionLike); !errors.Is(err, ErrSelfSwipe) {
		t.Fatalf("expected self swipe rejection, got %v", err)
	}
	if _, err := svc.Swipe(ctx, "a", "b", "superlike"); !errors.Is(err, ErrInvalidAction) {
		t.Fatalf("expected invalid action, got %v", err)
	}

	res, err := svc.Swipe(ctx, "a", "b", " LIKE ")
	if err != nil || res.Matched {
		t.Fatalf("first like must not match: %+v %v", res, err)
	}
	if _, err := svc.Swipe(ctx, "a", "b", ActionLike); !errors.Is(err, ErrAlreadySwiped) {
		t.Fatalf("repeated like must be rejected, got %v", err)
	}
	res, err = svc.Swipe(ctx, "b", "a", ActionLike)
	if err != nil || !res.Matched || repo.matches != 1 {
		t.Fatalf("reciprocal like must match: %+v %v", res, err)
	}
	if len(rec.events) != 4 {
		t.Fatalf("both members must be notified and pinged, got %v", rec.events)
	}

	res, err = svc.Swipe(ctx, "c", "a", ActionPass)
	if err != nil || res.Matched {
		t.Fatalf("pass never matches: %+v %v", res, err)
	}

	repo.ready = false
	if _, err := svc.Swipe(ctx, "d", "a", ActionLike); !errors.Is(err, ErrProfileIncomplete) {
		t.Fatalf("incomplete profiles cannot swipe, got %v", err)
	}
}

func TestOrderedPair(t *testing.T) {
	a, b := OrderedPair("b", "a")
	if a != "a" || b != "b" {
		t.Fatal("pair must be ordered")
	}
}
