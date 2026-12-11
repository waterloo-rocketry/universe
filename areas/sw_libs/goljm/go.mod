module github.com/waterloo-rocketry/universe/areas/sw_libs/goljm

go 1.27.0

require (
	github.com/ebitengine/purego v0.11.3
	golang.org/x/sys v0.51.0
)

require (
	github.com/fzipp/gocyclo v0.6.0 // indirect
	github.com/uudashr/gocognit v1.3.0 // indirect
	golang.org/x/mod v0.33.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/tools v0.42.0 // indirect
)

tool (
	github.com/fzipp/gocyclo/cmd/gocyclo
	github.com/uudashr/gocognit/cmd/gocognit
)
