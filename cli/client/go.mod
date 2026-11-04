module github.com/hive-ao/go-platform-cli/cli/client

go 1.25.0

require (
	github.com/coder/websocket v1.8.15
	github.com/spf13/cobra v1.10.2
	github.com/spf13/pflag v1.0.10
)

require (
	github.com/hive-ao/go-platform-cli/pkg/agent v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/guard v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/output v0.0.0
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/hive-ao/go-platform-cli/pkg/output => ../../pkg/output

replace github.com/hive-ao/go-platform-cli/pkg/agent => ../../pkg/agent

replace github.com/hive-ao/go-platform-cli/pkg/guard => ../../pkg/guard
