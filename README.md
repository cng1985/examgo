# ExamGo 在线考试

后端采用 Go、Gin、Fx、GORM 和 go-common v0.4.0。学生端与管理端分别使用 Vue 3 单文件组件、Vue Router 和 Vite。管理端使用 Element Plus 中文组件库，按需加载组件和样式。构建结果嵌入同一 Go 程序。详见 [工程结构和接口](docs/architecture.md) 与 [升级说明](migrations/README.md)。

## 本地演示

需要 Go 1.27+、Node.js 22.12+、npm。在项目根目录运行：

```sh
npm ci
npm run build
npm run demo
```

默认监听 127.0.0.1:8080。学生端路径为 /，管理端路径为 /admin/，原 /web-admin/ 会重定向到 /admin/。学生端演示模式首次访问自动登录，可点击头像退出或切换到管理端。两端使用独立会话，可在同一个浏览器中分别登录。

| 入口 | 演示账号 | 演示密码 |
| --- | --- | --- |
| 学生端 | student | student123 |
| 管理端 | admin | admin123 |

演示库 data/demo.db 首次创建时预置考试、学习记录与成绩。试卷开放时间以初始化时间为基准，过期后可在管理端调整。演示密码公开，仅限本地试用，请勿填写真实个人信息或真实密钥。

## 使用独立数据

先完成前端构建。关闭演示服务，确保未设置 EXAM_DEMO。首次启动通过环境安全注入 ADMIN_PASSWORD（8 至 72 字节），运行 npm start。默认新建 data/examgo.db，初始账号为 admin。密码仅在首次建库时生效，后续通过数据库中的 bcrypt 哈希验证。可选 ADDR 设置监听地址，DB_PATH 设置数据库路径。请使用独立的数据库文件，不要与演示模式混用。

1. 在学生管理中新增账号、设置班级与初始密码。可编辑资料、重置密码和停用账号。停用和重置密码会注销该学生的会话。
2. 在题库管理中创建选择题（单选）、判断题、填空题（单空）和问答题。标为练习的题目可在学生端反复练习、查看答案与解析，不参与考试抽题。
3. 在试卷管理中手选试题，或按科目与四种题型数量随机无重复抽取。保存后题目固定，发布后所有学生可见。每张试卷每人一次。修改题目或试卷不会影响已开始的答卷。
4. 系统按服务器时间限制考试，取开放截止时间与个人限时中的较早值。刷新后可选择继续考试，断网时仅保留服务器已收到的答案。服务重启需重新登录，逾期答卷会在恢复时结算。
5. 选择题、判断题和填空题按去除首尾空白并忽略大小写后的字符串匹配，空答计零分。问答题可人工或 AI 评分。每题按百分制计分，等权平均后四舍五入。待阅题暂按零分显示，未完成阅卷的考试不计入平均分。管理员可在阅卷中心修改分数。学生在我的成绩中查看明细与参考答案。

## 数据库配置

通过启动进程的环境变量配置数据库。默认沿用 SQLite 的 DB_PATH，未指定路径时正式库为 data/examgo.db，演示库为 data/demo.db。使用外部数据库时，先创建独立的空库和有建表、修改表、创建索引及读写权限的账号。MySQL 库使用 utf8mb4，PostgreSQL 使用 UTF8。默认启动时自动建表和更新表结构，pro 配置默认关闭自动迁移，不创建数据库，也不自动搬迁其他数据库中的数据。

| DB_DRIVER | DB_DSN 格式示例 |
| --- | --- |
| sqlite（默认） | 无需设置，文件路径由 DB_PATH 指定 |
| mysql | `examgo:PASSWORD@tcp(127.0.0.1:3306)/examgo?charset=utf8mb4&parseTime=true&timeout=5s` |
| postgres（也接受 pgsql、postgresql） | `postgres://examgo:PASSWORD@127.0.0.1:5432/examgo?sslmode=disable&connect_timeout=5` |

示例仅供本机开发。通过密钥管理系统注入实际 DB_DSN 和首次启动所需的 ADMIN_PASSWORD，设置 DB_DRIVER 后运行 npm start。PostgreSQL URL 中的特殊字符需百分号编码。远程连接请验证服务端证书（MySQL 使用 tls=true，PostgreSQL 使用 sslmode=verify-full 并配置受信任的 CA）。缺少外部数据库连接串或驱动名称无效时，启动会失败。

**注意** 外部数据库模式下 DB_PATH 不生效，npm run demo 也会连接 DB_DSN 指向的库。请为演示单独指定空库，避免在正式库中创建公开演示账号。切换数据库前备份原库。应用仍只支持单实例运行。

### 测试数据库

