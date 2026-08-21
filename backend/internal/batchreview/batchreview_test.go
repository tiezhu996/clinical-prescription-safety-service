package batchreview

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type trackedSource struct{ active, max int }
type trackedReader struct {
	io.Reader
	source *trackedSource
}

func (r *trackedReader) Close() error { r.source.active--; return nil }
func (s *trackedSource) Open(id string) (io.ReadCloser, error) {
	s.active++
	if s.active > s.max {
		s.max = s.active
	}
	return &trackedReader{strings.NewReader(id), s}, nil
}

func TestSourceReaderClosesEachItemPromptly(t *testing.T) {
	source := &trackedSource{}
	if _, err := NewSourceReader(source).ReadAll([]string{"a", "b", "c"}); err != nil {
		t.Fatal(err)
	}
	if source.active != 0 || source.max != 1 {
		t.Fatalf("active=%d max=%d", source.active, source.max)
	}
}

type fakeTx struct {
	committed, rolled bool
	rollbackErr       error
}

func (t *fakeTx) Commit() error   { t.committed = true; return nil }
func (t *fakeTx) Rollback() error { t.rolled = true; return t.rollbackErr }

func TestTransactionRunnerPreservesPrimaryError(t *testing.T) {
	primary := errors.New("write failed")
	tx := &fakeTx{rollbackErr: errors.New("rollback failed")}
	err := NewTransactionRunner(func() (Transaction, error) { return tx, nil }).Within(func(Transaction) error { return primary })
	if !errors.Is(err, primary) || !tx.rolled || tx.committed {
		t.Fatalf("err=%v rolled=%v committed=%v", err, tx.rolled, tx.committed)
	}
}

type fakeLease struct{ released bool }

func (l *fakeLease) Release() error { l.released = true; return nil }

func TestLeaseGuardReleasesOnFailure(t *testing.T) {
	lease := &fakeLease{}
	primary := errors.New("review failed")
	err := (LeaseGuard{}).Run(lease, func() error { return primary })
	if !lease.released || !errors.Is(err, primary) {
		t.Fatalf("released=%v err=%v", lease.released, err)
	}
}

type fakeSink struct {
	applied []string
	undone  []string
}

func (s *fakeSink) Apply(item string) error {
	if item == "bad" {
		return errors.New("bad item")
	}
	s.applied = append(s.applied, item)
	return nil
}
func (s *fakeSink) Undo(item string) error { s.undone = append(s.undone, item); return nil }

func TestRunnerRollsBackPartialBatch(t *testing.T) {
	sink := &fakeSink{}
	err := NewRunner(sink).Execute([]string{"a", "b", "bad", "c"})
	if err == nil || strings.Join(sink.undone, ",") != "b,a" {
		t.Fatalf("err=%v undone=%v", err, sink.undone)
	}
}
