package store

import "fmt"

func Migrate(state *State) error {
	if state.SchemaVersion > CurrentSchemaVersion {
		return ErrSchemaTooNew
	}
	if state.SchemaVersion < 0 {
		return fmt.Errorf("%w: 负模式版本", ErrInvalidSnapshot)
	}
	if state.SchemaVersion == 0 {
		migrateZeroToOne(state)
	}
	if state.SchemaVersion != CurrentSchemaVersion {
		return fmt.Errorf("%w: 无法迁移版本 %d", ErrInvalidSnapshot, state.SchemaVersion)
	}
	state.Normalize()
	return nil
}

func migrateZeroToOne(state *State) {
	state.Normalize()
	state.SchemaVersion = 1
}
