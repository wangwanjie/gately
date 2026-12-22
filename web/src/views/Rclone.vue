<template>
  <div>
    <PageHeader :title="t('rclone.title')" doc="modules/tools#rclone" :desc="t('rclone.desc')" :icon="HardDriveDownload">
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('groupSort.search')" />
      <ResetConfigButton v-if="!readonly" base="/api/rclone" :desc="t('components.resetConfig.rclone')" @done="onReset" />
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('rclone.addMount') }}</el-button>
    </PageHeader>

    <el-alert v-if="binError" type="warning" :title="binError" :closable="false" show-icon class="block-gap">
      <el-button v-if="!readonly" size="small" type="primary" :icon="Download" @click="installer?.install()">{{ t('components.programInstall.install') }}</el-button>
    </el-alert>

    <!-- 缺少挂载依赖：按系统给出安装指引 -->
    <el-alert v-if="deps.missing.length" type="warning" :title="t('rclone.depsMissing', { items: missingLabels })" :closable="false" show-icon class="block-gap" data-test="deps-missing">
      <ul class="hint-list">
        <li v-if="deps.os === 'windows'">
          {{ t('rclone.hintWindows') }} <a href="https://winfsp.dev" target="_blank" rel="noopener noreferrer">https://winfsp.dev</a>
        </li>
        <template v-else>
          <li v-if="deps.openwrt">{{ t('rclone.hintOpenwrt') }} <code>opkg install kmod-fuse fuse3-utils</code> / <code>apk add kmod-fuse fuse3-utils</code></li>
          <li v-else>{{ t('rclone.hintDebian') }} <code>apt install fuse3</code> · {{ t('rclone.hintRhel') }} <code>dnf install fuse3</code> · Alpine <code>apk add fuse3</code></li>
          <li v-if="deps.docker">{{ t('rclone.hintDocker') }} <code>--device /dev/fuse --cap-add SYS_ADMIN</code> · <code>-v /mnt/rclone:/mnt/rclone:rshared</code></li>
        </template>
        <li v-if="deps.os !== 'windows'">{{ t('rclone.hintNfs') }}</li>
      </ul>
    </el-alert>
    <el-alert v-else-if="deps.os === 'darwin'" type="info" :title="deps.fuseInstalled ? t('rclone.hintMacFuse') : t('rclone.hintMacNfs')" :closable="false" show-icon class="block-gap" data-test="deps-mac" />

    <GroupedList :gl="gl" :error="loadError" @retry="loadMounts" :compact="compact" grid :empty-text="t('rclone.empty')">
      <template #item="{ it: row, item: it, sorting, bind }">
        <EntityCard v-bind="bind" :off="!it.enable" :compact="compact || sorting">
          <template v-if="sorting" #lead>
            <SortCheck :gl="gl" :id="row.id" />
          </template>
          <template #title>{{ it.name }}</template>
          <template #sub>{{ presetLabel(it.preset) }} · {{ it.nfs ? 'NFS' : 'FUSE' }}<template v-if="it.readOnly"> · {{ t('rclone.readOnly') }}</template><template v-if="it.remark"> · {{ it.remark }}</template></template>
          <template #status><StatusBadge v-bind="badge(it)" /></template>
          <Field :label="t('rclone.remoteUrl')" mono wide>{{ it.url }}<span v-if="it.rootPath"> /{{ it.rootPath }}</span></Field>
          <Field :label="t('rclone.mountPoint')" mono wide>{{ it.mountPoint }}</Field>
          <div v-if="it.error" class="mount-error">{{ it.error }}</div>
          <div v-else-if="it.enable && (it.state.restarts ?? 0) > 0 && it.state.lastExit" class="mount-exit" data-test="last-exit">{{ t('rclone.lastExit', { reason: it.state.lastExit, n: it.state.restarts }) }}</div>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="row" />
          </template>
          <template v-else #actions>
            <el-switch :model-value="it.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: it.name || '-' })" size="small" @change="(v: boolean | string | number) => toggle(it, Boolean(v))" />
            <el-button v-if="!readonly" text size="small" :icon="RefreshCw" :disabled="!it.enable" @click="restart(it)">{{ t('common.restart') }}</el-button>
            <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openEditor(it)">{{ editText }}</el-button>
            <el-button v-if="!readonly" text size="small" :icon="CopyPlus" @click="openEditor(it, true)">{{ t('common.duplicate') }}</el-button>
            <el-button text size="small" :icon="ScrollText" @click="openObjectLogs(objectTarget('rclone', it))">{{ t('logx.object.menu') }}</el-button>
            <!-- 删除前列出目录与挂载点重叠的对象（文件服务用户、File Browser、静态站点等），确认后才删除 -->
            <el-button v-if="!readonly" text size="small" type="danger" :icon="Trash2" @click="remove(it)">{{ t('common.delete') }}</el-button>
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <div class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Terminal :size="16" />{{ t('rclone.program') }} <span v-if="version" class="g-card-desc">{{ version }}</span></div>
        <el-button v-if="!readonly" size="small" :icon="Save" @click="saveSettings">{{ t('common.save') }}</el-button>
      </div>
      <div class="g-card-body">
        <el-form label-width="110px" :label-position="labelPosition" :disabled="readonly" class="svc-form">
          <el-form-item :label="t('rclone.binary')">
            <el-input v-model="binPath" :placeholder="binary || t('rclone.binaryPlaceholder')" class="mono" />
            <div class="form-help">{{ t('rclone.binaryHelp', { path: installPath }) }}</div>
          </el-form-item>
          <el-form-item :label="t('rclone.cacheDir')">
            <el-input v-model="cacheDir" :placeholder="defaultCacheDir" class="mono" />
            <div class="form-help">{{ t('rclone.cacheDirHelp', { path: defaultCacheDir }) }}</div>
          </el-form-item>
        </el-form>
      </div>
    </div>

    <ProgramInstall v-if="!readonly" ref="installer" :key="resetCount" base="/api/rclone" :active-paths="[binary]" @changed="onInstalled" />

    <LogCard url="/api/rclone/logs" :clearable="!readonly" />

    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('rclone.editMount') : t('rclone.addMount')" :before-close="editorGuard.beforeClose" width="680px" :fullscreen="isMobile" class="rclone-dialog">
      <CopyHint :from="copyFrom" secrets />
      <el-form :model="editing" label-width="120px" :label-position="labelPosition" :disabled="readonly">
        <el-form-item :label="t('common.name')"><el-input v-model="editing.name" /></el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('rclone.webdavUrl')">
          <el-input v-model="editing.url" placeholder="https://dav.example.com/remote.php/dav/files/user/" class="mono" />
          <div class="form-help">{{ t('rclone.webdavUrlHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('rclone.vendor')">
          <el-select v-model="editing.vendor" clearable value-on-clear="" placeholder="other">
            <el-option v-for="v in vendors" :key="v" :label="v" :value="v" />
          </el-select>
          <div class="form-help">{{ t('rclone.vendorHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('rclone.username')"><el-input v-model="editing.username" autocomplete="off" /></el-form-item>
        <el-form-item :label="t('rclone.password')">
          <SecretInput v-model="editing.password" autocomplete="new-password" :reveal="secretOf(secretKey && `/api/rclone/mounts/${secretKey}/secrets`, 'password')" />
        </el-form-item>
        <el-form-item :label="t('rclone.rootPath')">
          <el-input v-model="editing.rootPath" placeholder="/" class="mono" />
          <div class="form-help">{{ t('rclone.rootPathHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('rclone.skipVerify')">
          <el-switch v-model="editing.skipVerify" />
          <div class="form-help">{{ t('rclone.skipVerifyHelp') }}</div>
        </el-form-item>

        <el-divider content-position="left">{{ t('rclone.sectionMount') }}</el-divider>
        <el-form-item :label="t('rclone.mountPoint')">
          <el-input v-model="editing.mountPoint" :placeholder="isWindows ? 'X:' : '/mnt/webdav'" class="mono" />
          <div class="form-help">{{ isWindows ? t('rclone.mountPointHelpWin') : t('rclone.mountPointHelp') }}</div>
          <ConfigDirHint v-if="!isWindows" :paths="[editing.mountPoint]" whole />
        </el-form-item>
        <el-form-item :label="t('rclone.mode')">
          <el-radio-group v-model="editing.mountMode">
            <el-radio-button v-for="m in deps.modes" :key="m" :value="m">{{ modeLabel(m) }}</el-radio-button>
          </el-radio-group>
          <div class="form-help">{{ t('rclone.modeHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('rclone.readOnly')">
          <el-switch v-model="editing.readOnly" />
          <div class="form-help">{{ t('rclone.readOnlyHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('rclone.preset')">
          <el-select v-model="editing.preset">
            <el-option v-for="p in presetNames" :key="p" :label="presetLabel(p)" :value="p" />
          </el-select>
          <div class="form-help">{{ t(`rclone.presetDesc.${editing.preset}`) }}</div>
          <div class="form-help">{{ t('rclone.presetHelp') }}</div>
        </el-form-item>

        <el-collapse v-model="openGroups" class="rclone-collapse">
          <el-collapse-item name="cache" :title="t('rclone.groupCache')">
            <el-form-item :label="t('rclone.vfsCacheMode')">
              <el-select v-model="editing.options.vfsCacheMode" clearable value-on-clear="" :placeholder="ph('vfsCacheMode')">
                <el-option v-for="m in cacheModes" :key="m" :label="m" :value="m" />
              </el-select>
              <div class="form-help">{{ t('rclone.vfsCacheModeHelp') }}</div>
            </el-form-item>
            <el-form-item v-for="f in cacheFields" :key="f.key" :label="t(`rclone.${f.key}`)">
              <el-input v-model="editing.options[f.key]" :placeholder="ph(f.key)" class="mono" />
              <div class="form-help">{{ t(`rclone.${f.key}Help`) }}</div>
            </el-form-item>
          </el-collapse-item>
          <el-collapse-item v-if="!isWindows" name="perm" :title="t('rclone.groupPerm')">
            <el-form-item :label="t('rclone.uid')">
              <el-input v-model="editing.options.uid" placeholder="0" class="mono" />
              <div class="form-help">{{ t('rclone.uidHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('rclone.gid')"><el-input v-model="editing.options.gid" placeholder="0" class="mono" /></el-form-item>
            <el-form-item :label="t('rclone.umask')">
              <el-input v-model="editing.options.umask" placeholder="022" class="mono" />
              <div class="form-help">{{ t('rclone.umaskHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('rclone.allowOther')">
              <el-switch v-model="editing.options.allowOther" />
              <div class="form-help">{{ t('rclone.allowOtherHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('rclone.allowNonEmpty')">
              <el-switch v-model="editing.options.allowNonEmpty" />
              <div class="form-help">{{ t('rclone.allowNonEmptyHelp') }}</div>
            </el-form-item>
          </el-collapse-item>
          <el-collapse-item name="other" :title="t('rclone.groupOther')">
            <el-form-item :label="t('rclone.noModTime')">
              <el-switch v-model="editing.options.noModTime" />
              <div class="form-help">{{ t('rclone.noModTimeHelp') }}</div>
            </el-form-item>
            <el-form-item v-if="isWindows || deps.os === 'darwin'" :label="t('rclone.volName')">
              <el-input v-model="editing.options.volName" />
              <div class="form-help">{{ t('rclone.volNameHelp') }}</div>
            </el-form-item>
            <el-form-item v-if="isWindows" :label="t('rclone.networkMode')">
              <el-switch v-model="editing.options.networkMode" />
              <div class="form-help">{{ t('rclone.networkModeHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('rclone.extraArgs')">
              <el-input v-model="editing.extraArgs" type="textarea" :rows="2" class="mono" placeholder="--transfers 4" />
              <div class="form-help">{{ t('rclone.extraArgsHelp') }}</div>
            </el-form-item>
          </el-collapse-item>
        </el-collapse>
        <el-form-item :label="t('common.remark')" class="remark-item"><el-input v-model="editing.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { CopyPlus, Download, Eye, HardDriveDownload, Pencil, Plus, RefreshCw, Save, ScrollText, Terminal, Trash2 } from 'lucide-vue-next'
import { objectTarget, openObjectLogs } from '../objectLogs'
import { api, errorText } from '../api'
import ConfigDirHint from '../components/ConfigDirHint.vue'
import SecretInput from '../components/SecretInput.vue'
import { secretOf } from '../secrets'
import PageHeader from '../components/PageHeader.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import GroupInput from '../components/GroupInput.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupedList } from '../composables/useGroupSort'
import CompactToggle from '../components/CompactToggle.vue'
import { useCompactView } from '../composables/useCompactView'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import ProgramInstall from '../components/ProgramInstall.vue'
import ResetConfigButton from '../components/ResetConfigButton.vue'
import { useFormLayout } from '../composables/useIsMobile'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { isReadonly as readonly } from '../nav'
import { confirmImpact } from '../composables/useImpactConfirm'
import { usePolling } from '../composables/usePolling'

// Options 为 rclone mount 的常用参数，留空表示沿用预设
interface Options {
  vfsCacheMode?: string
  vfsCacheMaxSize?: string
  vfsCacheMaxAge?: string
  dirCacheTime?: string
  readAhead?: string
  bufferSize?: string
  readChunkSize?: string
  attrTimeout?: string
  uid?: string
  gid?: string
  umask?: string
  allowOther?: boolean
  allowNonEmpty?: boolean
  noModTime?: boolean
  volName?: string
  networkMode?: boolean
}
type StringOption = 'vfsCacheMaxSize' | 'vfsCacheMaxAge' | 'dirCacheTime' | 'readAhead' | 'bufferSize' | 'readChunkSize' | 'attrTimeout'
interface Mount {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  remark: string
  enable: boolean
  type: string
  url: string
  username: string
  password: string
  vendor: string
  skipVerify: boolean
  rootPath: string
  mountPoint: string
  mountMode: string
  readOnly: boolean
  preset: string
  options: Options
  extraArgs: string
}
// MountView 是后端返回的挂载点，附带运行状态
interface MountView extends Mount {
  // restarts 为异常退出后自动重启的次数，lastExit 为最近一次退出的原因
  state: { running: boolean; restarts?: number; lastExit?: string }
  error: string
  mounted: boolean
  stale: boolean
  // command 为实际使用的 rclone 子命令：mount（FUSE）或 nfsmount（NFS）；只读身份查看时被脱敏，展示用 nfs
  command: string
  nfs: boolean
}
interface Deps {
  os: string
  missing: string[]
  fuseInstalled: boolean
  openwrt: boolean
  docker: boolean
  modes: string[]
}
interface SettingsView {
  settings: { binPath: string; cacheDir: string }
  binary: string
  version: string
  installPath: string
  defaultCacheDir: string
  error: string
  deps: Deps
  presets: Record<string, Options>
}

const vendors = ['nextcloud', 'owncloud', 'sharepoint', 'sharepoint-ntlm', 'fastmail', 'rclone', 'other']
const cacheModes = ['off', 'minimal', 'writes', 'full']
const presetNames = ['standard', 'media', 'lowmem', 'custom']
// 缓存与读取分组中的文本参数
const cacheFields: { key: StringOption }[] = [
  { key: 'vfsCacheMaxSize' },
  { key: 'vfsCacheMaxAge' },
  { key: 'dirCacheTime' },
  { key: 'readAhead' },
  { key: 'bufferSize' },
  { key: 'readChunkSize' },
  { key: 'attrTimeout' },
]

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
const { isMobile, labelPosition } = useFormLayout()
const mounts = ref<MountView[]>([])
const compact = useCompactView('rclone')
// 列表的搜索、分组与排序；顺序与分组的修改不会重启挂载点
const gl = useGroupedList<MountView>({
  storageKey: 'rclone.groups',
  items: () => mounts.value,
  base: '/api/rclone/mounts',
  reload: loadMounts,
  matches: (it, q) => [it.name, it.group ?? '', it.remark, it.url, it.mountPoint].join('\n').toLowerCase().includes(q),
})
const binPath = ref('')
const cacheDir = ref('')
const defaultCacheDir = ref('')
const binary = ref('')
const version = ref('')
const installPath = ref('')
const binError = ref('')
const deps = ref<Deps>({ os: '', missing: [], fuseInstalled: true, openwrt: false, docker: false, modes: ['auto', 'fuse'] })
const presets = ref<Record<string, Options>>({})
const installer = ref<InstanceType<typeof ProgramInstall>>()
const editorVisible = ref(false)
const saving = ref(false)
const editText = computed(() => (readonly.value ? t('viewState.view') : t('common.edit')))
const editing = ref<Mount>(empty())
// 编辑弹窗的未保存保护；只读查看时不拦截关闭
const editorGuard = useEditGuard({ visible: editorVisible, value: () => editing.value, disabled: () => readonly.value })
// 高级参数默认折叠
const openGroups = ref<string[]>([])
// 复制条目时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
// 查看密钥明文时取自哪个条目：复制时为模板，提交占位符即沿用模板的密钥
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
const isWindows = computed(() => deps.value.os === 'windows')
// 缺少的依赖名称，用于提示标题
const missingKeys: Record<string, string> = { 'fuse-device': 'rclone.missingFuseDevice', fusermount: 'rclone.missingFusermount', winfsp: 'rclone.missingWinfsp' }
const missingLabels = computed(() => deps.value.missing.map((m) => (missingKeys[m] ? t(missingKeys[m]) : m)).join(', '))
// 定时刷新，标签页在后台时暂停
const polling = usePolling(loadMounts, 4000)

function empty(): Mount {
  return {
    name: 'rclone',
    enable: true,
    type: 'webdav',
    url: '',
    username: '',
    password: '',
    vendor: '',
    skipVerify: false,
    rootPath: '',
    mountPoint: '',
    mountMode: 'auto',
    readOnly: false,
    preset: 'standard',
    options: {},
    extraArgs: '',
    remark: '',
  }
}

function presetLabel(p: string): string {
  return t(`rclone.presetName.${p || 'standard'}`)
}

function modeLabel(m: string): string {
  return t(`rclone.modeName.${m}`)
}

// ph 返回高级参数输入框的占位符：当前预设的值，没有则提示使用 rclone 默认值
function ph(key: keyof Options): string {
  const v = presets.value[editing.value.preset]?.[key]
  return v ? String(v) : t('rclone.rcloneDefault')
}

function badge(it: MountView): { type: StatusType; text: string; title?: string } {
  if (!it.enable) {
    return { type: 'off', text: t('rclone.deactivated') }
  }
  if (it.error) {
    return { type: 'error', text: t('rclone.startFailed'), title: it.error }
  }
  if (!it.state.running) {
    return { type: 'warn', text: t('rclone.notRunning'), title: it.state.lastExit || undefined }
  }
  if (it.stale) {
    return { type: 'warn', text: t('rclone.stale') }
  }
  if (it.mounted) {
    return { type: 'running', text: t('rclone.mounted') }
  }
  return { type: 'pending', text: t('rclone.mounting') }
}

async function loadMounts() {
  try {
    mounts.value = await api.get<MountView[]>('/api/rclone/mounts')
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
    // 轮询失败时保留上一次的状态
  }
}

async function loadSettings() {
  const r = await api.get<SettingsView>('/api/rclone/settings')
  binPath.value = r.settings.binPath
  cacheDir.value = r.settings.cacheDir
  defaultCacheDir.value = r.defaultCacheDir
  binary.value = r.binary
  version.value = r.version
  installPath.value = r.installPath
  binError.value = r.error
  deps.value = { ...r.deps, missing: r.deps.missing ?? [], modes: r.deps.modes?.length ? r.deps.modes : ['auto', 'fuse'] }
  presets.value = r.presets ?? {}
}

async function saveSettings() {
  try {
    await api.put('/api/rclone/settings', { binPath: binPath.value, cacheDir: cacheDir.value })
    ElMessage.success(t('common.saved'))
    await Promise.all([loadSettings(), loadMounts()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// resetCount 在恢复默认配置后递增，让在线安装卡片重新读取下载代理
const resetCount = ref(0)

async function onReset() {
  resetCount.value++
  await onInstalled()
}

// onInstalled 在安装、回滚、卸载后刷新程序信息与挂载点状态
async function onInstalled() {
  await Promise.all([loadSettings(), loadMounts()])
}

// openEditor 打开编辑框：copy 为 true 时以 it 为模板新建副本
function openEditor(it?: MountView, copy = false) {
  if (it) {
    // 去掉运行状态等只读字段，后端按未知字段拒绝请求
    const { state: _s, error: _e, mounted: _m, stale: _st, command: _c, nfs: _n, ...mt } = it
    editing.value = JSON.parse(JSON.stringify(mt))
  } else {
    editing.value = empty()
  }
  if (!editing.value.options) {
    editing.value.options = {}
  }
  if (!editing.value.preset) {
    editing.value.preset = 'standard'
  }
  if (!editing.value.mountMode) {
    editing.value.mountMode = 'auto'
  }
  copyFrom.value = null
  if (it && copy) {
    copyFrom.value = { key: it.key ?? '', name: it.name }
    editing.value.key = ''
    editing.value.name = uniqueName(it.name, mounts.value.map((x) => x.name))
    // 挂载点不能与原条目相同，清空让用户重新填写
    editing.value.mountPoint = ''
    editing.value.enable = false
  }
  // 已有高级参数时默认展开，便于查看
  openGroups.value = hasAdvanced(editing.value) ? ['cache', 'perm', 'other'] : []
  editorVisible.value = true
}

function hasAdvanced(m: Mount): boolean {
  return Object.values(m.options).some((v) => v !== '' && v !== false && v !== undefined) || m.extraArgs !== ''
}

async function save() {
  saving.value = true
  try {
    const { key, ...body } = editing.value
    if (key) {
      await api.put(`/api/rclone/mounts/${key}`, body)
    } else {
      await createItem('/api/rclone/mounts', body, copyFrom.value)
    }
    editorVisible.value = false
    await loadMounts()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggle(it: Mount, enable: boolean) {
  // 停用会卸载挂载点：先列出受影响的引用，没有引用时直接停用
  if (!enable && !(await confirmImpact({ kind: 'rclone', key: it.key ?? '', name: it.name, action: 'disable' }))) {
    return
  }
  try {
    await api.put(`/api/rclone/mounts/${it.key}/enable`, { enable })
    await loadMounts()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function restart(it: Mount) {
  try {
    await api.post(`/api/rclone/mounts/${it.key}/restart`)
    await loadMounts()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function remove(it: Mount) {
  if (!(await confirmImpact({ kind: 'rclone', key: it.key ?? '', name: it.name, action: 'delete', message: t('rclone.confirmDelete') }))) {
    return
  }
  try {
    await api.del(`/api/rclone/mounts/${it.key}`)
    await loadMounts()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

onMounted(() => {
  loadSettings()
  loadMounts()
  polling.start()
})
</script>

<style scoped>
.block-gap {
  margin-bottom: var(--g-space-6);
}
.block-gap :deep(.el-alert__description) {
  margin-top: var(--g-space-2);
}
.hint-list {
  margin: 0;
  padding-left: 18px;
  line-height: 1.8;
}
.hint-list code {
  padding: 1px 5px;
  border-radius: var(--g-radius-xs);
  background: var(--el-fill-color);
  word-break: break-all;
}
.svc-form {
  max-width: 640px;
}
.svc-form .el-form-item:last-child {
  margin-bottom: 0;
}
.mount-error {
  margin-top: var(--g-space-2);
  color: var(--el-color-danger);
  font-size: var(--g-fs-sm);
  word-break: break-all;
}
.mount-exit {
  margin-top: var(--g-space-2);
  color: var(--el-color-warning);
  font-size: var(--g-fs-sm);
  word-break: break-all;
}
.rclone-collapse {
  margin-bottom: 18px;
  border-top: 1px solid var(--el-border-color-lighter);
}
.remark-item {
  margin-top: var(--g-space-1);
}
@media (max-width: 640px) {
  .rclone-dialog :deep(.el-select) {
    width: 100%;
  }
}
</style>
