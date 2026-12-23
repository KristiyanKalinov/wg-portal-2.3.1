package wireguard

import (
	"context"
	"log/slog"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/h44z/wg-portal/internal/app"
	"github.com/h44z/wg-portal/internal/config"
	"github.com/h44z/wg-portal/internal/domain"
)

type StatisticsDatabaseRepo interface {
	GetAllInterfaces(ctx context.Context) ([]domain.Interface, error)
	GetInterfacePeers(ctx context.Context, id domain.InterfaceIdentifier) ([]domain.Peer, error)
	GetPeer(ctx context.Context, id domain.PeerIdentifier) (*domain.Peer, error)
	UpdatePeerStatus(
		ctx context.Context,
		id domain.PeerIdentifier,
		updateFunc func(in *domain.PeerStatus) (*domain.PeerStatus, error),
	) error
	UpdateInterfaceStatus(
		ctx context.Context,
		id domain.InterfaceIdentifier,
		updateFunc func(in *domain.InterfaceStatus) (*domain.InterfaceStatus, error),
	) error
	DeletePeerStatus(ctx context.Context, id domain.PeerIdentifier) error
	SavePeerConnectionEvent(ctx context.Context, ev domain.PeerConnectionEvent) error
}

type StatisticsMetricsServer interface {
	UpdateInterfaceMetrics(status domain.InterfaceStatus)
	UpdatePeerMetrics(peer *domain.Peer, status domain.PeerStatus)
	RecordPeerProblemEvent(iface domain.InterfaceIdentifier, eventType, reason string)
}

type StatisticsEventBus interface {
	// Subscribe subscribes to a topic
	Subscribe(topic string, fn interface{}) error
	// Publish sends a message to the message bus.
	Publish(topic string, args ...any)
}

type pingJob struct {
	Peer    domain.Peer
	Backend domain.InterfaceBackend
}

type StatisticsCollector struct {
	cfg *config.Config
	bus StatisticsEventBus

	pingWaitGroup sync.WaitGroup
	pingJobs      chan pingJob

	db StatisticsDatabaseRepo
	wg *ControllerManager
	ms StatisticsMetricsServer

	peerChangeEvent chan domain.PeerIdentifier

	mu                sync.Mutex
	lastEndpointShift map[domain.PeerIdentifier]time.Time
}

// NewStatisticsCollector creates a new statistics collector.
func NewStatisticsCollector(
	cfg *config.Config,
	bus StatisticsEventBus,
	db StatisticsDatabaseRepo,
	wg *ControllerManager,
	ms StatisticsMetricsServer,
) (*StatisticsCollector, error) {
	c := &StatisticsCollector{
		cfg: cfg,
		bus: bus,

		db: db,
		wg: wg,
		ms: ms,
	}

	c.connectToMessageBus()

	return c, nil
}

// StartBackgroundJobs starts the background jobs for the statistics collector.
// This method is non-blocking and returns immediately.
func (c *StatisticsCollector) StartBackgroundJobs(ctx context.Context) {
	c.startPingWorkers(ctx)
	c.startInterfaceDataFetcher(ctx)
	c.startPeerDataFetcher(ctx)
}

func (c *StatisticsCollector) startInterfaceDataFetcher(ctx context.Context) {
	if !c.cfg.Statistics.CollectInterfaceData {
		return
	}

	go c.collectInterfaceData(ctx)

	slog.Debug("started interface data fetcher")
}

func (c *StatisticsCollector) collectInterfaceData(ctx context.Context) {
	// Start ticker
	ticker := time.NewTicker(c.cfg.Statistics.DataCollectionInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return // program stopped
		case <-ticker.C:
			interfaces, err := c.db.GetAllInterfaces(ctx)
			if err != nil {
				slog.Warn("failed to fetch all interfaces for data collection", "error", err)
				continue
			}

			for _, in := range interfaces {
				physicalInterface, err := c.wg.GetController(in).GetInterface(ctx, in.Identifier)
				if err != nil {
					slog.Warn("failed to load physical interface for data collection", "interface", in.Identifier,
						"error", err)
					continue
				}
				now := time.Now()
				err = c.db.UpdateInterfaceStatus(ctx, in.Identifier,
					func(i *domain.InterfaceStatus) (*domain.InterfaceStatus, error) {
						td := domain.CalculateTrafficDelta(
							string(in.Identifier),
							i.UpdatedAt, now,
							i.BytesTransmitted, physicalInterface.BytesUpload,
							i.BytesReceived, physicalInterface.BytesDownload,
						)
						i.UpdatedAt = now
						i.BytesReceived = physicalInterface.BytesDownload
						i.BytesTransmitted = physicalInterface.BytesUpload

						// Update prometheus metrics
						go c.updateInterfaceMetrics(*i)

						// Publish stats update event
						c.bus.Publish(app.TopicInterfaceStatsUpdated, td)

						return i, nil
					})
				if err != nil {
					slog.Warn("failed to update interface status", "interface", in.Identifier, "error", err)
				}
				slog.Debug("updated interface status", "interface", in.Identifier)
			}
		}
	}
}

