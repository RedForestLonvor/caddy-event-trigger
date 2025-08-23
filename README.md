# Caddy Events Trigger (events.handlers.exec)

This is an event handler plugin designed for Caddy v2 that allows executing external commands when Caddy events occur. **This is a true event-triggered plugin, not a monitoring-based one**.

## Features

- ✅ **Event-Triggered**: Directly interfaces with Caddy v2's event system, triggering scripts in the synchronous execution path of event occurrence
- ✅ **Supports Multiple Caddy Events**: Including TLS certificate events, HTTP routing events, etc.
- ✅ **Placeholder Replacement**: Supports placeholders like `{event.name}`, `{event.data.identifier}`, etc.
- ✅ **Environment Variable Passing**: Can pass event data as environment variables to scripts
- ✅ **Timeout Control**: Can set command execution timeout
- ✅ **Working Directory**: Can specify the working directory for command execution
- ✅ **Shell Support**: Supports executing commands through shell
- ✅ **Error Handling**: Can choose to abort events when commands fail

## Installation

### Building with xcaddy

```bash
# Install xcaddy
go install github.com/caddyserver/xcaddy/cmd/xcaddy@latest

# Build Caddy with the plugin
xcaddy build --with github.com/redforest/caddy-events-trigger=.
```

## Configuration

### Configuration Options Reference

| Option | Type | Required | Default | Description |
|--------|------|----------|---------|-------------|
| `command` | `[]string` | Yes* | - | Command array to execute (each element is one argument) |
| `shell` | `string` | No | - | Execute command through specified shell |
| `timeout` | `duration` | No | Unlimited | Command execution timeout (e.g.: 30s, 5m, 1h) |
| `work_dir` | `string` | No | Current directory | Working directory for command execution |
| `env` | `map[string]string` | No | - | Additional environment variables (supports placeholders) |
| `abort_on_error` | `bool` | No | `false` | Whether to abort event when command fails |

*Note: At least one of `command` and `shell` must be set

### JSON Configuration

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

### Caddyfile Configuration

```caddyfile
{
  events {
    on cert_obtained exec ./my_script.sh
    on cert_obtained exec {
      command ./my_script.sh --cert {event.data.certificate_path}
      timeout 30s
      work_dir /tmp
      env PUSH_URL https://example.com/api
      abort_on_error false
    }
  }
}
```

## Supported Events

### Verified Supported Event Types

#### TLS Certificate Events
- `cert_obtained`: Certificate obtained successfully (requires TLS automation configuration)
- `cert_failed`: Certificate obtaining failed (requires TLS automation configuration)
- `tls_get_certificate`: TLS handshake certificate retrieval

#### HTTP Routing Events
- `*`: Wildcard event (triggered on HTTP requests)

#### Note
- `cert_obtaining` event was not verified in local testing
- For complete event list, refer to [Caddy v2 Event System Documentation](https://caddyserver.com/docs/modules/caddyevents/)

### Event Data Fields

- `identifier`: Certificate identifier (domain name)
- `certificate_path`: Certificate file path
- `private_key_path`: Private key file path
- `metadata_path`: Metadata file path
- `renewal`: Whether it's a renewal
- `remaining`: Remaining validity period

## Usage Examples

### 1. Basic Event Trigger Example

#### Listen to All Events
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
              "command": ["echo", "Event triggered: {event.name} - Time: {event.time}"]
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

#### Caddyfile Format
```caddyfile
{
  events {
    on started exec echo "Event triggered: {event.name} - Time: {event.time}"
  }
}

:8080 {
  respond "Hello from Caddy Events!"
}
```

### 2. Environment Variable Passing Example

#### Pass Event Data as Environment Variables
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
              "command": ["./my_script.sh"],
              "env": {
                "EVENT_TYPE": "{event.name}",
                "DOMAIN": "{event.data.identifier}",
                "CERT_FILE": "{event.data.certificate_path}",
                "KEY_FILE": "{event.data.private_key_path}",
                "TIMESTAMP": "{event.time}",
                "CUSTOM_VAR": "hello"
              }
            }
          ]
        }
      ]
    }
  }
}
```

#### Corresponding Script Example
```bash
#!/bin/bash
echo "Event type: $EVENT_TYPE"
echo "Domain: $DOMAIN"
echo "Certificate file: $CERT_FILE"
echo "Private key file: $KEY_FILE"
echo "Timestamp: $TIMESTAMP"
echo "Custom variable: $CUSTOM_VAR"
```

### 3. Shell Mode Execution Example

#### Execute Complex Commands Through Shell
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
              "command": ["set -e; echo 'hello from shell'; echo 'pipeline' | wc -w"]
            }
          ]
        }
      ]
    }
  }
}
```

