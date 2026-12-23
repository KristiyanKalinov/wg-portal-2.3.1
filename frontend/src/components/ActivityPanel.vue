<script setup>
import { computed, ref, watch } from "vue";
import { peerStore } from "@/stores/peers";
import { interfaceStore } from "@/stores/interfaces";
import { apiWrapper } from "@/helpers/fetch-wrapper";
import { base64_url_encode } from "@/helpers/encoding";
import { disconnectReasonLabel } from "@/helpers/utils";
import { notify } from "@kyvg/vue3-notification";
import PeerViewModal from "@/components/PeerViewModal.vue";

const peers = peerStore()
const interfaces = interfaceStore()

const LIMIT = 30
const PANEL_STATE_KEY = "wg-portal.activity-panels"
const events = ref([])
const problems = ref([])
const loading = ref(false)
const loadingProblems = ref(false)
const eventsError = ref("")
const problemsError = ref("")
const windowHours = ref(168)
const viewedPeerId = ref("")

function loadPanelState() {
  try {
    return JSON.parse(localStorage.getItem(PANEL_STATE_KEY)) || {}
  } catch (e) {
    return {}
  }
}

const savedPanelState = loadPanelState()
const showProblems = ref(savedPanelState.problems === true)
const showActivity = ref(savedPanelState.activity === true)

function isConnected(id) {
  return peers.hasStatistics && !!peers.Statistics(id).IsConnected
}

function percent(a, b) {
  return b === 0 ? 0 : Math.round((a * 100) / b)
}

function formatDuration(sec) {
  if (!sec) {
    return ""
  }
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  return [d && d + "d", h && h + "h", m && m + "m", (s || !(d || h || m)) && s + "s"].filter(Boolean).join(" ")
}

function errorMessage(e) {
  return e?.response?.data?.message || e?.message || String(e)
}

function csvCell(value) {
  const text = value == null ? "" : String(value)
  return `"${text.replaceAll('"', '""')}"`
}

function downloadCsv(filename, headers, rows) {
  const lines = [headers.map(csvCell).join(",")]
  rows.forEach(row => lines.push(row.map(csvCell).join(",")))
  const blob = new Blob(["\uFEFF" + lines.join("\r\n")], { type: "text/csv;charset=utf-8;" })
  const url = URL.createObjectURL(blob)
  const link = document.createElement("a")
  link.href = url
  link.download = filename
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 0)
}

const enabledPeers = computed(() => peers.All.filter(p => !p.Disabled))
const activeCount = computed(() => enabledPeers.value.filter(p => isConnected(p.Identifier)).length)
const overallPct = computed(() => percent(activeCount.value, enabledPeers.value.length))

const groups = computed(() => {
  const map = {}
  enabledPeers.value.forEach(p => {
    const name = p.Group || "(no group)"
    if (!map[name]) {
      map[name] = { name, total: 0, active: 0 }
    }
    map[name].total++
    if (isConnected(p.Identifier)) {
      map[name].active++
    }
  })
  return Object.values(map)
    .map(g => ({ ...g, pct: percent(g.active, g.total) }))
    .sort((a, b) => a.name.localeCompare(b.name))
})

const rows = computed(() => events.value.map(e => {
  const p = peers.Find(e.PeerId)
  return {
    id: e.ID,
    name: p ? (p.DisplayName || p.Identifier) : e.PeerId,
    user: p ? p.UserIdentifier : "",
    group: p ? (p.Group || "") : "",
    endpoint: e.Endpoint,
    time: e.OccurredAt ? new Date(e.OccurredAt).toLocaleString() : "",
    duration: formatDuration(e.DurationSec),
    reason: disconnectReasonLabel(e.Reason),
  }
}))

const problemRows = computed(() => problems.value.map(p => {
  const peer = peers.Find(p.PeerId)
  const counts = Object.entries(p.ReasonCounts || {})
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .map(([reason, count]) => `${disconnectReasonLabel(reason)}: ${count}`)
    .join(", ")
  return {
    id: p.PeerId,
    name: peer ? (peer.DisplayName || p.DisplayName || p.PeerId) : (p.DisplayName || p.PeerId),
    user: p.UserIdentifier || "",
    flaps: p.FlapCount,
    avgSession: formatDuration(p.AvgSessionSeconds),
    shortSessions: p.ShortSessionCount,
    topReason: disconnectReasonLabel(p.MostFrequentReason || p.LastReason),
    reasonBreakdown: counts,
    lastReason: disconnectReasonLabel(p.LastReason),
    lastDisconnect: p.LastDisconnectAt ? new Date(p.LastDisconnectAt).toLocaleString() : "",
    score: p.Score,
  }
}))

