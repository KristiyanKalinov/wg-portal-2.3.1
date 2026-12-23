package adapters

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/h44z/wg-portal/internal/config"
	"github.com/h44z/wg-portal/internal/domain"
)

func newGroupTestRepo(t *testing.T) (*SqlRepo, context.Context) {
	t.Helper()
	db := newTestDB(t)
	require.NoError(t, db.AutoMigrate(&domain.Group{}, &domain.Peer{}, &domain.Cidr{}))
	repo := &SqlRepo{db: db, cfg: &config.Config{}}
	ctx := domain.SetUserInfo(context.Background(), domain.SystemAdminContextUserInfo())
	return repo, ctx
}

func TestSqlRepo_GroupCRUD(t *testing.T) {
	repo, ctx := newGroupTestRepo(t)

	created, err := repo.CreateGroup(ctx, &domain.Group{Name: " sales ", Description: " Sales team "})
	require.NoError(t, err)
	assert.Equal(t, "sales", created.Name)
	assert.Equal(t, "Sales team", created.Description)
	assert.False(t, created.CreatedAt.IsZero())

	_, err = repo.CreateGroup(ctx, &domain.Group{Name: "sales"})
	require.ErrorIs(t, err, domain.ErrDuplicateEntry)

	peer1 := domain.Peer{Identifier: "peer-1", Group: "sales"}
	peer2 := domain.Peer{Identifier: "peer-2", Group: "sales"}
	peer3 := domain.Peer{Identifier: "peer-3"}
	require.NoError(t, repo.db.Create(&[]domain.Peer{peer1, peer2, peer3}).Error)

	group, err := repo.GetGroup(ctx, "sales")
	require.NoError(t, err)
	assert.Equal(t, 2, group.PeerCount)

	all, err := repo.GetAllGroups(ctx)
	require.NoError(t, err)
	require.Len(t, all, 1)
	assert.Equal(t, "sales", all[0].Name)
	assert.Equal(t, 2, all[0].PeerCount)

	_, err = repo.CreateGroup(ctx, &domain.Group{Name: "support"})
	require.NoError(t, err)

	_, err = repo.UpdateGroup(ctx, "sales", &domain.Group{Name: "support"})
	require.ErrorIs(t, err, domain.ErrDuplicateEntry)

	renamed, err := repo.UpdateGroup(ctx, "sales", &domain.Group{Name: "sales-emea", Description: "EMEA sales"})
	require.NoError(t, err)
	assert.Equal(t, "sales-emea", renamed.Name)
	assert.Equal(t, "EMEA sales", renamed.Description)
	assert.Equal(t, 2, renamed.PeerCount)

	_, err = repo.GetGroup(ctx, "sales")
	require.ErrorIs(t, err, domain.ErrNotFound)

	var peers []domain.Peer
	require.NoError(t, repo.db.Order("identifier").Find(&peers).Error)
	require.Len(t, peers, 3)
	assert.Equal(t, "sales-emea", peers[0].Group)
	assert.Equal(t, "sales-emea", peers[1].Group)
	assert.Equal(t, "", peers[2].Group)

	require.NoError(t, repo.DeleteGroup(ctx, "sales-emea"))

	_, err = repo.GetGroup(ctx, "sales-emea")
	require.ErrorIs(t, err, domain.ErrNotFound)
	require.NoError(t, repo.db.Find(&peers).Error)
	for _, p := range peers {
		assert.Equal(t, "", p.Group)
	}
}

func TestMigration_SeedsExistingPeerGroups(t *testing.T) {
	db := newTestDB(t)
	require.NoError(t, db.AutoMigrate(
		&SysStat{},
		&domain.Group{},
		&domain.Peer{},
		&domain.Cidr{},
	))
	require.NoError(t, db.Create(&SysStat{SchemaVersion: 4, MigratedAt: time.Now()}).Error)
	require.NoError(t, db.Create(&[]domain.Peer{
		{Identifier: "peer-a", Group: "legacy"},
		{Identifier: "peer-b", Group: "legacy"},
		{Identifier: "peer-c", Group: ""},
	}).Error)

	repo := &SqlRepo{db: db, cfg: &config.Config{}}
	require.NoError(t, repo.migrate())

	var latest SysStat
	require.NoError(t, db.Order("schema_version DESC").First(&latest).Error)
	assert.Equal(t, uint64(5), latest.SchemaVersion)

	groups, err := repo.GetAllGroups(context.Background())
	require.NoError(t, err)
	require.Len(t, groups, 1)
	assert.Equal(t, "legacy", groups[0].Name)
	assert.Equal(t, 2, groups[0].PeerCount)
}
