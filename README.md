# BotCHA

把「高等数学题」当作验证码的 Go 库：服务端随机生成一道数学题，渲染成独立的 SVG，校验用户填写的整数答案。零第三方依赖，可直接嵌入登录、注册、提交等需要验证码的流程。

[![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## 30 秒上手

要求 Go 1.22+。仓库自带一个可以直接点、直接填答案的本地 Demo：

```bash
git clone https://github.com/icecliffs/BotCHA.git
cd BotCHA
go run ./examples/http -addr :8080
```

打开 <http://localhost:8080/> 就能看到下面的验证码页面：自动生成一道题、填写整数答案、验证，答错或过期后自动换一题。

![BotCHA 本地 Demo 页面](docs/images/demo-page.png)

> 上图为仓库自带 Demo 的实际截图。Demo 页面源码就在 [`examples/http/index.html`](examples/http/index.html)，前后端加起来一个目录，可以直接照抄。

不想跑 Demo，只想接入自己的服务：跳到 [快速开始](#快速开始接入自己的服务)。

## 题目案例

下面每张图都是 BotCHA 用固定随机种子真实生成并保存的题目（720×220 PNG），不是设计稿。36 类模板覆盖高数、线代、概率、数论、组合、几何和复数，答案都是精确整数。

| 高等数学 · 嵌套定积分 | 高等数学 · 混合偏导 |
| :---: | :---: |
| <img src="docs/images/example-01-integral.png" width="360" alt="嵌套定积分验证码示例"> | <img src="docs/images/example-02-partial-derivative.png" width="360" alt="二阶混合偏导验证码示例"> |
| **线性代数 · 4×4 行列式** | **概率论 · 二项分布二阶矩** |
| <img src="docs/images/example-03-matrix-determinant.png" width="360" alt="4x4 矩阵行列式验证码示例"> | <img src="docs/images/example-04-binomial-moment.png" width="360" alt="二项分布二阶矩验证码示例"> |
| **数论 · 快速幂取模** | **复数 · 复数模** |
| <img src="docs/images/example-05-modular-power.png" width="360" alt="快速幂取模验证码示例"> | <img src="docs/images/example-06-complex-modulus.png" width="360" alt="复数模验证码示例"> |

## 特性

- **36 类随机题目模板**：高等数学 / 线性代数 / 概率论 / 数论 / 组合 / 解析几何 / 复数，每题参数随机，给出精确整数解。
- **纯 SVG 渲染**：题目由 Go 生成 SVG，自带排版、轻微旋转、噪点和位移滤镜；不依赖图片库、字体文件、前端框架或外部服务。
- **开箱即用的挑战存储**：`Service` 内置并发安全的内存存储，支持过期时间、一次性核验、错误答案同样作废、条目数量上限（淘汰最早过期项）。
- **无框架依赖**：只依赖 Go 标准库，可以用在 `net/http`、Gin、Echo、Fiber、gRPC Gateway 等任何后端，也可以只取 `GenerateProblem` 接入自己的存储。
- **答案不离开服务端**：对外返回 `Challenge{ID, SVG, ExpiresIn}`，不包含正确答案。

## 安装

```bash
go get github.com/icecliffs/BotCHA
```

要求 Go 1.22 或更高版本。

## 快速开始（接入自己的服务）

把下面这段放进你的后端（约 50 行），就已经有完整的「下发题目 → 校验答案」接口：

```go
package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"

    botcha "github.com/icecliffs/BotCHA"
)

func main() {
    captchas := botcha.New(botcha.Options{
        TTL:        2 * time.Minute,
        MaxEntries: 4096,
    })

    mux := http.NewServeMux()

    // 1. 下发题目：返回 captcha_id、svg、expires_in（秒）。不要返回答案。
    mux.HandleFunc("GET /api/captcha", func(w http.ResponseWriter, r *http.Request) {
        challenge, err := captchas.NewChallenge()
        if err != nil {
            http.Error(w, "生成验证码失败", http.StatusInternalServerError)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(challenge)
    })

    // 2. 校验答案：无论对错，同一个 captcha_id 都只能使用一次。
    mux.HandleFunc("POST /api/captcha/verify", func(w http.ResponseWriter, r *http.Request) {
        var req struct {
            CaptchaID string `json:"captcha_id"`
            Answer    string `json:"answer"`
        }
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "请求格式错误", http.StatusBadRequest)
            return
        }
        if !captchas.Verify(req.CaptchaID, req.Answer) {
            http.Error(w, "验证码错误或已过期，请换一题后重试", http.StatusBadRequest)
            return
        }
        w.WriteHeader(http.StatusOK)
    })

    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

完整可运行的 HTTP 示例（含 Demo 页面）见 [`examples/http/main.go`](examples/http/main.go) 和 [`examples/http/index.html`](examples/http/index.html)：

```bash
go run ./examples/http -addr :8080
```

## 前端展示

服务端返回的 `svg` 是一个完整的 `<svg>` 文档。最省事的做法是把它转成 Blob URL 放进 `<img>`：

```html
<div id="captcha"></div>
<script>
  fetch('/api/captcha').then(r => r.json()).then(({captcha_id, svg}) => {
    const img = new Image()
    img.alt = '数学验证码'
    img.src = URL.createObjectURL(new Blob([svg], {type: 'image/svg+xml'}))
    document.getElementById('captcha').appendChild(img)
    // 提交时携带 captcha_id 和用户填写的整数答案
  })
</script>
```

也可以直接在 Go 侧转成 data URI：

```go
image := botcha.SVGDataURI(challenge.SVG) // data:image/svg+xml;base64,...
```

如果页面的 CSP 比较严格，使用 data URI 时需要允许 `img-src data:`；用 Blob URL 或直接内嵌 `<svg>` 则不需要。

## 网站接入截图（预留）

我已经预留了两张网站实际接入后的截图位。等你装到自己的网站、截好图后，**直接用同名文件覆盖 `docs/images/` 下的占位图即可**，README 会自动显示新图，不需要修改 Markdown：

| 网站登录页（待替换） | 网站验证结果 / 其他页面（待替换） |
| :---: | :---: |
| <img src="docs/images/website-login.png" width="480" alt="网站登录页截图预留位"> | <img src="docs/images/website-result.png" width="480" alt="网站验证结果截图预留位"> |
| 截图后覆盖 `docs/images/website-login.png` | 截图后覆盖 `docs/images/website-result.png` |

建议截成 16:9（1440×900 或 1280×720）的 PNG/JPG；截图前请隐藏账号、Token、真实目标等敏感信息。更多说明见 [`docs/images/README.md`](docs/images/README.md)。

## API

### `Service`

```go
svc := botcha.New(botcha.Options{
    TTL:        2 * time.Minute, // 默认 2 分钟
    MaxEntries: 4096,            // 默认 4096
    Now:        time.Now,        // 测试时可注入假时钟
    RNG:        rng,             // 可选：注入 *rand.Rand 以获得确定性输出
})

challenge, err := svc.NewChallenge()
ok := svc.Verify(challenge.ID, answer)
```

| 项 | 说明 |
| --- | --- |
| `Challenge.ID` | 16 字节随机值的十六进制字符串（32 个字符），一次性使用 |
| `Challenge.SVG` | 题目 SVG，可直接内嵌到页面 |
| `Challenge.ExpiresIn` | 有效期，单位为秒（向上取整） |
| `Service.NewChallenge()` | 生成题目、保存答案并返回公开的挑战 |
| `Service.Verify(id, answer)` | 校验并**立即作废**该挑战，答错也作废 |
| `Service.TTL()` | 返回当前配置的有效期 |

`Service` 自带互斥锁，可被多个 HTTP handler 并发调用；但内存存储**仅在当前进程内有效**。多实例部署请使用会话粘滞，或把 `GenerateProblem` + 自己的 Redis/数据库存储组合起来。

### 只使用题目生成器

```go
rng := rand.New(rand.NewSource(time.Now().UnixNano()))
problem := botcha.GenerateProblem(rng)

// problem.Answer: int，只在服务端保存
// problem.SVG:    string，返回给浏览器
```

`GenerateProblem(nil)` 会从 `crypto/rand` 派生随机种子。类型 `*rand.Rand` 不是并发安全的，多 goroutine 共享时请自行加锁，或每个请求创建独立实例。

### 其他辅助函数

- `botcha.ParseAnswer(raw string) (int, bool)`：解析用户输入的整数答案（去除首尾空格，支持可选正负号；拒绝小数、指数和超长输入）。
- `botcha.SVGDataURI(svg string) string`：把 SVG 编码为 `data:image/svg+xml;base64,...`。
- `botcha.TemplateCount`：内置题目模板数量（36）。

## 题目模板

36 个模板覆盖以下方向（每题都随机生成参数，不是固定题库）：

- 高等数学：嵌套定积分、难极限、级数求和、混合偏导、二重积分、三重积分、Gamma 积分、链式法则、无穷极限有理分式、反常积分、立方和、矩阵多项式。
- 线性代数：3×3 / 4×4 行列式、矩阵 A² / A³ 的多项式行列式、特征值平方和、向量三重积。
- 概率论：Poisson 三阶矩、二项分布二阶矩。
- 数论：欧拉函数、快速幂取模、模逆元、约数和、最小公倍数、中国剩余定理。
- 组合与递推：Catalan 数、生成函数系数、线性递推、二阶递推、组合数取模、Fibonacci 数列。
- 其他：Vieta 定理、对称式、三角形面积、四面体体积、复数模。

生成器位于 [`problem.go`](problem.go)，模板列表是 `problemTemplates`。

## 目录结构

```text
.
├── service.go                 # Service、Options、Challenge、Verify、ParseAnswer、SVGDataURI
├── problem.go                 # 36 个数学题模板 + SVG 渲染
├── problem_test.go            # 每个模板的生成测试
├── service_test.go            # 一次性、过期、容量上限测试
├── examples/http/main.go      # 可直接运行的 HTTP Demo 后端
├── examples/http/index.html   # Demo 前端（单文件，无外部依赖）
├── docs/images/               # 题目案例图 + 网站截图预留位
├── .github/workflows/ci.yml   # go test -race + go vet
├── LICENSE                    # MIT
└── README.md
```

## 本地开发

```bash
go test ./...       # 题目、SVG、一次性校验、过期、容量上限
go vet ./...
go run ./examples/http -addr :8080   # 打开 http://localhost:8080/
```

CI 配置见 [`.github/workflows/ci.yml`](.github/workflows/ci.yml)。

## 安全说明

- `Problem.Answer` 与已存储的答案只应留在服务端；客户端拿到的 `Challenge` 不含答案。
- `Verify` 每次都会消耗挑战，**答错也不能复用同一道题**，避免对同一个 ID 暴力枚举答案。前端收到任何校验失败后都应重新请求一道题。
- 请把验证码接口放在 HTTPS、反向代理限流（按 IP、账号、设备维度）和登录审计之后；本库不替代风控。
- `MaxEntries` 为内存设置了上限；被刷时只保留新的 `MaxEntries` 个挑战，旧题会提前失效。
- 这是普通数学计算题，不是零知识证明或抗专业自动化求解的机制；适合作为登录流程中的一层反自动化。高风险场景建议叠加行为风控、设备风控或其他验证方式。
- 依赖只有 Go 标准库；没有外部进程、CGO 或原生库。

## 开源协议

[MIT](LICENSE) © 2026 icecliffs
