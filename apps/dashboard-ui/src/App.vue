<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";

type MetricRow = {
  agent_id: string;
  cpu_percent: number;
  memory_usage: number;
  net_mbps_est: number;
  persisted_at: string;
  sample_at?: string;
  correlation_id?: string;
};

type InsightRow = {
  agent_id: string;
  cpu_percent: number;
  memory_usage: number;
  net_mbps_est: number;
  heuristic_score: number;
  heuristic_alert: boolean;
  llm_model?: string;
  llm_summary?: string;
  persisted_at: string;
  sample_at?: string;
  correlation_id?: string;
};

const items = ref<MetricRow[]>([]);
const insights = ref<InsightRow[]>([]);
const error = ref<string | null>(null);
const loading = ref(false);
const lastFetch = ref<Date | null>(null);
const intervalMs = 3000;

let timer: ReturnType<typeof setInterval> | undefined;

const sorted = computed(() =>
  [...items.value].sort(
    (a, b) =>
      new Date(b.persisted_at).getTime() - new Date(a.persisted_at).getTime()
  )
);

const sortedInsights = computed(() =>
  [...insights.value].sort(
    (a, b) =>
      new Date(b.persisted_at).getTime() - new Date(a.persisted_at).getTime()
  )
);

async function fetchAll() {
  loading.value = true;
  error.value = null;
  try {
    const [mRes, iRes] = await Promise.all([
      fetch("/api/metrics/recent?limit=100"),
      fetch("/api/insights/recent?limit=50"),
    ]);
    if (!mRes.ok) {
      throw new Error(`métricas: ${mRes.status} ${mRes.statusText}`);
    }
    if (!iRes.ok) {
      throw new Error(`insights: ${iRes.status} ${iRes.statusText}`);
    }
    const mData = (await mRes.json()) as { items: MetricRow[] };
    const iData = (await iRes.json()) as { items: InsightRow[] };
    items.value = mData.items ?? [];
    insights.value = iData.items ?? [];
    lastFetch.value = new Date();
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e);
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void fetchAll();
  timer = setInterval(() => void fetchAll(), intervalMs);
});

onUnmounted(() => {
  if (timer !== undefined) {
    clearInterval(timer);
  }
});

function fmtTime(iso: string) {
  try {
    return new Date(iso).toLocaleString();
  } catch {
    return iso;
  }
}
</script>

<template>
  <div class="page">
    <header class="hdr">
      <div>
        <h1>Observabilidade</h1>
        <p class="sub">
          Métricas + insights (M3: heurística + LLM opcional). Polling {{ intervalMs / 1000 }}s —
          <span v-if="lastFetch">última leitura {{ lastFetch.toLocaleTimeString() }}</span>
          <span v-if="loading" class="muted"> atualizando…</span>
        </p>
      </div>
      <button type="button" class="btn" @click="fetchAll" :disabled="loading">
        Atualizar agora
      </button>
    </header>

    <p v-if="error" class="err">{{ error }}</p>

    <section class="section">
      <h2 class="h2">Análise / insights</h2>
      <p class="sub section-hint">
        Resumo heurístico + texto Ollama quando <code>LLM_ENABLED=true</code> e perfil <code>ai</code>.
      </p>
      <div class="wrap">
        <table class="tbl" v-if="sortedInsights.length">
          <thead>
            <tr>
              <th>Agente</th>
              <th>Alerta</th>
              <th>Score</th>
              <th>Resumo LLM</th>
              <th>Persistido</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="row in sortedInsights"
              :key="'i' + row.persisted_at + row.agent_id + (row.correlation_id ?? '')"
              :class="{ alertrow: row.heuristic_alert }"
            >
              <td class="mono">{{ row.agent_id }}</td>
              <td>{{ row.heuristic_alert ? "sim" : "—" }}</td>
              <td>{{ row.heuristic_score?.toFixed?.(2) ?? row.heuristic_score }}</td>
              <td class="wrapcell">{{ row.llm_summary || "—" }}</td>
              <td>{{ fmtTime(row.persisted_at) }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else-if="!loading && !error" class="muted">
          Sem insights ainda. Confirma o serviço <code>analysis</code> a correr.
        </p>
      </div>
    </section>

    <section class="section">
      <h2 class="h2">Métricas brutas</h2>
      <div class="wrap">
        <table class="tbl" v-if="sorted.length">
          <thead>
            <tr>
              <th>Agente</th>
              <th>CPU %</th>
              <th>Memória</th>
              <th>Rede (Mbps est.)</th>
              <th>Recebido</th>
              <th>Amostra</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in sorted" :key="row.persisted_at + row.agent_id + (row.correlation_id ?? '')">
              <td class="mono">{{ row.agent_id }}</td>
              <td>{{ row.cpu_percent?.toFixed?.(2) ?? row.cpu_percent }}</td>
              <td>{{ row.memory_usage?.toFixed?.(2) ?? row.memory_usage }}</td>
              <td>{{ row.net_mbps_est?.toFixed?.(4) ?? row.net_mbps_est }}</td>
              <td>{{ fmtTime(row.persisted_at) }}</td>
              <td>{{ row.sample_at ? fmtTime(row.sample_at) : "—" }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else-if="!loading && !error" class="muted">Sem métricas ainda.</p>
      </div>
    </section>
  </div>
</template>

<style>
:root {
  font-family:
    ui-sans-serif,
    system-ui,
    -apple-system,
    Segoe UI,
    Roboto,
    Helvetica,
    Arial,
    sans-serif;
  color: #e8eef5;
  background: #0b1118;
}

body {
  margin: 0;
}

.page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 1.5rem;
}

.hdr {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1rem;
}

h1 {
  margin: 0 0 0.25rem;
  font-size: 1.35rem;
}

.h2 {
  margin: 0 0 0.35rem;
  font-size: 1.08rem;
  color: #c6d7eb;
}

.section {
  margin-bottom: 2rem;
}

.section-hint {
  margin-top: 0;
  margin-bottom: 0.6rem;
  font-size: 0.8rem;
}

.sub {
  margin: 0;
  font-size: 0.875rem;
  color: #8ba0b6;
}

code {
  font-size: 0.82em;
  background: #182230;
  padding: 0.1em 0.35em;
  border-radius: 4px;
}

.muted {
  color: #8ba0b6;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.85rem;
}

.btn {
  background: #1e3a5f;
  color: #e8eef5;
  border: 1px solid #2d5480;
  border-radius: 6px;
  padding: 0.45rem 0.9rem;
  cursor: pointer;
  font-size: 0.875rem;
}

.btn:disabled {
  opacity: 0.55;
  cursor: default;
}

.err {
  color: #f8a199;
  background: #2a1715;
  border: 1px solid #55302b;
  border-radius: 6px;
  padding: 0.6rem 0.85rem;
}

.wrap {
  overflow-x: auto;
}

.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
}

.tbl th,
.tbl td {
  text-align: left;
  padding: 0.5rem 0.6rem;
  border-bottom: 1px solid #1f2a37;
}

.tbl th {
  color: #8ba0b6;
  font-weight: 600;
}

.tbl tbody tr:hover {
  background: #121922;
}

.alertrow td {
  background: rgba(90, 40, 32, 0.25);
}

.wrapcell {
  max-width: 28rem;
  white-space: normal;
  vertical-align: top;
  line-height: 1.35;
}
</style>
