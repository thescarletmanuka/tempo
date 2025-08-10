package api

//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -config codegen.cfg.yaml ../../api/openapi.yaml
//go:generate go run github.com/lerenn/asyncapi-codegen/cmd/asyncapi-codegen -p api -o events.gen.go -i ../../api/asyncapi.yaml
