<template>
  <!-- 按对象列出的变化：新增（绿）、修改、删除（红）；对象内的集合（如监听下的站点）缩进显示 -->
  <ul class="object-changes">
    <li v-for="(o, i) in objects" :key="i">
      <div class="row">
        <el-tag size="small" :type="tagType(o.change)" effect="light" class="tag">{{ t(`explain.change.${o.change}`) }}</el-tag>
        <span class="label">{{ label(o) }}</span>
      </div>
      <ObjectChanges v-if="o.children?.length" :objects="o.children" class="nested" />
    </li>
  </ul>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ObjectChange } from '../changePreview'

defineOptions({ name: 'ObjectChanges' })
defineProps<{ objects: ObjectChange[] }>()

const { t } = useI18n()

function tagType(change: string): 'success' | 'warning' | 'danger' | 'info' {
  switch (change) {
    case 'added':
      return 'success'
    case 'removed':
      return 'danger'
    case 'modified':
      return 'warning'
    default:
      return 'info'
  }
}

// label 返回对象的显示名：集合中的对象显示「集合 · 名称」，顶层字段显示字段名
function label(o: ObjectChange): string {
  if (o.field) {
    return o.field
  }
  const name = o.name || o.key || ''
  return o.collection ? `${o.collection} · ${name}` : name
}
</script>

<style scoped>
.object-changes {
  margin: 0;
  padding: 0;
  list-style: none;
}
.object-changes li {
  margin: 4px 0;
}
.row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}
.tag {
  flex: none;
}
.label {
  font-size: 13px;
  overflow-wrap: anywhere;
}
.nested {
  margin-left: 22px;
  padding-left: 8px;
  border-left: 2px solid var(--el-border-color-lighter);
}
</style>
