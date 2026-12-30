package reminders

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeRepo struct {
	mu      sync.Mutex
	due     []string
	hour    int
	day     time.Time
	saved   []string
	deleted []string
}

func (f *fakeRepo) Save(_ context.Context, player, endpoint string, _ int) error {
	f.saved = append(f.saved, player+" "+endpoint)
	return nil
}
func (f *fakeRepo) DeletePlayer(context.Context, string) error { return nil }
func (f *fakeRepo) DeleteEndpoint(_ context.Context, endpoint string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, endpoint)
	return nil
}
func (f *fakeRepo) Claim(_ context.Context, _ string, day time.Time, hour int) ([]string, error) {
	f.day, f.hour = day, hour
	return f.due, nil
}

type fixedClock struct{ day time.Time }

func (c fixedClock) Today() time.Time { return c.day }

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testPush(t *testing.T, respond roundTrip) *WebPush {
	t.Helper()
	key, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	push, err := NewWebPush(key, "mailto:oi@example.com")
	if err != nil {
		t.Fatal(err)
	}
	push.client.Transport = respond
	return push
}

func reply(status int) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(""))}
}

func TestEndpointsAreLimitedToBrowserPushServices(t *testing.T) {
	for _, endpoint := range []string{
		"https://fcm.googleapis.com/fcm/send/abc",
		"https://updates.push.services.mozilla.com/wpush/v2/abc",
		"https://db5p.notify.windows.com/w/?token=abc",
		"https://web.push.apple.com/abc",
	} {
		if !validEndpoint(endpoint) {
			t.Errorf("%s deveria ser aceito", endpoint)
		}
	}
	for _, endpoint := range []string{
		"", "http://fcm.googleapis.com/x", "https://localhost/x", "https://169.254.169.254/", "https://db:5432/",
		"https://fcm.googleapis.com.evil.com/x", "https://evil-push.apple.com/x", "https://evilfcm.googleapis.com/x",
		"https://user@fcm.googleapis.com/x", "https://fcm.googleapis.com:8443/x", "https://push.apple.com.evil.com/",
		"https://fcm.googleapis.com/" + strings.Repeat("a", 1024),
	} {
		if validEndpoint(endpoint) {
			t.Errorf("%s deveria ser recusado", endpoint)
		}
	}
}

func TestPushIsEmptyAndSignedWithVAPID(t *testing.T) {
	var got *http.Request
	push := testPush(t, func(r *http.Request) (*http.Response, error) { got = r; return reply(201), nil })
	if err := push.Send(context.Background(), "https://fcm.googleapis.com/fcm/send/abc"); err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodPost || got.ContentLength != 0 || got.Header.Get("TTL") != messageTTL {
		t.Fatalf("requisição inesperada: %+v", got)
	}
	token, public, ok := strings.Cut(strings.TrimPrefix(got.Header.Get("Authorization"), "vapid t="), ", k=")
	if !ok || public != push.PublicKey() {
		t.Fatal("cabeçalho VAPID inválido", got.Header)
	}
	parts := strings.Split(token, ".")
	decode := func(value string) []byte {
		raw, err := base64.RawURLEncoding.DecodeString(value)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	var claims struct {
		Audience string `json:"aud"`
		Expires  int64  `json:"exp"`
		Subject  string `json:"sub"`
	}
	if err := json.Unmarshal(decode(parts[1]), &claims); err != nil {
		t.Fatal(err)
	}
	if limit := time.Until(time.Unix(claims.Expires, 0)); claims.Audience != "https://fcm.googleapis.com" || claims.Subject != "mailto:oi@example.com" || limit <= 0 || limit > 24*time.Hour {
		t.Fatalf("declarações inesperadas: %+v", claims)
	}
	key, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), decode(public))
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	signature := decode(parts[2])
	if len(signature) != 64 || !ecdsa.Verify(key, digest[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		t.Fatal("assinatura não confere com a chave pública")
	}
}

func TestSendDueDropsClosedSubscriptions(t *testing.T) {
	push := testPush(t, func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/ok":
			return reply(201), nil
		case "/gone":
			return reply(410), nil
		case "/moved":
			response := reply(302)
			response.Header = http.Header{"Location": {"http://localhost/"}}
			return response, nil
		}
		return nil, errors.New("sem rede")
	})
	day := time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC)
	repo := &fakeRepo{}
	for _, path := range []string{"ok", "gone", "moved", "offline"} {
		repo.due = append(repo.due, "https://fcm.googleapis.com/"+path)
	}
	service := NewService(repo, push, fixedClock{day})
	service.now = func() time.Time { return time.Date(2026, 4, 15, 19, 5, 0, 0, time.FixedZone("BRT", -3*3600)) }
	sent, failed, err := service.SendDue(context.Background())
	if err != nil || sent != 1 || failed != 2 {
		t.Fatalf("esperava 1 envio e 2 falhas, recebeu %d, %d, %v", sent, failed, err)
	}
	if repo.hour != 22 || !repo.day.Equal(day) || len(repo.deleted) != 1 || !strings.HasSuffix(repo.deleted[0], "/gone") {
		t.Fatalf("estado inesperado: %+v", repo)
	}
}

func TestSubscriptionValidationAndDisabledServer(t *testing.T) {
	repo := &fakeRepo{}
	service := NewService(repo, testPush(t, nil), fixedClock{})
	ctx, endpoint := context.Background(), "https://web.push.apple.com/abc"
	for _, err := range []error{
		service.Subscribe(ctx, "", endpoint, 10),
		service.Subscribe(ctx, "key", endpoint, 24),
		service.Subscribe(ctx, "key", "https://example.com/", 10),
	} {
		if !errors.Is(err, ErrInvalidSubscription) {
			t.Fatal(err)
		}
	}
	if err := service.Subscribe(ctx, "key", endpoint, 22); err != nil || len(repo.saved) != 1 {
		t.Fatal(repo.saved, err)
	}

	push, err := NewWebPush("", "")
	if err != nil || push != nil {
		t.Fatal("sem chave não há lembrete", err)
	}
	off := NewService(repo, push, fixedClock{})
	if _, err := off.PublicKey(); !errors.Is(err, ErrDisabled) {
		t.Fatal(err)
	}
	if err := off.Subscribe(ctx, "key", endpoint, 22); !errors.Is(err, ErrDisabled) {
		t.Fatal(err)
	}
	if _, _, err := off.SendDue(ctx); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][2]string{{"não é base64", ""}, {"YWJj", ""}} {
		if _, err := NewWebPush(bad[0], bad[1]); err == nil {
			t.Fatal("chave inválida aceita", bad)
		}
	}
	if key, _ := GenerateKey(); key != "" {
		if _, err := NewWebPush(key, "geobingo"); err == nil {
			t.Fatal("contato inválido aceito")
		}
	}
}
