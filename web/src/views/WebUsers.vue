<template>
  <div>
    <PageHeader :title="t('webUsers.title')" doc="modules/web#shared-users" :desc="t('webUsers.desc')" :icon="UserCog" />

    <el-alert v-if="loadError" type="error" :title="loadError" :closable="false" show-icon class="block-gap" />

    <template v-if="form">
      <div class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><UsersRound :size="16" />{{ t('web.sharedUsers') }} <span class="g-card-desc">{{ t('webUsers.usersDesc') }}</span></div>
        </div>
        <div class="g-card-body">
          <div class="notice">{{ t('web.sharedUsersHelp') }}</div>
          <SharedUsers v-model="form.authUsers" />
          <el-form :model="form" label-width="130px" :label-position="labelPosition" :disabled="isReadonly" class="sub-form" @submit.prevent>
            <el-form-item :label="t('web.ssoDomain')">
              <ListInput v-model="form.ssoDomains" :split="splitCommasOrSpaces" separator=", " class="w-420 mono" placeholder="example.com, example.org" data-test="sso-domains" />
              <div class="form-help">{{ t('web.ssoDomainHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('web.selfServicePassword')">
              <el-switch v-model="form.selfServicePassword" />
              <div class="form-help">{{ t('web.selfServicePasswordHelp', { site: '/__gately_auth/password', oidc: '/__gately_oidc/password' }) }}</div>
            </el-form-item>
            <el-form-item :label="t('web.passkeyLogin')">
              <el-switch v-model="form.passkeyLogin" data-test="passkey-login" @change="onPasskeyLogin" />
              <div class="form-help">{{ t('web.passkeyLoginHelp', { site: '/__gately_auth/passkey', oidc: '/__gately_oidc/passkey' }) }}</div>
            </el-form-item>
            <!-- 依赖 Passkey 登录：未开启时不显示，关闭 Passkey 登录时一并关闭 -->
            <el-form-item v-if="form.passkeyLogin" :label="t('web.passkeyOnly')">
              <el-switch v-model="form.passkeyOnly" data-test="passkey-only" />
              <div class="form-help">{{ t('web.passkeyOnlyHelp') }}</div>
              <el-alert v-if="form.passkeyOnly && passkeyWarnings.length" type="warning" :closable="false" show-icon class="only-warn" data-test="passkey-only-warn">
                <div v-for="w in passkeyWarnings" :key="w">{{ w }}</div>
              </el-alert>
            </el-form-item>
          </el-form>
        </div>
      </div>

      <div class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><Globe :size="16" />{{ t('webUsers.sites.title') }} <span class="g-card-desc">{{ t('webUsers.sites.count', { on: checkedCount, total: sites.length }) }}</span></div>
        </div>
        <div class="g-card-body">
          <div class="notice">{{ t('webUsers.sites.help') }}</div>
          <div v-if="sites.length" class="toolbar g-sticky-bar">
            <el-input v-model="keyword" clearable :prefix-icon="Search" :placeholder="t('webUsers.sites.search')" class="w-260" />
            <el-button v-if="!isReadonly" size="small" :disabled="!selectable.length" @click="setVisible(true)">{{ t('webUsers.sites.checkVisible') }}</el-button>
            <el-button v-if="!isReadonly" size="small" :disabled="!selectable.length" @click="setVisible(false)">{{ t('webUsers.sites.uncheckVisible') }}</el-button>
            <el-button size="small" :icon="allFolded ? ChevronsUpDown : ChevronsDownUp" @click="foldAll(!allFolded)">
              {{ allFolded ? t('common.expandAll') : t('common.collapseAll') }}
            </el-button>
          </div>
          <div v-for="g in groups" :key="g.listener" class="lst">
            <!-- 监听器标题：点击收起或展开其下的站点；搜索时全部展开 -->
            <div class="lst-head" @click="fold.setCollapsed(g.listener, !fold.isCollapsed(g.listener))">
              <ChevronRight :size="14" class="lst-arrow" :class="{ open: !isFolded(g.listener) }" />
              <span class="lst-name">{{ g.name }}</span>
              <el-tag size="small" type="info">{{ g.tls ? 'HTTPS' : 'HTTP' }} :{{ g.port }}</el-tag>
              <el-tag v-if="!g.enable" size="small" type="info">{{ t('webUsers.sites.disabled') }}</el-tag>
              <span class="lst-count">{{ t('webUsers.sites.groupCount', { on: countOn(g.sites), total: g.sites.length }) }}</span>
            </div>
            <template v-for="sec in isFolded(g.listener) ? [] : g.sections" :key="sec.name">
              <!-- 站点按 Web 服务中的分组归类，每组可单独收起 -->
              <GroupHeader
                v-if="sec.grouped"
                class="site-group"
                :name="sec.name"
                :count-text="t('webUsers.sites.groupCount', { on: countOn(sec.items), total: sec.items.length })"
                :collapsed="isFolded(`${g.listener}/${sec.name}`)"
                :renamable="false"
                @toggle="fold.setCollapsed(`${g.listener}/${sec.name}`, !fold.isCollapsed(`${g.listener}/${sec.name}`))"
              />
            <div v-for="s in isFolded(`${g.listener}/${sec.name}`) && sec.grouped ? [] : sec.items" :key="s.site" class="site-row" :class="{ 'is-grouped': sec.grouped }">
              <el-checkbox v-model="checked[keyOf(s)]" :disabled="isReadonly || lockReason(s) !== ''">
                <span class="site-name">{{ siteName(s) }}</span>
              </el-checkbox>
              <span class="site-domains mono">{{ s.domains?.join(', ') }}</span>
              <span class="tags">
                <el-tag v-if="s.default" size="small" type="info">{{ t('webUsers.sites.defaultSite') }}</el-tag>
                <el-tag v-if="!s.enable" size="small" type="info">{{ t('webUsers.sites.disabled') }}</el-tag>
                <el-tag v-if="s.forwardAuth" size="small" type="info">{{ t('webUsers.sites.forwardAuth') }}</el-tag>
                <template v-else>
                  <el-tag v-if="s.webAuth" size="small">{{ t('webUsers.sites.webAuth') }}</el-tag>
                  <el-tag v-if="s.basicAuth" size="small">{{ t('webUsers.sites.basicAuth') }}</el-tag>
                  <el-tag v-if="!s.webAuth && !s.basicAuth" size="small" type="warning">{{ t('webUsers.sites.noAuth') }}</el-tag>
                </template>
                <el-tag v-if="willEnableAuth(s)" size="small" type="success">{{ t('webUsers.sites.willEnableAuth') }}</el-tag>
                <el-tag v-if="willDisableAuth(s)" size="small" type="danger">{{ t('webUsers.sites.willDisableAuth') }}</el-tag>
              </span>
              <div v-if="lockReason(s)" class="form-help lock">{{ lockReason(s) }}</div>
            </div>
            </template>
          </div>
          <EmptyState v-if="!sites.length" size="sm" :icon="Globe" :description="t('webUsers.sites.none')" />
          <EmptyState v-else-if="!groups.length" size="sm" :icon="SearchX" :description="t('webUsers.sites.noMatch')" />
        </div>
      </div>

      <!-- 登录页外观：独立保存，不影响上面的未保存修改 -->
      <div class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><Palette :size="16" />{{ t('loginPage.title') }} <span class="g-card-desc">{{ t('loginPage.cardDesc') }}</span></div>
        </div>
        <div class="g-card-body look-row">
          <span>{{ t('loginPage.current') }}<b>{{ t(`loginPage.styles.${lookStyle || LOGIN_STYLE_DEFAULT}`) }}</b></span>
          <el-button v-if="!isReadonly" size="small" type="primary" plain data-test="edit-login-page" @click="lookVisible = true">{{ t('loginPage.edit') }}</el-button>
        </div>
      </div>
      <LoginPageEditor v-if="lookVisible" v-model="lookVisible" @saved="(s) => (lookStyle = s)" @closed="lookVisible = false" />

      <div class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><KeyRound :size="16" />{{ t('web.oidcDivider') }}</div>
        </div>
        <div class="g-card-body">
          <div class="notice">{{ t('web.oidcIntro') }}</div>
          <el-form :model="form" label-width="130px" :label-position="labelPosition" :disabled="isReadonly" @submit.prevent>
            <OIDCProvider v-model="form.oidc" />
          </el-form>
        </div>
      </div>

      <SaveBar v-if="!isReadonly" :dirty="dirty" :saving="saving" @save="save" @reset="reset" />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import EmptyState from '../components/EmptyState.vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ChevronRight, ChevronsDownUp, ChevronsUpDown, Globe, KeyRound, Palette, Search, SearchX, UserCog, UsersRound } from 'lucide-vue-next'
import { api } from '../api'
import { isReadonly } from '../nav'
import PageHeader from '../components/PageHeader.vue'
import GroupHeader from '../components/GroupHeader.vue'
import { useCollapsed } from '../composables/useCollapsed'
import { buildSections } from '../groupSort'
import SaveBar from '../components/SaveBar.vue'
import { useLeaveGuard } from '../composables/useLeaveGuard'
import SharedUsers from '../components/SharedUsers.vue'
import ListInput from '../components/ListInput.vue'
import { splitCommasOrSpaces } from '../composables/useListText'
import OIDCProvider from '../components/OIDCProvider.vue'
import LoginPageEditor from '../components/LoginPageEditor.vue'
import { getLoginPage, LOGIN_STYLE_DEFAULT } from '../loginPage'
import { useFormLayout } from '../composables/useIsMobile'
import { type AuthUser, fromAPI, toAPI } from '../sharedUsers'
import { passkeySupported, usersWithoutPasskey } from '../passkeyOnly'
import { oidcFromAPI, oidcToAPI, type OIDCSettings } from '../oidc'

// 认证用户页面：集中管理 Web 服务的共享用户、单点登录、自助改密与 OIDC 身份提供方，
// 并批量设置各站点是否使用共享用户，接口为 /api/webservice/users，只读写这些设置
const { t } = useI18n()
const { labelPosition } = useFormLayout()

// UserSite 与后端 webservice.UserSite 对应
interface UserSite {
  listener: string
  listenerName: string
  port: number
  tls: boolean
  listenerEnable: boolean
  site: string
  name: string
  domains: string[] | null
  // group 为站点在 Web 服务列表中的分组
  group?: string
  enable: boolean
  default: boolean
  type: string
  basicAuth: boolean
  webAuth: boolean
  sharedUsers: boolean
  otherAuth: boolean
  forwardAuth: boolean
}

interface UsersReply {
  authUsers: AuthUser[] | null
  ssoDomains: string[] | null
  selfServicePassword: boolean
  passkeyLogin: boolean
  passkeyOnly: boolean
  oidc: Partial<OIDCSettings> | null
  sites: UserSite[] | null
}

interface UsersForm {
  authUsers: AuthUser[]
  ssoDomains: string[]
  selfServicePassword: boolean
  passkeyLogin: boolean
  passkeyOnly: boolean
  oidc: OIDCSettings
}

const form = ref<UsersForm>()
const sites = ref<UserSite[]>([])
// checked 为各站点勾选状态，键为 监听器key/站点key
const checked = ref<Record<string, boolean>>({})
const keyword = ref('')
const saving = ref(false)
const loadError = ref('')
// savedJSON 为最近一次加载或保存后的表单快照，用于判断是否有未保存的修改
const savedJSON = ref('')
let lastReply: UsersReply | undefined

function keyOf(s: UserSite): string {
  return `${s.listener}/${s.site}`
}

function siteName(s: UserSite): string {
  if (s.default) {
    return t('webUsers.sites.defaultSite')
  }
  return s.name || s.domains?.[0] || s.site
}

// lockReason 返回站点不能在这里切换的原因，空串表示可以切换
function lockReason(s: UserSite): string {
  if (s.forwardAuth) {
    return t('webUsers.sites.lockForward')
  }
  return ''
}

// onlyShared 判断站点是否只靠共享用户认证：取消后站点再没有能登录的用户，会同时关闭认证
function onlyShared(s: UserSite): boolean {
  return s.sharedUsers && (s.webAuth || s.basicAuth) && !s.otherAuth
}

// willDisableAuth 判断保存后是否会关闭站点认证，站点将变为无需登录即可访问
function willDisableAuth(s: UserSite): boolean {
  return onlyShared(s) && !checked.value[keyOf(s)]
}

// willEnableAuth 判断保存后是否会为站点开启网页认证（站点原本未开启任何认证）
function willEnableAuth(s: UserSite): boolean {
  return !s.sharedUsers && !!checked.value[keyOf(s)] && !s.webAuth && !s.basicAuth
}

const checkedCount = computed(() => sites.value.filter((s) => checked.value[keyOf(s)]).length)

// matched 为按关键词（站点名称、域名或监听器名称）筛选后的站点
const matched = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) {
    return sites.value
  }
  return sites.value.filter((s) => [siteName(s), s.listenerName, ...(s.domains ?? [])].some((v) => v.toLowerCase().includes(kw)))
})

