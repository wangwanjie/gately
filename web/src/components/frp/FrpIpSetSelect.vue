<template>
  <!-- 订阅 IP 列表多选（frps 访问控制名单与优先拒绝名单共用）：未加载成功的列表在选项后标出 -->
  <el-select v-model="model" multiple filterable :placeholder="t('frp.ipSetsPlaceholder')" :no-data-text="t('frp.ipSetsEmpty')" class="w-full">
    <el-option v-for="o in lists" :key="o.key" :label="o.name" :value="o.key">
      <span>{{ o.name }}</span>
      <span v-if="!o.loaded" class="opt-warn">{{ t('frp.ipSetNotLoaded') }}</span>
    </el-option>
  </el-select>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

export interface IpSetOption {
  key: string
  name: string
  loaded: boolean
}

// lists 为 Web 服务中订阅的 IP 列表
defineProps<{ lists: IpSetOption[] }>()
const model = defineModel<string[] | null>({ required: true })
const { t } = useI18n()
</script>

<style scoped>
.w-full {
  width: 100%;
}
.opt-warn {
  margin-left: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
</style>
