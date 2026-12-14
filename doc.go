// Package openapibuilder builds and validates OpenAPI 3.1.0 documents with
// Draft 2020-12 JSON Schema derivation from Go struct types via reflection and
// struct tags.
//
// This root package imports only the Go standard library and builds on 32-bit
// GOARCH=386. It provides the OpenAPI 3.1.0 document model, structural
// validation, deterministic JSON serialization, reflection-based schema
// derivation (honoring json and openapi struct tags), and a net/http handler
// for serving validated OpenAPI JSON.
//
// For Laravel for Go v0.3.0 route introspection and HTTP serving, import the
// sibling package github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder.
//
// Community package, not affiliated with Laravel.
package openapibuilder
