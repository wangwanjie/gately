<template>
  <!-- frps 代理的来访来源：地址、归属地与连接次数，悬停显示首次与最近连接时间 -->
  <div class="sources" data-test="frps-sources">
    <span v-if="!sources.length" class="meta">{{ empty }}</span>
    <span v-for="s in shown" :key="s.ip" class="src" :title="t('frpStatus.sourceTip', { first: timeText(s.first), last: timeText(s.last) })">
      <span class="mono">{{ s.ip }}</span>
      <IpGeo :ip="s.ip" short />
      <b class="count mono">{{ s.count }}</b>
    </span>
    <el-button v-if="limit && sources.length > limit" text size="small" type="primary" class="more" @click="emit('more')">{{ t('frpStatus.moreSources', { count: sources.length - limit }) }}</el-button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import IpGeo from './IpGeo.vue'

// ConnSource 与后端 frp.ConnSource 一致
export interface ConnSource {
  ip: string
  count: number
  first: string
  last: string
}

// limit 为最多显示的来源数，0 表示全部；sources 已按最近连接时间倒序
const props = defineProps<{ sources: ConnSource[]; limit: number; empty: string }>()
const emit = defineEmits<{ more: [] }>()
const { t } = useI18n()

const shown = computed(() => (props.limit ? props.sources.slice(0, props.limit) : props.sources))

function timeText(s: string) {
  const d = new Date(s)
  return d.toDateString() === new Date().toDateString() ? d.toLocaleTimeString() : d.toLocaleString()
}
</script>

<style scoped>
.sources {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}
.src {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  padding: 1px 8px;
  border-radius: 10px;
  font-size: 12px;
  background: var(--el-fill-color-light);
}
.count {
  color: var(--el-color-success);
}
.meta {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.more {
  padding: 0 4px;
  height: 20px;
}
</style>
