<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  batchCreateRoutingRules,
  createRoutingRule,
  deleteRoutingRule,
  fetchRoutingRules,
  fetchRoutingRulesPreview,
  updateRoutingRule,
  updateRoutingRuleSettings,
} from '../services/hysteriaService'
import type {
  RoutingRuleAction,
  RoutingRuleConflict,
  RoutingRuleItem,
  RoutingRuleMatchType,
  RoutingRuleScope,
  RoutingRuleSettings,
  RoutingRuleTier,
} from '../types'
import ToggleSwitch from './ToggleSwitch.vue'

const props = defineProps<{
  canManage: boolean
}>()

const emit = defineEmits<{
  (e: 'notify', message: string, type: 'success' | 'error' | 'info'): void
}>()

const loading = ref(true)
const saving = ref(false)
const items = ref<RoutingRuleItem[]>([])
const conflicts = ref<RoutingRuleConflict[]>([])
const usernames = ref<string[]>([])
const scopeFilter = ref<'all' | 'global' | 'user'>('all')
const usernameFilter = ref('')

const settings = ref<RoutingRuleSettings>({
  default_action: 'PROXY',
  bypass_private: true,
  update_interval_hours: 24,
})

const showEditorModal = ref(false)
const editingId = ref<number | null>(null)
const editorForm = ref({
  scope: 'global' as RoutingRuleScope,
  username: '',
  tier: 'normal' as RoutingRuleTier,
  match_type: 'DOMAIN-SUFFIX' as RoutingRuleMatchType,
  pattern: '',
  action: 'DIRECT' as RoutingRuleAction,
  priority: 100,
  enabled: true,
  note: '',
})

const showBatchModal = ref(false)
const batchForm = ref({
  scope: 'global' as RoutingRuleScope,
  username: '',
  tier: 'normal' as RoutingRuleTier,
  match_type: 'DOMAIN-SUFFIX' as RoutingRuleMatchType,
  patterns: '',
  action: 'DIRECT' as RoutingRuleAction,
  priority: 100,
  enabled: true,
  note: '',
})

const showPreviewModal = ref(false)
const previewUsername = ref('')
const previewMode = ref<'all' | 'force' | 'off'>('all')
const previewYaml = ref('')
const previewConflicts = ref<RoutingRuleConflict[]>([])
const previewLoading = ref(false)

const filteredItems = computed(() => {
  return items.value.filter((item) => {
    if (scopeFilter.value !== 'all' && item.scope !== scopeFilter.value) return false
    if (scopeFilter.value === 'user' && usernameFilter.value && item.username !== usernameFilter.value) return false
    return true
  })
})

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : '操作失败'
}

async function loadRules() {
  loading.value = true
  try {
    const res = await fetchRoutingRules('all', '')
    items.value = res.items
    settings.value = { ...res.settings }
    conflicts.value = res.conflicts
    usernames.value = res.usernames
  } catch (error) {
    emit('notify', errorMessage(error), 'error')
  } finally {
    loading.value = false
  }
}

async function handleSaveSettings() {
  if (!props.canManage || saving.value) return
  saving.value = true
  try {
    const res = await updateRoutingRuleSettings(settings.value)
    settings.value = { ...res.settings }
    emit('notify', '分流策略已保存', 'success')
  } catch (error) {
    emit('notify', errorMessage(error), 'error')
  } finally {
    saving.value = false
  }
}

function openCreateModal() {
  editingId.value = null
  editorForm.value = {
    scope: scopeFilter.value === 'user' ? 'user' : 'global',
    username: scopeFilter.value === 'user' ? usernameFilter.value || usernames.value[0] || '' : '',
    tier: 'normal',
    match_type: 'DOMAIN-SUFFIX',
    pattern: '',
    action: 'DIRECT',
    priority: 100,
    enabled: true,
    note: '',
  }
  showEditorModal.value = true
}

