package wireguard

import (
	"context"
	"time"

	"github.com/h44z/wg-portal/internal/domain"
)

func (m Manager) GetTopPeerProblems(ctx context.Context, id domain.InterfaceIdentifier, limit int, window time.Duration) ([]domain.PeerProblemStats, error) {
	if id != "" {
		if err := m.checkInterfaceAccess(ctx, id); err != nil {
			return nil, err
		}
	} else {
		if err := domain.ValidateAdminAccessRights(ctx); err != nil {
			return nil, err
		}
	}
	return m.db.GetTopPeerProblems(ctx, id, limit, window)
}
