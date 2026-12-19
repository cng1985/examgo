package app

import (
	"bytes"
	"context"
	"encoding/json"
	"examgo/internal/modules/account"
	"examgo/internal/modules/bank"
	"examgo/internal/modules/exam"
	"examgo/internal/platform/config"
	"examgo/internal/platform/database"
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func fixture(t *testing.T, driver, dsn string) config.Config {
	t.Helper()
	for _, k := range []string{"APP_PROFILE", "APP_CONFIG_DIR", "GITGO_DB_DRIVER", "GITGO_DB_CONFIG", "GITGO_DB_DSN", "GITGO_DB_PASSWORD", "DB_DRIVER", "DB_DSN", "DB_PATH", "APP_AUTO_MIGRATE"} {
		t.Setenv(k, "")
	}
	t.Setenv("DB_DRIVER", driver)
	t.Setenv("DB_DSN", dsn)
	t.Setenv("EXAM_DEMO", "1")
	cfg, e := config.Load([]string{"--base-dir", "../..", "--data-dir", t.TempDir(), "--addr", "127.0.0.1:0"})
	check(t, e)
	return cfg
}
func TestDatabaseRoundTrip(t *testing.T) {
	for _, tc := range []struct{ driver, key string }{{"sqlite", ""}, {"mysql", "TEST_MYSQL_DSN"}, {"pgsql", "TEST_POSTGRES_DSN"}, {"sqlserver", "TEST_SQLSERVER_DSN"}} {
		t.Run(tc.driver, func(t *testing.T) {
			dsn := os.Getenv(tc.key)
			if tc.key != "" && dsn == "" {
				t.Skip("set " + tc.key + " to run")
			}
			cfg := fixture(t, tc.driver, dsn)
			db, e := database.Open(cfg)
			check(t, e)
			pool, e := db.DB()
			check(t, e)
			defer pool.Close()
			tables, e := db.Migrator().GetTables()
			check(t, e)
			if len(tables) > 0 {
				t.Fatal("requires empty database")
			}
			check(t, pool.Close())
			var handler *gin.Engine
			var store *gorm.DB
			app := fx.New(fx.NopLogger, fx.Supply(cfg), Module, fx.Populate(&handler, &store))
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			check(t, app.Start(ctx))
			stopped := false
			defer func() {
				if !stopped {
					app.Stop(context.Background())
				}
			}()
			cookies := map[string]*http.Cookie{}
			post := func(prefix, op string, in any, want int) json.RawMessage {
				t.Helper()
				b, e := json.Marshal(in)
				check(t, e)
				req := httptest.NewRequest("POST", "/api/"+prefix+op, bytes.NewReader(b))
				req.Header.Set("Content-Type", "application/json")
				if k := cookies[prefix]; k != nil {
					req.AddCookie(k)
				}
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, req)
				var body struct {
					Code int
					Msg  string
					Data json.RawMessage
				}
				if w.Code != 200 {
					t.Fatal(op, w.Code)
				}
				check(t, json.Unmarshal(w.Body.Bytes(), &body))
				if body.Code != want {
					t.Fatal(op, body.Code, body.Msg)
				}
				if op == "login" {
					cookies[prefix] = w.Result().Cookies()[0]
				}
				return body.Data
			}
			for path, status := range map[string]int{"/exams": 200, "/admin/students": 200, "/health/live": 200, "/health/ready": 200, "/api/unknown": 404, "/admin/assets/missing.js": 404, "/web-admin/": 302} {
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
				if w.Code != status {
					t.Fatal(path, w.Code)
				}
			}
			const admin = "admin/"
			post("", "state", nil, 401)
			post("", "login", map[string]string{"Login": "student", "Password": "student123"}, 200)
			post(admin, "deletePaper", nil, 401)
			post("", "practice", map[string]int{"ID": 1}, 400)
			post(admin, "login", map[string]string{"Login": "admin", "Password": "admin123"}, 200)
			for _, name := range []string{"paper", "question", "user", "mark"} {
				var rows []json.RawMessage
				check(t, json.Unmarshal(post(admin, name+"/search", map[string]int{"page": 1, "page_size": 1}, 200), &rows))
				if len(rows) != 1 {
					t.Fatal("expected one row", name)
				}
			}
			post(admin, "user/search", map[string]int{"page": 1, "page_size": 101}, 400)
			post(admin, "user", account.StudentRequest{User: account.StudentSimple{ID: 1, Login: "malicious", Name: "blocked"}}, 400)
			p := bank.PaperRequest{Paper: bank.PaperSimple{Title: "跨库测试 📚", Minutes: 30, Begin: now() - 60, End: now() + 3600, Published: true}, Counts: map[string]int{"选择题": 1, "填空题": 1, "判断题": 1, "问答题": 1}}
			var id bank.BankResponse
			check(t, json.Unmarshal(post(admin, "paper", p, 200), &id))
			post("", "start", id, 200)
			post("", "start", id, 400)
			var state struct{ Records []exam.Attempt }
			check(t, json.Unmarshal(post("", "state", nil, 200), &state))
			a := state.Records[0]
			if a.Finish != 0 || len(a.Questions) != 4 || a.Questions[0].Answer != "" {
				t.Fatal("invalid snapshot or answer leak")
			}
			var r exam.Attempt
			check(t, store.Last(&r).Error)
			for i, q := range r.Questions {
				r.Answers[i] = q.Answer
			}
			post("", "save", exam.AnswerRequest{ID: r.ID, Answers: r.Answers}, 200)
			post("", "submit", exam.AnswerRequest{ID: r.ID, Answers: r.Answers}, 200)
			var pending exam.Attempt
			check(t, store.First(&pending, r.ID).Error)
			if pending.Score != 75 || !pending.Pending {
				t.Fatal("incorrect partial score")
			}
			post(admin, "mark", exam.MarkRequest{ID: r.ID, Marks: []int{100, 100, 100, 80}}, 200)
			var sub bank.BankResponse
			check(t, json.Unmarshal(post(admin, "subject", bank.SubjectRequest{Name: "物理测试"}, 200), &sub))
			batch := bank.ImportRequest{Questions: []bank.QuestionSimple{{Kind: "判断题", Title: "速度是矢量", Answer: "正确", Subject: "物理测试"}}}
			post(admin, "question/import", batch, 200)
			post(admin, "question/import", batch, 400)
			post(admin, "subject", bank.SubjectRequest{ID: sub.ID, Name: "力学测试"}, 200)
			post(admin, "deleteSubject", sub, 400)
			var summary struct{ Subjects []bank.SubjectSimple }
			check(t, json.Unmarshal(post(admin, "state", nil, 200), &summary))
			last := summary.Subjects[len(summary.Subjects)-1]
			if last.Name != "力学测试" || last.Count != 1 {
				t.Fatal("unexpected subject summary", last)
			}
			check(t, app.Stop(ctx))
			stopped = true
			reopened, e := database.Open(cfg)
			check(t, e)
			conn, e := reopened.DB()
			check(t, e)
			defer conn.Close()
			check(t, Bootstrap(cfg, reopened))
			var got exam.Attempt
			check(t, reopened.First(&got, r.ID).Error)
			if got.Title != p.Paper.Title || got.Score != 95 || got.Pending || len(got.Answers) != 4 || got.Answers[3] != r.Answers[3] || got.Feedback[3] != "人工评分" {
				t.Fatal("incorrect persisted result")
			}
			var count int64
			check(t, reopened.Model(&account.User{}).Count(&count).Error)
			if count != 2 {
				t.Fatal("duplicate users")
			}
		})
	}
}
func TestConfig(t *testing.T) {
	c := fixture(t, "sqlite", "")
	if !filepath.IsAbs(c.Database.SQLite.Path) {
		t.Fatal("relative database")
	}
	for _, args := range [][]string{{"--profile", "bad"}, {"--profile", "pro"}, {"--config-dir", t.TempDir()}} {
		if _, e := config.Load(append([]string{"--base-dir", "../.."}, args...)); e == nil {
			t.Fatal("unsafe config accepted", args)
		}
	}
}

func TestConfigOverrides(t *testing.T) {
	fixture(t, "sqlite", "")
	t.Setenv("EXAM_DEMO", "")
	t.Setenv("APP_SERVER_PORT", "8111")
	args := []string{"--base-dir", "../..", "--profile", "pro"}
	cfg, e := config.Load(args)
	check(t, e)
	if cfg.Migration.Auto || cfg.Server.Addr != "127.0.0.1:8111" {
		t.Fatal("profile override failed")
	}
	t.Setenv("GITGO_DB_DRIVER", "mysql")
	if _, e = config.Load(args); e == nil {
		t.Fatal("missing database credentials accepted")
	}
	t.Setenv("GITGO_DB_DRIVER", "unsupported")
	if _, e = config.Load(args); e == nil {
		t.Fatal("unknown driver accepted")
	}
}
