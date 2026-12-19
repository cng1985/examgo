package app

import (
	"examgo/internal/modules/account"
	"examgo/internal/modules/bank"
	"examgo/internal/modules/exam"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"strings"
	"time"
)

func now() int64 { return time.Now().Unix() }
func seed(db *gorm.DB) error {
	h, e := bcrypt.GenerateFromPassword([]byte("student123"), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	u := account.User{Name: "林同学", Login: "student", Class: "计算机 1 班", Hash: string(h)}
	if e = db.Create(&u).Error; e != nil {
		return e
	}
	subjects := []string{"程序设计基础", "数据库原理", "计算机网络", "数据结构"}
	data := [][]string{
		{"以下哪种类型表示真或假？|布尔型|整数|布尔型|字符串|浮点数", "循环中跳出当前循环的关键字是 ____。|break", "递归函数需要设置终止条件。|正确", "简述函数的作用。|封装可复用的逻辑，降低重复并方便维护。", "哪种结构可以重复执行语句？|循环|顺序|选择|循环|注释"},
		{"用于查询数据的 SQL 关键字是？|SELECT|DELETE|INSERT|SELECT|UPDATE", "SQL 中用于排序的子句是 ____。|ORDER BY", "主键的值可以为空。|错误", "简述数据库索引的作用。|加快数据检索，但会占用空间并增加写入成本。", "下列哪种是关系型数据库？|SQLite|Redis|SQLite|MongoDB|Neo4j"},
		{"HTTPS 默认端口是？|443|80|22|443|53", "把域名解析成 IP 地址的系统简称 ____。|DNS", "TCP 提供可靠的有序字节流。|正确", "简述路由器的作用。|根据路由表在不同网络之间转发数据包。", "IPv4 地址有多少位？|32|8|16|32|64"},
		{"先进先出的结构是？|队列|栈|队列|树|图", "后进先出的结构叫作 ____。|栈", "二分查找通常要求数据有序。|正确", "简述链表的特点。|节点通过指针连接，存储空间无需连续。", "数组按下标访问的时间复杂度是？|O(1)|O(n)|O(1)|O(n²)|O(log n)"}}
	for i, rows := range data {
		p := bank.Paper{Title: subjects[i] + []string{"期末考试", "单元测试", "章节测验", "基础测试"}[i], Minutes: []int{90, 60, 45, 60}[i], Published: true, Begin: now() - 86400, End: now() + int64(i+2)*86400}
		for j, row := range rows {
			v := strings.Split(row, "|")
			q := bank.Question{Subject: subjects[i], Kind: []string{"选择题", "填空题", "判断题", "问答题", "选择题"}[j], Title: v[0], Answer: v[1], Options: v[2:]}
			if e = db.Create(&q).Error; e != nil {
				return e
			}
			p.IDs = append(p.IDs, q.ID)
		}
		if i == 3 {
			p.Begin = now() + 86400
		}
		if e = db.Create(&p).Error; e != nil {
			return e
		}
	}
	for i, row := range []string{"哪个是整数？|42|3.14|42|true|hello", "SQL 中用于过滤行的关键字是 ____。|WHERE", "HTTP 是应用层协议。|正确", "请说明二叉树的基本特征。|每个节点最多有两个子节点，分为左子节点和右子节点。"} {
		v := strings.Split(row, "|")
		q := bank.Question{Study: true, Subject: subjects[i], Kind: []string{"选择题", "填空题", "判断题", "问答题"}[i], Title: v[0], Answer: v[1], Options: v[2:]}
		if e = db.Create(&q).Error; e != nil {
			return e
		}
	}
	var qs []bank.Question
	if e = db.Where("study=?", true).Order("id").Find(&qs).Error; e != nil {
		return e
	}
	for i := 1; i <= 28; i++ {
		if e = db.Create(&exam.Practice{UID: u.ID, QID: qs[i%len(qs)].ID, At: now() - int64((i-1)%12)*86400, Correct: i%6 != 0}).Error; e != nil {
			return e
		}
	}
	for i := 1; i <= 6; i++ {
		t := now() - int64(i)*86400
		q := qs[i%len(qs)]
		ans := q.Answer
		if i == 2 {
			ans = "错误"
		}
		r := exam.Attempt{UID: u.ID, Title: q.Subject + "随堂小测 " + string(rune('A'+i-1)), Questions: []bank.Question{q}, Answers: []string{ans}, Start: t - 180, Deadline: t + 600}
		exam.Grade(&r, t)
		if r.Pending {
			r.Marks[0] = 90
			exam.Sum(&r)
		}
		if e = db.Create(&r).Error; e != nil {
			return e
		}
	}
	return nil
}