function exportActivity() {
  downloadCsv("wg-portal-activity.csv",
    ["Time", "Device", "User", "Group", "Session", "Reason", "Endpoint"],
    rows.value.map(r => [r.time, r.name, r.user, r.group, r.duration, r.reason, r.endpoint]))
}

function exportProblems() {
  downloadCsv("wg-portal-problem-devices.csv",
    ["Device", "User", "Disconnects", "Avg. session", "Short sessions", "Top reason", "Reason breakdown", "Last reason", "Last disconnect", "Score"],
    problemRows.value.map(p => [p.name, p.user, p.flaps, p.avgSession, p.shortSessions, p.topReason, p.reasonBreakdown, p.lastReason, p.lastDisconnect, p.score]))
}

async function loadEvents() {
  const iface = interfaces.GetSelected
  if (!iface || !iface.Identifier) {
    events.value = []
    return
  }
  loading.value = true
  eventsError.value = ""
  try {
    const data = await apiWrapper.get(`/peer/iface/${base64_url_encode(iface.Identifier)}/history?event=disconnect&limit=${LIMIT}`)
    events.value = Array.isArray(data) ? data : []
  } catch (e) {
    eventsError.value = `Failed to load connection history: ${errorMessage(e)}`
    events.value = []
  }
  loading.value = false
}

async function loadProblems() {
  const iface = interfaces.GetSelected
  if (!iface || !iface.Identifier) {
    problems.value = []
    return
  }
  loadingProblems.value = true
  problemsError.value = ""
  try {
    const data = await apiWrapper.get(`/peer/iface/${base64_url_encode(iface.Identifier)}/problems?limit=5&hours=${windowHours.value}`)
    problems.value = Array.isArray(data) ? data : []
  } catch (e) {
    problemsError.value = `Failed to load problematic devices: ${errorMessage(e)}`
    problems.value = []
  }
  loadingProblems.value = false
}

async function resetProblems() {
  const iface = interfaces.GetSelected
  if (!iface || !iface.Identifier) {
    return
  }
  if (!confirm(`Reset disconnect history for ${iface.DisplayName || iface.Identifier}?`)) {
    return
  }
  try {
    await apiWrapper.delete(`/peer/iface/${base64_url_encode(iface.Identifier)}/history`)
    problems.value = []
    events.value = []
    problemsError.value = ""
    eventsError.value = ""
    notify({
      title: "History reset!",
      text: "Disconnect history for this interface has been cleared.",
      type: "success",
    })
  } catch (e) {
    notify({
      title: "Failed to reset history!",
      text: errorMessage(e),
      type: "error",
    })
  }
}

async function refresh() {
  await peers.LoadStats()
  await loadEvents()
  await loadProblems()
}

watch(() => (interfaces.GetSelected ? interfaces.GetSelected.Identifier : ""), () => {
  loadEvents()
  loadProblems()
}, { immediate: true })

watch(showProblems, (open) => {
  if (open) {
    loadProblems()
  }
})

watch(windowHours, () => {
  loadProblems()
})

watch([showProblems, showActivity], () => {
  localStorage.setItem(PANEL_STATE_KEY, JSON.stringify({
    problems: showProblems.value,
    activity: showActivity.value,
  }))
})
</script>

