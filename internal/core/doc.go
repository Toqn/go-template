// Package core contains domain types, business rules, and the interfaces they
// need from the outside world, such as repositories and clients. Adapters
// implement those interfaces.
//
// Core may import only the standard library, except net/http and database/sql,
// and other core packages. depguard enforces this; see .golangci.yml.
package core
