package check

import (
	"grantmesh/internal/graph"
	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

// Request asks whether Subject holds Permission on Object.
type Request struct {
	Object     tuple.Object
	Permission string
	Subject    tuple.Subject
}

// Checker evaluates requests against a schema and a tuple store.
type Checker struct {
	Schema *schema.Schema
	Store  *tuple.Store
	Cache  *Cache
}

// New returns a checker with a fresh cache.
func New(s *schema.Schema, st *tuple.Store) *Checker {
	return &Checker{Schema: s, Store: st, Cache: NewCache()}
}

// Check reports whether the request's subject holds the requested permission.
func (c *Checker) Check(req Request) (bool, error) {
	td, ok := c.Schema.Types[req.Object.Type]
	if !ok {
		return false, errUnknownType(req.Object.Type)
	}
	if _, ok := td.Permissions[req.Permission]; !ok {
		return false, errUnknownPermission(req.Object.Type, req.Permission)
	}
	if err := tuple.ValidateSubject(req.Subject); err != nil {
		return false, err
	}

	k := key(c.Schema.Version, c.Store.Version(), req)
	if allowed, ok := c.Cache.get(k); ok {
		return allowed, nil
	}

	allowed, err := graph.Walk(c.Schema, c.Store, req.Object, req.Permission, req.Subject)
	if err != nil {
		return false, err
	}
	c.Cache.put(k, allowed)
	return allowed, nil
}

// Write validates and stores a tuple.
func (c *Checker) Write(t tuple.Tuple) error {
	if err := schema.ValidateTuple(c.Schema, t); err != nil {
		return err
	}
	c.Store.Insert(t)
	return nil
}

// Remove deletes a tuple from the store.
func (c *Checker) Remove(t tuple.Tuple) bool {
	return c.Store.Delete(t)
}
