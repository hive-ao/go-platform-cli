module github.com/hive-ao/go-platform-cli/cli/quality

go 1.25.0

require (
	github.com/hive-ao/go-integrations-sdk/pkg/coverage v0.1.0
	github.com/hive-ao/go-platform-cli/pkg/agent v0.0.0
	github.com/spf13/cobra v1.10.2
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
)

replace github.com/hive-ao/go-platform-cli/pkg/output => ../../pkg/output

replace github.com/hive-ao/go-platform-cli/pkg/agent => ../../pkg/agent

replace github.com/hive-ao/go-platform-cli/pkg/guard => ../../pkg/guard