func (c *StatisticsCollector) startPeerDataFetcher(ctx context.Context) {
	if !c.cfg.Statistics.CollectPeerData {
		return
	}

	go c.collectPeerData(ctx)

	slog.Debug("started peer data fetcher")
}

func (c *StatisticsCollector) collectPeerData(ctx context.Context) {
	// Start ticker
	ticker := time.NewTicker(c.cfg.Statistics.DataCollectionInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return // program stopped
		case <-ticker.C:
			interfaces, err := c.db.GetAllInterfaces(ctx)
			if err != nil {
				slog.Warn("failed to fetch all interfaces for peer data collection", "error", err)
				continue
			}

			for _, in := range interfaces {
				peers, err := c.wg.GetController(in).GetPeers(ctx, in.Identifier)
				if err != nil {
					slog.Warn("failed to fetch peers for data collection", "interface", in.Identifier, "error", err)
					continue
				}
				now := time.Now()
				type pendingEvent struct {
					status        domain.PeerStatus
					reason        string
					prevEP        string
					details       string
					adminDisabled bool
				}
				var disconnected []pendingEvent
				connectedBefore := 0
				currentEndpoints := make(map[string][]domain.PeerIdentifier)
				endpointChangedPeers := make(map[domain.PeerIdentifier]bool)
				rapidSwitchPeers := make(map[domain.PeerIdentifier]bool)
				for _, peer := range peers {
					var connectionStateChanged bool
					var endpointChanged bool
					var rapidSwitch bool
					var newPeerStatus domain.PeerStatus
					var prevEndpoint string
					var disconnectReason string
					err = c.db.UpdatePeerStatus(ctx, peer.Identifier,
						func(p *domain.PeerStatus) (*domain.PeerStatus, error) {
							wasConnected := p.IsConnected
							if wasConnected {
								connectedBefore++
							}
							prevEndpoint = p.Endpoint

							var lastHandshake *time.Time
							if !peer.LastHandshake.IsZero() {
								lastHandshake = &peer.LastHandshake
							}

							td := domain.CalculateTrafficDelta(
								string(peer.Identifier),
								p.UpdatedAt, now,
								p.BytesTransmitted, peer.BytesDownload,
								p.BytesReceived, peer.BytesUpload,
							)

							// calculate if session was restarted
							p.UpdatedAt = now
							p.LastSessionStart = c.getSessionStartTime(*p, peer.BytesUpload, peer.BytesDownload,
								lastHandshake)
							p.BytesReceived = peer.BytesUpload      // store bytes that where uploaded from the peer and received by the server
							p.BytesTransmitted = peer.BytesDownload // store bytes that where received from the peer and sent by the server
							p.Endpoint = peer.Endpoint
							p.LastHandshake = lastHandshake
							p.CalcConnected(c.cfg.Backend.ReKeyTimeoutInterval)

							if prevEndpoint != "" && p.Endpoint != "" && prevEndpoint != p.Endpoint {
								endpointChanged = true
							}

							if wasConnected != p.IsConnected {
								slog.Debug("peer connection state changed",
									"peer", peer.Identifier, "connected", p.IsConnected)
								connectionStateChanged = true
								newPeerStatus = *p // store new status for event publishing
							}

							// Update prometheus metrics
							go c.updatePeerMetrics(ctx, *p)

							// Publish stats update event
							c.bus.Publish(app.TopicPeerStatsUpdated, td)

							return p, nil
						})
					if err != nil {
						slog.Warn("failed to update peer status", "peer", peer.Identifier, "error", err)
						continue
					}
					slog.Debug("updated peer status", "peer", peer.Identifier)
					if host := endpointHost(peer.Endpoint); host != "" {
						currentEndpoints[host] = append(currentEndpoints[host], peer.Identifier)
					}

					if endpointChanged {
						endpointChangedPeers[peer.Identifier] = true
						rapidSwitch = c.isRapidEndpointSwitch(peer.Identifier, now)
						if rapidSwitch {
							rapidSwitchPeers[peer.Identifier] = true
						}
						reason := domain.PeerDisconnectReasonEndpointRoam
						details := "Endpoint changed between polling samples"
						if rapidSwitch {
							reason = domain.PeerDisconnectReasonRapidEndpoint
							details = "Fast endpoint switching detected (possible duplicated/shared key or unstable roaming client)"
						}
						c.saveEvent(ctx, in.Identifier, domain.NewPeerEndpointChangeEvent(peer.Identifier, prevEndpoint, peer.Endpoint, now, reason, details))
					}

					if connectionStateChanged {
						pendingIdx := -1
						if newPeerStatus.IsConnected {
							c.saveEvent(ctx, in.Identifier, domain.NewPeerConnectionEventWithReason(newPeerStatus, "", prevEndpoint, ""))
						} else {
							disconnectReason = c.classifyDisconnectReason(prevEndpoint, newPeerStatus.Endpoint, endpointChanged, rapidSwitch)
							disconnected = append(disconnected, pendingEvent{
								status: newPeerStatus,
								reason: disconnectReason,
								prevEP: prevEndpoint,
							})
							pendingIdx = len(disconnected) - 1
						}

						peerModel, err := c.db.GetPeer(ctx, peer.Identifier)
						if err != nil {
							slog.Error("failed to fetch peer for data collection", "peer", peer.Identifier, "error", err)
							continue
						}
						if pendingIdx >= 0 {
							disconnected[pendingIdx].adminDisabled = peerModel.IsDisabled()
						}
						c.bus.Publish(app.TopicPeerStateChanged, newPeerStatus, *peerModel)
					}
				}

				duplicatePeers := c.detectDuplicateEndpointUsage(ctx, in.Identifier, currentEndpoints, now)

				massDisconnect := c.isMassDisconnect(connectedBefore, len(disconnected))
				if massDisconnect {
					affected := make([]domain.PeerIdentifier, 0, len(disconnected))
					for _, ev := range disconnected {
						if !ev.adminDisabled {
							affected = append(affected, ev.status.PeerId)
						}
					}
					c.publishProblemAlert(in.Identifier, domain.PeerDisconnectReasonMassDisconnect, affected,
						"multiple peers disconnected in the same polling interval", now)
				}
				for _, ev := range disconnected {
					reason := ev.reason
					details := ""
					if ev.adminDisabled {
						reason = domain.PeerDisconnectReasonAdminDisabled
						details = "peer was disabled by an administrator"
					} else {
						if duplicatePeers[ev.status.PeerId] {
							reason = domain.PeerDisconnectReasonDuplicateEndpoint
							details = "peer endpoint collided with another peer (possible duplicated/shared key)"
						}
						if massDisconnect {
							reason = domain.PeerDisconnectReasonMassDisconnect
							if details != "" {
								details += "; "
							}
							details += "disconnect coincided with a mass disconnect event"
						}
						if details == "" && endpointChangedPeers[ev.status.PeerId] {
							details = "endpoint changed shortly before disconnect"
						}
						if details == "" && rapidSwitchPeers[ev.status.PeerId] {
							details = "rapid endpoint switching observed"
						}
					}
					c.saveEvent(ctx, in.Identifier, domain.NewPeerConnectionEventWithReason(ev.status, reason, ev.prevEP, details))
				}
			}
		}
	}
}

