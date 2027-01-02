package store

import (
	"context"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type ActorKind string

const (
	ActorKindMember ActorKind = "member"
	ActorKindSystem ActorKind = "system"
)

func (ActorKind) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: []any{string(ActorKindMember), string(ActorKindSystem)}}
}

type ChangedBy struct{ memberID string }

var ChangedBySystem = ChangedBy{}

func ChangedByMember(id string) ChangedBy { return ChangedBy{memberID: id} }

func (c ChangedBy) kind() ActorKind {
	if c.memberID == "" {
		return ActorKindSystem
	}
	return ActorKindMember
}

func (c ChangedBy) memberIDOrNil() *string {
	if c.memberID == "" {
		return nil
	}
	return &c.memberID
}

type Actor struct {
	Kind ActorKind `json:"kind"`
	ID   *string   `json:"id,omitempty" format:"uuid"`
	Name *string   `json:"name,omitempty" gorm:"->"`
}

type MemberActor struct {
	Kind string  `json:"kind" enum:"member"`
	ID   *string `json:"id,omitempty" format:"uuid" doc:"Absent once the member has been deleted."`
	Name *string `json:"name,omitempty" doc:"Preferred name, else full name, else email. Absent once the member has been deleted."`
}

type SystemActor struct {
	Kind string `json:"kind" enum:"system"`
}

func (Actor) Schema(r huma.Registry) *huma.Schema {
	member := r.Schema(reflect.TypeFor[MemberActor](), true, "MemberActor")
	system := r.Schema(reflect.TypeFor[SystemActor](), true, "SystemActor")
	return &huma.Schema{
		OneOf: []*huma.Schema{member, system},
		Discriminator: &huma.Discriminator{
			PropertyName: "kind",
			Mapping:      map[string]string{string(ActorKindMember): member.Ref, string(ActorKindSystem): system.Ref},
		},
	}
}

const (
	capabilityGranted = "granted"
	capabilityRevoked = "revoked"
)

type CapabilityGrantEvent struct {
	ID         string    `json:"id" format:"uuid" gorm:"primaryKey;default:gen_random_uuid()"`
	UserID     string    `json:"-"`
	Capability string    `json:"capability" doc:"May name a capability no longer in the catalog."`
	Modifier   string    `json:"modifier,omitempty" doc:"Absent for the capability itself."`
	Action     string    `json:"action" enum:"granted,revoked"`
	Actor      Actor     `json:"actor" gorm:"embedded;embeddedPrefix:actor_"`
	OccurredAt time.Time `json:"occurredAt" gorm:"default:now()" doc:"Events from one change share this time and actor."`

	SequenceNumber int64 `json:"-" gorm:"->"`
}

func (s *Store) CapabilityHistory(ctx context.Context, userID string, before *int64, limit int) (events []CapabilityGrantEvent, more bool, err error) {
	query := s.db.WithContext(ctx).Table("capability_grant_events e").
		Select("e.*, coalesce(a.preferred_name, a.full_name, a.email, 'User ' || a.id) AS actor_name").
		Joins("LEFT JOIN users a ON a.id = e.actor_id").
		Where("e.user_id = ?", userID)
	if before != nil {
		query = query.Where("e.sequence_number < ?", *before)
	}
	if err := query.Order("e.sequence_number DESC").Limit(limit + 1).Find(&events).Error; err != nil {
		return nil, false, err
	}
	events, more = splitPage(events, limit)
	return events, more, nil
}
