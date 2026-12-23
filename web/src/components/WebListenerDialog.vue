<template>
  <!-- 监听编辑弹窗：新建、编辑、复制与只读查看。常用的是地址、端口与 HTTPS，其余收在「高级设置」里 -->
  <el-dialog v-model="listenerVisible" :title="readonly ? t('viewState.viewListener') : editingListener.key ? t('web.editListener') : t('web.addListener')" width="560px" :fullscreen="isMobile" :before-close="listenerGuard.beforeClose">
    <CopyHint :from="copyListenerFrom" />
    <el-alert v-if="!editingListener.key && !copyListenerFrom" :title="t('web.newListenerHint')" type="info" :closable="false" show-icon class="listener-hint" />
    <el-form ref="listenerForm" :model="editingListener" :rules="listenerRules" label-width="130px" :label-position="labelPosition" :disabled="readonly">
      <el-form-item :label="t('common.name')"><el-input v-model="editingListener.name" /></el-form-item>
      <el-form-item :label="t('web.listenIp')"><el-input v-model="editingListener.listenIp" :placeholder="t('web.listenIpPlaceholder')" /></el-form-item>
      <el-form-item :label="t('web.port')" prop="port" required><el-input-number v-model="editingListener.port" :min="1" :max="65535" /></el-form-item>
      <el-form-item label="HTTPS">
        <el-switch v-model="editingListener.tls" />
        <span class="help">{{ t('web.tlsHelp') }}</span>
      </el-form-item>
      <el-form-item :label="t('common.enable')"><el-switch v-model="editingListener.enable" /></el-form-item>
      <!-- 常用的是地址、端口与 HTTPS，其余收在「高级设置」里；打开已有监听时有改动的高级项会自动展开 -->
      <AdvancedToggle v-model="listenerAdv" :count="listenerAdvCount" />
      <div v-show="listenerAdv">
        <el-form-item :label="t('web.network')">
          <el-radio-group v-model="editingListener.network">
            <el-radio-button value="tcp">{{ t('web.networkDual') }}</el-radio-button>
            <el-radio-button value="tcp4">{{ t('web.networkIpv4') }}</el-radio-button>
            <el-radio-button value="tcp6">{{ t('web.networkIpv6') }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <!-- 额外的明文 HTTP 端口：与主端口共用全部站点，HTTPS 监听常用它再开一个 80 -->
        <el-form-item :label="t('web.httpPort')">
          <div class="access-row">
            <el-input-number v-model="httpPortInput" :min="1" :max="65535" :placeholder="t('web.httpPortOff')" controls-position="right" class="w-160" />
            <el-radio-group v-if="editingListener.tls && editingListener.httpPort" v-model="editingListener.httpPortMode">
              <el-radio-button value="redirect">{{ t('web.plainHttpRedirect') }}</el-radio-button>
              <el-radio-button value="serve">{{ t('web.plainHttpServe') }}</el-radio-button>
            </el-radio-group>
          </div>
          <div class="form-help">{{ editingListener.tls ? t('web.httpPortHelp') : t('web.httpPortPlainHelp') }}</div>
          <div v-if="editingListener.httpPort && editingListener.httpPort === editingListener.port" class="form-help warn">{{ t('web.httpPortSame') }}</div>
          <!-- 跳转端口取访问地址中的端口（后端不识别转发入口），经协议分流/端口转发访问且未填访问端口时提醒填写 -->
          <div v-if="httpPortEntryWarn" class="form-help warn">{{ t('web.httpPortEntryWarn', { listen: editingListener.port, port: editingEntry!.port, rule: editingEntry!.rule }) }}</div>
        </el-form-item>
        <!-- 仅用于生成站点链接：经协议分流、端口映射或 CDN 访问时，对外的协议与端口可能与监听不同 -->
        <el-form-item :label="t('web.accessAddr')">
          <div class="access-row">
            <el-select v-model="editingListener.accessScheme" class="w-120" :empty-values="[null, undefined]">
              <el-option :label="t('web.accessSchemeAuto', { scheme: editingListener.tls ? 'https' : 'http' })" value="" />
              <el-option label="http" value="http" />
              <el-option label="https" value="https" />
            </el-select>
            <el-input-number v-model="accessPortInput" :min="1" :max="65535" :placeholder="String(editingEntry?.port || editingListener.port || '')" controls-position="right" class="w-160" />
          </div>
          <div class="form-help">{{ t('web.accessAddrHelp', { example: accessExample }) }}</div>
          <div v-if="editingEntry && !editingListener.accessPort" class="form-help">{{ forwardEntryText(editingEntry, t) }}</div>
        </el-form-item>
        <el-form-item v-if="editingListener.tls" :label="t('web.minTls')">
          <el-select v-model="editingListener.minTls" class="w-120">
            <el-option v-for="v in ['1.0', '1.1', '1.2', '1.3']" :key="v" :label="'TLS ' + v" :value="v" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="editingListener.tls" :label="t('web.plainHttp')">
          <el-radio-group v-model="editingListener.plainHttp">
            <el-radio-button value="">{{ t('web.plainHttpOff') }}</el-radio-button>
            <el-radio-button value="redirect">{{ t('web.plainHttpRedirect') }}</el-radio-button>
            <el-radio-button value="serve">{{ t('web.plainHttpServe') }}</el-radio-button>
          </el-radio-group>
          <span class="help">{{ t('web.plainHttpHelp') }}</span>
        </el-form-item>
        <el-form-item v-if="editingListener.tls" label="HTTP/3">
          <el-switch v-model="editingListener.http3" />
          <span class="help">{{ t('web.http3Help') }}</span>
        </el-form-item>
        <!-- ECH：加密 ClientHello 中的真实 SNI；密钥由服务端生成，这里只展示需要发布到 HTTPS 记录的公开配置 -->
        <el-form-item v-if="editingListener.tls && editingListener.ech" label="ECH">
          <el-switch v-model="editingListener.ech.enable" />
          <span class="help">{{ t('web.echHelp') }}</span>
        </el-form-item>
        <template v-if="editingListener.tls && editingListener.ech?.enable">
          <el-form-item :label="t('web.echPublicName')" :rules="[{ required: true, message: t('web.echPublicNameRequired'), trigger: 'blur' }]" prop="ech.publicName">
            <el-input v-model="editingListener.ech.publicName" placeholder="public.example.com" class="w-320" />
            <div class="form-help">{{ t('web.echPublicNameHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('web.echRecord')">
            <template v-if="echConfigShown">
              <el-input :model-value="editingListener.ech.configList" type="textarea" :rows="3" readonly class="ech-config" />
              <div class="ech-actions">
                <el-button size="small" @click="copyText(editingListener.ech.configList ?? '')">{{ t('web.echCopyValue') }}</el-button>
                <el-button size="small" @click="copyText(echRecordExample)">{{ t('web.echCopyRecord') }}</el-button>
                <el-button size="small" @click="rotateEch">{{ t('web.echRotate') }}</el-button>
              </div>
              <div class="form-help">{{ t('web.echRecordHelp') }}</div>
            </template>
            <div v-else class="form-help">{{ t('web.echPending') }}</div>
            <div v-if="editingListener.http3" class="form-help warn">{{ t('web.echHttp3Note') }}</div>
          </el-form-item>
        </template>
        <el-form-item :label="t('web.acceptProxy')">
          <el-switch v-model="editingListener.acceptProxyProtocol" />
          <span class="help">{{ t('web.acceptProxyHelp') }}</span>
        </el-form-item>
        <el-form-item :label="t('siteAccess.countryFilter')">
          <el-radio-group v-model="editingListener.countryMode" data-test="listener-country-mode">
            <el-radio-button value="">{{ t('siteAccess.countryOff') }}</el-radio-button>
            <el-radio-button value="allow">{{ t('siteAccess.countryAllow') }}</el-radio-button>
            <el-radio-button value="deny">{{ t('siteAccess.countryDeny') }}</el-radio-button>
          </el-radio-group>
          <div class="form-help">{{ t('web.listenerCountryHelp') }}</div>
        </el-form-item>
        <el-form-item v-if="editingListener.countryMode" :label="t('siteAccess.countryCodes')">
          <ListInput v-model="listenerCountries" :split="splitCommasOrSpaces" separator=", " class="mono" :placeholder="t('siteAccess.countryCodesPlaceholder')" data-test="listener-countries" />
          <div class="form-help">
            {{ t('siteAccess.lanAlwaysAllowed') }}
            <span v-if="!geoLoaded" class="warn">{{ t('siteAccess.geoMissing') }}</span>
          </div>
          <div v-if="editingListener.acceptProxyProtocol" class="form-help">{{ t('web.listenerCountryProxyNote') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.autoFirewall')">
          <el-switch v-model="editingListener.autoFirewall" />
          <span class="help">{{ t('web.autoFirewallHelp') }}</span>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editingListener.remark" /></el-form-item>
      </div>
      <!-- 复制监听时可选是否带上站点；分享链接的令牌可绕过认证，不随副本复制 -->
      <el-form-item v-if="copyListenerFrom && copySiteCount" :label="t('web.copySites')">
        <el-checkbox v-model="copyListenerSites">{{ t('web.copySitesLabel', { count: copySiteCount }) }}</el-checkbox>
        <div class="form-help">{{ t('web.copySitesHelp') }}</div>
      </el-form-item>
    </el-form>
    <template #footer>
      <EditFooter :saving="saving" @cancel="listenerGuard.close()" @save="saveListener" />
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { api } from '../api'
import { isReadonly as readonly } from '../nav'
import EditFooter from './EditFooter.vue'
import CopyHint from './CopyHint.vue'
import AdvancedToggle from './AdvancedToggle.vue'
import ListInput from './ListInput.vue'
import { splitCommasOrSpaces } from '../composables/useListText'
import { useEditGuard } from '../composables/useEditGuard'
import { useFormLayout } from '../composables/useIsMobile'
import { validateForm } from '../composables/useFormValidate'
import { copyText } from '../composables/useClipboard'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import { echHttpsRecord } from '../ech'
import { accessPort, accessScheme, forwardedEntry, siteLink, type ForwardSource } from '../siteUrl'
import {
  emptyListener,
  forwardEntryText,
  listenErrorText,
  listenerAdvCount as countListenerAdv,
  listenerLabel,
  plainListener,
  stripShareLinks,
  type Listener,
  type ListenerView,
} from '../webSite'

// listeners 用于复制时生成不重名的名称；forwardSources 为协议分流与端口转发规则，推算经四层转发进入时的对外端口
const props = defineProps<{ listeners: ListenerView[]; forwardSources: ForwardSource[] }>()
// saved：监听已保存（或 ECH 密钥已轮换），由宿主刷新列表
const emit = defineEmits<{ saved: [] }>()
const { t } = useI18n()
const { isMobile, labelPosition } = useFormLayout()

const listenerVisible = ref(false)
const saving = ref(false)
const editingListener = ref<Listener>(emptyListener())
const listenerForm = ref<FormInstance>()
// 必填项未填时标红并聚焦，不必等后端返回 toast
const listenerRules = computed<FormRules>(() => ({
  port: [{ required: true, type: 'number', min: 1, max: 65535, message: t('web.portRequired'), trigger: 'change' }],
}))
// 复制监听时的模板（普通新增与编辑时为 null）、是否带上站点，以及模板中的站点数
const copyListenerFrom = ref<CopySource | null>(null)
const copyListenerSites = ref(true)
const copySiteCount = ref(0)
// 未保存保护：Esc、遮罩、关闭按钮、路由离开、刷新与搜索跳转都会先询问；只读查看不保护
const listenerGuard = useEditGuard({ visible: listenerVisible, value: () => [editingListener.value, copyListenerSites.value], disabled: () => readonly.value })

// editingEntry 为编辑中的监听自动识别出的入口，用作访问端口输入框的占位与说明
const editingEntry = computed(() => forwardedEntry(editingListener.value, '', props.forwardSources))

// accessPortInput 把 0（使用监听端口）映射为输入框的空值
const accessPortInput = computed<number | undefined>({
  get: () => editingListener.value.accessPort || undefined,
  set: (v) => {
    editingListener.value.accessPort = v ?? 0
  },
})

// accessExample 为表单说明里展示的示例地址，随所选协议与端口变化
const accessExample = computed(() => {
  const l = editingListener.value
  const eff = !l.accessPort && editingEntry.value ? { ...l, accessPort: editingEntry.value.port } : l
  return siteLink('example.com', eff)?.text ?? `${accessScheme(eff)}://example.com:${accessPort(eff)}`
})

// httpPortInput 把 0（不开启）映射为输入框的空值；首次填写端口时默认跳转到 HTTPS
const httpPortInput = computed<number | undefined>({
  get: () => editingListener.value.httpPort || undefined,
  set: (v) => {
    const l = editingListener.value
    l.httpPort = v ?? 0
    if (l.httpPort && !l.httpPortMode) {
      l.httpPortMode = 'redirect'
    }
  },
})

// httpPortEntryWarn：额外 HTTP 端口跳转到 HTTPS，但监听经转发入口访问且未填写访问端口时，跳转地址会用到外部不可达的监听端口
const httpPortEntryWarn = computed(() => {
  const l = editingListener.value
  return !!(l.tls && l.httpPort && l.httpPortMode === 'redirect' && !l.accessPort && editingEntry.value && editingEntry.value.port !== l.port)
})

// 打开编辑框时监听未开启 HTTPS 且已填写 HTTP 端口：后端把处理方式规范化成了直接服务，这不是用户的选择。
// 此后在对话框中开启 HTTPS 时恢复默认的跳转；用户在对话框里自己选过的处理方式不受影响
const httpModeNormalized = ref(false)
watch(
  () => editingListener.value,
  (l) => {
    httpModeNormalized.value = !l.tls && !!l.httpPort
  },
  { immediate: true },
)
watch(
  () => editingListener.value.tls,
  (tls) => {
    const l = editingListener.value
    if (tls && httpModeNormalized.value && l.httpPort && l.httpPortMode === 'serve') {
      l.httpPortMode = 'redirect'
    }
    if (tls) {
      httpModeNormalized.value = false
    }
  },
)

// listenerCountries 为国家代码输入；后端返回 null 时按空列表编辑
const listenerCountries = computed<string[]>({
  get: () => editingListener.value.countries ?? [],
  set: (v) => {
    editingListener.value.countries = v
  },
})
// geoLoaded 为 GeoIP 数据库是否已导入，未导入时国家过滤不生效，表单里提示；开启国家过滤时才查询
const geoLoaded = ref(true)
watch(
  () => listenerVisible.value && !!editingListener.value.countryMode,
  async (need) => {
    if (!need) {
      return
    }
    try {
      geoLoaded.value = (await api.get<{ loaded: boolean }>('/api/webservice/geoip')).loaded
    } catch {
      geoLoaded.value = false
    }
  },
)

// listenerAdv 为是否展开「高级设置」；listenerAdvCount 为其中与默认值不同的字段数，收起时提示
const listenerAdv = ref(false)
const listenerAdvCount = computed(() => countListenerAdv(editingListener.value))

// echSavedName 为打开编辑框时已保存的 ECH 公开域名，改动后展示的配置不再有效，需保存后重新生成
const echSavedName = ref('')
// echConfigShown 为是否展示 ECHConfigList：只在编辑已保存、公开域名未改动的监听时有效
const echConfigShown = computed(() => {
  const l = editingListener.value
  return !!(l.key && l.ech?.enable && l.ech.configList && l.ech.publicName.trim().toLowerCase() === echSavedName.value)
})
// echRecordExample 为可直接参考的 HTTPS 记录写法
const echRecordExample = computed(() => {
  const l = editingListener.value
  const host = l.sites?.flatMap((s) => s.domains ?? []).find((d) => d && !d.includes('*')) || 'example.com'
  return echHttpsRecord(host, l.ech?.configList ?? '', l)
})

async function rotateEch() {
  const l = editingListener.value
  if (!l.key) {
    return
  }
  try {
    await ElMessageBox.confirm(t('web.echRotateConfirm'), t('web.echRotate'), { type: 'warning' })
  } catch {
    return
  }
  try {
    const saved = await api.post<ListenerView>(`/api/webservice/listeners/${l.key}/ech/rotate`, {})
    if (l.ech && saved.ech) {
      l.ech.configList = saved.ech.configList
      l.ech.keys = saved.ech.keys
    }
    ElMessage.success(t('web.echRotated'))
    emit('saved')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// open 打开监听编辑框：不传 l 为新建；copy 为 true 时以 l 为模板新建副本，可选带上其中的站点
function open(l?: ListenerView, copy = false) {
  editingListener.value = l ? plainListener(l) : emptyListener()
  if (!editingListener.value.ech) {
    editingListener.value.ech = { enable: false, publicName: '' }
  }
  echSavedName.value = (l?.ech?.publicName ?? '').trim().toLowerCase()
  // 打开已有监听时有改动的高级项自动展开
  listenerAdv.value = listenerAdvCount.value > 0
  copyListenerFrom.value = null
  copySiteCount.value = 0
  copyListenerSites.value = true
  if (l && copy) {
    copyListenerFrom.value = { key: l.key ?? '', name: listenerLabel(l) }
    copySiteCount.value = l.sites?.length ?? 0
    editingListener.value.key = ''
    editingListener.value.name = uniqueName(l.name, props.listeners.map((x) => x.name))
  }
  listenerVisible.value = true
  void nextTick(() => listenerForm.value?.clearValidate())
}

async function saveListener() {
  if (!(await validateForm(listenerForm.value, () => void (listenerAdv.value = true)))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = editingListener.value
    // 密钥与配置列表由服务端维护，只提交开关与公开域名；关闭 HTTPS 时 ECH 一并关闭（此时界面隐藏了 ECH 区域）
    body.ech = { enable: !!body.tls && !!body.ech?.enable, publicName: (body.ech?.publicName ?? '').trim() }
    const from = copyListenerFrom.value
    let saved: ListenerView
    if (key) {
      saved = await api.put<ListenerView>(`/api/webservice/listeners/${key}`, body)
    } else if (from) {
      // 副本的站点不带分享链接；不复制站点时只保留监听本身与默认站点
      body.sites = copyListenerSites.value ? (body.sites ?? []).map(stripShareLinks) : []
      if (body.default) {
        body.default = stripShareLinks(body.default)
      }
      saved = await createItem<ListenerView>('/api/webservice/listeners', body, from)
    } else {
      saved = await api.post<ListenerView>('/api/webservice/listeners', body)
    }
    listenerVisible.value = false
    // 配置已保存但监听没能启动（端口被占用、没有权限等）：用警告提示原因，不能只说“已保存”
    if (saved?.enable && saved.error) {
      ElMessage({ type: 'warning', message: t('web.savedNotRunning', { reason: listenErrorText(saved, t) }), duration: 8000, showClose: true })
    } else {
      ElMessage.success(t('common.saved'))
    }
    emit('saved')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

// visible 供宿主在编辑期间暂停列表轮询
defineExpose({ open, visible: listenerVisible })
</script>

<style scoped>
.listener-hint {
  margin-bottom: var(--g-space-6);
}
.access-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.w-120 {
  width: 120px;
}
.w-160 {
  width: 160px;
}
.w-320 {
  width: 320px;
  max-width: 100%;
}
.ech-config {
  width: 100%;
  font-family: var(--el-font-family-mono, monospace);
  font-size: var(--g-fs-sm);
}
.ech-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
  margin-top: var(--g-space-3);
}
.form-help.warn {
  color: var(--el-color-warning);
}
.el-checkbox {
  white-space: normal;
  height: auto;
  min-height: 32px;
}
</style>
