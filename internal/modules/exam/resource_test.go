package exam

import (
	"context"
	"examgo/internal/modules/bank"
	"examgo/internal/platform/config"
	"examgo/internal/platform/database"
	"examgo/internal/platform/domain"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func fixture(t *testing.T) *Resource {
	var cfg config.Config
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = filepath.Join(t.TempDir(), "test.db")
	db, e := database.Open(cfg)
	check(e)
	pool, e := db.DB()
	check(e)
	t.Cleanup(func() { pool.Close() })
	check(db.AutoMigrate(&Config{}, &Attempt{}, &bank.Question{}, &bank.Paper{}))
	return &Resource{ctx: context.Background(), repo: NewRepository(db)}
}
func TestDeadlineAndSnapshot(t *testing.T) {
	a := fixture(t)
	db := a.repo.db
	q := bank.Question{Kind: "填空题", Answer: "break"}
	check(db.Create(&q).Error)
	p := bank.Paper{IDs: []int{q.ID}, Minutes: 1, Published: true, End: now() + 600}
	check(db.Create(&p).Error)
	ctx := domain.With(a.ctx, domain.Scope{ActorID: 2})
	_, e := a.Start(ctx, &StartRequest{ID: p.ID})
	check(e)
	var r Attempt
	check(db.Last(&r).Error)
	check(db.Model(&q).Update("answer", "changed").Error)
	r.Answers[0] = " BREAK "
	r.Deadline = now() - 1
	check(db.Save(&r).Error)
	check(a.expire(ctx))
	var got Attempt
	check(db.Last(&got).Error)
	if got.Finish != r.Deadline || got.Score != 100 || got.Pending {
		t.Fatal("deadline or answer snapshot incorrect")
	}
}
func TestAIReview(t *testing.T) {
	a := fixture(t)
	for _, score := range []int{120, 75} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer mock" {
				t.Error("invalid request")
			}
			fmt.Fprintf(w, `{"choices":[{"message":{"content":"{\"score\":%d,\"feedback\":\"评语\"}"}}]}`, score)
		}))
		check(a.repo.db.Save(&Config{ID: 1, Enabled: true, URL: srv.URL + "/v1", Secret: "mock", Model: "test"}).Error)
		r := Attempt{UID: 2, Questions: []bank.Question{{Kind: "问答题"}}, Answers: []string{"答"}}
		Grade(&r, now())
		check(a.repo.db.Create(&r).Error)
		a.review(r.ID)
		srv.Close()
		var got Attempt
		check(a.repo.db.Last(&got).Error)
		if score > 100 {
			if !got.Pending || !strings.Contains(got.Feedback[0], "失败") {
				t.Fatal(got)
			}
		} else if got.Pending || got.Score != 75 || !strings.Contains(got.Feedback[0], "评语") {
			t.Fatal(got)
		}
	}
}

func TestHTTPConfiguration(t *testing.T) {
	a := fixture(t)
	ctx := domain.With(a.ctx, domain.Scope{ActorID: 1, Admin: true})
	check(a.repo.db.Create(&Config{URL: "https://example.com/v1", Secret: "previous"}).Error)
	req := &ConfigRequest{Config: ConfigSimple{URL: "http://example.com/v1/", Model: "local", Enabled: true}}
	if _, err := a.Configure(ctx, req); err == nil {
		t.Fatal("reused existing secret over HTTP")
	}
	req.Key = "local-key"
	_, err := a.Configure(ctx, req)
	check(err)
	req.Key = ""
	_, err = a.Configure(ctx, req)
	check(err)
	var got Config
	check(a.repo.db.First(&got).Error)
	if got.URL != "http://example.com/v1" || got.Secret != "local-key" {
		t.Fatal("HTTP configuration not retained")
	}
	req.Config.NoKey = true
	_, err = a.Configure(ctx, req)
	check(err)
	check(a.repo.db.First(&got).Error)
	if got.Secret != "" || !got.NoKey {
		t.Fatal("anonymous service kept key")
	}
}
