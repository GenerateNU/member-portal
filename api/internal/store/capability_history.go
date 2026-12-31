package store

import (
	"context"
	"reflect"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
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
	Name *string   `json:"name,omitempty"`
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

type CapabilityGrantEvent struct {
	ID         string    `json:"id" format:"uuid"`
	Capability string    `json:"capability" doc:"May name a capability no longer in the catalog."`
	Modifier   string    `json:"modifier,omitempty" doc:"Absent for the capability itself."`
	Action     string    `json:"action" enum:"granted,revoked"`
	Actor      Actor     `json:"actor"`
	OccurredAt time.Time `json:"occurredAt" doc:"Events from one change share this time and actor."`

	SequenceNumber int64 `json:"-"`
}

func (s *Store) CapabilityHistory(ctx context.Context, userID string, before *int64, limit int) (events []CapabilityGrantEvent, more bool, err error) {
	rows, err := s.pool.Query(ctx,
		`SELECT e.id, e.capability, e.modifier, e.action, e.actor_kind, e.actor_id,
		        coalesce(a.preferred_name, a.full_name, a.email, 'User ' || a.id), e.occurred_at, e.sequence_number
		 FROM capability_grant_events e LEFT JOIN users a ON a.id = e.actor_id
		 WHERE e.user_id = $1 AND ($2::bigint IS NULL OR e.sequence_number < $2)
		 ORDER BY e.sequence_number DESC
		 LIMIT $3`, userID, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	events, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (CapabilityGrantEvent, error) {
		var e CapabilityGrantEvent
		err := r.Scan(&e.ID, &e.Capability, &e.Modifier, &e.Action, &e.Actor.Kind, &e.Actor.ID, &e.Actor.Name, &e.OccurredAt, &e.SequenceNumber)
		return e, err
	})
	if err != nil {
		return nil, false, err
	}
	events, more = splitPage(events, limit)
	return events, more, nil
}
