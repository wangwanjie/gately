<template>
  <!-- 端口：点开后可复制映射，按 HTTP/HTTPS 打开，地址可编辑预览；写明访问主机的来源。UDP 与未发布端口只提供复制 -->
  <el-popover v-if="info" v-model:visible="open" trigger="click" :width="320" placement="bottom-start" :persistent="false" @show="onShow">
    <template #reference>
      <button type="button" class="port mono" :class="{ link: openable }" :data-port="text">{{ text }}</button>
    </template>
    <div class="pl">
      <div class="pl-map mono">{{ mapping }}</div>
      <template v-if="openable">
        <div class="pl-src">{{ sourceText }}</div>
        <div v-if="target.loopback" class="pl-warn">{{ t('dockerUx.port.loopback') }}</div>
        <el-input v-model="url" size="small" class="mono" :aria-label="t('dockerUx.port.target')" />
        <div v-if="url && !valid" class="pl-warn">{{ t('dockerUx.port.invalid') }}</div>
        <div class="pl-ops">
          <el-button size="small" :type="scheme === 'http' ? 'primary' : undefined" :plain="scheme === 'http'" @click="setScheme('http')">HTTP</el-button>
          <el-button size="small" :type="scheme === 'https' ? 'primary' : undefined" :plain="scheme === 'https'" @click="setScheme('https')">HTTPS</el-button>
          <el-button size="small" type="primary" :icon="ExternalLink" :disabled="!valid" data-testid="port-open" @click="go">{{ t('dockerUx.port.open') }}</el-button>
        </div>
      </template>
      <div v-else class="pl-src">{{ t('dockerUx.port.copyOnly') }}</div>
      <el-button size="small" text :icon="Copy" data-testid="port-copy" @click="copyMapping">{{ t('dockerUx.port.copy') }}</el-button>
    </div>
  </el-popover>
  <span v-else class="mono">{{ text }}</span>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Copy, ExternalLink } from 'lucide-vue-next'
import { api } from '../../api'
import { copyText } from '../../composables/useClipboard'
import { canOpen, engineHostOf, mappingText, parsePortText, portUrl, safeUrl, targetHost, type PortInfo } from './portTarget'

const { t } = useI18n()

// text 为端口文本（如 8080→80/tcp）；hostIp 为绑定地址（概览里才有）；port 为已解析的端口（优先于 text）
const props = defineProps<{ text: string; hostIp?: string; port?: PortInfo }>()

const open = ref(false)
const engineHost = ref('')
const url = ref('')

const info = computed<PortInfo | null>(() => {
  const p = props.port ?? parsePortText(props.text)
  return p ? { ...p, hostIp: props.hostIp ?? p.hostIp } : null
})
const openable = computed(() => !!info.value && canOpen(info.value))
const mapping = computed(() => (info.value ? mappingText(info.value) : props.text))
const target = computed(() => targetHost({ engineHost: engineHost.value, hostIp: info.value?.hostIp, pageHost: location.hostname }))
const valid = computed(() => !!safeUrl(url.value))
// scheme 跟随地址框里的协议，手动改成 https 时按钮状态同步
const scheme = computed<'http' | 'https'>(() => (/^https:/i.test(url.value.trim()) ? 'https' : 'http'))
const sourceText = computed(() => {
  switch (target.value.source) {
    case 'engine':
      return t('dockerUx.port.fromEngine', { host: target.value.host })
    case 'binding':
      return t('dockerUx.port.fromBinding', { host: target.value.host })
    default:
      return t('dockerUx.port.fromPage', { host: target.value.host })
  }
})

// engineSetting 远程引擎地址只读一次，同页多个端口共用
let engineSetting: Promise<string> | null = null
function loadEngineHost(): Promise<string> {
  if (!engineSetting) {
    engineSetting = api
      .get<{ host?: string }>('/api/docker/settings')
      .then((s) => engineHostOf(s?.host))
      .catch(() => '')
  }
  return engineSetting
}

async function onShow() {
  engineHost.value = await loadEngineHost()
  if (info.value && openable.value) {
    url.value = portUrl(scheme.value, target.value.host, info.value.host)
  }
}

function setScheme(s: 'http' | 'https') {
  const cur = safeUrl(url.value)
  if (cur) {
    const u = new URL(cur)
    u.protocol = s + ':'
    url.value = u.href
  } else if (info.value) {
    url.value = portUrl(s, target.value.host, info.value.host)
  }
}

function go() {
  const href = safeUrl(url.value)
  if (href) {
    window.open(href, '_blank', 'noopener,noreferrer')
    open.value = false
  }
}

function copyMapping() {
  copyText(mapping.value)
}
</script>

<style scoped>
.port {
  padding: 0;
  border: none;
  background: none;
  font: inherit;
  color: inherit;
  text-align: left;
  cursor: pointer;
}
.port.link {
  color: var(--g-text-primary);
}
.port:hover {
  text-decoration: underline;
}
.port:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.pl {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-3);
}
.pl-map {
  font-weight: 600;
  word-break: break-all;
}
.pl-src {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.pl-warn {
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
.pl-ops {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.pl-ops .el-button + .el-button {
  margin-left: 0;
}
.pl > .el-button {
  align-self: flex-start;
  margin-left: 0;
}
</style>
