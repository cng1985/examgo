package exam

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) *App {
	t.Helper()
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "test.db"))
	t.Setenv("EXAM_DEMO", "1")
	a, e := Open()
	if e != nil {
		t.Fatal(e)
	}
	db, _ := a.db.DB()
	t.Cleanup(func() { db.Close() })
	return a
}
func TestDeadlineAndSnapshot(t *testing.T) {
	a := fixture(t)
	if msg := a.start(2, 1); msg != "" {
		t.Fatal(msg)
	}
	if a.start(2, 1) == "" {
		t.Fatal("duplicate attempt")
	}
	var r Attempt
	check(a.db.Last(&r).Error)
	check(a.db.Model(&Question{}).Where("id=?", r.Questions[0].ID).Update("answer", "changed").Error)
	r.Answers[0] = "布尔型"
	r.Answers[1] = " BREAK "
	r.Deadline = now() - 1
	check(a.db.Save(&r).Error)
	a.expire()
	var final Attempt
	check(a.db.Last(&final).Error)
	if final.Finish != r.Deadline || final.Score != 40 || final.Pending {
		t.Fatalf("invalid result %+v", final)
	}
}
func TestStudentBoundary(t *testing.T) {
	a := fixture(t)
	g := a.Router()
	var cookie *http.Cookie
	post := func(op, body string, status int) string {
		r := httptest.NewRequest("POST", "/api/"+op, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		g.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(op, w.Code, w.Body.String())
		}
		if op == "login" {
			cookie = w.Result().Cookies()[0]
		}
		return w.Body.String()
	}
	post("state", "{}", 401)
	post("login", `{"Login":"student","Password":"student123"}`, 200)
	post("deletePaper", `{"ID":1}`, 400)
	post("practice", `{"ID":1}`, 400)
	post("start", `{"ID":1}`, 200)
	var body struct{ Records []Attempt }
	check(json.Unmarshal([]byte(post("state", "{}", 200)), &body))
	r := body.Records[0]
	if r.Finish != 0 || r.Questions[0].Answer != "" {
		t.Fatal("answer leak")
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
		check(a.db.Save(&Config{ID: 1, Enabled: true, URL: srv.URL + "/v1", Secret: "mock", Model: "test"}).Error)
		r := Attempt{UID: 2, Questions: []Question{{Kind: "问答题"}}, Answers: []string{"答"}}
		grade(&r, now())
		check(a.db.Create(&r).Error)
		a.review(r.ID)
		srv.Close()
		var got Attempt
		check(a.db.Last(&got).Error)
		if score > 100 {
			if !got.Pending || !strings.Contains(got.Feedback[0], "失败") {
				t.Fatal(got)
			}
		} else if got.Pending || got.Score != 75 || !strings.Contains(got.Feedback[0], "评语") {
			t.Fatal(got)
		}
	}
}