#### Caddyfile Format
```caddyfile
{
  events {
    on started exec {
      shell /bin/sh
      command "set -e; echo 'hello from shell'; echo 'pipeline' | wc -w"
    }
  }
}
```

### 4. Working Directory Control Example

#### Specify Working Directory for Command Execution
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
              "command": ["./my_script.sh"],
              "work_dir": "/tmp/caddy_events"
            }
          ]
        }
      ]
    }
  }
}
```

#### Caddyfile Format
```caddyfile
{
  events {
    on started exec {
      command ./my_script.sh
      work_dir /tmp/caddy_events
    }
  }
}
```

### 5. Timeout Control Example

#### Set Command Execution Timeout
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
              "command": ["./long_running_script.sh"],
              "timeout": "5s"
            }
          ]
        }
      ]
    }
  }
}
```

#### Caddyfile Format
```caddyfile
{
  events {
    on started exec {
      command ./long_running_script.sh
      timeout 5s
    }
  }
}
```

### 6. Error Handling Example

#### Abort Event When Command Fails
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
              "command": ["/bin/sh", "-c", "exit 1"],
              "abort_on_error": true
            },
            {
              "handler": "exec",
              "command": ["echo", "This command will not execute"],
              "abort_on_error": false
            }
          ]
        }
      ]
    }
  }
}
```

#### Caddyfile Format
```caddyfile
{
  events {
    on started exec {
      command /bin/sh -c "exit 1"
      abort_on_error true
    }
    on started exec {
      command echo "This command will not execute"
      abort_on_error false
    }
  }
}
```

### 7. Placeholder Usage Example

#### Use Various Event Placeholders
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
              "command": [
                "echo",
                "Event name: {event.name}",
                "Event ID: {event.id}",
                "Event time: {event.time}",
                "Certificate identifier: {event.data.identifier}",
                "Certificate path: {event.data.certificate_path}",
                "Private key path: {event.data.private_key_path}"
              ]
            }
          ]
        }
      ]
    }
  }
}
```

### 8. SSL Certificate Renewal Push

#### Auto Push After Certificate Obtained Successfully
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
              "command": ["./push_cert.sh"],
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

#### Caddyfile Format
```caddyfile
{
  events {
    on cert_obtained exec {
      command ./push_cert.sh
      env DOMAIN {event.data.identifier}
      env CERT_FILE {event.data.certificate_path}
      env KEY_FILE {event.data.private_key_path}
      timeout 30s
      abort_on_error true
    }
  }
}
```

### 9. Real Application Scenario Examples

#### Scenario 1: Auto Notification After Website Deployment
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
              "command": [
                "curl -X POST https://hooks.slack.com/services/YOUR/WEBHOOK/URL -d '{\"text\":\"🚀 Caddy service started, time: {event.time}\"}'"
              ]
            }
          ]
        }
      ]
    }
  }
}
```

#### Scenario 2: Auto Reminder Before Certificate Expiry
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
              "command": ["./cert_monitor.sh"],
              "env": {
                "DOMAIN": "{event.data.identifier}",
                "EXPIRY_DATE": "{event.data.remaining}"
              },
              "work_dir": "/opt/caddy/monitoring"
            }
          ]
        }
      ]
    }
  }
}
```

