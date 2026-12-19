package bank

import (
	"context"
	"examgo/internal/platform/ai"
	"examgo/internal/platform/config"
	"examgo/internal/platform/database"
	"examgo/internal/platform/domain"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestGenerateAndImport(t *testing.T) {
	var cfg config.Config
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(db.AutoMigrate(&Subject{}, &Question{}, &ai.Config{}))
	must(db.Create(&Question{Title: "旧题", Subject: "数学"}).Error)
	must(BackfillSubjects(db))
	must(BackfillSubjects(db))
	var sub Subject
	must(db.First(&sub).Error)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request")
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, `{"Questions":[{"ID":9,"Kind":"判断题","Title":"1>0","Answer":"正确","Subject":"错误学科"}]}`)
	}))
	defer srv.Close()
	must(db.Create(&ai.Config{URL: srv.URL + "/v1", Model: "test", NoKey: true}).Error)
	res := NewResource(NewRepository(db))
	ctx := domain.With(context.Background(), domain.Scope{ActorID: 1, Admin: true})
	req := &GenerateRequest{Subject: sub.Name, Topic: "数字", Difficulty: "简单", Counts: map[string]int{"判断题": 1}, Study: true}
	if _, err = res.Generate(context.Background(), req); err == nil {
		t.Fatal("unauthorized")
	}
	preview, err := res.Generate(ctx, req)
	must(err)
	q := preview.Data.Questions[0]
	if q.ID != 0 || q.Subject != "数学" || !q.Study {
		t.Fatal(q)
	}
	req.Counts = map[string]int{"选择题": 1}
	if _, err = res.Generate(ctx, req); err == nil {
		t.Fatal("wrong kind")
	}
	dup := q
	dup.Title = "旧题"
	if _, err = res.Import(ctx, &ImportRequest{[]QuestionSimple{q, dup}}); err == nil {
		t.Fatal("duplicate accepted")
	}
	var n int64
	must(db.Model(&Question{}).Count(&n).Error)
	if n != 1 {
		t.Fatal("preview or failed import persisted")
	}
	_, err = res.Import(ctx, &ImportRequest{[]QuestionSimple{q}})
	must(err)
	_, err = res.Subject(ctx, &SubjectRequest{ID: sub.ID, Name: "代数"})
	must(err)
	must(db.Model(&Question{}).Where("subject=?", "代数").Count(&n).Error)
	if n != 2 {
		t.Fatal("rename missed questions")
	}
	if _, err = res.DeleteSubject(ctx, &DeleteRequest{ID: sub.ID}); err == nil {
		t.Fatal("nonempty subject deleted")
	}
}
