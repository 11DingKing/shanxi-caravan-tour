package audit

import (
	"context"
	"database/sql"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"time"
)

type Recorder struct{ Repo store.Audits }

func (r Recorder) Write(ctx context.Context, actor, entity, entityID, action, outcome, request, detail string) error {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	if !ok {
		return domain.ErrInvalidState
	}
	return r.Repo.Record(ctx, tx, domain.Audit{ActorID: actor, EntityType: entity, EntityID: entityID, Action: action, Outcome: outcome, RequestID: request, Detail: detail, CreatedAt: time.Now()})
}

type txKey struct{}
