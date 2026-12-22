<template>
  <!-- 名称显示：前半段溢出时省略，尾段（区分同前缀名称的部分）始终完整显示 -->
  <span class="dn">
    <span class="dn-head">{{ parts.head }}</span><span v-if="parts.tail" class="dn-tail">{{ parts.tail }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { splitDistinct } from './termIdentity'

// others 为同一列表中的其他名称，用来判断需要保留多长的尾段
const props = defineProps<{ name: string; others: readonly string[] }>()
const parts = computed(() => splitDistinct(props.name, props.others))
</script>

<style scoped>
.dn {
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
  white-space: nowrap;
}
.dn-head {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.dn-tail {
  flex-shrink: 0;
}
</style>
