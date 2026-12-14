# Go 邮箱验证码服务

基于 Go 和 Gin 的 HTTP 服务。业务后端传入收件邮箱和验证码，服务将任务放入内存队列，再通过 SMTP 异步发送 HTML 邮件。

**业务后端负责生成、保存和校验验证码。** 默认邮件模板提示用户在 5 分钟内使用，实际有效期和一次性使用规则由业务后端控制。

## 本地启动

准备 Go 1.25.0 或更高版本，以及支持 SMTP 的发件邮箱。在仓库根目录新建 `config.yaml`，将示例中的邮箱、SMTP 凭据和 JWT 密钥替换为自己的值。

```yaml
net:
  port: 8080

smtp:
  host: smtp.example.com
  port: 465
  email: "sender@example.com"
  password: "替换为 SMTP 密码或授权码"
  subject: "【禾易遗】校园邮箱验证码"

jwt:
  secret: "替换为随机生成的长密钥"
```

- `smtp.email` 同时用作 SMTP 登录账号和发件地址。端口 465 使用隐式 TLS，其他端口使用 Go 的 `smtp.SendMail`，在服务器支持时启用 STARTTLS。
- `smtp.subject` 可省略，留空时使用示例中的默认主题。发件人显示名固定为「禾易遗」。
- `jwt.secret` 同时用作登录密码和 JWT 签名密钥，可用 `openssl rand -hex 32` 生成。请勿留空、放入前端代码或随配置文件提交到 Git。

在仓库根目录运行：

```sh
go run .
```

服务从当前工作目录读取 `config.yaml` 和 `templates/*.html`。如需单独部署，可运行 `go build -o go-email-service .`，将配置文件和模板目录放在运行目录中。修改配置或模板后需重启服务。

## 调用示例

在另一个终端中执行以下命令。示例使用 `curl` 和 `jq`，端口与上面的配置一致。

### 1. 登录获取 JWT

将 `password` 替换为配置中的 `jwt.secret`。登录成功时，`POST /login` 返回的 JSON 包含 `token` 字段，令牌有效期为 1 小时。

```sh
BASE_URL=http://127.0.0.1:8080
TOKEN=$(curl -fsS "$BASE_URL/login" \
  -H 'Content-Type: application/json' \
  -d '{"password":"替换为配置中的 jwt.secret"}' | jq -er '.token')
```

### 2. 提交发送任务

将 `to` 改为测试收件邮箱。接口路径按当前代码拼写为 **`POST /send_verfication`**。在 `Authorization` 中直接传入 JWT，不加 `Bearer ` 前缀。`code` 使用字符串以保留前导零。

```sh
curl -i "$BASE_URL/send_verfication" \
  -H "Authorization: $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"to":"recipient@example.com","code":"012345"}'
```

成功时返回 HTTP 200 和 `{"status":"queued"}`，仅表示任务已入队。请查看服务端的 `[SMTP]` 日志确认发送结果。

| HTTP 状态码 | 原因 |
| --- | --- |
| 400 | 请求体无法解析为接口要求的 JSON 结构 |
| 401 | 登录密码错误，或发送请求的令牌缺失、无效或已过期 |
| 500 | 登录时生成 JWT 失败 |

## 运行注意事项

- **请求校验**：当前接口未校验邮箱格式或验证码是否为空。调用方应校验输入并限制发送频率。
- **队列与失败处理**：单个后台任务串行发送邮件，队列最多缓冲 100 条。队列满时请求会等待空位。发送失败只记录日志，不自动重试，进程退出后尚未发送的任务会丢失。
- **邮件模板**：[verification.html](templates/verification.html) 中的 `{{.Name}}` 为收件邮箱，`{{.Code}}` 为验证码。模板缺失或渲染失败时，服务使用仅包含验证码的简化邮件。
- **访问与日志**：服务默认监听所有网络接口，成功日志包含收件邮箱和明文验证码。建议仅允许可信后端访问，跨网络调用时使用 HTTPS，并在生产部署前移除验证码日志。

## 开发检查

运行 `go test ./...` 可检查各包能否编译。仓库目前没有自动化测试用例。
