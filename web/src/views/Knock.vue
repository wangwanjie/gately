<template>
  <div>
    <PageHeader :title="t('knock.title')" doc="modules/knock" :desc="t('knock.desc')" :icon="KeyRound">
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('groupSort.search')" />
      <el-button v-if="!readonly" :icon="Settings2" @click="openSettings">{{ t('knock.settings.button') }}</el-button>
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('knock.rule.add') }}</el-button>
    </PageHeader>

    <!-- 运行状态与当前有效的授权 -->
    <KnockStatusPanel v-if="status" :status="status" :has-enabled-rules="rules.some((r) => r.enable)" :readonly="readonly" @revoke="revoke" />

    <ListSkeleton v-if="!loaded" grid />
    <GroupedList v-else :gl="gl" :error="loadError" @retry="load" :compact="compact" grid :empty-text="t('knock.rule.empty')">
      <template v-if="!readonly" #empty>
        <el-button type="primary" :icon="Plus" @click="openEditor()">{{ t('knock.rule.add') }}</el-button>
      </template>
      <template #item="{ it, item: r, sorting, bind }">
        <EntityCard v-bind="bind" :off="!r.enable" :compact="compact || sorting" :clickable="!sorting" :click-label="t('common.edit')" @open="openEditor(r)">
          <template #lead>
            <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
            <el-switch v-else :model-value="r.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: r.name || '-' })" @change="(v: string | number | boolean) => toggle(r, Boolean(v))" />
          </template>
          <template #title>
            <span>{{ r.name }}</span>
            <el-tag v-if="r.firewall" size="small" type="warning" effect="plain">{{ t('knock.rule.firewallTag') }}</el-tag>
          </template>
          <template v-if="r.remark" #sub>{{ r.remark }}</template>
          <Field :label="t('knock.rule.ports')" :mono="r.ports.length > 0">
            <span v-if="r.ports.length">{{ r.ports.join(', ') }}</span>
            <span v-else class="muted" data-test="rule-web-only">{{ t('knock.rule.webOnly') }}</span>
          </Field>
          <Field :label="t('knock.rule.timeout')">{{ timeoutText(r) }}</Field>
          <Field v-if="r.user" :label="t('knock.rule.user')" mono>{{ r.user }}</Field>
          <Field v-if="r.identities?.length || r.singleAddr" :label="t('knock.identity.title')" wide>
            <div class="ident-tags" data-test="rule-identities">
              <el-tag v-if="r.sharedKeyOff" size="small" type="info" effect="plain">{{ t('knock.identity.sharedOffTag') }}</el-tag>
              <el-tag v-if="r.singleAddr" size="small" type="warning" effect="plain">{{ t('knock.identity.singleAddrTag') }}</el-tag>
              <el-tag v-for="id in r.identities ?? []" :key="id.id" size="small" :type="id.enable ? 'primary' : 'info'" effect="plain" :class="{ 'ident-off': !id.enable }" :title="identityTitle(r, id)">
                {{ id.name }}<span class="ident-count">{{ (id.id && r.identityStats?.[id.id]?.knocks) || 0 }}</span>
              </el-tag>
            </div>
          </Field>
          <Field :label="t('knock.rule.knocks')">
            {{ t('knock.rule.knockStats', { ok: r.stats.knocks, bad: r.stats.rejected }) }}
            <div v-if="r.stats.lastAt" class="muted">{{ t('knock.rule.lastKnock', { addr: r.stats.lastAddr, time: formatTime(r.stats.lastAt) }) }}</div>
          </Field>
          <Field v-if="r.usedBy.length" :label="t('knock.rule.usedBy')" wide>
            <div v-for="u in r.usedBy" :key="u" class="used-by">{{ u }}</div>
          </Field>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <template v-else #actions>
            <RowActions :items="actionsOf(r)" />
            <!-- 没有端口的规则只经网页登录放行，不接受敲门报文，没有客户端命令；客户端配置含密钥明文，只读账号不显示 -->
            <el-button v-if="!readonly && r.ports.length" type="primary" size="small" :icon="Terminal" class="client-btn" @click="clientDialog.open(r)">{{ t('knock.client.button') }}</el-button>
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <LogCard url="/api/knock/logs" :clearable="!readonly" />

    <!-- 规则编辑：名称与端口 → 密钥与身份 → 放行方式 → 高级 -->
    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('knock.rule.edit') : t('knock.rule.add')" width="640px" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" />
      <el-form ref="formRef" :model="editing" :rules="formRules" label-width="130px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
        <el-form-item :label="t('common.name')" prop="name"><el-input v-model="editing.name" :placeholder="t('knock.rule.namePlaceholder')" /></el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('knock.rule.ports')" prop="ports">
          <el-input v-model="portsText" class="mono" placeholder="tcp/22, udp/51820" />
          <div class="form-help">{{ t('knock.rule.portsHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('knock.rule.firewall')">
          <el-switch v-model="editing.firewall" />
          <div class="form-help">{{ t('knock.rule.firewallHelp') }}</div>
          <div v-if="editing.firewall" class="form-help warn">{{ t('knock.rule.firewallWarn') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>

        <el-divider content-position="left">{{ t('knock.rule.sectionKeys') }}</el-divider>
        <el-form-item :label="t('knock.rule.encKey')">
          <div class="key-row">
            <SecretInput v-model="editing.encKey" class="mono" autocomplete="off" :placeholder="t('knock.rule.keyAuto')" :reveal="secretOf(editing.key && !copyFrom && `/api/knock/rules/${editing.key}/secrets`, 'encKey')" />
            <el-button :icon="RefreshCw" @click="editing.encKey = randomKey(32)">{{ t('knock.rule.generate') }}</el-button>
          </div>
        </el-form-item>
        <el-form-item :label="t('knock.rule.hmacKey')">
          <div class="key-row">
            <SecretInput v-model="editing.hmacKey" class="mono" autocomplete="off" :placeholder="t('knock.rule.keyAuto')" :reveal="secretOf(editing.key && !copyFrom && `/api/knock/rules/${editing.key}/secrets`, 'hmacKey')" />
            <el-button :icon="RefreshCw" @click="editing.hmacKey = randomKey(64)">{{ t('knock.rule.generate') }}</el-button>
          </div>
          <div class="form-help">{{ t('knock.rule.keysHelp') }}</div>
        </el-form-item>
        <!-- 身份：每人一份密钥，敲门时据此识别是谁，可单独停用、删除或更换 -->
        <el-form-item :label="t('knock.identity.title')">
          <div class="identities">
            <div class="form-help">{{ t('knock.identity.help') }}</div>
            <div v-for="(id, i) in editing.identities ?? []" :key="uidOf(id)" class="identity" data-test="identity-row">
              <div class="identity-head">
                <el-switch v-model="id.enable" :aria-label="t('common.toggleItem', { name: id.name || '-' })" />
                <el-input v-model="id.name" class="identity-name" :placeholder="t('knock.identity.namePlaceholder')" data-test="identity-name" />
                <el-button text size="small" :icon="KeyRound" :type="openIdentities.has(id) ? 'primary' : undefined" data-test="identity-keys" @click="toggleIdentity(id)">{{ t('knock.identity.keys') }}</el-button>
                <el-button text size="small" type="danger" :icon="Trash2" :aria-label="t('common.delete')" data-test="identity-remove" @click="removeIdentity(i)" />
              </div>
              <div v-if="openIdentities.has(id)" class="identity-keys">
                <div class="key-label">{{ t('knock.rule.encKey') }}</div>
                <div class="key-row">
                  <SecretInput v-model="id.encKey" class="mono" autocomplete="off" :placeholder="t('knock.rule.keyAuto')" :reveal="identitySecret(id, 'encKey')" />
                  <el-button :icon="RefreshCw" @click="id.encKey = randomKey(32)">{{ t('knock.rule.generate') }}</el-button>
                </div>
                <div class="key-label">{{ t('knock.rule.hmacKey') }}</div>
                <div class="key-row">
                  <SecretInput v-model="id.hmacKey" class="mono" autocomplete="off" :placeholder="t('knock.rule.keyAuto')" :reveal="identitySecret(id, 'hmacKey')" />
                  <el-button :icon="RefreshCw" @click="id.hmacKey = randomKey(64)">{{ t('knock.rule.generate') }}</el-button>
                </div>
                <div class="key-label">{{ t('common.remark') }}</div>
                <el-input v-model="id.remark" />
              </div>
            </div>
            <el-button size="small" :icon="UserPlus" :disabled="!editing.ports.length || (editing.identities?.length ?? 0) >= maxIdentities" data-test="identity-add" @click="addIdentity">{{ t('knock.identity.add') }}</el-button>
            <div v-if="!editing.ports.length" class="form-help">{{ t('knock.identity.needPorts') }}</div>
          </div>
        </el-form-item>
        <el-form-item v-if="editing.identities?.length" :label="t('knock.identity.sharedOff')">
          <el-switch v-model="editing.sharedKeyOff" data-test="shared-off" />
          <div class="form-help">{{ t('knock.identity.sharedOffHelp') }}</div>
        </el-form-item>

        <el-divider content-position="left">{{ t('knock.rule.sectionGrant') }}</el-divider>
        <el-form-item :label="t('knock.rule.timeout')">
          <el-input-number v-model="editing.timeout" :min="5" :max="86400" />
          <span class="unit">{{ t('knock.unit.seconds') }}</span>
          <div class="form-help">{{ t('knock.rule.timeoutHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('knock.rule.requireAddr')">
          <el-switch v-model="editing.requireAddr" />
          <div class="form-help">{{ t('knock.rule.requireAddrHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('knock.identity.singleAddr')">
          <el-switch v-model="editing.singleAddr" data-test="single-addr" />
          <div class="form-help">{{ t('knock.identity.singleAddrHelp') }}</div>
        </el-form-item>

        <!-- HMAC 算法、客户端可请求的最长时长与用户名很少需要改，默认收起；改动过时打开编辑框自动展开 -->
        <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
        <div v-show="adv.open.value">
          <el-form-item :label="t('knock.rule.hmacType')">
            <el-select v-model="editing.hmacType" class="w-200">
              <el-option v-for="h in hmacTypes" :key="h" :label="h.toUpperCase()" :value="h" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('knock.rule.maxTimeout')" prop="maxTimeout">
            <el-input-number v-model="editing.maxTimeout" :min="0" :max="86400" />
            <span class="unit">{{ t('knock.unit.seconds') }}</span>
            <div class="form-help">{{ t('knock.rule.maxTimeoutHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('knock.rule.user')">
            <el-input v-model="editing.user" class="mono" :placeholder="t('knock.rule.userPlaceholder')" />
            <div class="form-help">{{ t('knock.rule.userHelp') }}</div>
          </el-form-item>
        </div>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>

    <!-- 全局设置 -->
    <el-dialog v-model="settingsVisible" :title="t('knock.settings.title')" width="560px" :fullscreen="isMobile">
      <el-form v-if="settingsForm" :model="settingsForm" label-width="140px" :label-position="labelPosition" @submit.prevent>
        <el-form-item :label="t('knock.settings.port')">
          <el-input-number v-model="settingsForm.port" :min="0" :max="65535" />
          <div class="form-help">{{ t('knock.settings.portHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('knock.settings.autoFirewall')">
          <el-switch v-model="settingsForm.autoFirewall" />
          <div class="form-help">{{ t('knock.settings.autoFirewallHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('knock.settings.allowLan')">
          <el-switch v-model="settingsForm.allowLan" />
          <div class="form-help">{{ t('knock.settings.allowLanHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('knock.settings.allowList')">
          <el-input v-model="allowText" type="textarea" :rows="3" class="mono" placeholder="203.0.113.0/24" />
          <div class="form-help">{{ t('knock.settings.allowListHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('knock.settings.maxAge')">
          <el-input-number v-model="settingsForm.maxAge" :min="10" :max="3600" />
          <span class="unit">{{ t('knock.unit.seconds') }}</span>
          <div class="form-help">{{ t('knock.settings.maxAgeHelp') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="settingsVisible = false" @save="saveSettings" />
      </template>
    </el-dialog>

    <!-- 客户端配置：生成 fwknop 命令与 .fwknoprc 配置段 -->
    <!-- 客户端配置弹窗按需加载，第一次打开时才下载 -->
    <component :is="clientDialog.component" v-if="clientDialog.mounted.value" :ref="clientDialog.bind" :knock-port="settings?.port" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, shallowReactive } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import type { FormInstance, FormRules } from 'element-plus'
import { CopyPlus, Eye, KeyRound, Pencil, Plus, RefreshCw, Settings2, Terminal, Trash2, UserPlus } from 'lucide-vue-next'
import { api, errorText } from '../api'
import { secretOf } from '../secrets'
import SecretInput from '../components/SecretInput.vue'
import PageHeader from '../components/PageHeader.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import GroupInput from '../components/GroupInput.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import CompactToggle from '../components/CompactToggle.vue'
import Field from '../components/Field.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import { useGroupedList } from '../composables/useGroupSort'
import { useCompactView } from '../composables/useCompactView'
import { useFormLayout } from '../composables/useIsMobile'
import { useListText, splitLines } from '../composables/useListText'
import { usePolling } from '../composables/usePolling'
import ListSkeleton from '../components/ListSkeleton.vue'
import RowActions, { type RowAction } from '../components/RowActions.vue'
import { logAction, objectTarget } from '../objectLogs'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import EditFooter from '../components/EditFooter.vue'
import KnockStatusPanel from '../components/knock/KnockStatusPanel.vue'
import type KnockClientDialog from '../components/knock/KnockClientDialog.vue'
import { useLazyDialog } from '../composables/useLazyDialog'
import type { KnockGrant, KnockStatus } from '../components/knock/types'
import { useEditGuard } from '../composables/useEditGuard'
import { useAdvancedFields } from '../composables/useAdvancedFields'
import { validateForm } from '../composables/useFormValidate'
import { isReadonly as readonly } from '../nav'
import { knockAdvancedDiffs, knockMaxTimeoutOk } from '../knockForm'
import { createItem, uniqueName, type CopySource } from '../copyDraft'

interface Rule {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  enable: boolean
  // ports 为可以请求放行的端口，如 tcp/22
  ports: string[]
  // firewall 为 true 时在系统防火墙中拦截这些端口
  firewall: boolean
  encKey: string
  hmacKey: string
  hmacType: string
  timeout: number
  maxTimeout: number
  user: string
  requireAddr: boolean
  // identities 为规则的身份（每人一份密钥）；sharedKeyOff 停用规则自身的共享密钥；singleAddr 每个身份同时只放行一个地址
  identities?: Identity[]
  sharedKeyOff?: boolean
  singleAddr?: boolean
  remark: string
}

interface Identity {
  // id 为身份在规则内的标识，新身份留空由服务端分配
  id?: string
  name: string
  enable: boolean
  encKey: string
  hmacKey: string
  remark?: string
}

interface KnockStats {
  knocks: number
  rejected: number
  lastAt?: string
  lastAddr?: string
}

interface RuleView extends Rule {
  key: string
  stats: KnockStats
  // identityStats 为各身份的统计：身份 ID -> 统计
  identityStats?: Record<string, KnockStats>
  // usedBy 为引用该规则的端口转发、协议分流、STUN 规则与路由
  usedBy: string[]
}

interface KnockSettings {
  port: number
  autoFirewall: boolean
  allowLan: boolean
  allowList: string[]
  maxAge: number
}

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
// 首次加载完成前显示骨架屏
const loaded = ref(false)
const { isMobile, labelPosition } = useFormLayout()
const compact = useCompactView('knock')
const rules = ref<RuleView[]>([])
const status = ref<KnockStatus>()
const settings = ref<KnockSettings>()
const gl = useGroupedList<RuleView>({
  storageKey: 'knock.groups',
  items: () => rules.value,
  base: '/api/knock/rules',
  reload: load,
  matches: (r, q) => [r.name, r.group ?? '', r.remark, r.user, ...r.ports, ...(r.identities ?? []).map((i) => i.name)].join('\n').toLowerCase().includes(q),
})
const hmacTypes = ['sha256', 'sha384', 'sha512']
const saving = ref(false)
const editorVisible = ref(false)
const editing = ref<Rule>(empty())
const copyFrom = ref<CopySource | null>(null)
const formRef = ref<FormInstance>()
// 编辑框的未保存保护；只读账号只查看，不提示
const editorGuard = useEditGuard({ visible: editorVisible, value: () => editing.value, disabled: () => readonly.value })
// 高级设置：HMAC 算法、最长时长与用户名与默认值不同时计数并自动展开
const adv = useAdvancedFields(() => knockAdvancedDiffs(editing.value), ['maxTimeout'])
// 与后端校验一致：名称必填；开启防火墙拦截时至少一个端口；最长时长为 0 或不小于放行时长
const formRules = computed<FormRules>(() => ({
  name: [{ required: true, whitespace: true, message: t('knock.rule.nameRequired'), trigger: 'blur' }],
  ports: [{ trigger: 'blur', validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => cb(editing.value.firewall && !editing.value.ports.length ? new Error(t('knock.rule.portsRequired')) : undefined) }],
  maxTimeout: [{ trigger: 'change', validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => cb(knockMaxTimeoutOk(editing.value) ? undefined : new Error(t('knock.rule.maxTimeoutTooSmall'))) }],
}))
const clientDialog = useLazyDialog<InstanceType<typeof KnockClientDialog>>(() => import('../components/knock/KnockClientDialog.vue'))
const portsText = useListText(
  () => editing.value.ports,
  (v) => (editing.value.ports = v),
  { split: (v) => v.split(/[\s,]+/).map((s) => s.trim()).filter(Boolean), separator: ', ' },
)
const settingsVisible = ref(false)
const settingsForm = ref<KnockSettings>()
const allowText = useListText(
  () => settingsForm.value?.allowList ?? [],
  (v) => {
    if (settingsForm.value) {
      settingsForm.value.allowList = v
    }
  },
  { split: splitLines },
)
// maxIdentities 与后端每条规则的身份上限一致
const maxIdentities = 64
// openIdentities 为编辑框中展开了密钥的身份；uidOf 为身份草稿分配列表 key（新身份还没有 ID，不能用 id）
const openIdentities = shallowReactive(new Set<Identity>())
const uids = new WeakMap<Identity, number>()
let nextUid = 0

// 每 5 秒刷新规则、状态与授权（剩余时间由 KnockStatusPanel 每秒更新），首次加载后开始
const polling = usePolling(load, 5000)

function empty(): Rule {
  return {
    name: '',
    enable: true,
    ports: ['tcp/22'],
    firewall: true,
    encKey: '',
    hmacKey: '',
    hmacType: 'sha256',
    timeout: 30,
    maxTimeout: 300,
    user: '',
    requireAddr: false,
    identities: [],
    sharedKeyOff: false,
    singleAddr: false,
    remark: '',
    group: '',
  }
}

function uidOf(id: Identity) {
  let n = uids.get(id)
  if (n === undefined) {
    n = ++nextUid
    uids.set(id, n)
  }
  return n
}

function addIdentity() {
  const list = (editing.value.identities ??= [])
  // 默认名称“成员 N”：取不重复的最小序号，用户再改成真实的人名或设备名
  const names = new Set(list.map((x) => x.name.trim().toLowerCase()))
  let n = list.length + 1
  while (names.has(t('knock.identity.defaultName', { n }).toLowerCase())) {
    n++
  }
  list.push({ name: t('knock.identity.defaultName', { n }), enable: true, encKey: '', hmacKey: '', remark: '' })
}

function removeIdentity(i: number) {
  const list = editing.value.identities ?? []
  const [id] = list.splice(i, 1)
  if (id) {
    openIdentities.delete(id)
  }
}

function toggleIdentity(id: Identity) {
  if (openIdentities.has(id)) {
    openIdentities.delete(id)
  } else {
    openIdentities.add(id)
  }
}

// identitySecret 返回已保存身份的密钥明文读取函数；新身份与复制中的规则没有明文可读
function identitySecret(id: Identity, field: 'encKey' | 'hmacKey') {
  return secretOf(editing.value.key && !copyFrom.value && id.id && `/api/knock/rules/${editing.value.key}/secrets`, `identities.${id.id}.${field}`)
}

// identityTitle 为卡片上身份标签的悬停说明：敲门次数与最近一次
function identityTitle(r: RuleView, id: Identity) {
  const st = id.id ? r.identityStats?.[id.id] : undefined
  const parts = [t('knock.rule.knockStats', { ok: st?.knocks ?? 0, bad: st?.rejected ?? 0 })]
  if (st?.lastAt) {
    parts.push(t('knock.rule.lastKnock', { addr: st.lastAddr, time: formatTime(st.lastAt) }))
  }
  if (!id.enable) {
    parts.unshift(t('knock.identity.disabled'))
  }
  return parts.join('\n')
}

async function load() {
  try {
    const [r, s, st] = await Promise.all([
      api.get<RuleView[]>('/api/knock/rules'),
      api.get<KnockStatus>('/api/knock/status'),
      api.get<KnockSettings>('/api/knock/settings'),
    ])
    rules.value = r
    status.value = s
    settings.value = st
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loaded.value = true
  }
}

// actionsOf 返回卡片的行内操作（客户端配置按钮单独放在最后）；只读账号只保留查看
function actionsOf(r: RuleView): RowAction[] {
  if (readonly.value) {
    return [{ key: 'view', label: t('viewState.view'), icon: Eye, primary: true, run: () => openEditor(r) }, logAction(() => objectTarget('knock', r))]
  }
  return [
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openEditor(r) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openEditor(r, true) },
    logAction(() => objectTarget('knock', r)),
    { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('knock.rule.confirmDelete'), run: () => remove(r) },
  ]
}

function formatTime(s?: string) {
  return s ? new Date(s).toLocaleString() : '-'
}

function timeoutText(r: Rule) {
  if (r.maxTimeout > 0) {
    return t('knock.rule.timeoutWithMax', { n: r.timeout, max: r.maxTimeout })
  }
  return t('knock.rule.timeoutValue', { n: r.timeout })
}

// randomKey 在浏览器中生成 n 字节随机密钥（base64），与 fwknop --key-gen 的长度一致
function randomKey(n: number) {
  const b = new Uint8Array(n)
  crypto.getRandomValues(b)
  return btoa(String.fromCharCode(...b))
}

function openEditor(r?: RuleView, duplicate = false) {
  copyFrom.value = null
  openIdentities.clear()
  if (!r) {
    editing.value = empty()
  } else {
    const draft: Rule = JSON.parse(JSON.stringify({ ...r, stats: undefined, usedBy: undefined, identityStats: undefined }))
    draft.identities ??= []
    if (duplicate) {
      // 复制的规则留空密钥，由服务端生成新密钥：共用密钥时敲门只会匹配到前一条规则
      copyFrom.value = { key: r.key, name: r.name }
      draft.key = undefined
      draft.name = uniqueName(r.name, rules.value.map((x) => x.name))
      draft.encKey = ''
      draft.hmacKey = ''
      // 复制的身份同样由服务端生成新密钥：各人的密钥只属于原规则
      for (const id of draft.identities ?? []) {
        id.encKey = ''
        id.hmacKey = ''
      }
    }
    editing.value = draft
  }
  adv.reset()
  editorVisible.value = true
  formRef.value?.clearValidate()
}

async function save() {
  if (readonly.value || !(await validateForm(formRef.value, adv.reveal))) {
    return
  }
  saving.value = true
  try {
    const body = { ...editing.value }
    if (body.key && !copyFrom.value) {
      await api.put(`/api/knock/rules/${body.key}`, body)
    } else {
      await createItem('/api/knock/rules', body, copyFrom.value)
    }
    editorVisible.value = false
    ElMessage.success(t('common.saved'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggle(r: RuleView, enable: boolean) {
  try {
    await api.put(`/api/knock/rules/${r.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function remove(r: RuleView) {
  try {
    await api.del(`/api/knock/rules/${r.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function revoke(g: KnockGrant) {
  try {
    await api.del('/api/knock/grants', { addr: g.addr, rule: g.rule })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function openSettings() {
  if (!settings.value) {
    return
  }
  settingsForm.value = JSON.parse(JSON.stringify(settings.value))
  settingsVisible.value = true
}

async function saveSettings() {
  if (readonly.value || !settingsForm.value) {
    return
  }
  saving.value = true
  try {
    await api.put('/api/knock/settings', settingsForm.value)
    settingsVisible.value = false
    ElMessage.success(t('common.saved'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
  polling.start()
})
</script>

<style scoped>
.muted {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.form-help.warn {
  color: var(--el-color-warning);
}
.used-by {
  word-break: break-all;
}
.ident-tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.ident-count {
  margin-left: var(--g-space-2);
  font-variant-numeric: tabular-nums;
  opacity: 0.7;
}
.ident-off {
  text-decoration: line-through;
}
.identities {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--g-space-3);
  width: 100%;
  min-width: 0;
}
.identity {
  width: 100%;
  padding: var(--g-space-3) var(--g-space-4);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  box-sizing: border-box;
}
.identity-head {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
.identity-head .el-button + .el-button {
  margin-left: 0;
}
.identity-name {
  flex: 1;
  min-width: 0;
}
.identity-keys {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  margin-top: var(--g-space-3);
}
.key-label {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  line-height: 1.4;
}
.client-btn {
  margin-left: auto;
}
.key-row {
  display: flex;
  gap: var(--g-space-3);
  width: 100%;
}
.key-row > :first-child {
  flex: 1;
  min-width: 0;
}
.w-200 {
  width: 200px;
}
.unit {
  margin-left: var(--g-space-3);
  color: var(--el-text-color-secondary);
}
@media (max-width: 767.98px) {
  .key-row {
    flex-direction: column;
  }
}
</style>
