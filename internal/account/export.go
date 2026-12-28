// SPDX-License-Identifier: Elastic-2.0

package account

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// maxExportRows bounds the identities and the keys of one export.
const maxExportRows = 10000

// Export is everything the board stores about one person, without credentials and their hashes.
type Export struct {
	Account     sqlcgen.ExportAccountRow
	Profile     accounts.ProfileExport
	Identities  []sqlcgen.ExportIdentitiesRow
	Keys        []sqlcgen.ExportKeysRow
	Memberships []sqlcgen.ExportMembershipsRow
}

// Read collects the export of a person. The caller has checked that it is the person who asks.
func Read(ctx context.Context, pool *pgxpool.Pool, svc *accounts.Service, id uuid.UUID) (Export, error) {
	q := sqlcgen.New(pool)
	var out Export
	var err error
	if out.Account, err = q.ExportAccount(ctx, id); err != nil {
		return Export{}, fmt.Errorf("export the account: %w", err)
	}
	if out.Profile, err = svc.ExportProfile(ctx, id); err != nil {
		return Export{}, fmt.Errorf("export the profile: %w", err)
	}
	if out.Identities, err = q.ExportIdentities(ctx, sqlcgen.ExportIdentitiesParams{AccountID: id, MaxRows: maxExportRows}); err != nil {
		return Export{}, fmt.Errorf("export the identities: %w", err)
	}
	if out.Keys, err = q.ExportKeys(ctx, sqlcgen.ExportKeysParams{AccountID: id, MaxRows: maxExportRows}); err != nil {
		return Export{}, fmt.Errorf("export the keys: %w", err)
	}
	if out.Memberships, err = q.ExportMemberships(ctx, sqlcgen.ExportMembershipsParams{UserID: id, MaxRows: maxExportRows}); err != nil {
		return Export{}, fmt.Errorf("export the memberships: %w", err)
	}
	return out, nil
}
