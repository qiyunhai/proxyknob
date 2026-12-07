<script setup>
import { ref, computed, onMounted } from 'vue'
import * as backend from '../wailsjs/go/main/App'

// ---------- 状态 ----------
const form = ref({
  host: '192.168.1.33',
  port: 7897,
  protocol: 'mixed',
  bypass: [],
  autoTest: true,
})

const info = ref({ os: '', arch: '', backend: '', envScript: '', configPath: '' })
const state = ref({ enabled: false, host: '', port: 0, protocol: '', server: '', bypass: [], pac: '', raw: '' })
const busy = ref('') // '' | 'enable' | 'disable' | 'test' | 'testDirect'
const banner = ref({ type: '', text: '' })
const proxyTest = ref(null)
const directTest = ref(null)
const showBypass = ref(false)
const showEnv = ref(false)
const envScript = ref('')
const copied = ref(false)

const bypassText = computed({
  get: () => form.value.bypass.join('\n'),
  set: (v) => {
    form.value.bypass = v.split('\n').map((s) => s.trim()).filter(Boolean)
  },
})

const isBusy = computed(() => busy.value !== '')

const statusLabel = computed(() => (state.value.enabled ? '代理已开启' : '直连'))
const statusClass = computed(() => (state.value.enabled ? 'on' : 'off'))

const canEnable = computed(
  () => !isBusy.value && form.value.host.trim() !== '' && Number(form.value.port) > 0
)

const protocolOptions = [
  { value: 'mixed', label: 'HTTP + SOCKS5 混合端口', hint: 'Clash / Mihomo 默认，适合 7897 这类混合端口' },
  { value: 'http', label: '仅 HTTP / HTTPS', hint: '只把网页流量走代理' },
  { value: 'socks5', label: '仅 SOCKS5', hint: '需要系统支持 SOCKS 代理' },
]

// ---------- 初始化 ----------
onMounted(async () => {
  try {
    info.value = await backend.GetInfo()
  } catch (e) {
    console.error(e)
  }
  try {
    const s = await backend.GetSettings()
    form.value = {
      host: s.host || '192.168.1.33',
      port: s.port || 7897,
      protocol: s.protocol || 'mixed',
      bypass: s.bypass && s.bypass.length ? s.bypass : [],
      autoTest: s.autoTest !== false,
    }
  } catch (e) {
    console.error(e)
  }
  await refreshStatus()
})

// ---------- 动作 ----------
async function refreshStatus() {
  try {
    state.value = await backend.GetStatus()
  } catch (e) {
    console.error(e)
  }
}

async function enableProxy() {
  if (!canEnable.value) return
  busy.value = 'enable'
  banner.value = { type: '', text: '' }
  proxyTest.value = null
  try {
    const res = await backend.EnableProxy({
      host: form.value.host,
      port: Number(form.value.port),
      protocol: form.value.protocol,
      bypass: form.value.bypass,
      autoTest: form.value.autoTest,
    })
    banner.value = { type: res.ok ? 'success' : 'error', text: res.message }
    if (res.state) state.value = res.state
    if (res.test) proxyTest.value = res.test
    if (!res.ok) await refreshStatus()
  } catch (e) {
    banner.value = { type: 'error', text: '调用失败：' + (e && e.message ? e.message : String(e)) }
  } finally {
    busy.value = ''
  }
}

async function disableProxy() {
  busy.value = 'disable'
  banner.value = { type: '', text: '' }
  try {
    const res = await backend.DisableProxy()
    banner.value = { type: res.ok ? 'success' : 'error', text: res.message }
    if (res.state) state.value = res.state
    if (!res.ok) await refreshStatus()
  } catch (e) {
    banner.value = { type: 'error', text: '调用失败：' + (e && e.message ? e.message : String(e)) }
  } finally {
    busy.value = ''
  }
}

async function testProxy() {
  busy.value = 'test'
  banner.value = { type: '', text: '' }
  try {
    proxyTest.value = await backend.TestProxy({
      host: form.value.host,
      port: Number(form.value.port),
      protocol: form.value.protocol,
      bypass: form.value.bypass,
      autoTest: false,
    })
  } catch (e) {
    banner.value = { type: 'error', text: '测试失败：' + (e && e.message ? e.message : String(e)) }
  } finally {
    busy.value = ''
  }
}