#### Scenario 3: Service Status Monitoring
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
              "command": ["./health_check.sh"],
              "env": {
                "SERVICE_NAME": "caddy",
                "START_TIME": "{event.time}",
                "STATUS": "running"
              },
              "timeout": "10s",
              "abort_on_error": false
            }
          ]
        }
      ]
    }
  }
}
```

### 2. Certificate Failure Alert

```json
{
  "events": ["cert_failed"],
  "handlers": [
    {
      "handler": "exec",
      "command": ["./alert.sh"],
      "env": {
        "DOMAIN": "{event.data.identifier}",
        "ERROR": "{event.data.error}"
      }
    }
  ]
}
```

### 3. Listen to All Events

```json
{
  "events": ["*"],
  "handlers": [
    {
      "handler": "exec",
      "command": ["echo", "Event: {event.name} triggered at {event.time}"]
    }
  ]
}
```

## Testing

### 1. Quick Feature Verification

#### Verify Plugin Works Properly
```bash
# Create simple test configuration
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
              "command": ["echo", "✅ Plugin working properly! Event: {event.name}"]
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
                  "body": "Test page"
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

# Start Caddy for testing
./caddy run --config test_simple.json

# Access in another terminal
curl http://localhost:8080
```

### 2. Run Complete Test Suite

```bash
# Run all non-TLS tests
bash tests/run_all.sh

# Run complete tests including TLS (requires server environment)
RUN_TLS_TESTS=1 bash tests/run_all.sh
```

### 2. Verify Plugin Loading

```bash
./caddy list-modules | grep events
# Should show: events and events.handlers.exec
```

### 3. Test Specific Features Individually

```bash
# Test environment variable injection
bash tests/test_env_vars.sh

# Test shell mode
bash tests/test_shell_mode.sh

# Test working directory
bash tests/test_workdir.sh

# Test timeout control
bash tests/test_timeout.sh

# Test error abort
bash tests/test_abort_on_error.sh
```

### 4. View Test Logs

```bash
# Test outputs are in tests/logs/ directory
ls -la tests/logs/

# View specific test output
cat tests/logs/env_vars_test.json.out
```

## Development

### Local Development

```bash
# Clone repository
git clone https://github.com/redforest/caddy-events-trigger.git
cd caddy-events-trigger

# Install dependencies
go mod tidy

# Build plugin
go build ./...

# Build Caddy
xcaddy build --with github.com/redforest/caddy-events-trigger=.
```

## License

MIT License

## Contributing

Issues and Pull Requests are welcome!

## FAQ

### Q: Why isn't my script executing?
**A:** Check the following:
1. Confirm event name is correct (e.g.: `started` not `*`)
2. Check if script path is correct (recommend using absolute path)
3. Check Caddy logs for error messages
4. Confirm script has execute permissions

### Q: Environment variables not being passed to script?
**A:** Check the following:
1. Confirm `env` configuration is correct
2. Check placeholder syntax is correct (e.g.: `{event.name}`)
3. Confirm script can receive environment variables

### Q: What to do when command times out?
**A:** You can:
1. Increase `timeout` value (e.g.: `60s`)
2. Optimize script execution efficiency
3. Use asynchronous processing approach

### Q: How to debug event triggering?
**A:** Suggestions:
1. Use `echo` command to test basic functionality
2. Check Caddy log output
3. Add debug information in scripts
4. Use `set -x` to enable shell debug mode

## Related Links

- [Caddy v2 Event System](https://caddyserver.com/docs/modules/caddyevents/)
- [xcaddy Build Tool](https://github.com/caddyserver/xcaddy)
- [Caddy Plugin Development Guide](https://caddyserver.com/docs/extending-caddy)