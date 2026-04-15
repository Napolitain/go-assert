// Package assert provides panic-based runtime assertions, scoped protocol guards,
// and semantic trace specifications.
//
// The zero value of the guard types is ready to use. Guards that enforce
// obligations across a scope expose a Check method intended for use with defer.
package assert
