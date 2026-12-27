package discovery

import (
	"context"
	"testing"

	"example.com/api/internal/platform/realtime"
)

type fakeRepo struct {
	Repository
	onSwiped func()
}

func (fakeRepo) ViewerStatus(context.Context, string) (viewerStatus, error) {
	return viewerStatus{Complete: true}, nil
}

func (f fakeRepo) Swipe(context.Context, string, string, string) (swipeResult, error) {
	f.onSwiped()
	return swipeResult{}, nil
}

type fakeNotifier struct{ errs []error }

func (f *fakeNotifier) Notify(ctx context.Context, _, _, _, _ string, _ map[string]string) {
	f.errs = append(f.errs, ctx.Err())
}

func (*fakeNotifier) Withdraw(context.Context, string, string) {}

// The client may vanish right after its swipe was saved, which cancels the
// request context. The other person must still be notified.
func TestSwipeNotifiesWhenTheSwiperDisconnects(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	notifier := &fakeNotifier{}
	service := NewService(fakeRepo{onSwiped: cancel}, nil, notifier, realtime.Nop{}, nil)

	_, err := service.Swipe(ctx, "00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000002", ActionLike)
	if err != nil {
		t.Fatalf("swipe: %v", err)
	}
	if len(notifier.errs) != 1 || notifier.errs[0] != nil {
		t.Fatalf("expected one notification with a live context, got %v", notifier.errs)
	}
}