async function testDirect() {
  busy.value = 'testDirect'
  try {
    directTest.value = await backend.TestDirect()
  } catch (e) {
    banner.value = { type: 'error', text: '测试失败：' + (e && e.message ? e.message : String(e)) }
  } finally {
    busy.value = ''
  }
}

async function toggleEnv() {
  showEnv.value = !showEnv.value
  if (showEnv.value && !envScript.value) {
    try {
      envScript.value = await backend.GetEnvScript({
        host: form.value.host,
        port: Number(form.value.port),
        protocol: form.value.protocol,
        bypass: form.value.bypass,
        autoTest: false,
      })
    } catch (e) {
      envScript.value = '# 生成失败：' + e
    }
  }
}

async function copyEnv() {
  try {
    await navigator.clipboard.writeText(envScript.value)
    copied.value = true
    setTimeout(() => (copied.value = false), 1600)
  } catch (e) {
    banner.value = { type: 'error', text: '复制失败，请手动选中复制' }
  }
}

// ---------- 展示辅助 ----------
function protocolName(p) {
  if (p === 'http') return 'HTTP / HTTPS'
  if (p === 'socks5') return 'SOCKS5'
  if (p === 'mixed') return 'HTTP + SOCKS5 混合'
  return ''
}

function stageText(t) {
  if (!t) return ''
  if (t.stage === 'ok') return '连通正常'
  if (t.stage === 'tcp') return '代理端口不可达'
  if (t.stage === 'latency') return '已连上代理，但访问外网失败'
  if (t.stage === 'ip') return '能上网，但查询出口 IP 失败'
  if (t.stage === 'config') return '配置不合法'
  return '异常'
}

function testClass(t) {
  if (!t) return ''
  return t.stage === 'ok' ? 'ok' : 'fail'
}
</script>

