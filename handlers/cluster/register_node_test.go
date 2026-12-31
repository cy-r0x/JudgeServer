package cluster

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/judgenot0/judge-backend/config"
	"github.com/judgenot0/judge-backend/middlewares"
)

const testKey = "test-key"

func newTestServer() http.Handler {
	mux := http.NewServeMux()
	mw := middlewares.NewMiddlewares(&config.Config{EngineKey: testKey})
	NewHandler().RegisterRoutes(mux, middlewares.NewManager(), mw)
	return mux
}

func sign(body, timestamp, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("register_node\n" + timestamp + "\n" + body))
	return hex.EncodeToString(mac.Sum(nil))
}

func register(srv http.Handler, body, timestamp, signature string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/register_node", strings.NewReader(body))
	req.Header.Set("X-Engine-Timestamp", timestamp)
	req.Header.Set("Authorization", "Bearer "+signature)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func registerSigned(srv http.Handler, body string) *httptest.ResponseRecorder {
	now := strconv.FormatInt(time.Now().Unix(), 10)
	return register(srv, body, now, sign(body, now, testKey))
}

func nodeCount(t *testing.T, srv http.Handler) int {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/get_nodes", nil))
	var res struct{ Data []Node }
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	return len(res.Data)
}

func TestRegisterNodeNeedsEngineSignature(t *testing.T) {
	srv := newTestServer()
	body := `{"targets":["10.0.0.1:8080"]}`
	now := strconv.FormatInt(time.Now().Unix(), 10)
	old := strconv.FormatInt(time.Now().Add(-6*time.Minute).Unix(), 10)
	future := strconv.FormatInt(time.Now().Add(6*time.Minute).Unix(), 10)

	refused := map[string][3]string{
		"no signature":      {body, now, ""},
		"no timestamp":      {body, "", sign(body, "", testKey)},
		"wrong key":         {body, now, sign(body, now, "other-key")},
		"other body":        {`{"targets":["10.0.0.9:8080"]}`, now, sign(body, now, testKey)},
		"other timestamp":   {body, now, sign(body, old, testKey)},
		"too old":           {body, old, sign(body, old, testKey)},
		"too far in future": {body, future, sign(body, future, testKey)},
	}
	for name, c := range refused {
		if rec := register(srv, c[0], c[1], c[2]); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d, want 401", name, rec.Code)
		}
	}
	if n := nodeCount(t, srv); n != 0 {
		t.Fatalf("refused requests registered %d nodes", n)
	}

	if rec := registerSigned(srv, body); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"node":"node_1"`) {
		t.Fatalf("signed request: got %d %s", rec.Code, rec.Body)
	}
}

func TestRegisterNodeKeepsNameAndRefusesEmptyTargets(t *testing.T) {
	srv := newTestServer()
	registerSigned(srv, `{"targets":["10.0.0.1:8080"]}`)
	registerSigned(srv, `{"targets":["10.0.0.2:8080"]}`)
	if rec := registerSigned(srv, `{"targets":["10.0.0.1:8080"]}`); !strings.Contains(rec.Body.String(), `"node":"node_1"`) {
		t.Errorf("a node that registers again lost its name: %s", rec.Body)
	}
	for _, body := range []string{`{}`, `{"targets":[]}`, `{"targets":[""]}`, `not json`} {
		if rec := registerSigned(srv, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", body, rec.Code)
		}
	}
	if rec := registerSigned(srv, `{"targets":["`+strings.Repeat("a", 11*1024)+`"]}`); rec.Code != http.StatusBadRequest {
		t.Errorf("huge body: got %d, want 400", rec.Code)
	}
	if n := nodeCount(t, srv); n != 2 {
		t.Errorf("got %d nodes, want 2", n)
	}
}

// Run with -race. Before the lock, this ended the whole process.
func TestRegisterNodeManyAtOnce(t *testing.T) {
	srv := newTestServer()
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Go(func() {
			registerSigned(srv, fmt.Sprintf(`{"targets":["10.0.0.%d:8080"]}`, i%100))
			srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/get_nodes", nil))
		})
	}
	wg.Wait()
	if n := nodeCount(t, srv); n != 100 {
		t.Errorf("got %d nodes, want 100", n)
	}
}

// The same example is in the engine's cmd/register_node_test.go. If one side
// changes how it signs, one of the two tests fails.
func TestSignatureMatchesEngine(t *testing.T) {
	got := sign(`{"targets":["10.0.0.1:8080"]}`, "1700000000", testKey)
	if want := "b90581f9dc0b151e54c8beeaf62c8118f298cb2b45d2f7f4997d38a5df88e86a"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
