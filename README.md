# Simple Mahjong Server

一个使用 Go 开发的麻将游戏服务端，为 Flutter 客户端提供联机游戏支持。

## 功能

- 麻将房间创建与加入
- 多人联机与实时通信
- 出牌、碰、杠、胡牌、自摸等操作
- 支持推倒胡和四川麻将玩法
- 使用 SQLite 保存相关数据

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

- [麻将客户端](https://github.com/fix221/Simple-Mahjong-Flutter-Client)
- [麻将服务端](https://github.com/fix221/Simple-Mahjong-Server)
