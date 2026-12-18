package matching

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

type fakeRepo struct {
	complete bool
	outcome  swipeOutcome
	swiped   []string
	ended    [][2]string
}

func (f *fakeRepo) Candidates(context.Context, string, int) ([]string, error) {
	return []string{"c1", "c2"}, nil
}
func (f *fakeRepo) ProfileComplete(context.Context, string) (bool, error) { return f.complete, nil }
func (f *fakeRepo) Swipe(_ context.Context, swiper, target, action string) (swipeOutcome, error) {
	f.swiped = append(f.swiped, swiper+">"+target+":"+action)
	return f.outcome, nil
}
func (f *fakeRepo) EndMatch(_ context.Context, a, b string) error {
	f.ended = append(f.ended, [2]string{a, b})
	return nil
}

type fakeCards struct{}

func (fakeCards) Cards(_ context.Context, viewer string, ids []string) ([]profiles.Card, error) {
	out := make([]profiles.Card, 0, len(ids))
	for _, id := range ids {
		out = append(out, profiles.Card{UserID: id, FirstName: "name-" + id + "-seen-by-" + viewer})
	}
	return out, nil
}

type notification struct{ userID, kind, body string }

type fakeNotifier struct{ sent []notification }

func (f *fakeNotifier) Notify(_ context.Context, userID, kind, _, body string, _ map[string]string) {
	f.sent = append(f.sent, notification{userID, kind, body})
}

type fakePublisher struct{ events map[string][]string }

func (f *fakePublisher) Publish(userID string, e realtime.Event) {
	if f.events == nil {
		f.events = map[string][]string{}
	}
	f.events[userID] = append(f.events[userID], e.Type)
}

func TestSwipeRequiresCompleteProfileAndRejectsSelf(t *testing.T) {
	repo := &fakeRepo{complete: false}
	svc := NewService(repo, fakeCards{}, &fakeNotifier{}, &fakePublisher{})
	if _, err := svc.Swipe(context.Background(), "me", "me", ActionLike); !errors.Is(err, ErrSelfSwipe) {
		t.Fatalf("expected ErrSelfSwipe, got %v", err)
	}
	if _, err := svc.Swipe(context.Background(), "me", "you", ActionLike); !errors.Is(err, ErrProfileIncomplete) {
		t.Fatalf("expected ErrProfileIncomplete, got %v", err)
	}
	if _, err := svc.Discover(context.Background(), "me", 10); !errors.Is(err, ErrProfileIncomplete) {
		t.Fatalf("discovery must require a complete profile, got %v", err)
	}
	if len(repo.swiped) != 0 {
		t.Fatal("nothing must be recorded when validation fails")
	}
}

func TestOneSidedLikeDoesNotNotify(t *testing.T) {
	repo := &fakeRepo{complete: true}
	notifier, pub := &fakeNotifier{}, &fakePublisher{}
	svc := NewService(repo, fakeCards{}, notifier, pub)
	resp, err := svc.Swipe(context.Background(), "me", "you", ActionLike)
	if err != nil || resp.Matched {
		t.Fatalf("unexpected result %+v, %v", resp, err)
	}
	if len(notifier.sent) != 0 || len(pub.events) != 0 {
		t.Fatal("a like must stay private until it is mutual")
	}
}

func TestMatchIsAnnouncedToBothSidesWithTheirOwnView(t *testing.T) {
	repo := &fakeRepo{complete: true, outcome: swipeOutcome{Matched: true, MatchID: "m1", CreatedAt: time.Now()}}
	notifier, pub := &fakeNotifier{}, &fakePublisher{}
	svc := NewService(repo, fakeCards{}, notifier, pub)

	resp, err := svc.Swipe(context.Background(), "me", "you", ActionLike)
	if err != nil || !resp.Matched || resp.Match == nil {
		t.Fatalf("expected a match, got %+v, %v", resp, err)
	}
	if resp.Match.User.UserID != "you" || resp.Match.User.FirstName != "name-you-seen-by-me" {
		t.Fatalf("swiper must receive the other member's card from their point of view: %+v", resp.Match.User)
	}
	if len(pub.events["me"]) != 1 || len(pub.events["you"]) == 0 {
		t.Fatalf("both members must receive match.created: %+v", pub.events)
	}
	if len(notifier.sent) != 1 || notifier.sent[0].userID != "you" || notifier.sent[0].kind != "match" {
		t.Fatalf("the member who liked first must be notified: %+v", notifier.sent)
	}
}

func TestDiscoverReturnsCardsInRankOrder(t *testing.T) {
	svc := NewService(&fakeRepo{complete: true}, fakeCards{}, nil, nil)
	cards, err := svc.Discover(context.Background(), "me", 0)
	if err != nil || len(cards) != 2 || cards[0].UserID != "c1" {
		t.Fatalf("unexpected cards %+v, %v", cards, err)
	}
}

func TestEndMatchPublishesToBothMembers(t *testing.T) {
	repo := &fakeRepo{}
	pub := &fakePublisher{}
	svc := NewService(repo, fakeCards{}, nil, pub)
	if err := svc.EndMatch(context.Background(), "me", "you"); err != nil {
		t.Fatal(err)
	}
	if len(repo.ended) != 1 || pub.events["you"][0] != "match.ended" || pub.events["me"][0] != "match.ended" {
		t.Fatalf("unexpected state: %+v %+v", repo.ended, pub.events)
	}
}

func TestOrderedPair(t *testing.T) {
	a, b := orderedPair("b", "a")
	if a != "a" || b != "b" {
		t.Fatal("pair must be ordered")
	}
}
