[English](README.md) | [中文](README_zh.md)

# vcsstat

一个命令行工具，用于统计版本控制仓库（Git 和 SVN）中指定作者在特定时间范围内的代码提交行数。

## 功能特性

- **多 VCS 支持** - 同时支持 Git 和 SVN 仓库
- **自动检测** - 根据路径或 URL 自动识别 VCS 类型
- **多仓库处理** - 单条命令处理多个仓库
- **灵活的时间范围** - 支持绝对日期、相对天数/小时、命名周
- **并发处理** - 并行处理仓库和 diff 分析，提升性能
- **进度追踪** - 长时间操作显示可视化进度条
- **零依赖** - 仅使用 Go 标准库构建

## 安装

### 从源码安装

```bash
go install github.com/cyenx/vcsstat/cmd/vcsstat@latest
```

### 本地构建

```bash
git clone https://github.com/cyenx/vcsstat.git
cd vcsstat
go build -o vcsstat ./cmd/vcsstat
```

## 快速开始

```bash
# 统计作者 "john" 最近 7 天的代码行数
vcsstat https://github.com/user/repo --author=john --time=7d

# 多仓库统计
vcsstat repo1 repo2 repo3 --author=alice --time=30d

# 使用邮箱作为作者过滤条件
vcsstat . --author=john@example.com --time="this week"
```

## 命令行参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `--author` | *必填* | 作者名或邮箱（大小写敏感，精确匹配） |
| `--time` | `30d` | 时间范围 |
| `--repo` | - | 仓库 URL，逗号分隔或多次指定 |
| `--repo-file` | - | 包含仓库 URL 的文件（每行一个） |
| `--vcs` | `auto` | VCS 类型：`auto`、`git` 或 `svn` |
| `--username` | - | VCS 认证用户名 |
| `--password` | - | VCS 认证密码 |
| `--repo-concurrency` | `3` | 并行处理的仓库数量 |
| `--diff-concurrency` | `5` | 并行获取的 diff 数量 |

## 时间格式

| 格式 | 示例 | 说明 |
|------|------|------|
| `YYYY` | `2024` | 整年 |
| `YYYY-MM` | `2024-12` | 整月 |
| `YYYY-MM-DD` | `2024-12-25` | 指定日期 |
| `Nd` | `7d`, `30d` | 最近 N 天 |
| `Nh` | `24h`, `48h` | 最近 N 小时 |
| `this week` | - | 本周（周一至今） |
| `last week` | - | 上周（周一至周日） |

## 使用示例

### 单仓库

```bash
# 最近 7 天
vcsstat https://github.com/user/repo --author=john --time=7d

# 指定月份
vcsstat /path/to/local/repo --author=alice --time=2024-12

# 本周
vcsstat . --author=bob --time="this week"
```

### 多仓库

```bash
# 位置参数
vcsstat repo1 repo2 repo3 --author=john --time=30d

# 逗号分隔
vcsstat --repo=repo1,repo2,repo3 --author=john --time=30d

# 多次指定 --repo
vcsstat --repo=repo1 --repo=repo2 --author=john --time=30d

# 从文件读取
vcsstat --repo-file=repos.txt --author=john --time=30d
```

### SVN 认证

```bash
vcsstat https://svn.example.com/project \
  --author=john --time=30d \
  --username=svnuser --password=secret
```

### 自定义并发

```bash
vcsstat --repo=repo1,repo2,repo3 --author=alice \
  --time=30d --repo-concurrency=5 --diff-concurrency=10
```

## 输出示例

```
================================================================================
Repository: https://github.com/user/repo
User:       john
Period:     2024-12-01 00:00:00 ~ 2024-12-31 23:59:59
Commits:    42
Added:      1234 lines
Deleted:    567 lines
Net:        +667 lines
================================================================================
                              TOTAL
Repositories: 2 (0 failed)
Commits:      85
Added:        2468 lines
Deleted:      1134 lines
Net:          +1334 lines
================================================================================
```

## 环境要求

- Go 1.23+
- Git（用于 Git 仓库）
- SVN（用于 SVN 仓库）

## 许可证

MIT License