<template>
  <div class="page">
    <!-- 顶部状态条 -->
    <header class="topbar">
      <div class="brand">
        <div class="logo" aria-hidden="true">
          <svg viewBox="0 0 512 512" width="38" height="38">
            <defs>
              <linearGradient id="lk-bg" x1="0" y1="0" x2="1" y2="1">
                <stop offset="0" stop-color="#4C8DFF" />
                <stop offset="1" stop-color="#2459CF" />
              </linearGradient>
            </defs>
            <rect width="512" height="512" rx="116" fill="url(#lk-bg)" />
            <path d="M 108.3 282 A 150 150 0 1 1 403.7 282" fill="none" stroke="#fff" stroke-width="18" stroke-linecap="round" opacity="0.32" />
            <path d="M 256 106 A 150 150 0 0 1 385.9 181" fill="none" stroke="#fff" stroke-width="18" stroke-linecap="round" />
            <circle cx="126.1" cy="181" r="13" fill="none" stroke="#fff" stroke-width="7" opacity="0.55" />
            <circle cx="385.9" cy="181" r="17" fill="#fff" />
            <circle cx="256" cy="256" r="104" fill="#fff" />
            <path d="M 286 239 L 332 212" stroke="#2F6FED" stroke-width="28" stroke-linecap="round" />
          </svg>
        </div>
        <div>
          <h1>ProxyKnob <span class="h1-sub">代理切换器</span></h1>
          <p class="sub">把系统代理指向局域网节点，或一键切回直连</p>
        </div>
      </div>
      <div class="status" :class="statusClass">
        <span class="dot"></span>
        <span class="status-text">{{ statusLabel }}</span>
      </div>
    </header>

    <main class="content">
      <!-- 操作反馈 -->
      <div v-if="banner.text" class="banner" :class="banner.type">
        <span class="banner-icon">{{ banner.type === 'success' ? '✓' : '!' }}</span>
        <span>{{ banner.text }}</span>
      </div>

      <!-- 当前系统代理 -->
      <section class="card">
        <div class="card-head">
          <h2>当前系统代理</h2>
          <button class="btn ghost sm" :disabled="isBusy" @click="refreshStatus">刷新</button>
        </div>
        <div class="kv-grid">
          <div class="kv">
            <span class="k">状态</span>
            <span class="v">
              <span class="pill" :class="statusClass">{{ state.enabled ? '已开启' : '已关闭（直连）' }}</span>
            </span>
          </div>
          <div class="kv">
            <span class="k">代理服务器</span>
            <span class="v mono">{{ state.server || '—' }}</span>
          </div>
          <div class="kv">
            <span class="k">协议</span>
            <span class="v">{{ protocolName(state.protocol) || '—' }}</span>
          </div>
        </div>
        <p class="backend">生效机制：{{ info.backend || '检测中…' }}</p>
        <p v-if="state.pac" class="warn-line">检测到 PAC 脚本：{{ state.pac }}</p>
      </section>

      <!-- 代理设置 -->
      <section class="card">
        <div class="card-head">
          <h2>代理设置</h2>
        </div>

        <div class="field-row">
          <div class="field grow">
            <label for="host">代理 IP / 主机名</label>
            <input
              id="host"
              v-model.trim="form.host"
              type="text"
              class="mono"
              placeholder="192.168.1.33"
              spellcheck="false"
              autocomplete="off"
            />
          </div>
          <div class="field port">
            <label for="port">端口</label>
            <input
              id="port"
              v-model.number="form.port"
              type="number"
              min="1"
              max="65535"
              class="mono"
              placeholder="7897"
            />
          </div>
        </div>
        <p class="hint">可以直接粘贴 <code class="mono">192.168.1.33:7897</code> 或 <code class="mono">http://192.168.1.33:7897</code>，会自动拆分。</p>

        <div class="field">
          <label>协议</label>
          <div class="radio-group">
            <label
              v-for="opt in protocolOptions"
              :key="opt.value"
              class="radio"
              :class="{ active: form.protocol === opt.value }"
            >
              <input v-model="form.protocol" type="radio" :value="opt.value" />
              <span class="radio-title">{{ opt.label }}</span>
              <span class="radio-hint">{{ opt.hint }}</span>
            </label>
          </div>
        </div>

        <div class="field">
          <button class="link" type="button" @click="showBypass = !showBypass">
            {{ showBypass ? '收起' : '展开' }}「不走代理」列表（{{ form.bypass.length }} 项）
          </button>
          <div v-if="showBypass" class="bypass">
            <textarea v-model="bypassText" rows="7" class="mono" spellcheck="false"></textarea>
            <p class="hint">每行一项。局域网网段默认绕过，避免访问内网设备和代理服务器自身时绕圈。</p>
          </div>
        </div>

        <label class="check">
          <input v-model="form.autoTest" type="checkbox" />
          <span>开启代理后自动测试连通性</span>
        </label>

        <div class="actions">
          <button class="btn primary" :disabled="!canEnable" @click="enableProxy">
            {{ busy === 'enable' ? '正在开启…' : '开启系统代理' }}
          </button>
          <button class="btn" :disabled="isBusy" @click="disableProxy">
            {{ busy === 'disable' ? '正在切换…' : '切换回直连' }}
          </button>
          <span class="spacer"></span>
          <button class="btn ghost" :disabled="isBusy || !form.host" @click="testProxy">
            {{ busy === 'test' ? '测试中…' : '测试代理' }}
          </button>
          <button class="btn ghost" :disabled="isBusy" @click="testDirect">
            {{ busy === 'testDirect' ? '测试中…' : '测试直连' }}
          </button>
        </div>
      </section>

      <!-- 连通性结果 -->
      <section v-if="proxyTest || directTest" class="card">
        <div class="card-head">
          <h2>连通性</h2>
        </div>
        <div class="result-grid">
          <div v-if="proxyTest" class="result" :class="testClass(proxyTest)">
            <div class="result-head">
              <span class="result-title">经代理</span>
              <span class="result-badge">{{ stageText(proxyTest) }}</span>
            </div>
            <dl>
              <div><dt>目标</dt><dd class="mono">{{ proxyTest.target }}</dd></div>
              <div><dt>延迟</dt><dd>{{ proxyTest.latencyMs ? proxyTest.latencyMs + ' ms' : '—' }}</dd></div>
              <div><dt>出口 IP</dt><dd class="mono">{{ proxyTest.exitIP || '—' }}</dd></div>
              <div><dt>归属地</dt><dd>{{ proxyTest.location || '—' }}</dd></div>
            </dl>
            <p v-if="proxyTest.error" class="result-error">{{ proxyTest.error }}</p>
          </div>

          <div v-if="directTest" class="result" :class="testClass(directTest)">
            <div class="result-head">
              <span class="result-title">直连</span>
              <span class="result-badge">{{ stageText(directTest) }}</span>
            </div>
            <dl>
              <div><dt>目标</dt><dd>{{ directTest.target }}</dd></div>
              <div><dt>延迟</dt><dd>{{ directTest.latencyMs ? directTest.latencyMs + ' ms' : '—' }}</dd></div>
              <div><dt>出口 IP</dt><dd class="mono">{{ directTest.exitIP || '—' }}</dd></div>
              <div><dt>归属地</dt><dd>{{ directTest.location || '—' }}</dd></div>
            </dl>
            <p v-if="directTest.error" class="result-error">{{ directTest.error }}</p>
          </div>
        </div>
        <p v-if="proxyTest && directTest && proxyTest.exitIP && directTest.exitIP" class="hint">
          <template v-if="proxyTest.exitIP !== directTest.exitIP">
            出口 IP 不同（直连 {{ directTest.exitIP }} → 代理 {{ proxyTest.exitIP }}），说明流量确实走了代理节点。
          </template>
          <template v-else>
            两条链路出口 IP 相同，代理可能没有真正生效。
          </template>
        </p>
      </section>

      <!-- 终端环境变量 -->
      <section class="card">
        <div class="card-head">
          <h2>终端 / 命令行</h2>
          <button class="btn ghost sm" @click="toggleEnv">
            {{ showEnv ? '收起' : '查看环境变量' }}
          </button>
        </div>
        <p class="hint">
          系统代理只影响浏览器和遵循系统设置的应用。终端里的 <code class="mono">curl</code>、<code class="mono">git</code>、<code class="mono">apt</code> 等需要环境变量。
        </p>
        <div v-if="showEnv" class="env">
          <pre class="mono">{{ envScript }}</pre>
          <div class="env-actions">
            <button class="btn ghost sm" @click="copyEnv">{{ copied ? '已复制' : '复制' }}</button>
            <span v-if="info.envScript" class="hint">已写入：<code class="mono">{{ info.envScript }}</code></span>
          </div>
        </div>
      </section>
    </main>
  </div>
