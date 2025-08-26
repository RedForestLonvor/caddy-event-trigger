# Caddy Events Trigger (events.handlers.exec)

**中文** | [English](README.md)

这是一个为Caddy v2设计的事件处理器插件，允许在Caddy事件发生时执行外部命令。**这是一个真正的事件触发型插件，不是监听式的**。

## 特性

- ✅ **事件触发型**: 直接对接Caddy v2的事件系统，在事件发生的同步执行路径中触发脚本
- ✅ **支持多种Caddy事件**: 包括TLS证书事件、HTTP路由事件等
- ✅ **占位符替换**: 支持`{event.name}`、`{event.data.identifier}`等占位符
- ✅ **环境变量传递**: 可将事件数据作为环境变量传递给脚本
- ✅ **超时控制**: 可设置命令执行超时
- ✅ **工作目录**: 可指定命令执行的工作目录
- ✅ **Shell支持**: 支持通过shell执行命令
- ✅ **错误处理**: 可选择在命令失败时中止事件

## 安装

### 使用xcaddy构建

```bash
# 安装xcaddy
go install github.com/caddyserver/xcaddy/cmd/xcaddy@latest

# 构建包含插件的Caddy
xcaddy build --with github.com/RedForestLonvor/caddy-event-trigger=.
```

## 配置

### 配置选项参考

| 选项 | 类型 | 必需 | 默认值 | 描述 |
|------|------|------|--------|------|
| `command` | `[]string` | 是* | - | 要执行的命令数组（每个元素是一个参数） |
| `shell` | `string` | 否 | - | 通过指定的shell执行命令 |
| `shell_args` | `[]string` | 否 | - | 在 `-c` 之前传给 shell 的额外参数 |
| `timeout` | `duration` | 否 | 无限制 | 命令执行超时时间（如：30s, 5m, 1h） |
| `work_dir` | `string` | 否 | 当前目录 | 命令执行的工作目录 |
| `env` | `map[string]string` | 否 | - | 额外的环境变量（支持占位符） |
| `abort_on_error` | `bool` | 否 | `false` | 命令失败时是否中止事件 |

*注：`command` 和 `shell` 至少需要设置一个

### JSON配置

```json
{
  "apps": {
    "events": {
      "subscriptions": [
        {
          "events": ["cert_obtained"],
          "handlers": [
            {
              "handler": "exec",
              "command": ["./my_script.sh"],
              "env": {
                "CERT_ID": "{event.data.identifier}",
                "CERT_PATH": "{event.data.certificate_path}",
                "KEY_PATH": "{event.data.private_key_path}"
              },
              "timeout": "30s",
              "work_dir": "/tmp",
              "abort_on_error": false
            }
          ]
        }
      ]
    }
  }
}
```

### Caddyfile配置

```caddyfile
{
  events {
    on cert_obtained exec ./my_script.sh
    on cert_obtained exec {
      shell /bin/sh
      shell_args -euxo pipefail
      command ./my_script.sh --cert {event.data.certificate_path}
      timeout 30s
      work_dir /tmp
      env PUSH_URL https://example.com/api
      abort_on_error false
    }
  }
}
```

## 支持的事件

### 已验证支持的事件类型

#### TLS证书事件
- `cert_obtained`: 证书获取成功（需要TLS自动化配置）
- `cert_failed`: 证书获取失败（需要TLS自动化配置）
- `tls_get_certificate`: TLS握手获取证书

#### HTTP路由事件
- `started`: Caddy服务器启动
- `*`: 通配符事件（匹配所有事件）

#### 注意
- 事件类型可能因Caddy版本和加载的模块而异
- 某些事件如`cert_obtaining`在本地测试中未验证
- 你可以通过监控Caddy日志或使用通配符`*`事件来发现可用事件

### 事件数据字段

- `identifier`: 证书标识符（域名）
- `certificate_path`: 证书文件路径
- `private_key_path`: 私钥文件路径
- `metadata_path`: 元数据文件路径
- `renewal`: 是否为续签
- `remaining`: 剩余有效期

## 使用示例

### 1. 基础事件触发示例

#### 监听服务器启动事件
```json
{
  "apps": {
    "events": {
      "subscriptions": [
        {
          "events": ["started"],
          "handlers": [
            {
              "handler": "exec",
              "command": ["echo", "服务器启动时间: {event.time}"]
            }
          ]
        }
      ]
    },
    "http": {
      "servers": {
        "test": {
          "listen": [":8080"],
          "routes": [
            {
              "handle": [
                {
                  "handler": "static_response",
                  "body": "Hello from Caddy Events!"
                }
              ]
            }
          ]
        }
      }
    }
  }
}
```

