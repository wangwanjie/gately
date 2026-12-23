<template>
  <!-- 编辑表单中的凭据来源：选择已保存的凭据，或就地填写（就地填写的字段由所在表单渲染，在本组件之后） -->
  <el-form-item :label="t('dnsCreds.source')">
    <el-radio-group v-model="mode" :disabled="readonly" data-test="dnscred-mode">
      <el-radio-button value="saved">{{ t('dnsCreds.modeSaved') }}</el-radio-button>
      <el-radio-button value="inline">{{ t('dnsCreds.modeInline') }}</el-radio-button>
    </el-radio-group>
    <el-button v-if="!readonly && mode === 'inline' && saveAs" link type="primary" :icon="BookmarkPlus" class="side" data-test="dnscred-save-as" @click="onSaveAs">
      {{ t('dnsCreds.saveAs') }}
    </el-button>
  </el-form-item>
  <el-form-item v-if="mode === 'saved'" :label="t('dnsCreds.credential')" :error="missing ? t('dnsCreds.pickRequired') : ''" required>
    <el-select v-model="key" class="w-260" filterable :disabled="readonly" :placeholder="t('dnsCreds.pickPlaceholder')" data-test="dnscred-select">
      <el-option v-for="c in usable" :key="c.key" :label="c.name" :value="c.key">
        <span>{{ c.name }}</span>
        <span class="opt-provider">{{ providerTitle(c.provider) }}</span>
      </el-option>
    </el-select>
    <el-button v-if="!readonly" link type="primary" :icon="Settings2" class="side" @click="managerVisible = true">{{ t('dnsCreds.manage') }}</el-button>
    <div v-if="selected" class="form-help">{{ t('dnsCreds.selectedHelp', { provider: providerTitle(selected.provider) }) }}</div>
    <div v-else-if="!usable.length" class="form-help">{{ acme ? t('dnsCreds.noneAcme') : t('dnsCreds.none') }}</div>
  </el-form-item>
  <DNSCredentialManager ref="managerRef" v-model="managerVisible" @changed="set" @created="onCreated" />
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { BookmarkPlus, Settings2 } from 'lucide-vue-next'
import DNSCredentialManager from './DNSCredentialManager.vue'
import { useDNSCreds } from '../../composables/useDNSCreds'
import { usableCreds, type CredMode, type DNSCredential } from '../../dnscreds'
import type { ProviderMeta } from '../../ddns'

const props = defineProps<{
  // providers 为所在页面的服务商列表，用于显示名称与筛选（证书页只含支持 ACME 的服务商）
  providers: ProviderMeta[]
  acme?: boolean
  readonly?: boolean
  // missing 为 true 时提示尚未选择凭据（所在表单保存前校验）
  missing?: boolean
  // saveAs 返回把当前就地填写的凭据存为常用凭据时的预填内容（含密钥明文），返回 null 表示取消
  saveAs?: () => Promise<Partial<DNSCredential> | null>
}>()
const mode = defineModel<CredMode>('mode', { required: true })
const key = defineModel<string>('credentialKey', { required: true })
// select 在选中的凭据变化时发出，所在表单据此切换服务商（记录线路、代理状态等按服务商显示）
const emit = defineEmits<{ select: [c: DNSCredential | undefined] }>()

const { t } = useI18n()
const { list, set, find } = useDNSCreds()
const managerVisible = ref(false)
const managerRef = ref<InstanceType<typeof DNSCredentialManager>>()

// 证书只能用支持 ACME DNS 验证的服务商
const usable = computed(() => usableCreds(list.value, props.providers, !!props.acme))
const selected = computed(() => (mode.value === 'saved' ? find(key.value) : undefined))

function providerTitle(name: string) {
  return props.providers.find((p) => p.name === name)?.title ?? name
}

watch([mode, key, list], () => {
  emit('select', selected.value)
})

async function onSaveAs() {
  try {
    const prefill = await props.saveAs?.()
    if (prefill) {
      await managerRef.value?.openNew(prefill)
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function onCreated(c: DNSCredential) {
  if (!usable.value.some((x) => x.key === c.key)) {
    return
  }
  key.value = c.key
  mode.value = 'saved'
}
</script>

<style scoped>
.side {
  margin-left: var(--g-space-3);
}
.w-260 {
  width: 260px;
  max-width: 100%;
}
.opt-provider {
  float: right;
  margin-left: var(--g-space-5);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.form-help {
  width: 100%;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}
</style>