</template>

<style scoped>
.page {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 24px;
  background: var(--card);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.logo {
  /* 图标自带圆角底板，这里不再加背景与圆角 */
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

h1 {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
  letter-spacing: 0.2px;
  display: flex;
  align-items: baseline;
  gap: 8px;
}

.h1-sub {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-muted);
  letter-spacing: 0;
}

.sub {
  margin: 1px 0 0;
  font-size: 12.5px;
  color: var(--text-muted);
}

.status {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 6px 13px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
  border: 1px solid transparent;
}
.status .dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
}
.status.on {
  color: var(--success);
  background: var(--success-soft);
  border-color: #bfe6cd;
}
.status.off {
  color: var(--text-sub);
  background: #eef1f5;
  border-color: var(--border);
}

.content {
  flex: 1;
  overflow-y: auto;
  padding: 20px 24px 28px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.card {
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 18px 20px;
  box-shadow: var(--shadow);
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

h2 {
  margin: 0;
  font-size: 14.5px;
  font-weight: 600;
}

.banner {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 11px 14px;
  border-radius: var(--radius-sm);
  font-size: 13.5px;
  border: 1px solid transparent;
}
.banner-icon {
  flex-shrink: 0;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 11px;
  font-weight: 700;
  color: #fff;
  margin-top: 1px;
}
.banner.success {
  background: var(--success-soft);
  border-color: #bfe6cd;
  color: #14532d;
}
.banner.success .banner-icon {
  background: var(--success);
}
.banner.error {
  background: var(--danger-soft);
  border-color: #f5c6c6;
  color: #7f1d1d;
}
.banner.error .banner-icon {
  background: var(--danger);
}

.kv-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
  gap: 12px;
}

.kv {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  background: #f8fafc;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}
.kv .k {
  font-size: 12px;
  color: var(--text-muted);
}
.kv .v {
  font-size: 13.5px;
  font-weight: 500;
  word-break: break-all;
}

.pill {
  display: inline-block;
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 12.5px;
  font-weight: 600;
}
.pill.on {
  background: var(--success-soft);
  color: var(--success);
}
.pill.off {
  background: #eef1f5;
  color: var(--text-sub);
}

.backend {
  margin: 12px 0 0;
  font-size: 12.5px;
  color: var(--text-muted);
}

.warn-line {
  margin: 8px 0 0;
  font-size: 12.5px;
  color: var(--warn);
  background: var(--warn-soft);
  padding: 7px 10px;
  border-radius: var(--radius-sm);
  word-break: break-all;
}

.field {
  margin-bottom: 14px;
}
.field:last-of-type {
  margin-bottom: 0;
}

.field-row {
  display: flex;
  gap: 12px;
  margin-bottom: 6px;
}
.field.grow {
  flex: 1;
  min-width: 0;
}
.field.port {
  width: 128px;
  flex-shrink: 0;
}

label {
  display: block;
  font-size: 12.5px;
  font-weight: 500;
  color: var(--text-sub);
  margin-bottom: 6px;
}

input[type='text'],
input[type='number'],
textarea {
  width: 100%;
  padding: 9px 11px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  background: #fff;
  color: var(--text);
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}
input:focus,
textarea:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(47, 111, 237, 0.13);
}

textarea {
  resize: vertical;
  line-height: 1.55;
}

.hint {
  margin: 0 0 14px;
  font-size: 12.5px;
  color: var(--text-muted);
}
.hint code,
.field-row + .hint code {
  background: #eef1f5;
  padding: 1px 5px;
  border-radius: 4px;
  font-size: 12px;
}

.radio-group {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 10px;
}

.radio {
  display: block;
  margin: 0;
  padding: 11px 13px;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-sm);
  cursor: pointer;
  background: #fff;
  transition: border-color 0.15s, background 0.15s;
}
.radio:hover {
  border-color: #b3c4e4;
}
.radio.active {
  border-color: var(--primary);
  background: var(--primary-soft);
}
.radio input {
  position: absolute;
  opacity: 0;
  pointer-events: none;
}
.radio-title {
  display: block;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text);
  margin-bottom: 2px;
}
.radio-hint {
  display: block;
  font-size: 12px;
  color: var(--text-muted);
  margin: 0;
}

