package app

import (
	"context"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) ListFarms(ctx context.Context) ([]domain.Farm, error) {
	var result []domain.Farm
	err := a.Repo.View(ctx, func(view store.View) error { result = store.Farms(view.State()); return nil })
	return result, err
}
func (a *App) CreateFarm(ctx context.Context, name, region, timezone, actor string) (domain.Farm, error) {
	now := a.Clock.Now()
	farm, err := domain.NewFarm(name, region, timezone, now)
	if err != nil {
		return domain.Farm{}, err
	}
	err = a.Repo.Update(ctx, func(tx store.Tx) error {
		for _, existing := range tx.State().Farms {
			if existing.Name == farm.Name {
				return domain.NewError(domain.CodeConflict, "农场名称已经存在")
			}
		}
		tx.State().Farms[farm.ID] = farm
		event, err := domain.NewAudit(farm.ID, actor, "farm.created", "farm", farm.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event)
		return nil
	})
	return farm, err
}

func (a *App) ListFields(ctx context.Context, farmID domain.ID) ([]domain.Field, error) {
	var result []domain.Field
	err := a.Repo.View(ctx, func(view store.View) error {
		if _, err := view.Farm(farmID); err != nil {
			return err
		}
		result = store.FieldsByFarm(view.State(), farmID)
		return nil
	})
	return result, err
}
func (a *App) CreateField(ctx context.Context, farmID domain.ID, name, crop, timezone string, soil domain.SoilType, area float64, windows []domain.LocalWindow, actor string) (domain.Field, error) {
	now := a.Clock.Now()
	field, err := domain.NewField(farmID, name, crop, timezone, soil, area, windows, now)
	if err != nil {
		return domain.Field{}, err
	}
	err = a.Repo.Update(ctx, func(tx store.Tx) error {
		farm, err := tx.Farm(farmID)
		if err != nil {
			return err
		}
		if !farm.Active {
			return domain.NewError(domain.CodeInvalidState, "农场已停用")
		}
		for _, existing := range tx.State().Fields {
			if existing.FarmID == farmID && existing.Name == field.Name {
				return domain.NewError(domain.CodeConflict, "地块名称已经存在")
			}
		}
		tx.State().Fields[field.ID] = field
		event, err := domain.NewAudit(farmID, actor, "field.created", "field", field.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event)
		return nil
	})
	return field, err
}
