<template>
  <!-- 删除记录或任务的确认框：服务商支持时可勾选同时删除服务商处的解析，默认值取全局设置；执行失败时保留对话框 -->
  <el-dialog v-model="st.visible" :title="st.title" width="480px" :fullscreen="isMobile" append-to-body>
    <p class="del-msg">{{ st.message }}</p>
    <ul v-if="st.domains.length" class="del-list mono">
      <li v-for="d in st.domains" :key="d">{{ d }}</li>
    </ul>
    <template v-if="st.canRemote">
      <el-checkbox v-model="st.remote">{{ t('ddns.deleteRemote') }}</el-checkbox>
      <div class="form-help">{{ st.remote ? t('ddns.deleteRemoteHint') : t('ddns.deleteLocalOnly') }}</div>
    </template>
    <div v-else class="form-help">{{ t('ddns.deleteRemoteUnsupported', { provider: st.provider }) }}</div>
    <template #footer>
      <el-button @click="st.visible = false">{{ t('common.cancel') }}</el-button>
      <el-button type="danger" :loading="st.loading" @click="confirm">{{ st.confirmText }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { useIsMobile } from '../../composables/useIsMobile'
import type { ProviderMeta } from '../../ddns'

export interface DeleteAsk {
  title: string
  message: string
  // domains 为将被删除的记录（「类型 域名」），为空时不列出
  domains: string[]
  // provider 为服务商内部名，用来判断能否同时删除服务商处的解析
  provider: string
  // confirmText 为确认按钮文字，默认「删除」
  confirmText?: string
  // run 按是否勾选「同时从服务商删除」执行删除；抛出错误时提示并保留对话框
  run: (remote: boolean) => Promise<void>
}

// providers 为服务商元数据；defaultRemote 为全局设置中「同时删除服务商解析」的默认值
const props = defineProps<{ providers: ProviderMeta[]; defaultRemote: boolean }>()
const { t } = useI18n()
const isMobile = useIsMobile()

const st = reactive({
  visible: false,
  loading: false,
  title: '',
  message: '',
  domains: [] as string[],
  provider: '',
  canRemote: false,
  remote: false,
  confirmText: '',
  run: (async () => {}) as (remote: boolean) => Promise<void>,
})

// ask 打开确认框
function ask(o: DeleteAsk) {
  const meta = props.providers.find((p) => p.name === o.provider)
  Object.assign(st, {
    ...o,
    provider: meta?.title ?? o.provider,
    canRemote: !!meta?.supportsDelete,
    remote: !!meta?.supportsDelete && props.defaultRemote,
    confirmText: o.confirmText ?? t('common.delete'),
    loading: false,
    visible: true,
  })
}

async function confirm() {
  if (st.loading) {
    return
  }
  st.loading = true
  try {
    await st.run(st.canRemote && st.remote)
    st.visible = false
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    st.loading = false
  }
}

defineExpose({ ask })
</script>

<style scoped>
.del-msg {
  margin: 0 0 var(--g-space-3);
}
.del-list {
  margin: 0 0 var(--g-space-5);
  padding-left: var(--g-space-7);
  max-height: 180px;
  overflow: auto;
  font-size: var(--g-fs-md);
}
</style>