### 2. 环境变量传递示例

```json
{
  "apps": {
    "events": {
      "subscriptions": [
        {
          "events": ["cert_obtained"],
          "handlers": [
            {
              "handler": "exec",
              "command": ["./deploy_cert.sh"],
              "env": {
                "EVENT_TYPE": "{event.name}",
                "DOMAIN": "{event.data.identifier}",
                "CERT_FILE": "{event.data.certificate_path}",
                "KEY_FILE": "{event.data.private_key_path}",
                "TIMESTAMP": "{event.time}"
              }
            }
          ]
        }
      ]
    }
  }
}
```

### 3. Shell模式复杂命令

```json
{
  "apps": {
    "events": {
      "subscriptions": [
        {
          "events": ["started"],
          "handlers": [
            {
              "handler": "exec",
              "shell": "/bin/sh",
              "shell_args": ["-euxo", "pipefail"],
              "command": ["set -e; echo '服务器已启动'; date | tee /var/log/caddy-start.log"]
            }
          ]
        }
      ]
    }
  }
}
```

### 4. 实际应用：SSL证书自动部署

```json
{
  "apps": {
    "events": {
      "subscriptions": [
        {
          "events": ["cert_obtained"],
          "handlers": [
            {
              "handler": "exec",
              "command": ["./deploy_to_cdn.sh"],
              "env": {
                "DOMAIN": "{event.data.identifier}",
                "CERT_FILE": "{event.data.certificate_path}",
                "KEY_FILE": "{event.data.private_key_path}"
              },
              "timeout": "30s",
              "abort_on_error": true
            }
          ]
        }
      ]
    }
  }
}
```

## 测试

### 快速验证

```bash
# 创建简单测试配置
cat > test_simple.json << 'EOF'
{
  "apps": {
    "events": {
      "subscriptions": [
        {
          "events": ["started"],
          "handlers": [
            {
              "handler": "exec",
              "command": ["echo", "✅ 插件工作正常！事件: {event.name}"]
            }
          ]
        }
      ]
    },
    "http": {
      "servers": {
        "test": {
          "listen": [":8080"],
          "routes": [
            {
              "handle": [
                {
                  "handler": "static_response",
                  "body": "测试页面"
                }
              ]
            }
          ]
        }
      }
    }
  }
}
EOF

# 测试插件
./caddy run --config test_simple.json
```

### 运行完整测试套件

```bash
# 运行所有测试
bash tests/run_all.sh

# 运行单个测试
bash tests/test_env_vars.sh       # 环境变量测试
bash tests/test_shell_mode.sh     # Shell模式测试  
bash tests/test_timeout.sh        # 超时控制测试
bash tests/test_abort_on_error.sh # 错误处理测试
```

### 验证插件加载

```bash
# 检查插件是否加载
./caddy list-modules | grep events
# 应该显示: events 和 events.handlers.exec
```

## 开发

### 本地开发

```bash
# 克隆仓库
git clone https://github.com/RedForestLonvor/caddy-event-trigger.git
cd caddy-event-trigger

# 安装依赖
go mod tidy

# 构建带插件的Caddy
xcaddy build --with github.com/RedForestLonvor/caddy-event-trigger=.
```

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！

## 常见问题

### Q: 为什么我的脚本没有执行？
**A:** 检查以下几点：
1. 确认事件名称正确
2. 检查脚本路径是否正确（建议使用绝对路径）
3. 查看Caddy日志是否有错误信息
4. 确认脚本有执行权限

### Q: 环境变量没有传递到脚本中？
**A:** 检查以下几点：
1. 确认 `env` 配置正确
2. 检查占位符语法是否正确（如：`{event.name}`）
3. 确认脚本能接收到环境变量

### Q: 如何调试事件触发？
**A:** 建议：
1. 使用 `echo` 命令测试基本功能
2. 查看Caddy日志输出
3. 在脚本中添加调试信息
4. 使用通配符事件 `*` 捕获所有事件

## 相关链接

- [Caddy v2 模块系统](https://caddyserver.com/docs/modules/)
- [xcaddy 构建工具](https://github.com/caddyserver/xcaddy)
- [Caddy 插件开发指南](https://caddyserver.com/docs/extending-caddy)