默认测试只使用临时 SQLite 文件。可为 TEST_MYSQL_DSN、TEST_POSTGRES_DSN 和 TEST_SQLSERVER_DSN 分别指定一次性空测试库，再运行 `go test -tags nomsgpack -count=1 -v ./...`。集成测试会写入演示数据并重新连接验证成绩，结束后保留测试表。下次运行请使用新的空库。测试不读取业务库连接串来执行写操作。

## 学科管理与 AI 出题

在管理端「题库管理 → 学科管理」新增学科、改名或删除空学科。改名同步更新当前题库，历史答卷保留原始快照。可按学科、题型和关键词筛选题目。

在「AI 配置」填写 Go 服务端可访问的 OpenAI 兼容基础地址，例如 `https://api.openai.com/v1` 或 `http://127.0.0.1:11434/v1`。服务端追加 `/chat/completions`，模型需支持 JSON Object 输出。在容器中，127.0.0.1 指向容器自身。HTTP 会明文传输密钥和请求内容，仅限可信网络。填写模型和 API Key，或勾选「免密服务」清除旧密钥并省略 Authorization。更换地址后需重新填写密钥。

在「题库管理 → AI 智能出题」选择学科、难度、练习或考试用途，输入知识点或材料，指定四种题型的数量，每批 1–10 题。模型会收到这些出题要求。逐题核对并编辑题干、选项、答案和解析，勾选后确认入库。同学科重名题干会导致整批回滚，修改或取消勾选后可以重试。

## AI 阅卷

出题无需开启自动阅卷。开启后，问答题阅卷会向模型发送题干、参考答案与作答。接口超时、异常或分数超出 0–100 时保持待阅状态，可手工重试 AI 或直接人工评分。AI 请求异步执行，请稍后刷新阅卷中心。建议人工复核。

密钥不返回前端，当前以明文保存在所选数据库中。限制文件和备份访问。上线前应接入密钥管理、HTTPS 和审计，并按并发规模压测。当前版本仅适合单实例，进程内会话有效期 8 小时，重启后失效。未提供防作弊监考或分布式任务队列。

## 开发与验证

先运行 npm ci，再运行 npm run build。两端分别使用本目录的 package-lock.json，Go 编译及测试需要两端 dist 目录。前端开发可分别执行 npm run dev --prefix web 与 npm run dev --prefix web-admin，开发服务器将 /api 转发到 8080 端口。前端更改后重新构建并重新编译 Go，运行中的嵌入文件不会自动改变。

Linux 和 macOS 可使用上文的 Bash 脚本。Windows 下完成 npm 构建后，使用 PowerShell 执行以下命令启动演示。

```powershell
$env:EXAM_DEMO = '1'
go run -tags nomsgpack ./cmd/server
```

```sh
go test -tags nomsgpack ./...
go vet -tags nomsgpack ./...
go build -tags nomsgpack -o examgo ./cmd/server
./examgo --version
```

AI 测试使用本地模拟服务，不消耗模型配额。三库测试覆盖 SQLite、MySQL 8.4、PostgreSQL 17。SQL Server 仅接入驱动，需设置 TEST_SQLSERVER_DSN 另行验证。

## 运行和发布

- 配置按 configs/application.yaml、指定 profile 文件、环境变量、命令行的顺序加载。支持 --base-dir、--config-dir、--data-dir、--profile 和 --addr。对应 APP_BASE_DIR、APP_CONFIG_DIR、APP_DATA_DIR、APP_PROFILE、ADDR。profile 可选 dev 或 pro。
- 数据库优先使用 GITGO_DB_DRIVER、GITGO_DB_DSN，兼容 DB_DRIVER、DB_DSN 和 DB_PATH。可用 GITGO_DB_CONFIG 指定 configs 目录内单独的文件名，文件用 database 作为根键。使用分项连接参数时通过 GITGO_DB_PASSWORD 提供密码。切换驱动前检查目标库。
- pro 配置拒绝演示模式，默认关闭自动迁移，使用 Secure 会话 Cookie，需在 HTTPS 后面部署。首次建库经备份与审核后设置 APP_AUTO_MIGRATE=true 和 ADMIN_PASSWORD，初始化后撤销临时变量。探针为 GET /health/live 和 GET /health/ready。
- Windows 打包入口为 scripts/build-platforms.cmd，调用同目录的 PowerShell 脚本。发布前提交配置模板并确认工作树干净。脚本仅打包 Git 中的模板。
- Linux 本地运行使用 sh scripts/examgo.sh start，可选 stop、restart、status、logs。发布包中使用 sh examgo.sh。安装 systemd 前先核对发布包和校验文件，创建仅 root 可读的 /etc/examgo.env，再以 root 身份执行 sh install-linux.sh。服务目录为 /opt/examgo，默认数据目录为 /var/lib/examgo。非默认监听地址需要指定 READY_URL。
