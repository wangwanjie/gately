<template>
  <!-- 编辑弹窗的底部按钮：取消经过未保存保护（由页面的 useEditGuard 处理），只读查看时只保留「关闭」并说明不会保存 -->
  <span v-if="ro" class="edit-footer-ro" data-test="readonly-footer">{{ t('viewState.readonlyFooter') }}</span>
  <slot />
  <el-button @click="emit('cancel')">{{ ro ? t('common.close') : t('common.cancel') }}</el-button>
  <el-button v-if="!ro" type="primary" :loading="saving" :disabled="saveDisabled" @click="emit('save')">{{ saveText || t('common.save') }}</el-button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { isReadonly } from '../nav'

// readonly 未传时按当前账号是否只读；布尔属性缺省会被转成 false，这里显式默认为 undefined
const props = withDefaults(defineProps<{
  saving?: boolean
  saveDisabled?: boolean
  saveText?: string
  readonly?: boolean
}>(), { readonly: undefined })
const emit = defineEmits<{ cancel: []; save: [] }>()
const { t } = useI18n()
const ro = computed(() => props.readonly ?? isReadonly.value)
</script>

<style scoped>
.edit-footer-ro {
  margin-right: 12px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
</style>
