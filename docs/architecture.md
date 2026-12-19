# ExamGo 工程与接口

本项目参照 Go 项目结构与开发标准规范 v3.13。单实例运行，账号分学生、管理员两种身份，不引入虚构的商品、租户和小程序模块。

## 模块边界

- cmd/server 只调用 app.Run。internal/app 加载配置和日志、组装 Fx、限时初始化表和演示数据。连接池先注册关闭钩子，HTTP 最后开始监听。停止时依次撤销就绪并排空请求、停止考试计时与阅卷任务、关闭数据库。
- internal/platform 提供配置、数据库、日志、会话、Scope、Gin 中间件、路由、响应与生命周期。登录只接受对应端的账号。受保护路由从独立 Cookie 查找服务端身份，写入标准 context。
- internal/modules/account 负责账号与学生管理。bank 管理学科、习题、AI 出题和试卷。internal/platform/ai 为出题和阅卷提供共享模型客户端。exam 负责答卷、练习及评分。portal 聚合授权后的学习首页和管理端分页读模型。父级模块只组合 Fx 模块。实体留在 entity.go，接口模型在 domain.go，转换在 convert.go。Resource 编排校验和业务逻辑，Repository 执行 SQL 与事务。无需业务编排的只读分页直接使用类型化 Repository 查询。
- web 和 web-admin 独立维护入口、路由、布局、业务模块、Vite 配置和锁文件。ui 共享 Vue 组件、样式和网络请求实现。Go 用 embed.FS 嵌入构建结果，只为已声明的页面路径提供 SPA 入口，缺失资源和未知 API 不回退到 HTML。

## 协议变更

旧接口客户端需要与后端同步升级。普通接口统一 POST application/json，应用成功或失败都返回 HTTP 200。检查顶层整数 code 和字符串 msg，成功码为 200。普通结果读取 data，分页额外读取 total、page、page_size。401 表示会话失效，403 表示身份无权执行该动作。探针和静态文件使用 HTTP 状态码。

| 路由前缀 | 动作 | 使用范围 |
| --- | --- | --- |
| /api 和 /api/admin | info、login、logout、state | 对应端，state 需登录 |
| /api | start、save、submit、practice | 当前学生 |
| /api/admin | subject、deleteSubject、question/generate、question/import | 管理员，生成预览与批量入库分开执行 |
| /api/admin | paper、question、user、mark、config、ai、deletePaper、deleteQuestion | 管理员 |
| /api/admin | paper/search、question/search、user/search、mark/search | 管理员，page 从 1 开始，page_size 为 1–100，可选 keyword，question/search 另支持 subject 和 kind |

开始考试在事务中校验时间和重复考试，按试卷顺序复制题目。交卷按服务端时间截断，超时不接收迟到答案。阅卷外部请求不持有数据库事务，回写前重新检查该题是否已被人工评阅。

## 验收边界

本地已验证双端构建、浏览器主流程、三库集成、配置覆盖、越权拒绝、超时与快照、模拟 AI、Linux 直接启停。SQL Server、真实 AI、Windows 打包和系统级安装需要对应环境验证。登录限流和会话为进程内状态。学习首页仍汇总个人记录，手选试题按页加载候选集。当前没有跨实例幂等锁、管理表单版本冲突检测、持久化任务队列或密钥托管。生产部署前需要单独评估和验证。
