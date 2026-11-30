<div align="center">

# 🦀 Rustdesk Api Server Pro

**自研 RustDesk API Server（对标 OSS 服务端的账号/设备管理能力）**

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-纯%20Go%20实现-003B57?logo=sqlite&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-单容器部署-2496ED?logo=docker&logoColor=white)
![Port](https://img.shields.io/badge/端口-21114-FF6F00)
![Platform](https://img.shields.io/badge/平台-Windows%20%7C%20Linux-lightgrey)

</div>

---

## ✨ 特性一览

- 📦 **单二进制**：Go + 纯 Go SQLite（无 CGO），Windows/Linux 直接运行，或 Docker 单容器部署
- 🔌 **客户端接口与官方 1.5.x 完全对齐**：登录/心跳/设备上报/审计/个人+共享地址簿/标签/设备分组
- ⚡ **零阻塞设计**：心跳、设备上报、审计全部走异步写入队列，接口毫秒级返回
- 🎨 **管理后台**：Vue3 + Element Plus 内嵌二进制，二次元毛玻璃主题，中英文切换
- 🌐 **前端资源 100% 本地化**：JS/CSS/字体/图标全部随二进制分发，部署后不依赖任何 CDN
- 🧙 **安装向导**：数据库为空时浏览器打开即进入「创建管理员」页面，无默认密码

> 💡 默认端口：**21114**

---

## 🚀 一、快速部署（宝塔 Docker，推荐）

### 1️⃣ 上传部署包

把 `deploy/raspro-deploy.zip` 上传到服务器，解压到 `/www/wwwroot/Rustdesk-Api-Server-Pro/`：

```
raspro              Linux 静态二进制
config.yaml         配置文件（按需修改）
Dockerfile          镜像构建文件
docker-compose.yml  可选：compose 方式启动
raspro.service      可选：systemd 方式运行
```

### 2️⃣ 构建镜像并启动

```bash
cd "/www/wwwroot/Rustdesk-Api-Server-Pro"

# 构建镜像
docker build -t raspro:latest .

# 启动容器（注意：必须挂载 data 目录，否则重建容器数据会丢！）
docker run -d --name raspro --restart always -p 21114:21114 \
  -v "/www/wwwroot/Rustdesk-Api-Server-Pro/config.yaml:/app/config.yaml:ro" \
  -v "/www/wwwroot/Rustdesk-Api-Server-Pro/data:/app/data" \
  raspro:latest
```

### 3️⃣ 初始化

浏览器打开 `http://<服务器IP>:21114` → 安装向导创建管理员 → 登录仪表盘。

### 4️⃣ 升级版本

```bash
# 上传新的 raspro 二进制覆盖后：
docker rm -f raspro
docker build -t raspro:latest .
# 按上面第 2 步的 docker run 重建（data 挂载保留，数据不丢）
```

> 🔄 升级后**无需动客户端**：服务端会通过心跳响应通知客户端重新上报设备信息，约 30 秒内设备自动重新建档。

---

## 📱 二、客户端配置

RustDesk 客户端 → ID/中继服务器：

| 项 | 值 |
|---|---|
| 🆔 ID 服务器 | `<服务器IP>:21116` |
| 🔀 中继服务器 | `<服务器IP>:21117` |
| 🌍 API Server | `http://<服务器IP>:21114` |

被控端登录 API 账号 → 设备入库可查；主控端**不登录**账号（原因见「已知问题」）。

公网访问：防火墙/安全组放行 21114（API），hbbs/hbbr 的 21115-21119 照常映射。

---

## 🧩 三、功能总览

### 🤝 客户端接口（与官方对齐）

| 接口 | 说明 |
|---|---|
| POST /api/login、/api/login-options、/api/logout | 账号登录、登录方式列表、登出（token 有效期取 `security.token_days`） |
| POST /api/heartbeat | 设备心跳（30 秒去重，异步落库）；**未知设备响应携带 sysinfo 触发客户端自动重报建档** |
| POST /api/sysinfo、/api/sysinfo_ver | 设备建档/信息更新（异步落库） |
| POST /api/audit/conn、/api/audit/file | 连接审计、文件传输审计（异步落库） |
| GET/POST /api/ab 等地址簿接口 | 个人地址簿、标签、共享集合全量对齐 |
| GET /api/users、/api/peers、/api/device-group/accessible | 群组成员/设备/可见分组 |
| POST /api/forgot-password、/api/reset-password | 忘记密码（SMTP） |
| POST /api/register/send-code、/api/register | 自助注册（邮箱验证码，管理台开关） |
| POST /api/oidc/auth、auth-query、callback | OIDC/OAuth 单点登录，未配置时返回明确错误 |
| GET /api/server-config、/api/server-config-v2 | Web 客户端配置下发 |

### 🖥️ 管理后台

- 📊 **仪表盘**：用户/设备/在线/今日连接/今日登录 + 服务器配置展示
- 👥 **用户管理**：增删改、启用禁用、重置密码（改密自动吊销全部令牌）
- 💻 **设备管理**：搜索、备注、删除、在线状态、30 秒自动刷新、归组
- 📖 **共享地址簿**：集合 CRUD + 授权规则（只读/读写/完全控制），被授权人客户端直接可见
- 📁 **设备分组**：分组 CRUD、按组下发到客户端
- 🔍 **审计/日志**：连接审计、文件审计、登录日志，分页搜索；日志保留天数（0 永久，每小时自动清理过期日志/令牌/验证码）
- ⚙️ **服务器设置**：ID/中继/API 服务器与公钥、注册开关、SMTP 测试发送

---

## ⚙️ 四、配置

参考 `config.example.yaml`，同名环境变量 `RASPRO_*` 优先：

| 环境变量 | 说明 |
|---|---|
| RASPRO_SERVER_PORT | 监听端口（默认 **21114**） |
| RASPRO_DB_PATH | SQLite 路径（默认 ./data/raspro.db） |
| RASPRO_ID_SERVER / RASPRO_RELAY_SERVER / RASPRO_API_SERVER / RASPRO_KEY | 服务器信息下发 |
| RASPRO_TOKEN_DAYS | 登录令牌有效期天数（默认 30，滑动续期） |

OIDC：在 config.yaml 的 `oidc.providers` 中配置提供方（Keycloak/Authentik/Auth0 等）。

> ⚠️ 宝塔在线编辑 YAML 容易丢缩进，导致配置项静默落回默认值——建议本地改好 `config.yaml` 再上传。

---

## ⚠️ 五、已知问题与规避

**Failed to secure tcp**：自建 API 服务器 + 自建中继时，官方客户端若**发起方登录了 API 账户**，可能出现
连接缓慢/超时（上游长期未修复的握手兼容问题）。

**规避方式：远程发起方不要在 RustDesk 客户端登录 API 账户，被控端登录没有问题。**

本工具链构建的精简被控端（INCOMING_ONLY）天然满足该拓扑：
被控端登录 API → 设备入库可查；发起方不登录 → 直连/中继不受影响。

---

## ❓ 六、常见问题

**设备总数/在线数为 0？**
设备建档只发生在客户端上报 sysinfo 时。当前版本心跳对未知设备会下发 `sysinfo` 指令强制客户端重报（约 30 秒内自动建档）。若长时间为 0，检查：
```bash
docker logs raspro --tail 100 2>&1 | grep -E "sysinfo|heartbeat"
```
有 heartbeat 无 sysinfo → 旧版本二进制，按「升级版本」更新；两者都无 → 客户端未配置 API Server 或端口不通。

**容器数据丢了（要重新走安装向导）？**
重建容器时漏了 `-v ".../data:/app/data"` 挂载。找回旧库：把备份的 `data/raspro.db` 放回挂载目录后重启容器。

**悬虚镜像/409 删除失败？**
正常现象：旧镜像层被新镜像引用。`docker image prune -f` 清理无标签镜像即可。

---

## 🛠️ 七、开发

```bash
# 后端（本机 Go 1.22+）
go build ./... && go vet ./...

# 前端
cd web && npm install && npm run build   # 产物嵌入二进制

# Windows 运行
go build -o bin\raspro.exe .
bin\raspro.exe -config config.yaml

# Linux 交叉编译（部署包用）
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o deploy/raspro .

# 打部署包：deploy/ 下 raspro + config.yaml + Dockerfile + docker-compose.yml + raspro.service → raspro-deploy.zip
```

📁 目录结构：

```
main.go / internal/{config,database,model,middleware,api,admin,server,store,dto,mail}
web/        前端源码（Vue3 + Element Plus + vue-i18n），build 后 go:embed 嵌入
deploy/     部署产物（Linux 二进制 + Dockerfile + 配置模板）
data/       运行时数据（SQLite、webclient 静态资源），Docker 挂载点
```

---

<div align="center">

**Rustdesk Api Server Pro** · 用 ❤️ 和 Go 打造

</div>
