<template>
  <!-- 导入现有 frpc / frps 配置：选择导入到新实例或已有实例，粘贴或选择文件，先预览解析结果再导入 -->
  <el-dialog v-model="visible" :title="role === 'client' ? t('frp.importFrpc') : t('frp.importFrps')" width="640px" :fullscreen="isMobile">
    <el-alert type="info" :closable="false" show-icon class="block-gap" :title="t('frp.importTip')" />
    <el-form label-width="100px" :label-position="labelPosition" class="import-form" @submit.prevent>
      <el-form-item :label="t('frp.importTarget')">
        <el-select v-model="target" class="w-260" :empty-values="[null, undefined]" @change="preview = undefined">
          <el-option :label="t('frp.newInstance')" value="" />
          <el-option v-for="it in targets" :key="it.key" :label="it.name" :value="it.key" />
        </el-select>
      </el-form-item>
      <el-form-item v-if="!target" :label="t('frp.instanceName')">
        <el-input v-model="name" class="w-260" :placeholder="role === 'client' ? t('frp.importNameClientPlaceholder') : 'frps'" />
      </el-form-item>
    </el-form>
    <div class="import-file">
      <el-button size="small" :icon="FileUp" @click="pickFile">{{ t('frp.pickFile') }}</el-button>
      <span class="help">{{ t('frp.pasteHint') }}</span>
      <input ref="fileInput" type="file" class="hidden-input" @change="onFile" />
    </div>
    <el-input v-model="text" type="textarea" :rows="10" class="mono" :placeholder="role === 'client' ? t('frp.pastePlaceholder') : t('frp.pastePlaceholderServer')" @input="preview = undefined" />
    <el-radio-group v-if="role === 'client' && target" v-model="proxyMode" class="import-mode" @change="preview = undefined">
      <el-radio value="append">{{ t('frp.modeAppend') }}</el-radio>
      <el-radio value="replace">{{ t('frp.modeReplace') }}</el-radio>
    </el-radio-group>
    <div v-if="preview" class="import-preview">
      <div class="preview-title">{{ t('frp.parseResult') }}</div>
      <div v-if="preview.client" class="preview-line mono">
        {{ preview.client.serverAddr || t('frp.notFilled') }}:{{ preview.client.serverPort }}
        <template v-if="preview.client.protocol"> · {{ preview.client.protocol }}</template>
        <template v-if="preview.client.token"> · {{ t('frp.hasToken') }}</template>
      </div>
      <div v-if="preview.server" class="preview-line mono">
        bind {{ hostPort(preview.server.bindAddr, preview.server.bindPort) }}
        <template v-if="preview.server.proxyBindAddr"> · proxy {{ preview.server.proxyBindAddr }}</template>
        <template v-if="preview.server.vhostHttpPort"> · http {{ preview.server.vhostHttpPort }}</template>
        <template v-if="preview.server.vhostHttpsPort"> · https {{ preview.server.vhostHttpsPort }}</template>
        <template v-if="preview.server.subdomainHost"> · {{ preview.server.subdomainHost }}</template>
        <template v-if="preview.server.dashboardPort"> · {{ t('frp.dashboard') }} {{ preview.server.dashboardAddr }}:{{ preview.server.dashboardPort }}</template>
      </div>
      <div v-if="role === 'client'" class="preview-line">
        {{ t('frp.proxyCount', { count: preview.proxies.length }) }}
        <div class="tags">
          <el-tag v-for="p in preview.proxies" :key="p.name" size="small" type="info">{{ p.name }} · {{ p.type }}</el-tag>
        </div>
      </div>
      <el-alert v-for="w in preview.warnings" :key="w" type="warning" :title="w" :closable="false" show-icon class="preview-warn" />
      <el-alert v-if="preview.applied" type="success" :closable="false" show-icon :title="doneText" class="preview-warn" />
    </div>
    <template #footer>
      <el-button @click="visible = false">{{ t('common.close') }}</el-button>
      <el-button :loading="importing" :disabled="!text.trim()" @click="run(false)">{{ t('frp.parsePreview') }}</el-button>
      <el-button type="primary" :loading="importing" :disabled="!preview || preview.applied" @click="run(true)">{{ t('common.import') }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { FileUp } from 'lucide-vue-next'
import { api } from '../../api'
import { hostPort, type ImportResult } from '../../frp'
import { useFormLayout } from '../../composables/useIsMobile'

// targets 为可导入到的已有实例（与当前标签页的类型一致）
defineProps<{ targets: { key: string; name: string }[] }>()
// imported 在导入成功后触发，key 为导入到的实例
const emit = defineEmits<{ imported: [key: string | undefined] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

const visible = ref(false)
const text = ref('')
const proxyMode = ref('append')
// target 为导入到的已有实例 key，空表示新建实例
const target = ref('')
const name = ref('')
const importing = ref(false)
const preview = ref<ImportResult>()
const fileInput = ref<HTMLInputElement>()
// role 为导入的配置类型：client 为 frpc、server 为 frps，打开时按当前标签页传入
const role = ref<'client' | 'server'>('client')
const doneText = computed(() => (role.value === 'client' ? t('frp.importedClient', { count: preview.value?.added ?? 0 }) : t('frp.importedServer')))

// open 打开导入框并清空上一次的内容；role 为当前标签页对应的配置类型
function open(kind: 'client' | 'server') {
  role.value = kind
  text.value = ''
  target.value = ''
  name.value = ''
  preview.value = undefined
  visible.value = true
}

function pickFile() {
  fileInput.value?.click()
}

// onFile 读取所选配置文件并填入文本框
async function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) {
    text.value = await file.text()
    preview.value = undefined
  }
  input.value = ''
}

// run 先预览再导入；apply 为 true 时保存并通知页面刷新
async function run(apply: boolean) {
  importing.value = true
  try {
    preview.value = await api.post<ImportResult>('/api/frp/import', {
      role: role.value,
      content: text.value,
      apply,
      proxyMode: proxyMode.value,
      target: target.value,
      name: name.value,
    })
    if (apply) {
      emit('imported', preview.value.key)
    }
  } catch (e) {
    preview.value = undefined
    ElMessage.error((e as Error).message)
  } finally {
    importing.value = false
  }
}

defineExpose({ open })
</script>

<style scoped>
.block-gap {
  margin-bottom: var(--g-space-6);
}
.import-form .el-form-item {
  margin-bottom: var(--g-space-5);
}
.import-file {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  margin-bottom: var(--g-space-3);
}
.hidden-input {
  display: none;
}
.import-mode {
  margin-top: var(--g-space-4);
}
.import-preview {
  margin-top: var(--g-space-5);
}
.preview-title {
  font-weight: 500;
  margin-bottom: var(--g-space-2);
}
.preview-line {
  margin-bottom: var(--g-space-3);
}
.tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1);
  margin-top: var(--g-space-2);
}
.preview-warn {
  margin-top: var(--g-space-2);
}
.w-260 {
  width: 260px;
}
</style>