function openEditModal(item: RoutingRuleItem) {
  editingId.value = item.id
  editorForm.value = {
    scope: item.scope,
    username: item.username,
    tier: item.tier,
    match_type: item.match_type,
    pattern: item.pattern,
    action: item.action,
    priority: item.priority,
    enabled: item.enabled,
    note: item.note,
  }
  showEditorModal.value = true
}

async function handleSaveRule() {
  if (!props.canManage || saving.value) return
  saving.value = true
  try {
    const payload = {
      ...editorForm.value,
      tier: editorForm.value.scope === 'user' ? 'normal' : editorForm.value.tier,
      username: editorForm.value.scope === 'user' ? editorForm.value.username : '',
    }
    if (editingId.value === null) {
      await createRoutingRule(payload)
      emit('notify', '规则已创建', 'success')
    } else {
      await updateRoutingRule(editingId.value, payload)
      emit('notify', '规则已更新', 'success')
    }
    showEditorModal.value = false
    await loadRules()
  } catch (error) {
    emit('notify', errorMessage(error), 'error')
  } finally {
    saving.value = false
  }
}

async function handleToggleEnabled(item: RoutingRuleItem, nextValue: boolean) {
  if (!props.canManage || saving.value) return
  saving.value = true
  try {
    await updateRoutingRule(item.id, {
      scope: item.scope,
      username: item.username,
      tier: item.tier,
      match_type: item.match_type,
      pattern: item.pattern,
      action: item.action,
      priority: item.priority,
      enabled: nextValue,
      note: item.note,
    })
    await loadRules()
  } catch (error) {
    emit('notify', errorMessage(error), 'error')
  } finally {
    saving.value = false
  }
}

async function handleDeleteRule(item: RoutingRuleItem) {
  if (!props.canManage || saving.value) return
  if (!window.confirm(`确认删除规则 ${item.match_type}:${item.pattern}？`)) return
  saving.value = true
  try {
    await deleteRoutingRule(item.id)
    emit('notify', '规则已删除', 'success')
    await loadRules()
  } catch (error) {
    emit('notify', errorMessage(error), 'error')
  } finally {
    saving.value = false
  }
}

function openBatchModal() {
  batchForm.value = {
    scope: scopeFilter.value === 'user' ? 'user' : 'global',
    username: scopeFilter.value === 'user' ? usernameFilter.value || usernames.value[0] || '' : '',
    tier: 'normal',
    match_type: 'DOMAIN-SUFFIX',
    patterns: '',
    action: 'DIRECT',
    priority: 100,
    enabled: true,
    note: '',
  }
  showBatchModal.value = true
}

async function handleBatchImport() {
  if (!props.canManage || saving.value) return
  saving.value = true
  try {
    const res = await batchCreateRoutingRules({
      ...batchForm.value,
      tier: batchForm.value.scope === 'user' ? 'normal' : batchForm.value.tier,
      username: batchForm.value.scope === 'user' ? batchForm.value.username : '',
    })
    showBatchModal.value = false
    emit('notify', `导入完成：新增 ${res.created} 条，更新 ${res.updated} 条`, 'success')
    await loadRules()
  } catch (error) {
    emit('notify', errorMessage(error), 'error')
  } finally {
    saving.value = false
  }
}

async function refreshPreview() {
  previewLoading.value = true
  try {
    const res = await fetchRoutingRulesPreview(previewUsername.value, previewMode.value)
    previewYaml.value = res.rules_yaml
    previewConflicts.value = res.conflicts
  } catch (error) {
    emit('notify', errorMessage(error), 'error')
  } finally {
    previewLoading.value = false
  }
}

function openPreviewModal() {
  previewUsername.value = usernameFilter.value
  previewMode.value = 'all'
  showPreviewModal.value = true
  void refreshPreview()
}

function actionLabel(action: RoutingRuleAction): string {
  switch (action) {
    case 'PROXY':
      return '代理'
    case 'REJECT':
      return '拦截'
    default:
      return '直连'
  }
}

