<template>
  <!-- 访问路径：由外向内逐跳列出，经过 Gately 转发的跳高亮，受影响的跳标红 -->
  <ol class="path-chain" data-test="access-path">
    <li v-for="(h, i) in path.hops" :key="i" :class="['hop', 'k-' + h.kind, { risk: riskHops.includes(i), 'has-addr': showAddr(h) }]">
      <span class="label">{{ hopLabel(h) }}</span>
      <!-- 地址与箭头放在一起换行，箭头不会单独落到下一行 -->
      <span v-if="showAddr(h) || i < path.hops.length - 1" class="tail">
        <span v-if="showAddr(h)" class="addr mono">{{ h.listen }}</span>
        <ArrowRight v-if="i < path.hops.length - 1" :size="14" class="sep" />
      </span>
    </li>
  </ol>
</template>

<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'
import { hopLabel, type AccessPath, type PathHop } from '../accessPath'

withDefaults(defineProps<{ path: AccessPath; riskHops?: number[] }>(), { riskHops: () => [] })

// 管理界面的监听地址已写在说明里，不再单独显示
const showAddr = (h: PathHop) => !!h.listen && h.kind !== 'admin'
</script>

<style scoped>
.path-chain {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.hop {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
}
/* 手机上放不下时地址换到说明的下一行，不挤窄说明（长 IPv6 地址） */
.has-addr {
  flex-wrap: wrap;
}
.tail {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  flex-shrink: 0;
  max-width: 100%;
}
.label {
  min-width: 0;
  overflow-wrap: anywhere;
  padding: 3px 8px;
  border-radius: 6px;
  border: 1px solid var(--g-border);
  font-size: 13px;
  background: var(--el-fill-color-light);
}
.k-portforward .label,
.k-protoroute .label,
.k-webservice .label {
  border-color: var(--el-color-primary-light-5);
  background: var(--el-color-primary-light-9);
}
.risk .label {
  border-color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
  color: var(--el-color-danger);
}
.addr {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  min-width: 0;
  overflow-wrap: anywhere;
}
.sep {
  flex-shrink: 0;
  color: var(--el-text-color-placeholder);
}
</style>
