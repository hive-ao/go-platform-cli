module github.com/hive-ao/go-platform-cli/pkg/rawapi

go 1.25.0

require (
	github.com/hive-ao/go-platform-cli/pkg/guard v0.0.0
	github.com/spf13/pflag v1.0.10
)

require gopkg.in/yaml.v3 v3.0.1 // indirect

replace github.com/hive-ao/go-platform-cli/pkg/guard => ../guard
