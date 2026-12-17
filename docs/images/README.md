# 截图与图片说明

README 顶部展示的所有图片都放在这个目录。

## 题目案例

`example-01` 到 `example-06` 是 BotCHA 用固定随机种子实际生成的 6 道题，已从 SVG 渲染为 720×220 PNG：

| 文件 | 题型 |
| --- | --- |
| `example-01-integral.png` | 嵌套定积分 |
| `example-02-partial-derivative.png` | 二阶混合偏导 |
| `example-03-matrix-determinant.png` | 4×4 矩阵行列式 |
| `example-04-binomial-moment.png` | 二项分布二阶矩 |
| `example-05-modular-power.png` | 快速幂取模 |
| `example-06-complex-modulus.png` | 复数模 |

`demo-page.png` 是仓库自带 `examples/http` Demo 的实际页面截图（1280×860）。

## 把网站实际截图换进来（预留位）

这两张目前是带文字的占位图，已经写在 README 的「网站接入截图（预留）」小节里：

- `website-login.png`：装到网站后的登录页（能看到验证码的位置）
- `website-result.png`：答对 / 答错的页面状态，或注册、找回密码等其它接入场景

替换方法（二选一，不需要改 README 的 Markdown）：

1. 用新截图直接覆盖同目录下的同名文件，保持文件名 `website-login.png`、`website-result.png` 不变；
2. 如果新图是 JPG，把文件命名为 `website-login.jpg` / `website-result.jpg` 后，把 README 里对应的 `src` 从 `.png` 改成 `.jpg`。

建议：

- 使用 16:9 比例，例如 1440×900 或 1280×720；PNG / JPG 均可；
- 截登录页 + 验证码区域，最好能同时看到输入框或「换一题」按钮；
- 截图前隐藏账号、密码、Token、Cookie、真实目标和其它敏感信息；
- 如果浏览器地址栏涉及内网地址，也可以裁掉或打码；
- 改完用 GitHub 预览检查图片是否显示、排版是否清晰。
