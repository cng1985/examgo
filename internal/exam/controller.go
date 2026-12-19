package exam

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
	"time"
)

type Input struct {
	ID                           int
	Login, Password, Answer, Key string
	Answers                      []string
	Marks                        []int
	Question                     Question
	Paper                        Paper
	User                         User
	Config                       Config
	Counts                       map[string]int
	Subject                      string
}

func (a *App) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	g := gin.New()
	g.Use(gin.CustomRecovery(func(c *gin.Context, _ any) { c.JSON(500, gin.H{"error": "操作失败，请检查数据"}) }))
	g.GET("/", func(c *gin.Context) { c.File("web/dist/index.html") })
	g.Static("/assets", "web/dist/assets")
	g.StaticFile("/books.png", "web/dist/books.png")
	g.GET("/web-admin", func(c *gin.Context) { c.Redirect(302, "/web-admin/") })
	g.Static("/web-admin/", "web-admin/dist")
	g.POST("/api/:action", a.handle)
	return g
}
func fail(c *gin.Context, msg string) { c.JSON(400, gin.H{"error": msg}) }
func (a *App) handle(c *gin.Context) {
	if !strings.HasPrefix(c.GetHeader("Content-Type"), "application/json") {
		fail(c, "请求格式错误")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var x Input
	if c.ShouldBindJSON(&x) != nil {
		fail(c, "参数错误")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.expire()
	op := c.Param("action")
	db := a.db
	admin := c.GetHeader("X-Portal") == "admin"
	cookie := "exam"
	if admin {
		cookie = "exam_admin"
	}
	token, _ := c.Cookie(cookie)
	s := a.sessions[token]
	var u User
	if op == "logout" {
		delete(a.sessions, token)
		c.JSON(200, gin.H{})
		return
	}
	if op == "login" {
		if db.Where("login=?", x.Login).Take(&u).Error != nil || u.Admin != admin || u.Disabled || bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(x.Password)) != nil {
			fail(c, "账号或密码有误，或账号已停用")
			return
		}
		b := make([]byte, 32)
		_, e := rand.Read(b)
		check(e)
		delete(a.sessions, token)
		token = hex.EncodeToString(b)
		a.sessions[token] = session{u.ID, time.Now().Add(24 * time.Hour)}
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie(cookie, token, 86400, "/", "", c.Request.TLS != nil, true)
	} else if s.uid == 0 || time.Now().After(s.expires) || db.First(&u, s.uid).Error != nil || u.Admin != admin || u.Disabled {
		c.JSON(401, gin.H{"demo": a.demo})
		return
	}
	if op == "state" || op == "login" {
		out := gin.H{"me": u, "demo": a.demo}
		if u.Admin {
			out["users"] = all[User](db.Where("admin=false"))
			out["questions"] = all[Question](db)
			out["papers"] = all[Paper](db)
			out["records"] = all[Attempt](db.Where("finish>0").Order("finish desc"))
			var cfg Config
			check(db.First(&cfg).Error)
			out["config"] = cfg
			out["hasKey"] = cfg.Secret != ""
		} else {
			out["papers"] = all[Paper](db.Where("published=true"))
			out["practice"] = all[Practice](db.Where("uid=?", u.ID))
			qs := all[Question](db.Where("study=true"))
			for i := range qs {
				qs[i].Answer = ""
				qs[i].Explain = ""
			}
			out["questions"] = qs
			rs := all[Attempt](db.Where("uid=?", u.ID).Order("id desc"))
			for i, r := range rs {
				if r.Finish == 0 {
					for j := range r.Questions {
						rs[i].Questions[j].Answer = ""
						rs[i].Questions[j].Explain = ""
					}
				}
			}
			out["records"] = rs
		}
		out["now"] = now()
		c.JSON(200, out)
		return
	}
	if u.Admin {
		if msg := a.manage(op, x); msg != "" {
			fail(c, msg)
			return
		}
	} else {
		switch op {
		case "start":
			if msg := a.start(u.ID, x.ID); msg != "" {
				fail(c, msg)
				return
			}
		case "save", "submit":
			var r Attempt
			if db.Where("id=? and uid=?", x.ID, u.ID).Take(&r).Error != nil || len(r.Answers) != len(x.Answers) {
				fail(c, "答卷无效")
				return
			}
			if r.Finish == 0 && now() < r.Deadline {
				r.Answers = x.Answers
				if op == "submit" {
					a.finish(&r, now())
				} else {
					check(db.Save(&r).Error)
				}
			}
		case "practice":
			var q Question
			if x.ID <= 0 || db.Where("study=true").First(&q, x.ID).Error != nil {
				fail(c, "未开放练习")
				return
			}
			ok := same(x.Answer, q.Answer)
			check(db.Create(&Practice{UID: u.ID, QID: q.ID, At: now(), Correct: ok}).Error)
			c.JSON(200, gin.H{"correct": ok, "answer": q.Answer, "explain": q.Explain})
			return
		default:
			fail(c, "无权操作")
			return
		}
	}
	c.JSON(200, gin.H{})
}
