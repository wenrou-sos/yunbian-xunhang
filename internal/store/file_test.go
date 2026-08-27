package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
	"yunbian-xunhang/internal/domain"
)

func TestFilePersistenceRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "state.json")
	persistence, err := NewFilePersistence(path)
	if err != nil {
		t.Fatal(err)
	}
	state := NewState()
	farm, err := domain.NewFarm("测试农场", "河套地区", "Asia/Shanghai", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	state.Farms[farm.ID] = farm
	if err := persistence.Save(context.Background(), state); err != nil {
		t.Fatal(err)
	}
	loaded, err := persistence.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Farms[farm.ID].Name != "测试农场" {
		t.Fatalf("loaded=%v", loaded.Farms)
	}
}
func TestTransactionRollbackOnError(t *testing.T) {
	repo := NewMemoryRepository(NewState(), nil)
	expected := domain.NewError(domain.CodeInvalid, "取消")
	err := repo.Update(context.Background(), func(tx Tx) error {
		farm, _ := domain.NewFarm("回滚农场", "测试区域", "UTC", time.Now())
		tx.State().Farms[farm.ID] = farm
		return expected
	})
	if err != expected {
		t.Fatalf("err=%v", err)
	}
	_ = repo.View(context.Background(), func(view View) error {
		if len(view.State().Farms) != 0 {
			t.Fatal("失败事务不应提交")
		}
		return nil
	})
}
