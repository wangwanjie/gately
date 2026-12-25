<template>
  <!-- 绑定只读令牌：保存前由后端连接对方校验，令牌保存后不再返回 -->
  <el-dialog v-model="visible" :title="t('instances.bind.title', { name: instance?.alias ?? '' })" width="520px" :fullscreen="isMobile" :close-on-click-modal="false">
    <p class="form-help intro">{{ t('instances.bind.help') }}</p>
    <el-alert v-if="error" :type="needPublic ? 'warning' : 'error'" :closable="false" show-icon class="block" :title="error" />
    <el-form :label-position="labelPosition" label-width="110px" @submit.prevent="save">
      <el-form-item :label="t('instances.bind.token')" required>
        <SecretInput v-model="token" autocomplete="off" :placeholder="instance?.bound ? t('instances.bind.replace') : 'gtl_…'" data-test="bind-token" />
        <div class="form-help">{{ t('instances.bind.tokenHelp') }}</div>
      </el-form-item>
      <el-form-item v-if="isHttps" :label="t('instances.bind.skipVerify')">
        <el-switch v-model="skipVerify" />
        <div class="form-help">{{ t('instances.bind.skipVerifyHelp') }}</div>
      </el-form-item>
      <el-checkbox v-if="needPublic" v-model="allowPublic" class="public" data-test="bind-public">{{ t('instances.bind.allowPublic') }}</el-checkbox>
    </el-form>
    <template #footer>
      <el-popconfirm v-if="instance?.bound" :title="t('instances.bind.confirmUnbind')" width="280" @confirm="unbind">
        <template #reference>
          <el-button type="danger" plain class="unbind" :disabled="busy">{{ t('instances.bind.unbind') }}</el-button>
        </template>
      </el-popconfirm>
      <el-button @click="visible = false">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="busy" :disabled="!token.trim() || (needPublic && !allowPublic)" @click="save">{{ t('instances.bind.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { ApiError, api, errorText } from '../api'
import SecretInput from './SecretInput.vue'
import { useFormLayout } from '../composables/useIsMobile'
import type { Instance } from '../instances'

const props = defineProps<{ instance?: Instance }>()
const visible = defineModel<boolean>({ required: true })
const emit = defineEmits<{ changed: [] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

const token = ref('')
const skipVerify = ref(false)
const allowPublic = ref(false)
// 后端返回 409 表示地址解析到公网，需要确认；此时令牌还没有发给对方
const needPublic = ref(false)
const error = ref('')
const busy = ref(false)
const isHttps = computed(() => /^https:/i.test(props.instance?.url ?? ''))

// 打开与关闭时都清空，令牌不留在内存中的表单里
watch(visible, () => {
  token.value = ''
  skipVerify.value = false
  allowPublic.value = false
  needPublic.value = false
  error.value = ''
})

function path(): string {
  return `/api/instances/${encodeURIComponent(props.instance?.key ?? '')}/binding`
}

async function save() {
  if (busy.value || !token.value.trim() || (needPublic.value && !allowPublic.value)) {
    return
  }
  busy.value = true
  error.value = ''
  try {
    const res = await api.put<{ scopesVerified: boolean }>(path(), { token: token.value.trim(), skipVerify: isHttps.value && skipVerify.value, allowPublic: allowPublic.value })
    if (res.scopesVerified) {
      ElMessage.success(t('instances.bind.done'))
    } else {
      ElMessage.warning({ message: t('instances.bind.doneUnverified'), duration: 8000 })
    }
    visible.value = false
    emit('changed')
  } catch (e) {
    needPublic.value = e instanceof ApiError && e.status === 409
    error.value = needPublic.value ? t('instances.bind.publicWarning') : errorText(e)
  } finally {
    busy.value = false
  }
}

async function unbind() {
  busy.value = true
  try {
    await api.del(path())
    visible.value = false
    emit('changed')
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.intro {
  margin: 0 0 var(--g-space-5);
}
.block {
  margin-bottom: var(--g-space-5);
}
.public {
  height: auto;
  white-space: normal;
}
.unbind {
  float: left;
}
</style>
