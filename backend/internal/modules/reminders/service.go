// Package reminders sends one notification a day to players who asked for it and
// have not played yet.
package reminders

import (
	"GeoBingo/internal/game"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

const (
	reminderTheme   = "geography"
	parallelSending = 8
)

var (
	ErrDisabled            = errors.New("lembretes desativados neste servidor")
	ErrInvalidSubscription = errors.New("inscrição de lembrete inválida")
)

type repository interface {
	Save(context.Context, string, string, int) error
	DeletePlayer(context.Context, string) error
	DeleteEndpoint(context.Context, string) error
	Claim(context.Context, string, time.Time, int) ([]string, error)
}

type sender interface {
	PublicKey() string
	Send(context.Context, string) error
}

type Service struct {
	repo   repository
	sender sender
	clock  game.Clock
	now    func() time.Time
}

// NewService accepts a nil WebPush, which leaves the feature off.
func NewService(repo repository, push *WebPush, clock game.Clock) *Service {
	service := &Service{repo: repo, clock: clock, now: time.Now}
	if push != nil {
		service.sender = push
	}
	return service
}

func (s *Service) PublicKey() (string, error) {
	if s.sender == nil {
		return "", ErrDisabled
	}
	return s.sender.PublicKey(), nil
}

func (s *Service) Subscribe(ctx context.Context, playerKey, endpoint string, hourUTC int) error {
	if s.sender == nil {
		return ErrDisabled
	}
	if playerKey == "" || hourUTC < 0 || hourUTC > 23 || !validEndpoint(endpoint) {
		return ErrInvalidSubscription
	}
	return s.repo.Save(ctx, playerKey, endpoint, hourUTC)
}

func (s *Service) Unsubscribe(ctx context.Context, playerKey string) error {
	if playerKey == "" {
		return ErrInvalidSubscription
	}
	return s.repo.DeletePlayer(ctx, playerKey)
}

// SendDue reminds the players of the current hour. A failed delivery is not
// retried: missing one reminder is better than sending two.
func (s *Service) SendDue(ctx context.Context) (sent, failed int64, err error) {
	if s.sender == nil {
		return 0, 0, nil
	}
	endpoints, err := s.repo.Claim(ctx, reminderTheme, s.clock.Today(), s.now().UTC().Hour())
	if err != nil {
		return 0, 0, err
	}
	var delivered, lost atomic.Int64
	var wg sync.WaitGroup
	slots := make(chan struct{}, parallelSending)
	for _, endpoint := range endpoints {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			err := s.sender.Send(ctx, endpoint)
			if errors.Is(err, errSubscriptionGone) {
				err = s.repo.DeleteEndpoint(ctx, endpoint)
				if err == nil {
					return
				}
			}
			if err != nil {
				lost.Add(1)
				return
			}
			delivered.Add(1)
		})
	}
	wg.Wait()
	return delivered.Load(), lost.Load(), ctx.Err()
}