func (c *StatisticsCollector) getSessionStartTime(
	oldStats domain.PeerStatus,
	newReceived, newTransmitted uint64,
	latestHandshake *time.Time,
) *time.Time {
	if latestHandshake == nil {
		return nil // currently not connected
	}

	oldestHandshakeTime := time.Now().Add(-1 * c.cfg.Backend.ReKeyTimeoutInterval) // if a handshake is older than the rekey interval + grace-period, the peer is no longer connected
	switch {
	// old session was never initiated
	case oldStats.BytesReceived == 0 && oldStats.BytesTransmitted == 0 && (newReceived > 0 || newTransmitted > 0):
		return latestHandshake
	// session never received bytes -> first receive
	case oldStats.BytesReceived == 0 && newReceived > 0 && (oldStats.LastHandshake == nil || oldStats.LastHandshake.Before(oldestHandshakeTime)):
		return latestHandshake
	// session never transmitted bytes -> first transmit
	case oldStats.BytesTransmitted == 0 && newTransmitted > 0 && (oldStats.LastSessionStart == nil || oldStats.LastHandshake.Before(oldestHandshakeTime)):
		return latestHandshake
	// session restarted as newer send or transmit counts are lower
	case (newReceived != 0 && newReceived < oldStats.BytesReceived) || (newTransmitted != 0 && newTransmitted < oldStats.BytesTransmitted):
		return latestHandshake
	// session initiated (but some bytes were already transmitted
	case oldStats.LastSessionStart == nil && (newReceived > oldStats.BytesReceived || newTransmitted > oldStats.BytesTransmitted):
		return latestHandshake
	default:
		return oldStats.LastSessionStart
	}
}

