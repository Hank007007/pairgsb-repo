package exec

import (
	"context"
	"fmt"
)

// Tx is an open transaction.
type Tx interface {
	Exec(ctx context.Context, statement string) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// Beginner opens transactions on a database.
type Beginner interface {
	Begin(ctx context.Context) (Tx, error)
}

// Connector opens a connection for a dialect from a connection string.
type Connector interface {
	Connect(ctx context.Context, dsn string) (Beginner, error)
}

var connectors = map[string]Connector{}

// Register makes a connector available under a dialect name.
func Register(dialect string, connector Connector) {
	connectors[dialect] = connector
}

// Lookup returns the connector registered for a dialect.
func Lookup(dialect string) (Connector, error) {
	connector, ok := connectors[dialect]
	if !ok {
		return nil, fmt.Errorf("no connector registered for dialect %q", dialect)
	}
	return connector, nil
}

// Execute runs every statement of script inside one transaction. Execution
// stops at the first failing statement and the transaction is rolled back.
func Execute(ctx context.Context, db Beginner, script string) error {
	statements, err := SplitStatements(script)
	if err != nil {
		return err
	}
	if len(statements) == 0 {
		return nil
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	for index, statement := range statements {
		if err := tx.Exec(ctx, statement); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("statement %d: %w", index+1, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
