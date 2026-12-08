package discovery

import (
	"context"
	"testing"
	"time"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/realtime"
)

type fakeRepo struct {
	result swipeResult
	err    error
	calls  int
}

func (f *fakeRepo) Candidates(context.Context, string, int) ([]string, error) {
	return []string{"b", "c"}, nil
}
func (f *fakeRepo) RecordSwipe(context.Context, string, string, string) (swipeResult, error) {
	f.calls++
	return f.result, f.err
}
func (f *fakeRepo) ResetPasses(context.Context, string) (int, error) { return 0, nil }

type fakeProfiles struct{ complete bool }

func (f fakeProfiles) IsComplete(context.Context, string) (bool, error) { return f.complete, nil }
func (f fakeProfiles) Cards(_ context.Context, _ string, ids []string) (map[string]profiles.Card, error) {
	out := map[string]profiles.Card{}
	for _, id := range ids {
		if id != "c" { // "c" vanished between ranking and hydration
			out[id] = profiles.Card{UserID: id}
		}
	}
	return out, nil
}
func (f fakeProfiles) Summaries(_ context.Context, ids []string) (map[string]profiles.Summary, error) {
	out := map[string]profiles.Summary{}
	for _, id := range ids {
		out[id] = profiles.Summary{UserID: id, FirstName: "name-" + id}
	}
	return out, nil
}

type fakeNotifier struct{ got []notifications.Input }

func (f *fakeNotifier) Notify(_ context.Context, in notifications.Input) { f.got = append(f.got, in) }

type fakePub struct{ events map[string][]string }

func (f *fakePub) Publish(userID string, ev realtime.Event) {
	f.events[userID] = append(f.events[userID], ev.Type)
}

func newSvc(repo *fakeRepo, complete bool) (*Service, *fakeNotifier, *fakePub) {
	n := &fakeNotifier{}
	p := &fakePub{events: map[string][]string{}}
	return NewService(repo, fakeProfiles{complete: complete}, n, p), n, p
}

func TestSwipeRejectsSelfAndIncompleteProfiles(t *testing.T) {
	repo := &fakeRepo{}
	svc, _, _ := newSvc(repo, false)
	if _, err := svc.Swipe(context.Background(), "a", "a", ActionLike); err != ErrSelfSwipe {
		t.Fatalf("expected ErrSelfSwipe, got %v", err)
	}
	if _, err := svc.Swipe(context.Background(), "a", "b", ActionLike); err != ErrProfileIncomplete {
		t.Fatalf("expected ErrProfileIncomplete, got %v", err)
	}
	if repo.calls != 0 {
		t.Fatal("repository must not be reached")
	}
}

func TestMatchIsAnnouncedToBothUsers(t *testing.T) {
	repo := &fakeRepo{result: swipeResult{Matched: true, MatchID: "m1", CreatedAt: time.Now()}}
	svc, notifier, pub := newSvc(repo, true)
	resp, err := svc.Swipe(context.Background(), "a", "b", ActionLike)
	if err != nil || !resp.Matched || resp.Match.User.UserID != "b" {
		t.Fatalf("unexpected response %+v %v", resp, err)
	}
	if len(notifier.got) != 2 || len(pub.events["a"]) != 1 || len(pub.events["b"]) != 1 {
		t.Fatalf("both users must be notified: %+v %+v", notifier.got, pub.events)
	}
	for _, n := range notifier.got {
		if n.Type != notifications.TypeMatch || n.RefID != "m1" {
			t.Fatalf("unexpected notification %+v", n)
		}
	}
}

func TestCandidatesKeepRankingOrderAndSkipMissing(t *testing.T) {
	svc, _, _ := newSvc(&fakeRepo{}, true)
	cards, err := svc.Candidates(context.Background(), "a", 10)
	if err != nil || len(cards) != 1 || cards[0].UserID != "b" {
		t.Fatalf("unexpected cards %+v %v", cards, err)
	}
}
