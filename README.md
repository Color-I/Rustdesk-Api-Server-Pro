<div align="center">

# 🦀 Rustdesk Api Server Pro

**RustDesk API Server：兼容官方 1.5.x 客户端，Go 单二进制 + Vue3 管理后台**

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-纯%20Go-003B57?logo=sqlite&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3-4FC08D?logo=vuedotjs&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-单容器-2496ED?logo=docker&logoColor=white)
![Port](https://img.shields.io/badge/端口-21114-FF6F00)
![Platform](https://img.shields.io/badge/平台-Windows%20%7C%20Linux-lightgrey)

</div>

---

## ✨ 特性一览

- 📦 **单二进制**：Go + 纯 Go SQLite（无 CGO），Windows/Linux 直跑或 Docker 部署
- 🔌 **接口与官方 1.5.x 对齐**：登录/心跳/设备上报/审计/地址簿/标签/设备分组
- ⚡ **异步落库**：心跳、设备上报、审计走写入队列，不阻塞接口
- 🎨 **管理后台**：Vue3 + Element Plus 内嵌二进制，二次元毛玻璃主题，中英切换
- 🌐 **前端资源本地化**：JS/CSS/字体/图标随二进制分发，无 CDN 依赖
- 🧙 **三步安装向导**：部署前提说明 → 创建管理员 → 填写 ID/中继/API 地址与端口（不预置默认端口，可顺带配置邮箱与日志策略）

> 💡 默认端口：**21114**

---

## 🚀 一、快速部署（宝塔 Docker，推荐）

### 1️⃣ 上传部署包

把 `deploy/raspro-deploy.zip` 解压到 `/www/wwwroot/Rustdesk-Api-Server-Pro/`：

```text
raspro              Linux 静态二进制
config.yaml         配置文件（按需修改）
Dockerfile          镜像构建文件
docker-compose.yml  可选：compose 方式启动
raspro.service      可选：systemd 方式运行
```

### 2️⃣ 构建镜像并启动

```bash
cd "/www/wwwroot/Rustdesk-Api-Server-Pro"

docker build -t raspro:latest .

# 必须挂载 data，否则重建容器数据会丢
docker run -d --name raspro --restart always -p 21114:21114 \
  -v "/www/wwwroot/Rustdesk-Api-Server-Pro/config.yaml:/app/config.yaml:ro" \
  -v "/www/wwwroot/Rustdesk-Api-Server-Pro/data:/app/data" \
  raspro:latest
```

### 3️⃣ 初始化

浏览器打开 `http://<服务器IP>:21114`，按三步向导完成：

1. **开始之前**：确认 hbbs/hbbr 已部署、防火墙已放行端口；
2. **管理员账户**：用户名、密码（可留邮箱）；
3. **服务器配置**：填 ID / 中继 / API 的主机与端口（不预置默认值，按实际部署填），可选填公钥、SMTP 邮箱、日志保留天数。

填完即进入仪表盘，配置存入数据库，重启不丢。

### 4️⃣ 升级版本

```bash
# 覆盖新的 raspro 二进制后：
docker rm -f raspro
docker build -t raspro:latest .
# 按第 2 步重建容器（保留 data 挂载）
```

> 🔄 升级后无需动客户端：心跳响应会触发客户端重报设备信息，约 30 秒自动建档。

---

## 📱 二、客户端配置

RustDesk 客户端 → ID/中继服务器：

| 项 | 值 |
|---|---|
| 🆔 ID 服务器 | `<服务器IP>:21116` |
| 🔀 中继服务器 | `<服务器IP>:21117` |
| 🌍 API Server | `http://<服务器IP>:21114` |

被控端登录 API 账号 → 设备入库可查；主控端不登录账号（原因见第五节）。

公网访问：放行 21114（API），hbbs/hbbr 的 21115-21119 照常映射。

### 🌐 Web 客户端（浏览器里控制，可选）

浏览器不能直连 RustDesk 的私有 TCP 协议，必须在浏览器里跑官方 Web 客户端（Flutter + WASM），它通过 hbbs 的 **WebSocket 21118/21119** 通信，服务器地址从本地存储的 `custom-rendezvous-server` 读取。

启用步骤：

1. 把官方 Web 客户端产物放到 `data/webclient/`（`index.html`、`main.dart.js`、`js/`、`libs/`、`assets-*`、`libopus.js/.wasm`、`ffmpeg*.js/.wasm`、`favicon.svg`、`manifest.json`、`icons/`）；
2. 在其 `index.html` 的 `<base>` 之前加一行：`<script src="/webclient-config.js"></script>`；
3. 重启服务，访问 `http://<服务器IP>:21114/webclient/`。

`/webclient-config.js` 由本服务端生成，会把管理台里配置的 ID 服务器、API 地址、公钥写进浏览器本地存储（**仅在本地未设置时写入**，用户在客户端里改过就不覆盖）。

注意事项：
- hbbs 必须监听 21118（ws）/ 21119（wss），你服务器上这两个端口默认是开的；
- **公网必须上 HTTPS**：HTTPS 页面不允许连 `ws://`，也不允许跨协议调 `http://` 的 API；`127.0.0.1` 除外；
- 官方前端产物未入库（`data/` 被 gitignore），需自行获取，分发前请确认其授权条款。

---

## 🧩 三、功能

### 🤝 客户端接口

| 接口 | 说明 |
|---|---|
| POST /api/login、/api/login-options、/api/logout | 登录、登录方式列表、登出（token 有效期取 `security.token_days`） |
| POST /api/heartbeat | 心跳（30 秒去重，异步落库）；未知设备响应携带 sysinfo 触发重报建档 |
| POST /api/sysinfo、/api/sysinfo_ver | 设备建档/信息更新（异步落库） |
| POST /api/audit/conn、/api/audit/file | 连接审计、文件传输审计（异步落库） |
| GET/POST /api/ab 等地址簿接口 | 个人地址簿、标签、共享集合 |
| GET /api/users、/api/peers、/api/device-group/accessible | 群组成员/设备/可见分组 |
| POST /api/forgot-password、/api/reset-password | 忘记密码（SMTP） |
| POST /api/register/send-code、/api/register | 自助注册（邮箱验证码，管理台开关） |
| POST /api/oidc/auth、auth-query、callback | OIDC/OAuth 单点登录，未配置时返回明确错误 |
| POST /api/server-config、/api/server-config-v2 | 供官方 Web 客户端读取服务器信息（桌面/手机客户端不调用） |

### 🖥️ 管理后台

- 📊 **仪表盘**：用户/设备/在线/今日连接/今日登录、服务器配置
- 👥 **用户管理**：增删改、启用禁用、重置密码（自动吊销全部令牌）
- 💻 **设备管理**：搜索、备注、删除、在线状态、30 秒刷新、归组
- 📖 **共享地址簿**：集合 CRUD + 授权规则（只读/读写/完全控制），被授权人客户端可见
- 📁 **设备分组**：分组 CRUD、按组批量归组
- 🔍 **审计/日志**：连接/文件/登录审计，分页搜索；保留天数 0 为永久，每小时清理过期日志/令牌/验证码
- ⚙️ **服务器设置**：ID/中继/API 地址与公钥、注册开关、SMTP 测试

---

## ⚙️ 四、配置

参考 `config.example.yaml`，同名环境变量 `RASPRO_*` 优先：

| 环境变量 | 说明 |
|---|---|
| RASPRO_SERVER_PORT | 监听端口（默认 **21114**） |
| RASPRO_DB_PATH | SQLite 路径（默认 ./data/raspro.db） |
| RASPRO_ID_SERVER / RASPRO_RELAY_SERVER / RASPRO_API_SERVER / RASPRO_KEY | 服务器信息（展示 / 连接自检 / Web 客户端读取） |
| RASPRO_TOKEN_DAYS | 令牌有效期天数（默认 30，滑动续期） |

OIDC 提供方在 config.yaml 的 `oidc.providers` 配置（Keycloak/Authentik/Auth0 等）。

> ⚠️ 宝塔在线编辑 YAML 易丢缩进，导致配置静默回退默认值；建议本地改好后上传。

---

## ⚠️ 五、已知问题与规避

**Failed to secure tcp**：自建 API + 中继时，发起方登录 API 账户会导致连接缓慢/超时（上游握手兼容问题）。

**规避：远程发起方不要在 RustDesk 客户端登录 API 账户，被控端登录没有问题。**

精简被控端（INCOMING_ONLY）已满足该拓扑：被控端登录 API 入库，发起方不登录，直连/中继不受影响。

---

## ❓ 六、常见问题

**设备总数/在线数为 0？**
建档只在客户端上报 sysinfo 时发生；心跳会在响应里回一个空 `sysinfo` 让客户端重报（约 30 秒）。长时间为 0 时检查：
```bash
docker logs raspro --tail 100 2>&1 | grep -E "sysinfo|heartbeat"
```
有 heartbeat 无 sysinfo → 旧版本二进制，按「升级版本」更新；两者都无 → 客户端未配置 API Server 或端口不通。

**容器数据丢了（要重新走安装向导）？**
重建容器时漏了 `-v ".../data:/app/data"` 挂载。把备份的 `data/raspro.db` 放回挂载目录后重启容器。

**悬虚镜像/409 删除失败？**
旧镜像层被新镜像引用，正常现象。`docker image prune -f` 清理即可。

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

```text
.
├── main.go
├── internal/      config / database / model / middleware / api / admin / server / store / dto / mail
├── web/           前端源码（Vue3 + Element Plus + vue-i18n），build 后 go:embed 嵌入
├── deploy/        部署产物（Linux 二进制 + Dockerfile + 配置模板）
└── data/          运行时数据（SQLite、webclient 静态资源），Docker 挂载点
```

---

<div align="center">

**Rustdesk Api Server Pro** · 用 ❤️ 和 Go 打造

</div>