onMounted(() => {
  void loadRules()
})
</script>

<template>
  <section class="content-page routing-page">
    <article class="card routing-toolbar">
      <div class="routing-toolbar-row">
        <label class="routing-inline-field">
          <span>作用域</span>
          <select v-model="scopeFilter">
            <option value="all">全部</option>
            <option value="global">全局</option>
            <option value="user">用户覆盖</option>
          </select>
        </label>
        <label v-if="scopeFilter === 'user'" class="routing-inline-field">
          <span>用户</span>
          <select v-model="usernameFilter">
            <option value="">全部用户</option>
            <option v-for="name in usernames" :key="name" :value="name">{{ name }}</option>
          </select>
        </label>
        <label class="routing-inline-field">
          <span>兜底动作</span>
          <select v-model="settings.default_action" :disabled="!canManage">
            <option value="PROXY">代理</option>
            <option value="DIRECT">直连</option>
          </select>
        </label>
        <label class="routing-inline-field">
          <span>更新周期(h)</span>
          <input v-model.number="settings.update_interval_hours" type="number" min="1" max="720" :disabled="!canManage" />
        </label>
        <div class="routing-inline-switch">
          <span>局域网直连</span>
          <ToggleSwitch v-model="settings.bypass_private" label="局域网直连" :disabled="!canManage" />
        </div>
        <div class="routing-toolbar-actions">
          <button v-if="canManage" class="secondary compact-button" :disabled="saving" @click="handleSaveSettings">保存策略</button>
          <button class="secondary compact-button" @click="openPreviewModal">预览下发</button>
          <button v-if="canManage" class="secondary compact-button" @click="openBatchModal">批量导入</button>
          <button v-if="canManage" class="primary compact-button" @click="openCreateModal">新增规则</button>
        </div>
      </div>
    </article>

    <article v-if="conflicts.length" class="card routing-conflict-card">
      <div class="routing-conflict-title">规则冲突提示（{{ conflicts.length }}）</div>
      <ul class="routing-conflict-list">
        <li v-for="(conflict, index) in conflicts" :key="index">{{ conflict.message }}</li>
      </ul>
    </article>

    <article class="card">
      <div v-if="loading" class="empty-card"><p>加载中…</p></div>
      <div v-else-if="!filteredItems.length" class="empty-card"><p>暂无分流规则</p></div>
      <div v-else class="table-wrap">
        <table class="data-table">
          <thead>
            <tr>
              <th>作用域</th>
              <th>层级</th>
              <th>类型</th>
              <th>匹配内容</th>
              <th>动作</th>
              <th>优先级</th>
              <th>状态</th>
              <th>备注</th>
              <th v-if="canManage">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in filteredItems" :key="item.id">
              <td>{{ item.scope === 'global' ? '全局' : item.username }}</td>
              <td>
                <span class="status-pill" :class="item.tier === 'force' ? 'warning' : 'neutral'">
                  {{ item.scope === 'user' ? '用户覆盖' : item.tier === 'force' ? '强制' : '推荐' }}
                </span>
              </td>
              <td><code>{{ item.match_type }}</code></td>
              <td><code>{{ item.pattern }}</code></td>
              <td>
                <span class="status-pill" :class="item.action === 'PROXY' ? 'accent' : item.action === 'REJECT' ? 'danger' : 'success'">
                  {{ actionLabel(item.action) }}
                </span>
              </td>
              <td>{{ item.priority }}</td>
              <td>
                <ToggleSwitch
                  :model-value="item.enabled"
                  label="启用规则"
                  :disabled="!canManage || saving"
                  @update:model-value="(val) => handleToggleEnabled(item, val)"
                />
              </td>
              <td>{{ item.note || '—' }}</td>
              <td v-if="canManage" class="table-actions">
                <button class="secondary compact-button" @click="openEditModal(item)">编辑</button>
                <button class="secondary compact-button danger-button" @click="handleDeleteRule(item)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </article>

    <div v-if="showEditorModal" class="modal-overlay">
      <section class="modal-card routing-modal-card">
        <div class="section-head">
          <h3>{{ editingId === null ? '新增分流规则' : '编辑分流规则' }}</h3>
          <button class="secondary compact-button" @click="showEditorModal = false">关闭</button>
        </div>
        <div class="modal-form-grid">
          <label class="form-field">
            <span>作用域</span>
            <select v-model="editorForm.scope">
              <option value="global">全局</option>
              <option value="user">用户覆盖</option>
            </select>
          </label>
          <label v-if="editorForm.scope === 'user'" class="form-field">
            <span>用户名</span>
            <select v-model="editorForm.username">
              <option value="" disabled>选择用户</option>
              <option v-for="name in usernames" :key="name" :value="name">{{ name }}</option>
            </select>
          </label>
          <label v-else class="form-field">
            <span>层级</span>
            <select v-model="editorForm.tier">
              <option value="normal">推荐</option>
              <option value="force">强制</option>
            </select>
          </label>
          <label class="form-field">
            <span>类型</span>
            <select v-model="editorForm.match_type">
              <option value="DOMAIN-SUFFIX">DOMAIN-SUFFIX</option>
              <option value="DOMAIN">DOMAIN</option>
              <option value="DOMAIN-KEYWORD">DOMAIN-KEYWORD</option>
              <option value="IP-CIDR">IP-CIDR</option>
              <option value="IP-CIDR6">IP-CIDR6</option>
            </select>
          </label>
          <label class="form-field">
            <span>动作</span>
            <select v-model="editorForm.action">
              <option value="DIRECT">直连</option>
              <option value="PROXY">代理</option>
              <option value="REJECT">拦截</option>
            </select>
          </label>
          <label class="form-field">
            <span>匹配内容</span>
            <input v-model="editorForm.pattern" type="text" placeholder="example.com 或 1.2.3.0/24" />
          </label>
          <label class="form-field">
            <span>优先级</span>
            <input v-model.number="editorForm.priority" type="number" min="1" max="9999" />
          </label>
          <label class="form-field">
            <span>备注</span>
            <input v-model="editorForm.note" type="text" />
          </label>
          <label class="form-field">
            <span>启用</span>
            <ToggleSwitch v-model="editorForm.enabled" label="启用规则" />
          </label>
        </div>
        <div class="card-actions">
          <button class="secondary" @click="showEditorModal = false">取消</button>
          <button class="primary" :disabled="saving" @click="handleSaveRule">{{ saving ? '保存中...' : '保存' }}</button>
        </div>
      </section>
    </div>

    <div v-if="showBatchModal" class="modal-overlay">
      <section class="modal-card routing-modal-card">
        <div class="section-head">
          <h3>批量导入分流规则</h3>
          <button class="secondary compact-button" @click="showBatchModal = false">关闭</button>
        </div>
        <div class="modal-form-grid">
          <label class="form-field">
            <span>作用域</span>
            <select v-model="batchForm.scope">
              <option value="global">全局</option>
              <option value="user">用户覆盖</option>
            </select>
          </label>
          <label v-if="batchForm.scope === 'user'" class="form-field">
            <span>用户名</span>
            <select v-model="batchForm.username">
              <option value="" disabled>选择用户</option>
              <option v-for="name in usernames" :key="name" :value="name">{{ name }}</option>
            </select>
          </label>
          <label v-else class="form-field">
            <span>层级</span>
            <select v-model="batchForm.tier">
              <option value="normal">推荐</option>
              <option value="force">强制</option>
            </select>
          </label>
          <label class="form-field">
            <span>类型</span>
            <select v-model="batchForm.match_type">
              <option value="DOMAIN-SUFFIX">DOMAIN-SUFFIX</option>
              <option value="DOMAIN">DOMAIN</option>
              <option value="DOMAIN-KEYWORD">DOMAIN-KEYWORD</option>
              <option value="IP-CIDR">IP-CIDR</option>
              <option value="IP-CIDR6">IP-CIDR6</option>
            </select>
          </label>
          <label class="form-field">
            <span>动作</span>
            <select v-model="batchForm.action">
              <option value="DIRECT">直连</option>
              <option value="PROXY">代理</option>
              <option value="REJECT">拦截</option>
            </select>
          </label>
          <label class="form-field">
            <span>优先级</span>
            <input v-model.number="batchForm.priority" type="number" min="1" max="9999" />
          </label>
          <label class="form-field">
            <span>备注</span>
            <input v-model="batchForm.note" type="text" />
          </label>
        </div>
        <label class="form-field" style="margin-top: 12px;">
          <span>匹配列表（每行一条）</span>
          <textarea v-model="batchForm.patterns" class="config-editor" rows="7" placeholder="openai.com&#10;claude.ai" spellcheck="false"></textarea>
        </label>
        <div class="card-actions">
          <button class="secondary" @click="showBatchModal = false">取消</button>
          <button class="primary" :disabled="saving" @click="handleBatchImport">{{ saving ? '导入中...' : '导入' }}</button>
        </div>
      </section>
    </div>

    <div v-if="showPreviewModal" class="modal-overlay">
      <section class="modal-card routing-modal-card">
        <div class="section-head">
          <h3>下发规则预览</h3>
          <button class="secondary compact-button" @click="showPreviewModal = false">关闭</button>
        </div>
        <div class="routing-toolbar-row" style="margin-bottom: 12px;">
          <label class="routing-inline-field">
            <span>用户</span>
            <select v-model="previewUsername" @change="refreshPreview">
              <option value="">仅全局</option>
              <option v-for="name in usernames" :key="name" :value="name">{{ name }}</option>
            </select>
          </label>
          <label class="routing-inline-field">
            <span>下发模式</span>
            <select v-model="previewMode" @change="refreshPreview">
              <option value="all">完整（all）</option>
              <option value="force">仅强制（force）</option>
              <option value="off">纯节点（off）</option>
            </select>
          </label>
        </div>
        <ul v-if="previewConflicts.length" class="routing-conflict-list" style="margin-bottom: 12px;">
          <li v-for="(conflict, index) in previewConflicts" :key="index">{{ conflict.message }}</li>
        </ul>
        <textarea class="config-editor" :value="previewLoading ? '加载中…' : previewYaml" rows="12" readonly spellcheck="false"></textarea>
      </section>
    </div>
  </section>
</template>

<style scoped>
.routing-page{gap:16px}.routing-toolbar{padding:16px 20px}.routing-toolbar-row{display:flex;align-items:center;gap:14px;flex-wrap:wrap}.routing-inline-field{display:inline-flex;align-items:center;gap:8px;font-size:12px;color:var(--text-muted)}.routing-inline-field select,.routing-inline-field input{height:38px;padding:0 10px;border-radius:10px;border:1px solid var(--panel-border);background:var(--panel-bg-soft);color:var(--text-main);font:inherit;font-size:12px}.routing-inline-field input{width:76px}.routing-inline-switch{display:inline-flex;align-items:center;gap:8px;font-size:12px;color:var(--text-muted)}.routing-toolbar-actions{display:flex;align-items:center;gap:8px;margin-left:auto;flex-wrap:wrap}.routing-conflict-card{border:1px solid rgba(251,191,36,.32);padding:14px 18px}.routing-conflict-title{font-size:13px;font-weight:600;color:var(--warning);margin-bottom:8px}.routing-conflict-list{margin:0;padding-left:18px;font-size:12px;line-height:1.7;color:var(--text-muted)}.routing-modal-card{width:min(760px,100%)}.table-actions{display:flex;gap:6px;white-space:nowrap}
</style>