// selectable 为筛选结果中可以切换的站点
const selectable = computed(() => matched.value.filter((s) => lockReason(s) === ''))

// groups 把筛选后的站点按监听器归类，保持后端返回的顺序；监听器内再按站点在 Web 服务中的分组归类，
// 分组顺序与 Web 服务页一致，未分组的站点（含默认站点）在最后
const groups = computed(() => {
  const out: { listener: string; name: string; port: number; tls: boolean; enable: boolean; sites: UserSite[] }[] = []
  for (const s of matched.value) {
    let g = out.find((x) => x.listener === s.listener)
    if (!g) {
      g = { listener: s.listener, name: s.listenerName || `:${s.port}`, port: s.port, tls: s.tls, enable: s.listenerEnable, sites: [] }
      out.push(g)
    }
    g.sites.push(s)
  }
  return out.map((g) => {
    const secs = buildSections(g.sites, (s) => (s.default ? '' : (s.group ?? '')))
    const grouped = secs.some((sec) => sec.name)
    return { ...g, sections: secs.map((sec) => ({ ...sec, grouped })) }
  })
})

// 监听器与站点分组的收起状态，键为 监听器key 与 监听器key/分组名；搜索时全部展开
const fold = useCollapsed('webUsers.sites')
function isFolded(id: string) {
  return !keyword.value.trim() && fold.isCollapsed(id)
}
const allFolded = fold.allCollapsed(() => groups.value.map((g) => g.listener))
// foldAll 收起时收起全部监听器；展开时监听器与站点分组全部展开
function foldAll(v: boolean) {
  fold.setAll(groups.value.map((g) => g.listener), v)
}

