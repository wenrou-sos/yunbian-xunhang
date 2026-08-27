package store

import (
	"context"
	"yunbian-xunhang/internal/domain"
)

type View interface {
	State() *State
	Farm(domain.ID) (domain.Farm, error)
	Field(domain.ID) (domain.Field, error)
	Device(domain.ID) (domain.Device, error)
	Template(domain.ID) (domain.Template, error)
	TemplateVersion(domain.ID) (domain.TemplateVersion, error)
	Rollout(domain.ID) (domain.Rollout, error)
	Command(domain.ID) (domain.Command, error)
	WeatherEvent(domain.ID) (domain.WeatherEvent, error)
	Drift(domain.ID) (domain.Drift, error)
	Schedule(domain.ID) (domain.IrrigationSchedule, error)
}

type Tx interface {
	View
	AppendAudit(domain.AuditEvent)
	CheckRevision(actual, expected domain.Revision) error
}

type Repository interface {
	View(context.Context, func(View) error) error
	Update(context.Context, func(Tx) error) error
	Close() error
}

type Persistence interface {
	Load(context.Context) (*State, error)
	Save(context.Context, *State) error
}
