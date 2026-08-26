package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type FilePersistence struct {
	path string
	mode os.FileMode
}

func NewFilePersistence(path string) (*FilePersistence, error) {
	if path == "" {
		return nil, errors.New("数据文件路径不能为空")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("解析数据路径: %w", err)
	}
	return &FilePersistence{path: absolute, mode: 0o600}, nil
}

func (p *FilePersistence) Path() string { return p.path }

func (p *FilePersistence) Load(ctx context.Context) (*State, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file, err := os.Open(p.path)
	if errors.Is(err, os.ErrNotExist) {
		return NewState(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("打开数据文件: %w", err)
	}
	defer file.Close()
	decoder := json.NewDecoder(io.LimitReader(file, 64<<20))
	decoder.DisallowUnknownFields()
	var state State
	if err := decoder.Decode(&state); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidSnapshot, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, ErrInvalidSnapshot
		}
		return nil, fmt.Errorf("%w: %v", ErrInvalidSnapshot, err)
	}
	state.Normalize()
	return &state, nil
}

func (p *FilePersistence) Save(ctx context.Context, state *State) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	directory := filepath.Dir(p.path)
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return fmt.Errorf("创建数据目录: %w", err)
	}
	temporary, err := os.CreateTemp(directory, ".yunbian-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时快照: %w", err)
	}
	name := temporary.Name()
	committed := false
	defer func() {
		temporary.Close()
		if !committed {
			_ = os.Remove(name)
		}
	}()
	if err := temporary.Chmod(p.mode); err != nil {
		return fmt.Errorf("设置快照权限: %w", err)
	}
	encoder := json.NewEncoder(temporary)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(state); err != nil {
		return fmt.Errorf("编码快照: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("刷新快照: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("关闭快照: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	backup := p.path + ".previous"
	if _, err := os.Stat(p.path); err == nil {
		_ = os.Remove(backup)
		if err := os.Rename(p.path, backup); err != nil {
			return fmt.Errorf("备份当前快照: %w", err)
		}
	}
	if err := os.Rename(name, p.path); err != nil {
		_ = os.Rename(backup, p.path)
		return fmt.Errorf("提交数据快照: %w", err)
	}
	committed = true
	_ = os.Remove(backup)
	return nil
}