// countOn 统计已勾选的站点数
function countOn(list: UserSite[]) {
  return list.filter((s) => checked.value[keyOf(s)]).length
}

function setVisible(on: boolean) {
  for (const s of selectable.value) {
    checked.value[keyOf(s)] = on
  }
}

// changedSites 为勾选状态与已保存状态不同的站点
function changedSites() {
  return sites.value
    .filter((s) => !!checked.value[keyOf(s)] !== s.sharedUsers)
    .map((s) => ({ listener: s.listener, site: s.site, sharedUsers: !!checked.value[keyOf(s)], disableAuth: willDisableAuth(s) || undefined }))
}

function snapshot(): string {
  if (!form.value) {
    return ''
  }
  const f = form.value
  return JSON.stringify({ users: toAPI(f.authUsers), sso: f.ssoDomains, self: f.selfServicePassword, passkey: f.passkeyLogin, passkeyOnly: f.passkeyOnly, oidc: oidcToAPI(f.oidc), sites: changedSites() })
}

// onPasskeyLogin 关闭 Passkey 登录时一并关闭仅 Passkey 登录，否则后端会拒绝保存
function onPasskeyLogin() {
  if (form.value && !form.value.passkeyLogin) {
    form.value.passkeyOnly = false
  }
}

// passkeyWarnings 为开启仅 Passkey 登录后需要留意的内容：还没有 Passkey 的用户，以及共享用户将无法登录的站点（按当前勾选状态）
const passkeyWarnings = computed(() => {
  const sep = t('webUsers.sites.sep')
  const users = usersWithoutPasskey(form.value?.authUsers ?? [])
  const blocked = sites.value.filter((s) => !s.forwardAuth && checked.value[keyOf(s)] && !passkeySupported(s))
  return [
    ...(users.length ? [t('webUsers.passkeyOnly.noPasskey', { users: users.join(sep) })] : []),
    ...(blocked.length ? [t('webUsers.passkeyOnly.unsupported', { sites: blocked.map((s) => `${siteName(s)} (:${s.port})`).join(sep) })] : []),
  ]
})

