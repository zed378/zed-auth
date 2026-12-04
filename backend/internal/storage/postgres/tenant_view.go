package postgres

import (
	"context"
	"errors"
)

// WithTenant runs fn with a tenant view of the existing transaction. It does
// not commit: the enclosing transaction owns atomicity, including audit writes.
func (t *Tx) WithTenant(ctx context.Context, orgID string, fn func(*Tx) error) error {
	if !t.IsInstanceScoped() {
		return errors.New("tenant view requires an instance-scoped transaction")
	}
	if orgID == "" {
		return ErrEmptyOrgID
	}
	if _, err := t.Exec(ctx, `SELECT set_config('app.current_org_id', $1, true)`, orgID); err != nil {
		return err
	}
	err := fn(&Tx{tx: t.tx, orgID: orgID})
	_, restoreErr := t.Exec(ctx, `SELECT set_config('app.current_org_id', $1, true)`, t.orgID)
	if err != nil {
		return err
	}
	return restoreErr
}