func (c *StatisticsCollector) startPingWorkers(ctx context.Context) {
	if !c.cfg.Statistics.UsePingChecks {
		return
	}

	if c.pingJobs != nil {
		return // already started
	}

	c.pingWaitGroup = sync.WaitGroup{}
	c.pingWaitGroup.Add(c.cfg.Statistics.PingCheckWorkers)
	c.pingJobs = make(chan pingJob, c.cfg.Statistics.PingCheckWorkers)

	// start workers
	for i := 0; i < c.cfg.Statistics.PingCheckWorkers; i++ {
		go c.pingWorker(ctx)
	}

	// start cleanup goroutine
	go func() {
		c.pingWaitGroup.Wait()

		slog.Debug("stopped ping checks")
	}()

	go c.enqueuePingChecks(ctx)

	slog.Debug("started ping checks")
}

func (c *StatisticsCollector) enqueuePingChecks(ctx context.Context) {
	// Start ticker
	ticker := time.NewTicker(c.cfg.Statistics.PingCheckInterval)
	defer ticker.Stop()
	defer close(c.pingJobs)

	for {
		select {
		case <-ctx.Done():
			return // program stopped
		case <-ticker.C:
			interfaces, err := c.db.GetAllInterfaces(ctx)
			if err != nil {
				slog.Warn("failed to fetch all interfaces for ping checks", "error", err)
				continue
			}

			for _, in := range interfaces {
				peers, err := c.db.GetInterfacePeers(ctx, in.Identifier)
				if err != nil {
					slog.Warn("failed to fetch peers for ping checks", "interface", in.Identifier, "error", err)
					continue
				}
				for _, peer := range peers {
					c.pingJobs <- pingJob{
						Peer:    peer,
						Backend: in.Backend,
					}
				}
			}
		}
	}
}

func (c *StatisticsCollector) pingWorker(ctx context.Context) {
	defer c.pingWaitGroup.Done()
	for job := range c.pingJobs {
		peer := job.Peer
		backend := job.Backend

		var connectionStateChanged bool
		var newPeerStatus domain.PeerStatus

		peerPingable := c.isPeerPingable(ctx, backend, peer)
		slog.Debug("peer ping check completed", "peer", peer.Identifier, "pingable", peerPingable)

		now := time.Now()
		err := c.db.UpdatePeerStatus(ctx, peer.Identifier,
			func(p *domain.PeerStatus) (*domain.PeerStatus, error) {
				wasConnected := p.IsConnected

				if peerPingable {
					p.IsPingable = true
					p.LastPing = &now
				} else {
					p.IsPingable = false
					p.LastPing = nil
				}
				p.UpdatedAt = time.Now()
				p.CalcConnected(c.cfg.Backend.ReKeyTimeoutInterval)

				if wasConnected != p.IsConnected {
					connectionStateChanged = true
					newPeerStatus = *p // store new status for event publishing
				}

				// Update prometheus metrics
				go c.updatePeerMetrics(ctx, *p)

				return p, nil
			})
		if err != nil {
			slog.Warn("failed to update peer ping status", "peer", peer.Identifier, "error", err)
		} else {
			slog.Debug("updated peer ping status", "peer", peer.Identifier)
		}

		if connectionStateChanged {
			reason := ""
			if !newPeerStatus.IsConnected {
				reason = domain.PeerDisconnectReasonTimeout
				if !c.cfg.Statistics.UsePingChecks || peer.CheckAliveAddress() == "" {
					reason = domain.PeerDisconnectReasonPingTimeout
				}
			}
			c.saveEvent(ctx, peer.InterfaceIdentifier, domain.NewPeerConnectionEventWithReason(newPeerStatus, reason, "", "state changed by ping check"))
			// publish event if connection state changed
			c.bus.Publish(app.TopicPeerStateChanged, newPeerStatus, peer)
		}
	}
}

