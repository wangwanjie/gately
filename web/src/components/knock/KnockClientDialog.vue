<template>
  <!-- 端口敲门的客户端配置：为规则生成 fwknop 命令与 ~/.fwknoprc 配置段，密钥按需从服务端取回明文 -->
  <el-dialog v-model="visible" :title="t('knock.client.title', { name: rule?.name })" width="680px" :fullscreen="isMobile">
    <el-form label-width="120px" :label-position="labelPosition" @submit.prevent>
      <!-- 规则有身份时按身份生成：每人拿到的只有自己的密钥 -->
      <el-form-item v-if="choices.length > 1" :label="t('knock.client.identity')">
        <el-select v-model="client.identity" class="w-200" data-test="client-identity" @change="loadKeys">
          <el-option v-for="o in choices" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
      </el-form-item>
      <el-form-item :label="t('knock.client.server')">
        <el-input v-model="client.server" class="mono" :placeholder="t('knock.client.serverPlaceholder')" />
      </el-form-item>
      <el-form-item :label="t('knock.client.via')">
        <el-radio-group v-model="client.via">
          <el-radio-button value="udp">{{ t('knock.client.viaUdp', { port: knockPort || FWKNOP_DEFAULT_PORT }) }}</el-radio-button>
          <el-radio-button value="tcp">{{ t('knock.client.viaTcp') }}</el-radio-button>
        </el-radio-group>
        <div v-if="client.via === 'tcp'" class="tcp-port">
          <el-input-number v-model="client.tcpPort" :min="1" :max="65535" />
          <span class="form-help">{{ t('knock.client.tcpHelp') }}</span>
        </div>
        <div v-else-if="!knockPort" class="form-help warn">{{ t('knock.client.udpOff') }}</div>
      </el-form-item>
      <el-form-item :label="t('knock.client.addr')">
        <el-radio-group v-model="client.addr">
          <el-radio-button value="resolve">{{ t('knock.client.addrResolve') }}</el-radio-button>
          <el-radio-button value="source" :disabled="rule?.requireAddr">{{ t('knock.client.addrSource') }}</el-radio-button>
          <el-radio-button value="fixed">{{ t('knock.client.addrFixed') }}</el-radio-button>
        </el-radio-group>
        <el-input v-if="client.addr === 'fixed'" v-model="client.fixed" class="mono fixed-ip" placeholder="203.0.113.10" />
        <div class="form-help">{{ t(`knock.client.addrHelp.${client.addr}`) }}</div>
      </el-form-item>
      <el-form-item :label="t('knock.client.ports')">
        <el-checkbox-group v-model="client.ports">
          <el-checkbox v-for="p in rule?.ports ?? []" :key="p" :value="p" class="mono">{{ p }}</el-checkbox>
        </el-checkbox-group>
      </el-form-item>
    </el-form>
    <div v-if="error" class="form-help warn">{{ error }}</div>
    <template v-else>
      <!-- 推荐 ~/.fwknoprc：命令行中的密钥会留在 shell 历史与进程列表中 -->
      <div class="snippet-head">
        <span>{{ t('knock.client.rc') }}</span>
        <el-button size="small" :icon="Copy" @click="copyText(rcText)">{{ t('common.copy') }}</el-button>
      </div>
      <pre class="snippet mono">{{ rcText }}</pre>
      <div class="form-help">{{ t('knock.client.rcHelp', { name: stanza }) }}</div>
      <div class="snippet-head">
        <span>{{ t('knock.client.command') }}</span>
        <el-button size="small" :icon="Copy" @click="copyText(commandText)">{{ t('common.copy') }}</el-button>
      </div>
      <pre class="snippet mono">{{ commandText }}</pre>
      <div class="form-help warn">{{ t('knock.client.commandWarn') }}</div>
    </template>
    <div class="form-help">{{ t('knock.client.install') }}</div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Copy } from 'lucide-vue-next'