<template>
  <PeerViewModal :peerId="viewedPeerId" :visible="viewedPeerId !== ''" @close="viewedPeerId = ''" />

  <div class="card border-secondary mb-4">
    <div class="card-header d-flex justify-content-between align-items-center" role="button" tabindex="0" @click="showActivity = !showActivity" @keydown.enter.prevent="showActivity = !showActivity">
      <span><i class="fas" :class="showActivity ? 'fa-chevron-down' : 'fa-chevron-right'"></i> Activity</span>
      <span class="d-flex gap-3 align-items-center" @click.stop>
        <a href="#" class="btn-link" title="Export CSV" @click.stop.prevent="exportActivity"><i class="fas fa-file-export"></i></a>
        <a href="#" class="btn-link" title="Refresh" @click.stop.prevent="refresh"><i class="fas fa-sync-alt"></i></a>
      </span>
    </div>
    <div v-show="showActivity" class="card-body">
      <p v-if="!peers.hasStatistics" class="text-muted mb-0">
        Peer statistics are not enabled, so activity cannot be calculated.
      </p>
      <div v-else class="row">
        <div class="col-lg-5 mb-3">
          <h5>Active devices</h5>
          <div class="progress mb-1" style="height: 1.4rem;">
            <div class="progress-bar bg-success" :style="{ width: overallPct + '%' }">{{ overallPct }}%</div>
          </div>
          <small class="text-muted">{{ activeCount }} of {{ enabledPeers.length }} enabled devices connected</small>

          <h5 class="mt-4">By group</h5>
          <div v-for="g in groups" :key="g.name" class="mb-2">
            <div class="d-flex justify-content-between">
              <span>{{ g.name }}</span>
              <small class="text-muted">{{ g.active }}/{{ g.total }}</small>
            </div>
            <div class="progress" style="height: 1.1rem;">
              <div class="progress-bar bg-primary" :style="{ width: g.pct + '%' }">{{ g.pct }}%</div>
            </div>
          </div>
        </div>
        <div class="col-lg-7">
          <h5>Last disconnects (up to {{ LIMIT }})</h5>
          <p v-if="eventsError" class="alert alert-danger py-1 mb-2">{{ eventsError }}</p>
          <p v-if="rows.length === 0 && !eventsError" class="text-muted">
            {{ loading ? 'Loading...' : 'No disconnects recorded yet.' }}
          </p>
          <div v-else-if="rows.length > 0" class="table-responsive" style="max-height: 24rem; overflow-y: auto;">
            <table class="table table-sm table-striped">
              <thead>
                <tr><th>Time</th><th>Device</th><th>User</th><th>Group</th><th>Session</th><th>Reason</th><th>Endpoint</th></tr>
              </thead>
              <tbody>
                <tr v-for="r in rows" :key="r.id">
                  <td class="text-nowrap">{{ r.time }}</td>
                  <td>{{ r.name }}</td>
                  <td>{{ r.user }}</td>
                  <td><span v-if="r.group" class="badge bg-secondary">{{ r.group }}</span></td>
                  <td class="text-nowrap">{{ r.duration }}</td>
                  <td><span class="badge bg-secondary">{{ r.reason }}</span></td>
                  <td>{{ r.endpoint }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div class="card border-secondary mb-4">
    <div class="card-header d-flex justify-content-between align-items-center" role="button" tabindex="0" @click="showProblems = !showProblems" @keydown.enter.prevent="showProblems = !showProblems">
      <span><i class="fas" :class="showProblems ? 'fa-chevron-down' : 'fa-chevron-right'"></i> Top 5 problematic devices</span>
      <span class="d-flex gap-3 align-items-center" @click.stop>
        <select v-model.number="windowHours" class="form-select form-select-sm w-auto" title="Statistics window" @click.stop>
          <option :value="24">Last 24h</option>
          <option :value="72">Last 72h</option>
          <option :value="168">Last 7 days</option>
          <option :value="720">Last 30 days</option>
          <option :value="2160">Last 90 days</option>
        </select>
        <a href="#" class="btn-link" title="Export CSV" @click.stop.prevent="exportProblems"><i class="fas fa-file-export"></i></a>
        <a href="#" class="btn-link" title="Reset history" @click.stop.prevent="resetProblems"><i class="fas fa-trash"></i></a>
        <a href="#" class="btn-link" title="Refresh" @click.stop.prevent="loadProblems"><i class="fas fa-sync-alt"></i></a>
      </span>
    </div>
    <div v-show="showProblems" class="card-body">
      <p v-if="!peers.hasStatistics" class="text-muted mb-0">
        Peer statistics are not enabled, so problem devices cannot be calculated.
      </p>
      <template v-else>
        <p v-if="problemsError" class="alert alert-danger py-1 mb-2">{{ problemsError }}</p>
        <p v-if="problemRows.length === 0 && !problemsError" class="text-muted mb-0">
          {{ loadingProblems ? 'Loading...' : 'No disconnects recorded yet.' }}
        </p>
        <div v-else-if="problemRows.length > 0" class="table-responsive">
          <table class="table table-sm table-striped">
            <thead>
              <tr>
                <th>Device</th><th>User</th><th>Disconnects</th><th>Avg. session</th>
                <th>Short sessions (&lt;5m)</th><th>Top reason</th><th>Reason breakdown</th>
                <th>Last reason</th><th>Last disconnect</th><th>Score</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in problemRows" :key="p.id" role="button" tabindex="0" @click="viewedPeerId = p.id" @keydown.enter.prevent="viewedPeerId = p.id">
                <td>{{ p.name }}</td>
                <td>{{ p.user }}</td>
                <td>{{ p.flaps }}</td>
                <td class="text-nowrap">{{ p.avgSession }}</td>
                <td>{{ p.shortSessions }}</td>
                <td><span class="badge bg-secondary">{{ p.topReason }}</span></td>
                <td><small class="text-muted">{{ p.reasonBreakdown }}</small></td>
                <td><span class="badge bg-secondary">{{ p.lastReason }}</span></td>
                <td class="text-nowrap">{{ p.lastDisconnect }}</td>
                <td>{{ p.score }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>
  </div>
</template>
