<template>
  <!-- 状态卡片里的一排指标（端口敲门、入侵防护共用）：浅底色块，数字用指标字阶与等宽数字，手机上两列 -->
  <div class="stat-tiles">
    <div v-for="s in items" :key="s.key" class="stat-tile">
      <div class="stat-value">{{ s.value }}</div>
      <div class="stat-label">{{ s.label }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
export interface StatTile {
  key: string
  value: number | string
  label: string
}

defineProps<{ items: StatTile[] }>()
</script>

<style scoped>
.stat-tiles {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--g-space-5);
}
.stat-tile {
  padding: var(--g-space-4) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  min-width: 0;
}
.stat-value {
  font-size: var(--g-fs-2xl);
  font-weight: 600;
  line-height: var(--g-lh-tight);
  font-variant-numeric: tabular-nums;
}
.stat-label {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
@media (max-width: 767.98px) {
  .stat-tiles {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