func (c *StatisticsCollector) isPeerPingable(
	ctx context.Context,
	backend domain.InterfaceBackend,
	peer domain.Peer,
) bool {
	if !c.cfg.Statistics.UsePingChecks {
		return false
	}

	checkAddr := peer.CheckAliveAddress()
	if checkAddr == "" {
		return false
	}

	stats, err := c.wg.GetControllerByName(backend).PingAddresses(ctx, checkAddr)
	if err != nil {
		slog.Debug("failed to ping peer", "peer", peer.Identifier, "error", err)
		return false
	}

	return stats.IsPingable()
}

func (c *StatisticsCollector) updateInterfaceMetrics(status domain.InterfaceStatus) {
	c.ms.UpdateInterfaceMetrics(status)
}

func (c *StatisticsCollector) updatePeerMetrics(ctx context.Context, status domain.PeerStatus) {
	// Fetch peer data from the database
	peer, err := c.db.GetPeer(ctx, status.PeerId)
	if err != nil {
		slog.Warn("failed to fetch peer data for metrics", "peer", status.PeerId, "error", err)
		return
	}
	c.ms.UpdatePeerMetrics(peer, status)
}

func (c *StatisticsCollector) connectToMessageBus() {
	_ = c.bus.Subscribe(app.TopicPeerIdentifierUpdated, c.handlePeerIdentifierChangeEvent)
}

func (c *StatisticsCollector) isRapidEndpointSwitch(peerID domain.PeerIdentifier, now time.Time) bool {
	const rapidSwitchWindow = 2 * time.Minute
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastEndpointShift == nil {
		c.lastEndpointShift = make(map[domain.PeerIdentifier]time.Time)
	}
	prev, ok := c.lastEndpointShift[peerID]
	c.lastEndpointShift[peerID] = now
	return ok && now.Sub(prev) <= rapidSwitchWindow
}

func (c *StatisticsCollector) detectDuplicateEndpointUsage(
	ctx context.Context,
	iface domain.InterfaceIdentifier,
	endpoints map[string][]domain.PeerIdentifier,
	now time.Time,
) map[domain.PeerIdentifier]bool {
	affected, duplicates := findDuplicateEndpointPeers(endpoints)
	for endpoint, peers := range duplicates {
		for _, id := range peers {
			ev := domain.PeerConnectionEvent{
				PeerID:     id,
				EventType:  domain.PeerEventEndpointChange,
				Reason:     domain.PeerDisconnectReasonDuplicateEndpoint,
				Endpoint:   endpoint,
				Details:    "multiple peers observed with the same endpoint in one poll (possible duplicated key/config)",
				OccurredAt: now,
			}
			c.saveEvent(ctx, iface, ev)
		}
		c.publishProblemAlert(iface, domain.PeerDisconnectReasonDuplicateEndpoint, peers,
			"multiple peers observed with the same endpoint "+endpoint, now)
	}
	return affected
}

func findDuplicateEndpointPeers(endpoints map[string][]domain.PeerIdentifier) (map[domain.PeerIdentifier]bool, map[string][]domain.PeerIdentifier) {
	affected := make(map[domain.PeerIdentifier]bool)
	duplicates := make(map[string][]domain.PeerIdentifier)
	for endpoint, ids := range endpoints {
		uniq := make(map[domain.PeerIdentifier]struct{}, len(ids))
		for _, id := range ids {
			uniq[id] = struct{}{}
		}
		if len(uniq) < 2 {
			continue
		}
		peers := make([]domain.PeerIdentifier, 0, len(uniq))
		for id := range uniq {
			affected[id] = true
			peers = append(peers, id)
		}
		sort.Slice(peers, func(i, j int) bool { return peers[i] < peers[j] })
		duplicates[endpoint] = peers
	}
	return affected, duplicates
}

func endpointHost(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(endpoint); err == nil {
		return stripZone(host)
	}
	return stripZone(strings.Trim(endpoint, "[]"))
}

func stripZone(host string) string {
	if idx := strings.Index(host, "%"); idx >= 0 {
		return host[:idx]
	}
	return host
}

func (c *StatisticsCollector) handlePeerIdentifierChangeEvent(oldIdentifier, newIdentifier domain.PeerIdentifier) {
	ctx := domain.SetUserInfo(context.Background(), domain.SystemAdminContextUserInfo())

	// remove potential left-over status data
	err := c.db.DeletePeerStatus(ctx, oldIdentifier)
	if err != nil {
		slog.Error("failed to delete old peer status for migrated peer", "oldIdentifier", oldIdentifier,
			"newIdentifier", newIdentifier, "error", err)
	}
}
