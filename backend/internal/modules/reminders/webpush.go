package reminders

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultSubject = "https://geobingo.earth"
	// A reminder delivered hours later would be about yesterday's board.
	messageTTL = "14400"
)

var errSubscriptionGone = errors.New("inscrição encerrada pelo navegador")

// Push services of the browsers we support. The server posts to an address sent
// by the client, so anything else is refused.
var pushHosts = []string{
	"fcm.googleapis.com",
	".push.services.mozilla.com",
	".notify.windows.com",
	".push.apple.com",
}

func validEndpoint(raw string) bool {
	if len(raw) > 1024 {
		return false
	}
	endpoint, err := url.Parse(raw)
	if err != nil || endpoint.Scheme != "https" || endpoint.User != nil || endpoint.Port() != "" || endpoint.Fragment != "" {
		return false
	}
	host := strings.ToLower(endpoint.Hostname())
	for _, allowed := range pushHosts {
		if host == allowed || (strings.HasPrefix(allowed, ".") && strings.HasSuffix(host, allowed)) {
			return true
		}
	}
	return false
}

// WebPush wakes up the service worker, which writes the notification itself. The
// message is empty, so there is nothing to encrypt; VAPID proves who sent it.
type WebPush struct {
	key     *ecdsa.PrivateKey
	public  string
	subject string
	client  *http.Client
	now     func() time.Time
}

// NewWebPush returns nil without a key, which turns reminders off.
func NewWebPush(privateKey, subject string) (*WebPush, error) {
	privateKey = strings.TrimSpace(privateKey)
	if privateKey == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(privateKey)
	if err != nil {
		return nil, fmt.Errorf("VAPID_PRIVATE_KEY inválida: %w", err)
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, fmt.Errorf("VAPID_PRIVATE_KEY inválida: %w", err)
	}
	public, err := key.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		subject = defaultSubject
	}
	if !strings.HasPrefix(subject, "https://") && !strings.HasPrefix(subject, "mailto:") {
		return nil, errors.New("VAPID_SUBJECT deve começar com https:// ou mailto:")
	}
	return &WebPush{
		key:     key,
		public:  base64.RawURLEncoding.EncodeToString(public),
		subject: subject,
		now:     time.Now,
		client: &http.Client{
			Timeout:       10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// GenerateKey creates the value of VAPID_PRIVATE_KEY.
func GenerateKey() (string, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", err
	}
	raw, err := key.Bytes()
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func (p *WebPush) PublicKey() string { return p.public }

func (p *WebPush) Send(ctx context.Context, endpoint string) error {
	if !validEndpoint(endpoint) {
		return errSubscriptionGone
	}
	token, err := p.token(endpoint)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, http.NoBody)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "vapid t="+token+", k="+p.public)
	request.Header.Set("TTL", messageTTL)
	request.Header.Set("Urgency", "normal")
	request.Header.Set("Topic", "daily")
	response, err := p.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode >= 200 && response.StatusCode < 300:
		return nil
	case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone:
		return errSubscriptionGone
	default:
		return fmt.Errorf("serviço de push respondeu %d", response.StatusCode)
	}
}

// token is the ES256 JWT required by RFC 8292.
func (p *WebPush) token(endpoint string) (string, error) {
	target, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{
		"aud": target.Scheme + "://" + target.Host,
		"exp": p.now().Add(12 * time.Hour).Unix(),
		"sub": p.subject,
	})
	if err != nil {
		return "", err
	}
	encode := base64.RawURLEncoding.EncodeToString
	unsigned := encode([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + encode(claims)
	digest := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, p.key, digest[:])
	if err != nil {
		return "", err
	}
	var signature [64]byte
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return unsigned + "." + encode(signature[:]), nil
}
