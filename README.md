<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/horizontal-dark.png">
    <img src="docs/brand/horizontal.png" width="282" alt="Argo Token">
  </picture>
</h1>

<p align="center">配置 Argo CD CLI 的服务器和只读凭据。</p>

[标识与下载](docs/brand/README.md) · [更新记录](CHANGELOG.md) · [Harness Terminal](https://github.com/hongmengchen/harness-terminal) · [Harness Desk](https://github.com/hongmengchen/harness-desk)

[![CI](https://github.com/hongmengchen/argo-token/actions/workflows/ci.yml/badge.svg)](https://github.com/hongmengchen/argo-token/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hongmengchen/argo-token)](https://github.com/hongmengchen/argo-token/releases)
[![License](https://img.shields.io/github/license/hongmengchen/argo-token)](LICENSE)

![Argo Token 配置界面](docs/screenshot.png)

*当前 TUI 界面使用隔离的示例配置；截图不含真实凭据。*

启动 TUI，填服务器、粘贴 token，验证通过后写入本机 0600 文件；`~/.zshrc` 里的
`argocd()` 包装函数每次调用都把 token 注入到那一个进程。之后 `argocd app list`
直接用，不用每次 `argocd login`。

- 地址、token、存放路径都在本机，**仓库里不出现任何真实域名或凭据**
- token 只写进 `0600` 文件，输出里永远只有掩码
- 验证失败（401/403）绝不覆盖原来能用的 token
- 不依赖 `argocd login`，也不把 token 放进全局环境

## Harness Desk 2 原生入口

`v2/plugin.json` 声明 Windows x64 的 CLI 和 TUI，均使用包根目录的 `argo-token.exe`。后台直接调用 `argo-token --hd-check-v2`，无需交互。成功输出时退出码为 0，标准输出只有一个 JSON 对象，例如 `{"protocol":2,"status":"ok","message":"凭据检查通过"}`。状态以 `status` 为准，`message` 为固定文案。旧版 `plugin.json`、`--plugin-manifest` 和独立构建保留。

检查已保存的 Argo CD 配置及绝对路径的凭据文件。只通过 HTTPS 查询身份，不修复 env。JWT 已到期或服务器返回 401 时报告 `invalid`。验证通过且剩余时间不超过 24 小时时报告 `expiring`。已清除凭据、403、网络异常和保存进行中返回 `unknown`。

`set`、TUI 验证保存和跳过验证保存共用同一写入流程。先在各目标目录准备配置、凭据和 env 的新文件与恢复副本，再逐个替换。目标重复、是目录或符号链接时拒绝写入。替换失败会逆序还原，首次创建的文件会撤回。如果外部编辑导致无法回滚，会报告保留的原件路径。副本可能包含凭据，请勿分享。跨文件替换不能保证断电原子性。异常退出后需先确认没有其他写入任务，核对三份文件和残留的 `.argo-token-*` 之后，再移除配置目录下残留的空 `config.json.lock` 目录。

## Harness Desk 插件

新版插件启用后会随 HD 在后台检查。打开砚青可接收临期和异常提醒，点击消息直接进入 Argo Token。后台只读本工具保存的配置和凭据，不会修改 shell 配置或自动换新。仅使用 HTTPS，不跟随重定向。通过 Argo CD 的用户信息接口核实身份，必要时复用项目角色的只读验证。权限不足和连接失败会单独标明。

可运行 `argo-token alerts --json` 查看供 HD 使用的脱敏状态。到期时间来自 JWT 的 `exp`，未声明时无法预测过期时间。配置缺失或已主动清除凭据时无提醒。

[Harness Desk](https://github.com/hongmengchen/harness-desk) v1.2.1 及以上的 Windows x64 版支持这个可选插件。准备好 Node.js 24，在「插件 → 发现」中找到 **Argo Token** 并安装。点击侧栏的「Argo」，再点击右上角的「在终端打开」。在工具主界面按 Esc 退出。

```powershell
hd discover
hd install argo-token --yes
hd run argo-token --tui
hd run argo-token --json -- --version
```

HD 插件包与独立版复用同一份 Windows 可执行文件。校验程序和查看使用说明不读取凭据。使用当前用户的 Argo Token 设置和 ~/.argocd 目录。在终端中确认的修改会影响共用配置。HD 入口不执行自动换新，由插件中心管理版本。卸载插件保留用户配置。请勿在参数中传递凭据。

## Harness Terminal 插件

可以独立使用，也可以从 [Harness Terminal](https://github.com/hongmengchen/harness-terminal) 的终端列表打开。两种入口使用同一个可执行文件和现有配置。退出插件后返回管理器。

```sh
hmck install argo-token
hmck run argo-token
hmck plugin lock argo-token
hmck plugin unlock argo-token
hmck upgrade argo-token
```

[插件清单](plugin.json) 随二进制一同发布。运行 `argo-token --plugin-manifest` 可离线查看，不读取用户配置。使用 `hmck plugin disable argo-token` 停用管理器入口，`hmck plugin enable argo-token` 恢复。停用和锁定只约束管理器，独立命令仍可使用。

## 安装

安装 Node.js 后可运行 `npm install -g @hongmengchen/argo-token`；HT 也可直接从 npm 安装原生程序。

从源码构建需要 Go 1.24+。Skill 的唯一维护源是 [skills 仓库](https://github.com/hongmengchen/skills/tree/main/argo-token)；本仓库跟踪 `.agents/skills/argo-token/` 中由工具生成的锁定版本，供源码构建和 `go install` 使用，不要手工修改。更新 skill 时应通过 skills 工具同步，并同时提交生成副本与锁文件。发布的二进制已内嵌 skill，无需运行时联网下载。

使用 Node.js 22.20.0+ 校验或恢复锁定版本：

```bash
npx --yes skills@1.10.1 install --frozen-lockfile --agent claude-code
```

```bash
go build -o argo-token . && install -m 0755 argo-token ~/.local/bin/
```

还需要官方 CLI：

```bash
brew install argocd        # macOS
argo-token version         # 本工具版本
argocd version --client    # CLI 版本
```

## TUI

```bash
argo-token
```

当前界面见上方截图。

- token 输入是掩码，可以直接粘贴；前面带的 `Bearer `、`ARGOCD_AUTH_TOKEN=`、引号和折行会自动清掉。已有 token 时留空表示沿用
- 服务器可以只写域名，自动补 `https://`
- 服务器在 Traefik / nginx 后面时 `--grpc-web` 必须开（默认开），env 里会带上
- 保存成功会显示登录身份和服务器版本；失败会说明是 token 被拒还是网络不通

## shell 集成

把下面这段放进 `~/.zshrc`（`argo-token env` 会打印同样的内容）：

```zsh
argocd() {
  [ -r "$HOME/.argocd/env" ] && source "$HOME/.argocd/env"
  local tok="${ARGOCD_TOKEN_FILE:-$HOME/.argocd/token}"
  # 从别的机器同步来的旧配置可能是 Windows 反斜杠路径（~\.argocd\token），读不到就退回默认位置
  [ -r "$tok" ] || tok="$HOME/.argocd/token"
  if [ -r "$tok" ]; then
    ARGOCD_AUTH_TOKEN="$(<"$tok")" command argocd "$@"
  else
    [[ "$1 $2" != "version --client" ]] && \
      print -u2 "⚠ 还没配置 token：运行 argo-token 填写后再试"
    command argocd "$@"
  fi
}
```

`~/.argocd/env` 由工具生成，只有地址、`--grpc-web`、token 路径，没有 token 本身。
函数每次调用都会重新 source 它，所以在 TUI 里改完配置不用重开 shell。
从其他机器同步配置后，可以运行 `argo-token status` 或 `argo-token check` 核对并修复本机 env。打开编辑表单或后台检查时不会重写 env。

`ARGOCD_SERVER` 只写主机名（`argocd` CLI 不认 `https://` 前缀，会拼成 `https://https//…`）；
服务器用 `http://` 时自动加 `--plaintext`。

## 命令

```bash
argo-token                   # TUI（默认）
argo-token status            # 当前配置（不回显 token）
argo-token status --json
argo-token check             # 用已保存的 token 验证
argo-token check --json
argo-token set -server https://argocd.example.com    # token 从 stdin 读
argo-token clear             # 删 token 文件，配置保留
argo-token env               # 打印 shell 片段
argo-token skill             # 写 agent skill
argo-token version
```

`set` 的选项：

| 参数 | 作用 |
| --- | --- |
| `-server <url>` | Argo CD 地址（第一次写入必填） |
| `-token-file <path>` | token 存哪，默认 `~/.argocd/token` |
| `-token <value>` | 直接给值（不推荐，会留在 shell 历史里；默认 stdin） |
| `-no-verify` | 不联网验证就写入（离线时用） |
| `-no-grpc-web` | 不设 `--grpc-web` |
| `-json` | 输出 JSON |

退出码：

| 码 | 含义 |
| --- | --- |
| `0` | 写入成功 / 验证通过 / 查询成功 |
| `1` | 服务器拒绝 token（401/403），没有写入任何文件 |
| `2` | 用法错误、网络不通、配置缺失 |

## 文件

| 文件 | 内容 | 权限 |
| --- | --- | --- |
| `~/.config/argo-token/config.json`（macOS：`~/Library/Application Support/argo-token/`） | 服务器、token 路径、grpc-web | 0600 |
| `~/.argocd/token` | 只有 token | 0600 |
| `~/.argocd/env` | `ARGOCD_SERVER`（主机名）/ `ARGOCD_OPTS` / `ARGOCD_TOKEN_FILE` | 0600 |

写入都是「同目录临时文件 + rename」，不会留下半个文件。

## 安全

- 这是给**只读账号**用的：写操作会返回 `PermissionDenied`，属于预期
- token 只在真正调用 `argocd` 的进程里出现（`ARGOCD_AUTH_TOKEN`），不 export 到全局
- `status` / `check` / TUI 输出里的 token 一律是掩码
- `argo-token clear` 随时删本地 token；吊销请去 Argo CD 的 Accounts 页面

## 常见问题

| 现象 | 处理 |
| --- | --- |
| `Unauthenticated` / 401 | token 抄错、过期或被撤销；`argo-token` 重填。报错里会带上服务器的原话（签名不对、已撤销…），照着它判断 |
| 失败提示「没有列应用的权限」 | token 本身有效，但角色没有 `applications, get/list`；换角色或补 RBAC |
| 连不上 | 地址、网络/代理、证书；先 `argo-token check` |
| gRPC 相关报错 | 反向代理后面必须 `--grpc-web`；确认 env 里 `ARGOCD_OPTS` |
| `PermissionDenied` | 只读角色，写操作本来就不允许 |
| `argocd: command not found` | 先装 argocd CLI，本工具只负责配置 |

## 开发

```bash
gofmt -l . && go vet ./... && go test ./... && go build -o argo-token .
```

测试全部用 `httptest` 假服务和临时 `HOME`，不碰真实的 `~/.argocd`。

## License

MIT
