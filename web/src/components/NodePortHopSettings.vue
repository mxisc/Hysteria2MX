<script setup lang="ts">
import ToggleSwitch from './ToggleSwitch.vue'

defineProps<{
  enabled: boolean
  portRange: string
  intervalSeconds: number
}>()

const emit = defineEmits<{
  'update:enabled': [value: boolean]
  'update:portRange': [value: string]
  'update:intervalSeconds': [value: number]
}>()

function onIntervalInput(event: Event) {
  const raw = Number((event.target as HTMLInputElement).value)
  emit('update:intervalSeconds', Number.isFinite(raw) ? raw : 30)
}
</script>

<template>
  <div class="obfs-settings">
    <div class="obfs-settings-head">
      <div class="obfs-settings-icon" aria-hidden="true">
        <svg viewBox="0 0 24 24">
          <path d="M4 17h4l3-10 3 10h6" />
          <path d="m17 14 3 3-3 3" />
        </svg>
      </div>
      <div class="obfs-settings-copy"><strong>端口跳跃</strong></div>
      <ToggleSwitch :model-value="enabled" label="端口跳跃" @update:model-value="emit('update:enabled', $event)" />
    </div>
    <div v-if="enabled" class="hop-fields-row">
      <label class="form-field">
        <span>端口范围</span>
        <input
          :value="portRange"
          type="text"
          placeholder="20000-40000"
          @input="emit('update:portRange', ($event.target as HTMLInputElement).value)"
        />
      </label>
      <label class="form-field">
        <span>间隔秒</span>
        <input
          :value="intervalSeconds"
          type="number"
          min="5"
          max="3600"
          placeholder="30"
          @input="onIntervalInput"
        />
      </label>
    </div>
  </div>
</template>

<style scoped>
.obfs-settings{border:1px solid var(--panel-border);background:var(--panel-bg-soft);border-radius:16px;padding:14px 16px;margin:0}
.obfs-settings-head{display:flex;align-items:center;gap:14px}
.obfs-settings-icon{display:grid;place-items:center;width:42px;height:42px;flex:none;border-radius:12px;background:var(--accent-soft);color:var(--accent)}
.obfs-settings-icon svg{width:24px;height:24px;fill:none;stroke:currentColor;stroke-width:1.6}
.obfs-settings-copy{flex:1}
.obfs-settings-copy strong{font-size:13px}
.hop-fields-row{display:grid;grid-template-columns:1.6fr 1fr;gap:8px;margin:12px 0 0}
@media(max-width:600px){.obfs-settings{padding:15px}.obfs-settings-icon{display:none}.hop-fields-row{grid-template-columns:1fr}}
</style>