import { api } from '../../api'
import { copyText } from '../../composables/useClipboard'
import { useFormLayout } from '../../composables/useIsMobile'
import { FWKNOP_DEFAULT_PORT, buildCommand, buildRc, clientKeyChoices, stanzaName, type KnockClientRule, type KnockKeys } from '../../knockClient'

// ClientRule 为生成配置需要的规则字段
export interface ClientRule extends KnockClientRule {
  ports: string[]
  requireAddr: boolean
}

// knockPort 为全局设置中的敲门 UDP 端口，0 表示未监听
const props = defineProps<{ knockPort?: number }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()
const visible = ref(false)
const rule = ref<ClientRule>()
const keys = ref<KnockKeys>()
// 表单选择在多次打开之间保留（服务器地址、发送方式等通常不变）
const client = reactive({ server: '', via: 'udp', tcpPort: 443, addr: 'resolve', fixed: '', ports: [] as string[], identity: '' })

const choices = computed(() => clientKeyChoices(rule.value, t('knock.client.sharedKey')))
const stanza = computed(() => stanzaName(rule.value, client.identity))
const port = computed(() => (client.via === 'tcp' ? client.tcpPort : props.knockPort || FWKNOP_DEFAULT_PORT))
const opts = computed(() => ({ server: client.server, via: client.via, port: port.value, addr: client.addr, fixed: client.fixed, ports: client.ports }))

const error = computed(() => {
  if (!choices.value.length) {
    return t('knock.client.noKeys')
  }
  if (!keys.value) {
    return t('knock.client.loading')
  }
  if (!client.server.trim()) {
    return t('knock.client.needServer')
  }
  if (!client.ports.length) {
    return t('knock.client.needPorts')
  }
  if (client.addr === 'fixed' && !client.fixed.trim()) {
    return t('knock.client.needFixed')
  }
  return ''
})

const commandText = computed(() => (rule.value && keys.value ? buildCommand(rule.value, keys.value, opts.value) : ''))
const rcText = computed(() => (rule.value && keys.value ? buildRc(rule.value, keys.value, opts.value, stanza.value) : ''))

// loadKeys 读取所选身份（或共享密钥）的密钥明文
async function loadKeys() {
  const r = rule.value
  if (!r) {
    return
  }
  keys.value = undefined
  const want = client.identity
  const prefix = want ? `identities.${want}.` : ''
  try {
    const m = await api.get<Record<string, string>>(`/api/knock/rules/${r.key}/secrets`)
    // 等待期间切换了身份或规则时丢弃旧结果
    if (client.identity !== want || rule.value !== r) {
      return
    }
    keys.value = { encKey: m?.[prefix + 'encKey'] ?? '', hmacKey: m?.[prefix + 'hmacKey'] ?? '' }
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// open 为规则打开客户端配置
async function open(r: ClientRule) {
  rule.value = r
  keys.value = undefined
  client.server = client.server || window.location.hostname
  client.ports = r.ports.slice(0, 1)
  if (r.requireAddr && client.addr === 'source') {
    client.addr = 'resolve'
  }
  // 默认选第一个可用的密钥：共享密钥停用时为第一个启用的身份
  client.identity = choices.value[0]?.value ?? ''
  visible.value = true
  await loadKeys()
}

defineExpose({ open })
</script>

<style scoped>
.w-200 {
  width: 200px;
}
.form-help.warn {
  color: var(--el-color-warning);
}
.tcp-port {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  flex-wrap: wrap;
  margin-top: var(--g-space-3);
}
.fixed-ip {
  margin-top: var(--g-space-3);
  max-width: 260px;
}
.snippet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: var(--g-space-5) 0 var(--g-space-2);
  font-weight: 600;
}
.snippet {
  margin: 0;
  padding: var(--g-space-4) var(--g-space-5);
  border-radius: var(--g-radius-xs);
  background: var(--el-fill-color-light);
  font-size: var(--g-fs-sm);
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
