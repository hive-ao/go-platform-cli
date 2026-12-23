module github.com/hive-ao/go-platform-cli/cli/google

go 1.26.0

require (
	github.com/hive-ao/go-platform-cli/pkg/agent v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/configsrc v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/google v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/guard v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/oauthlogin v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/output v0.0.0
	github.com/hive-ao/go-platform-cli/pkg/rawapi v0.0.0
	github.com/spf13/cobra v1.10.2
	github.com/spf13/pflag v1.0.10
	gopkg.in/yaml.v3 v3.0.1
)

require github.com/inconshreveable/mousetrap v1.1.0 // indirect

replace github.com/hive-ao/go-platform-cli/pkg/agent => ../../pkg/agent

replace github.com/hive-ao/go-platform-cli/pkg/configsrc => ../../pkg/configsrc

replace github.com/hive-ao/go-platform-cli/pkg/google => ../../pkg/google

replace github.com/hive-ao/go-platform-cli/pkg/guard => ../../pkg/guard

replace github.com/hive-ao/go-platform-cli/pkg/output => ../../pkg/output

replace github.com/hive-ao/go-platform-cli/pkg/rawapi => ../../pkg/rawapi

replace github.com/hive-ao/go-platform-cli/pkg/oauthlogin => ../../pkg/oauthlogin