const dirty = computed(() => !!form.value && snapshot() !== savedJSON.value)

function apply(r: UsersReply) {
  lastReply = r
  form.value = {
    authUsers: fromAPI(r.authUsers),
    ssoDomains: r.ssoDomains ?? [],
    selfServicePassword: !!r.selfServicePassword,
    passkeyLogin: !!r.passkeyLogin,
    passkeyOnly: !!r.passkeyOnly,
    oidc: oidcFromAPI(r.oidc),
  }
  sites.value = r.sites ?? []
  checked.value = Object.fromEntries(sites.value.map((s) => [keyOf(s), s.sharedUsers]))
  savedJSON.value = snapshot()
}

async function load() {
  try {
    apply(await api.get<UsersReply>('/api/webservice/users'))
    loadError.value = ''
  } catch (e) {
    loadError.value = (e as Error).message
  }
}

// reset 撤销未保存的修改，回到最近一次加载或保存的状态
function reset() {
  if (lastReply) {
    apply(lastReply)
  }
}

async function save() {
  const f = form.value
  if (!f) {
    return
  }
  // 会关闭认证的站点保存后无需登录即可访问，先列出站点请用户确认
  const exposed = sites.value.filter(willDisableAuth)
  if (exposed.length) {
    try {
      await ElMessageBox.confirm(
        t('webUsers.sites.disableConfirm', { sites: exposed.map(siteName).join(t('webUsers.sites.sep')) }),
        t('webUsers.sites.disableTitle'),
        { type: 'warning', confirmButtonText: t('webUsers.sites.disableOk'), cancelButtonText: t('common.cancel') },
      )
    } catch {
      return
    }
  }
  // 首次开启仅 Passkey 登录且有用户或站点受影响时，先列出请用户确认
  if (f.passkeyOnly && !lastReply?.passkeyOnly && passkeyWarnings.value.length) {
    try {
      await ElMessageBox.confirm(passkeyWarnings.value.join('\n\n'), t('webUsers.passkeyOnly.confirmTitle'), {
        type: 'warning',
        customStyle: { whiteSpace: 'pre-line' },
        confirmButtonText: t('webUsers.passkeyOnly.confirmOk'),
        cancelButtonText: t('common.cancel'),
      })
    } catch {
      return
    }
  }
  saving.value = true
  try {
    const body = { authUsers: toAPI(f.authUsers), ssoDomains: f.ssoDomains, selfServicePassword: f.selfServicePassword, passkeyLogin: f.passkeyLogin, passkeyOnly: f.passkeyOnly, oidc: oidcToAPI(f.oidc), sites: changedSites() }
    apply(await api.put<UsersReply>('/api/webservice/users', body))
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

// 有未保存的修改时，离开页面、刷新或经全局搜索跳转前确认，避免误操作丢失修改
useLeaveGuard(() => dirty.value)

// lookStyle 为当前生效的登录页样式（全局设置），lookVisible 为外观对话框
const lookStyle = ref('')
const lookVisible = ref(false)

async function loadLook() {
  try {
    lookStyle.value = (await getLoginPage()).loginPage.style
  } catch {
    // 读取失败时显示默认样式，打开对话框时会再次读取并提示错误
  }
}

onMounted(() => {
  load()
  loadLook()
})
</script>

<style scoped>
.look-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-5);
}
.look-row b {
  margin-left: var(--g-space-1);
}
.block-gap {
  margin-bottom: var(--g-space-6);
}
.w-260 {
  width: 260px;
  max-width: 100%;
}
.w-420 {
  width: 420px;
  max-width: 100%;
}
.notice {
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  margin-bottom: var(--g-space-4);
}
.sub-form {
  margin-top: var(--g-space-6);
}
.only-warn {
  margin-top: var(--g-space-3);
  line-height: 1.6;
  overflow-wrap: anywhere;
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
  margin-bottom: var(--g-space-5);
}
.toolbar .el-button + .el-button {
  margin-left: 0;
}
.lst + .lst {
  margin-top: var(--g-space-5);
}
.lst-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
  padding-bottom: var(--g-space-2);
  border-bottom: 1px solid var(--g-border);
  cursor: pointer;
  user-select: none;
}
.lst-arrow {
  color: var(--el-text-color-secondary);
  transition: transform 0.15s;
}
.lst-arrow.open {
  transform: rotate(90deg);
}
.lst-count {
  margin-left: auto;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.site-group {
  margin-top: var(--g-space-2);
  border-radius: var(--g-radius);
}
.site-row.is-grouped {
  padding-left: var(--g-space-7);
}
.lst-name {
  font-size: var(--g-fs-md);
  font-weight: 600;
}
.site-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  column-gap: var(--g-space-4);
  padding: var(--g-space-2) 0 var(--g-space-2) var(--g-space-1);
  border-bottom: 1px dashed var(--g-border);
}
.site-row:last-child {
  border-bottom: none;
}
.site-name {
  font-weight: 500;
}
.site-domains {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.tags {
  display: inline-flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.lock {
  flex-basis: 100%;
  margin-top: 0;
  padding-left: var(--g-space-8);
}
</style>
