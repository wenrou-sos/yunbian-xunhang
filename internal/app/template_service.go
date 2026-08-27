package app

import (
	"context"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) ListTemplates(ctx context.Context, farmID domain.ID) ([]domain.Template, error) {
	var result []domain.Template
	err := a.Repo.View(ctx, func(view store.View) error {
		if _, err := view.Farm(farmID); err != nil {
			return err
		}
		result = store.TemplatesByFarm(view.State(), farmID)
		return nil
	})
	return result, err
}
func (a *App) CreateTemplate(ctx context.Context, farmID domain.ID, name, description, actor string, parameters domain.IrrigationParameters) (domain.Template, error) {
	now := a.Clock.Now()
	template, err := domain.NewTemplate(farmID, name, description, now)
	if err != nil {
		return domain.Template{}, err
	}
	if _, err := template.AddVersion(parameters, actor, now); err != nil {
		return domain.Template{}, err
	}
	err = a.Repo.Update(ctx, func(tx store.Tx) error {
		if _, err := tx.Farm(farmID); err != nil {
			return err
		}
		for _, existing := range tx.State().Templates {
			if existing.FarmID == farmID && existing.Name == template.Name {
				return domain.NewError(domain.CodeConflict, "模板名称已经存在")
			}
		}
		tx.State().Templates[template.ID] = template
		event, err := domain.NewAudit(farmID, actor, "template.created", "template", template.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithDetail("version", "1"))
		return nil
	})
	return template, err
}
func (a *App) SubmitTemplateVersion(ctx context.Context, templateID, versionID domain.ID, actor string, expected domain.Revision) (domain.TemplateVersion, error) {
	now := a.Clock.Now()
	var result domain.TemplateVersion
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		template, err := tx.Template(templateID)
		if err != nil {
			return err
		}
		found := false
		for index := range template.Versions {
			if template.Versions[index].ID != versionID {
				continue
			}
			found = true
			if err := tx.CheckRevision(template.Versions[index].Revision, expected); err != nil {
				return err
			}
			before := string(template.Versions[index].Status)
			if err := template.Versions[index].Submit(actor, now); err != nil {
				return err
			}
			result = template.Versions[index]
			event, err := domain.NewAudit(template.FarmID, actor, "template_version.submitted", "template_version", versionID, now)
			if err != nil {
				return err
			}
			tx.AppendAudit(event.WithTransition(before, string(result.Status), "提交评审"))
			break
		}
		if !found {
			return domain.NewError(domain.CodeNotFound, "模板版本不存在")
		}
		template.Touch(now)
		tx.State().Templates[template.ID] = template
		return nil
	})
	return result, err
}
func (a *App) ReviewTemplateVersion(ctx context.Context, templateID, versionID domain.ID, approve bool, actor, reason string, expected domain.Revision) (domain.TemplateVersion, error) {
	now := a.Clock.Now()
	var result domain.TemplateVersion
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		template, err := tx.Template(templateID)
		if err != nil {
			return err
		}
		for index := range template.Versions {
			version := &template.Versions[index]
			if version.ID != versionID {
				continue
			}
			if err := tx.CheckRevision(version.Revision, expected); err != nil {
				return err
			}
			before := string(version.Status)
			if err := version.Review(approve, actor, reason, now); err != nil {
				return err
			}
			result = *version
			template.Touch(now)
			tx.State().Templates[template.ID] = template
			event, err := domain.NewAudit(template.FarmID, actor, "template_version.reviewed", "template_version", versionID, now)
			if err != nil {
				return err
			}
			tx.AppendAudit(event.WithTransition(before, string(version.Status), reason))
			return nil
		}
		return domain.NewError(domain.CodeNotFound, "模板版本不存在")
	})
	return result, err
}
