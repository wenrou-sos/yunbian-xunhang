package store

import (
	"context"
	"sync"
	"testing"
	"time"

	"yunbian-xunhang/internal/domain"
)

func TestConcurrentRepositoryUpdatesPreserveBothTransactions(t *testing.T) {
	repository := NewMemoryRepository(NewState(), nil)
	firstEntered := make(chan struct{})
	secondEntered := make(chan struct{})
	releaseFirst := make(chan struct{})
	errors := make(chan error, 2)

	var workers sync.WaitGroup
	workers.Add(2)
	go func() {
		defer workers.Done()
		errors <- repository.Update(context.Background(), func(tx Tx) error {
			close(firstEntered)
			<-releaseFirst
			tx.State().Farms["farm-concurrent-a"] = domain.Farm{}
			return nil
		})
	}()
	<-firstEntered
	go func() {
		defer workers.Done()
		errors <- repository.Update(context.Background(), func(tx Tx) error {
			close(secondEntered)
			tx.State().Farms["farm-concurrent-b"] = domain.Farm{}
			return nil
		})
	}()

	select {
	case <-secondEntered:
		close(releaseFirst)
	case <-time.After(500 * time.Millisecond):
		close(releaseFirst)
	}
	workers.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatalf("concurrent update returned error: %v", err)
		}
	}

	err := repository.View(context.Background(), func(view View) error {
		state := view.State()
		if _, ok := state.Farms["farm-concurrent-a"]; !ok {
			t.Error("first successful transaction was lost")
		}
		if _, ok := state.Farms["farm-concurrent-b"]; !ok {
			t.Error("second successful transaction was lost")
		}
		if state.Commit != 2 {
			t.Errorf("commit = %d, want 2 successful commits", state.Commit)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
