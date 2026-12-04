# Simple Mahjong Server

一个使用 Go 开发的麻将游戏服务端，为 Flutter 客户端提供联机游戏支持。

## 功能

- 麻将房间创建与加入
- 多人联机与实时通信
- 出牌、碰、杠、胡牌、自摸等操作
- 支持四种玩法：推倒胡、川麻换三张、贵阳捉鸡、广东大和
- 服务端机器人：房主可添加/移除机器人，支持简单 / 普通 / 困难
- 使用 SQLite 保存相关数据

## 玩法说明

| 玩法 | 牌张 | 规则要点 |
| --- | --- | --- |
| 推倒胡 | 136 | 仅自摸 / 抢杠；保留牌尾 6 张封牌与买马结算 |
| 川麻换三张 | 108 | 换三张、定缺、血战到底，胡牌分累计结算 |
| 贵阳捉鸡 | 108 | 3 番起胡，胡牌后翻鸡并按各家鸡数结算 |
| 广东大和 | 136 | 不可吃，仅大牌型，3 番起胡 |

杠费：直杠由放杠者付 3 分；暗杠其余三家各付 2 分；补杠其余三家各付 1 分。

## 机器人

创建房间时可直接带上机器人，也可以进入房间后由房主添加：

```json
// 创建房间：0-3 个机器人，bot_level: 0 简单 / 1 普通 / 2 困难
{"type":"create_room","data":{"rule":"guiyang","bots":3,"bot_level":1}}

// 房间内添加机器人
{"type":"add_bot","data":{"level":2}}

// 移除机器人（id 可省略，默认移除最后一个）
{"type":"remove_bot","data":{"id":"BOT-XXXXXX"}}
```

机器人由服务端统一驱动，会自动完成换三张、定缺、出牌、碰、杠、胡和过牌。
机器人是普通玩家对象但要标记 `is_bot: true`、`online: true`，房间视图中可据此在客户端区分展示。

## 联机协议速览

消息格式为 `{"type":"<类型>","data":{...}}`。

| 类型 | 说明 |
| --- | --- |
| `register` / `login` / `set_name` | 注册、登录、设置昵称 |
| `create_room` | 创建房间，可带 `rule` / `bots` / `bot_level` |
| `join_room` / `leave_room` / `list_rooms` | 加入、离开、列出房间 |
| `add_bot` / `remove_bot` | 房主增删机器人（开局前） |
| `start_game` | 房主开局，至少 2 人 |
| `exchange` | 川麻换三张 |
| `dingque` | 川麻定缺 |
| `discard` | 出牌 |
| `action` | 碰 / 明杠 / 胡 / 过 |
| `kong` | 暗杠 / 补杠 |
| `self_win` | 自摸 / 抢杠胡 |

服务端下发的关键消息包括 `room`、`room_list`、`game_start`、`turn`、`discard`、`seat_draw`、`game_over` 等，
结算时 `game_over` 的 `result` 包含每位玩家的 `won` / `kong_delta` / `win_delta` / `delta`。

## 规则变更说明

- **补杠收分**：其余三家各付 1 分（共 3 分）；直杠由放杠者付 3 分，暗杠其余三家各付 2 分。
- **川麻结算**：每次胡牌的分累计到 `State.SichuanDelta`，血战结束（含牌墙摸空）后统一并入，先胡的分不会被流局吞掉。
- **推倒胡买马不变**：马牌与牌尾 6 张封牌仍然只用于推倒胡。

## 测试

```bash
go build ./...
go test ./...
go vet ./...
```

包含番型判定测试、杠费测试，以及四种玩法的全机器人完整对局测试。

## 技术栈

- Go
- WebSocket
- SQLite

## 环境要求

- Go 1.22 或更高版本
- Git（用于克隆项目）

SQLite 数据库由程序使用，无需单独安装数据库服务。

## 安装与运行

```bash
git clone https://github.com/fix221/Simple-Mahjong-Server.git
cd Simple-Mahjong-Server
go mod download
go run .
```

服务端默认使用 `8081` 端口。

## 配置说明

项目支持通过环境变量 `MAHJONG_DB` 指定 SQLite 数据库文件路径。

Linux / macOS：

```bash
export MAHJONG_DB="./data/mahjong.db"
go run .
```

Windows PowerShell：

```powershell
$env:MAHJONG_DB = ".\data\mahjong.db"
go run .
```

请确保数据库所在目录已经存在且具有读写权限。

如果不指定该变量，程序将使用默认数据库路径。

## 相关项目

- [麻将客户端](https://github.com/fix221/Simple-Mahjong-Flutter-Client)：Flutter 客户端，支持 Android / iOS / Windows / macOS / Web，联机与离线人机均可玩。
- [麻将服务端](https://github.com/fix221/Simple-Mahjong-Server)
