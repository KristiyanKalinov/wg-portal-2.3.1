package adapters

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"github.com/h44z/wg-portal/internal/domain"
)

const maxProblemEvents = 20000

type peerProblemEventRow struct {
	PeerID              string         `gorm:"column:peer_id"`
	DisplayName         sql.NullString `gorm:"column:display_name"`
	UserIdentifier      sql.NullString `gorm:"column:user_identifier"`
	InterfaceIdentifier sql.NullString `gorm:"column:interface_identifier"`
	Reason              sql.NullString `gorm:"column:reason"`
	OccurredAt          sql.NullString `gorm:"column:occurred_at"`
	DurationSec         sql.NullInt64  `gorm:"column:duration_sec"`
}

type peerProblemAggregate struct {
	stats        domain.PeerProblemStats
	durationSum  int64
	durationHits int64
	reasonCounts map[string]int64
	lastAt       time.Time
}

func (r *SqlRepo) GetTopPeerProblems(
	ctx context.Context,
	ifaceId domain.InterfaceIdentifier,
	limit int,
	window time.Duration,
) ([]domain.PeerProblemStats, error) {
	if limit <= 0 || limit > 20 {
		limit = 5
	}
	if window <= 0 {
		window = 168 * time.Hour
	}
	since := time.Now().UTC().Add(-window)

	tx := r.db.WithContext(ctx).Table("peer_connection_events AS e").
		Select(`e.peer_id,
			COALESCE(p.display_name, '') AS display_name,
			COALESCE(p.user_identifier, '') AS user_identifier,
			COALESCE(p.interface_identifier, '') AS interface_identifier,
			COALESCE(e.reason, '') AS reason,
			e.occurred_at,
			e.duration_sec`).
		Joins("LEFT JOIN peers p ON p.identifier = e.peer_id").
		Where("e.event_type = ? AND e.occurred_at >= ?", domain.PeerEventDisconnect, since).
		Where("COALESCE(e.reason, '') <> ?", domain.PeerDisconnectReasonAdminDisabled)
	if ifaceId != "" {
		tx = tx.Where("p.interface_identifier = ?", ifaceId)
	}
	tx = tx.Order("e.occurred_at DESC").Limit(maxProblemEvents)

	var events []peerProblemEventRow
	if err := tx.Scan(&events).Error; err != nil {
		return nil, err
	}

	aggregates := make(map[domain.PeerIdentifier]*peerProblemAggregate)
	for _, ev := range events {
		peerID := domain.PeerIdentifier(ev.PeerID)
		if peerID == "" {
			continue
		}
		agg := aggregates[peerID]
		if agg == nil {
			agg = &peerProblemAggregate{
				stats: domain.PeerProblemStats{
					PeerID:              peerID,
					DisplayName:         ev.DisplayName.String,
					UserIdentifier:      domain.UserIdentifier(ev.UserIdentifier.String),
					InterfaceIdentifier: domain.InterfaceIdentifier(ev.InterfaceIdentifier.String),
				},
				reasonCounts: make(map[string]int64),
			}
			aggregates[peerID] = agg
		}

		reason := ev.Reason.String
		if reason == "" {
			reason = domain.PeerDisconnectReasonUnknown
		}
		agg.reasonCounts[reason]++
		agg.stats.FlapCount++

		if ev.DurationSec.Valid && ev.DurationSec.Int64 > 0 {
			agg.durationSum += ev.DurationSec.Int64
			agg.durationHits++
			if ev.DurationSec.Int64 < 300 {
				agg.stats.ShortSessionCount++
			}
		}

		occurredAt, err := parseDbTimestamp(ev.OccurredAt.String)
		if err == nil && occurredAt.After(agg.lastAt) {
			agg.lastAt = occurredAt
			agg.stats.LastReason = reason
			agg.stats.LastDisconnectAt = &occurredAt
		}
	}

	out := make([]domain.PeerProblemStats, 0, len(aggregates))
	for _, agg := range aggregates {
		if agg.durationHits > 0 {
			agg.stats.AvgSessionSeconds = agg.durationSum / agg.durationHits
		}
		agg.stats.ReasonCounts = agg.reasonCounts

		reasons := make([]string, 0, len(agg.reasonCounts))
		for reason := range agg.reasonCounts {
			reasons = append(reasons, reason)
		}
		sort.Slice(reasons, func(i, j int) bool {
			if agg.reasonCounts[reasons[i]] != agg.reasonCounts[reasons[j]] {
				return agg.reasonCounts[reasons[i]] > agg.reasonCounts[reasons[j]]
			}
			return reasons[i] < reasons[j]
		})
		if len(reasons) > 0 {
			agg.stats.MostFrequentReason = reasons[0]
			agg.stats.MostFrequentReasonCount = agg.reasonCounts[reasons[0]]
		}

		score := agg.stats.FlapCount*10 + agg.stats.ShortSessionCount*5
		if agg.stats.AvgSessionSeconds > 0 && agg.stats.AvgSessionSeconds < 300 {
			score += 10
		}
		agg.stats.Score = score
		out = append(out, agg.stats)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].FlapCount != out[j].FlapCount {
			return out[i].FlapCount > out[j].FlapCount
		}
		if out[i].ShortSessionCount != out[j].ShortSessionCount {
			return out[i].ShortSessionCount > out[j].ShortSessionCount
		}
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].LastDisconnectAt == nil {
			return false
		}
		if out[j].LastDisconnectAt == nil {
			return true
		}
		return out[i].LastDisconnectAt.After(*out[j].LastDisconnectAt)
	})

	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func parseDbTimestamp(value string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		time.RFC3339Nano,
	}
	var err error
	for _, layout := range layouts {
		var parsed time.Time
		parsed, err = time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, err
}
