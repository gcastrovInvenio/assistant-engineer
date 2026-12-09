// Package conformance holds tests about the project itself rather than about
// one package: the plugin's own requirement documents must pass the plugin's
// own checks, every software requirement must have a proof, and the packaging
// (launcher, hook, manifests, skills, web files) must keep its promises.
//
// The package has no runtime code. It is compiled only by `go test`.
package conformance