.link {
  background: none;
  border: none;
  padding: 0;
  color: var(--primary);
  font-size: 13px;
  cursor: pointer;
  font-weight: 500;
}
.link:hover {
  text-decoration: underline;
}

.bypass {
  margin-top: 8px;
}

.check {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 4px 0 16px;
  font-size: 13px;
  color: var(--text-sub);
  cursor: pointer;
}
.check input {
  width: 15px;
  height: 15px;
  accent-color: var(--primary);
  margin: 0;
}

.actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.spacer {
  flex: 1;
}

.btn {
  padding: 9px 18px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-strong);
  background: #fff;
  color: var(--text);
  font-weight: 600;
  font-size: 13.5px;
  cursor: pointer;
  transition: background 0.15s, border-color 0.15s, opacity 0.15s;
}
.btn:hover:not(:disabled) {
  background: #f3f5f9;
}
.btn.primary {
  background: var(--primary);
  border-color: var(--primary);
  color: #fff;
}
.btn.primary:hover:not(:disabled) {
  background: var(--primary-hover);
  border-color: var(--primary-hover);
}
.btn.ghost {
  background: transparent;
  border-color: var(--border-strong);
  color: var(--text-sub);
  font-weight: 500;
}
.btn.sm {
  padding: 5px 12px;
  font-size: 12.5px;
}
.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.result-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 12px;
}

.result {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  padding: 13px 15px;
  background: #f8fafc;
}
.result.ok {
  border-color: #bfe6cd;
  background: #f4fbf6;
}
.result.fail {
  border-color: #f5c6c6;
  background: #fdf6f6;
}

.result-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}
.result-title {
  font-size: 13.5px;
  font-weight: 600;
}
.result-badge {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 9px;
  border-radius: 999px;
  background: #eef1f5;
  color: var(--text-sub);
}
.result.ok .result-badge {
  background: var(--success-soft);
  color: var(--success);
}
.result.fail .result-badge {
  background: var(--danger-soft);
  color: var(--danger);
}

dl {
  margin: 0;
  display: grid;
  gap: 6px;
}
dl > div {
  display: flex;
  gap: 10px;
  font-size: 13px;
}
dt {
  width: 62px;
  flex-shrink: 0;
  color: var(--text-muted);
}
dd {
  margin: 0;
  word-break: break-all;
}

.result-error {
  margin: 10px 0 0;
  font-size: 12.5px;
  color: var(--danger);
  word-break: break-all;
}

.result-grid + .hint {
  margin: 12px 0 0;
}

.env {
  margin-top: 4px;
}
.env pre {
  margin: 0;
  padding: 13px 15px;
  background: #1e2530;
  color: #e6edf3;
  border-radius: var(--radius-sm);
  font-size: 12.5px;
  line-height: 1.65;
  overflow-x: auto;
  white-space: pre;
}
.env-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 10px;
  flex-wrap: wrap;
}
.env-actions .hint {
  margin: 0;
}
</style>
