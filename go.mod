module github.com/gmcorenet/bundle-notification

go 1.26.2

require github.com/gmcorenet/sdk/gmcore-bundle v0.0.0

require (
	github.com/kr/text v0.2.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace (
	github.com/gmcorenet/sdk/gmcore-bundle => ../../sdks/gmcore-bundle
	github.com/gmcorenet/sdk/gmcore-mailer => ../../sdks/gmcore-mailer
	github.com/gmcorenet/sdk/gmcore-messenger => ../../sdks/gmcore-messenger
	github.com/gmcorenet/sdk/gmcore-notifier => ../../sdks/gmcore-notifier
	github.com/gmcorenet/sdk/gmcore-templating => ../../sdks/gmcore-templating
)
