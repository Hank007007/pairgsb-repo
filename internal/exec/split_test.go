package exec

import (
	"context"
	"testing"
)

func TestSplitStatementsSimpleScript(t *testing.T) {
	script := "ALTER TABLE t ADD COLUMN a INT;\nALTER TABLE t ADD COLUMN b INT;\n"
	got, err := SplitStatements(script)
	if err != nil {
		t.Fatalf("SplitStatements: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d statements, want 2: %#v", len(got), got)
	}
	if got[0] != "ALTER TABLE t ADD COLUMN a INT" {
		t.Fatalf("statement 0 = %q", got[0])
	}
	if got[1] != "ALTER TABLE t ADD COLUMN b INT" {
		t.Fatalf("statement 1 = %q", got[1])
	}
}

func TestSplitStatementsIgnoresTrailingTerminator(t *testing.T) {
	got, err := SplitStatements("SELECT 1;\n")
	if err != nil {
		t.Fatalf("SplitStatements: %v", err)
	}
	if len(got) != 1 || got[0] != "SELECT 1" {
		t.Fatalf("got %#v, want [SELECT 1]", got)
	}
}

type fakeTx struct {
	executed   []string
	committed  bool
	rolledBack bool
	failAt     int
}

func (tx *fakeTx) Exec(_ context.Context, statement string) error {
	tx.executed = append(tx.executed, statement)
	if tx.failAt > 0 && len(tx.executed) == tx.failAt {
		return errTest
	}
	return nil
}

func (tx *fakeTx) Commit(context.Context) error { tx.committed = true; return nil }
func (tx *fakeTx) Rollback(context.Context) error {
	tx.rolledBack = true
	return nil
}

type fakeDB struct{ tx *fakeTx }

func (db fakeDB) Begin(context.Context) (Tx, error) { return db.tx, nil }

type testError string

func (e testError) Error() string { return string(e) }

const errTest = testError("exec failed")

func TestExecuteRunsAllStatementsAndCommits(t *testing.T) {
	tx := &fakeTx{}
	if err := Execute(context.Background(), fakeDB{tx: tx}, "SELECT 1;\nSELECT 2;\n"); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(tx.executed) != 2 {
		t.Fatalf("executed %d statements, want 2", len(tx.executed))
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("committed=%v rolledBack=%v, want commit only", tx.committed, tx.rolledBack)
	}
}

func TestExecuteRollsBackOnFailure(t *testing.T) {
	tx := &fakeTx{failAt: 2}
	err := Execute(context.Background(), fakeDB{tx: tx}, "SELECT 1;\nSELECT 2;\nSELECT 3;\n")
	if err == nil {
		t.Fatal("Execute = nil, want error")
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("committed=%v rolledBack=%v, want rollback only", tx.committed, tx.rolledBack)
	}
}
