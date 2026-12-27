<template>
  <div class="layout" :class="{ collapsed }">
    <!-- 键盘与读屏用户跳过侧边栏的导航项，直接进入正文；平时隐藏，获得焦点时显示 -->
    <a href="#main-content" class="skip-link" @click.prevent="skipToContent">{{ t('layout.skipToContent') }}</a>
    <aside v-if="!isMobile" class="aside">
      <SideNav :collapsed="collapsed" @search="paletteOpen = true" />
      <button class="collapse-btn" :title="collapsed ? t('layout.expandSidebar') : t('layout.collapseSidebar')" @click="toggleCollapse">
        <PanelLeftOpen v-if="collapsed" :size="18" />
        <PanelLeftClose v-else :size="18" />
      </button>
    </aside>
    <el-drawer v-else v-model="drawer" direction="ltr" size="260px" :with-header="false" class="nav-drawer">
      <SideNav collapsible @navigate="drawer = false" @search="openPaletteFromDrawer" />
    </el-drawer>

    <div class="main">
      <!-- 在线演示实例的提示条，非演示实例不显示 -->
      <DemoBanner />
      <header class="header">
        <div class="header-left">
          <button v-if="isMobile" class="icon-btn" :aria-label="t('layout.openMenu')" @click="drawer = true">
            <Menu :size="20" />
          </button>
          <!-- 手机上页头滚走后也要知道在哪一页：顶栏显示当前页面名 -->
          <template v-if="isMobile">
            <AppLogo :size="26" />
            <span class="header-title">{{ route.meta.titleKey ? t(route.meta.titleKey as string) : 'Gately' }}</span>
          </template>
          <template v-else>
            <span v-if="group" class="crumb">{{ group }}</span>
            <ChevronRight v-if="group" :size="14" class="crumb-sep" />
            <span class="header-title">{{ t(route.meta.titleKey as string) }}</span>
          </template>
        </div>
        <div class="header-right">
          <!-- 手机上侧边栏收在抽屉里，顶栏放全局搜索入口 -->
          <button v-if="isMobile" class="icon-btn" :aria-label="t('palette.open')" aria-haspopup="dialog" data-test="header-search" @click="paletteOpen = true">
            <Search :size="20" />
          </button>
          <LocaleSwitcher :remember="role === 'admin'" />
          <ThemePicker />
          <el-dropdown trigger="click" popper-class="user-popper" @command="onCommand" @visible-change="lockScroll">
            <button class="user-btn">
              <span class="avatar">{{ (username || 'A').slice(0, 1).toUpperCase() }}</span>
              <span v-if="!isMobile" class="user-name">{{ username }}</span>
              <!-- 手机顶栏放不下文字标签，只读身份改用图标表示，留出位置显示页面名 -->
              <template v-if="role === 'readonly'">
                <Eye v-if="isMobile" :size="16" class="muted" :aria-label="t('layout.readonlyBadge')" role="img" data-test="readonly-icon" />
                <el-tag v-else size="small" type="info" effect="light">{{ t('layout.readonlyBadge') }}</el-tag>
              </template>
              <ChevronDown v-if="!isMobile" :size="14" class="muted" />
            </button>
            <template #dropdown>
              <el-dropdown-menu>
                <!-- 修改密码与系统设置只对管理员开放 -->
                <el-dropdown-item v-if="role === 'admin'" command="password" :icon="KeyRound">{{ t('layout.changePassword') }}</el-dropdown-item>
                <el-dropdown-item v-if="role === 'admin'" command="settings" :icon="Settings">{{ t('layout.systemSettings') }}</el-dropdown-item>
                <el-dropdown-item command="docs" :icon="BookOpen">{{ t('common.docs') }}</el-dropdown-item>
                <!-- API 文档不在侧边栏显示，只读账号进不了设置页，从这里打开 -->
                <el-dropdown-item command="apidocs" :icon="Braces">{{ t('nav.items.apiDocs.title') }}</el-dropdown-item>
                <!-- 以已安装应用的方式打开时不再显示安装入口 -->
                <el-dropdown-item v-if="!pwaState.standalone" command="install" :icon="MonitorDown" data-test="install-app">{{ t('pwa.install') }}</el-dropdown-item>
                <el-dropdown-item command="logout" :icon="LogOut" divided>{{ t('layout.logout') }}</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>
      <main id="main-content" ref="mainEl" class="content" tabindex="-1">
        <!-- 顶部提醒区：高度写入 --g-banners-h，供一屏布局的页面（如系统日志）扣除 -->
        <div ref="bannersEl" class="top-banners">
          <!-- 管理端安全评分不理想时提醒加固：高风险一直显示，建议加固级别可暂缓 7 天或在服务端永久忽略。默认密码与弱密码由强制修改对话框处理，不再重复提示 -->
          <SecurityBanner v-if="role === 'admin' && !passwordIssue" :status="secStatus" :level="bannerKind" @fix="goFix" @snooze="snoozeBanner" @ack="confirmSecurityAck(t)" />
          <!-- 批量修改中：修改已保存但暂缓生效，改好后一起生效 -->
          <HoldBanner v-if="role === 'admin'" />
          <!-- 只读账号：说明可以浏览和搜索、不能修改 -->
          <ReadonlyBanner />
          <!-- 自动检查发现新版本或当前版本受安全问题影响时提示 -->
          <UpdateBanner :is-admin="role === 'admin'" />
          <!-- 赞助提示只在概览页显示，规则见 sponsorBanner.ts -->
          <SponsorBanner v-if="role === 'admin' && route.name === 'overview'" />
        </div>
        <!-- pageKey 只在命令面板跳到当前页面并带新参数时变化，让只在挂载时读取参数的页面重新挂载 -->
        <!-- 页面切换时新页面轻量淡入（只动 opacity/transform，不等待旧页面离开，见 onRouteEnter） -->
        <div ref="pageEl" class="page-view" @animationend="onPageAnimEnd">
          <router-view v-slot="{ Component }">
            <component :is="Component" :key="pageKey" />
          </router-view>
        </div>
      </main>
    </div>
    <!-- 全局搜索（命令面板） -->
    <CommandPalette v-if="used.palette" v-model="paletteOpen" />
    <!-- 首次使用引导的接口只对管理员开放，读取到角色后才挂载 -->
    <Onboarding v-if="sessionRole === 'admin' && !passwordIssue" />
    <!-- 默认密码或强度不足的密码：必须先修改，对话框无法关闭 -->
    <InstallAppDialog v-if="used.install" v-model="installOpen" :guide="installGuideMode" />
    <ForcePasswordDialog v-if="role === 'admin' && passwordIssue" :issue="passwordIssue" :username="username" @done="afterPasswordFixed" />
    <!-- 保存可能切断访问路径的配置后，确认不了时倒计时提示，超时服务端自动回滚 -->
    <ConfigConfirmDialog v-if="role === 'admin'" />
    <!-- 保存前提醒：修改会影响当前访问管理界面经过的转发 -->
    <AccessRiskDialog v-if="role === 'admin' && used.risk" />
    <!-- 删除或停用前的影响确认、恢复备份与回滚历史版本前的变更说明 -->
    <ImpactDialog v-if="role === 'admin' && used.impact" />
    <RestorePreview v-if="role === 'admin' && used.restore" />
    <!-- 对象日志：各模块对象的「更多 → 日志」共用，第一次打开时才加载 -->
    <ObjectLogDialog v-if="used.objectLogs" />
  </div>
</template>

<script setup lang="ts">
import Onboarding from '../components/Onboarding.vue'
import { objectLogs } from '../objectLogs'
import DemoBanner from '../components/DemoBanner.vue'
import UpdateBanner from '../components/UpdateBanner.vue'
import SponsorBanner from '../components/SponsorBanner.vue'
import SecurityBanner from '../components/SecurityBanner.vue'
import ConfigConfirmDialog from '../components/ConfigConfirmDialog.vue'
import { riskPrompt } from '../accessPath'
import { impactState } from '../composables/useImpactConfirm'
import { changePreview } from '../changePreview'
import HoldBanner from '../components/HoldBanner.vue'
import { loadConfirmStatus } from '../configConfirm'
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { BookOpen, Braces, ChevronDown, ChevronRight, Eye, KeyRound, LogOut, Menu, MonitorDown, PanelLeftClose, PanelLeftOpen, Search, Settings } from 'lucide-vue-next'
import { docsUrl } from '../docsUrl'
import { api } from '../api'
import { bannerLevel, fixTarget, SEC_SNOOZE_KEY, SEC_SNOOZE_MS, snoozeKey } from '../security'
import { confirmSecurityAck, loadSecurity, securityStatus as secStatus } from '../composables/useSecurity'
import SideNav from '../components/SideNav.vue'
import { isPaletteShortcut, pageKey, paletteOpen } from '../composables/usePalette'
import AppLogo from '../components/AppLogo.vue'
import ThemePicker from '../components/ThemePicker.vue'
import LocaleSwitcher from '../components/LocaleSwitcher.vue'
import { currentGuide, promptInstall, pwaState, type InstallGuide } from '../pwa'
import ReadonlyBanner from '../components/ReadonlyBanner.vue'
import { instanceName } from '../instanceName'
import { absentModules, disabledModules, fallbackPath, groupByPath, pathEnabled, sessionRole, sessionUser } from '../nav'
import { useIsMobile } from '../composables/useIsMobile'
import { useScrollLock } from '../composables/useScrollLock'
import { syncThemeFromServer } from '../composables/useTheme'

// 只在需要时才出现的对话框按需加载：代码不进外壳 chunk，第一次打开时才下载并挂载，之后保持挂载（保留关闭动画与内部状态）。
// 强制改密只在密码有问题时出现；其余由全局状态触发
const CommandPalette = defineAsyncComponent(() => import('../components/CommandPalette.vue'))
const InstallAppDialog = defineAsyncComponent(() => import('../components/InstallAppDialog.vue'))
const ForcePasswordDialog = defineAsyncComponent(() => import('../components/ForcePasswordDialog.vue'))
const AccessRiskDialog = defineAsyncComponent(() => import('../components/AccessRiskDialog.vue'))
const ImpactDialog = defineAsyncComponent(() => import('../components/ImpactDialog.vue'))
const RestorePreview = defineAsyncComponent(() => import('../components/RestorePreview.vue'))
const ObjectLogDialog = defineAsyncComponent(() => import('../components/ObjectLogDialog.vue'))
const used = reactive({ palette: false, install: false, risk: false, impact: false, restore: false, objectLogs: false })
// markUsed 在状态第一次变为打开时记下，对应对话框从此挂载
function markUsed(key: keyof typeof used, open: () => boolean) {
  watch(
    open,
    (v) => {
      if (v) {
        used[key] = true
      }
    },
    { immediate: true },
  )
}
markUsed('palette', () => paletteOpen.value)
// 命令面板里的 router.afterEach 负责记录最近访问、跳到登录页时清除本用户记录，
// 必须在会话一开始就挂载：首屏渲染完、浏览器空闲时提前挂载（对话框保持关闭），代码仍不进 Layout 块
onMounted(() => {
  const mount = () => {
    used.palette = true
  }
  if (typeof window.requestIdleCallback === 'function') {
    window.requestIdleCallback(mount, { timeout: 3000 })
  } else {
    window.setTimeout(mount, 1000)
  }
})
markUsed('risk', () => riskPrompt.visible)
markUsed('impact', () => impactState.visible)
markUsed('restore', () => changePreview.visible)
markUsed('objectLogs', () => objectLogs.visible)

const route = useRoute()
const { t, locale } = useI18n()
const router = useRouter()
const isMobile = useIsMobile()
const username = ref('')
const role = ref('admin')
// 主账号密码的问题：default 为仍在使用默认密码，weak 为强度不足；有问题时弹出无法关闭的修改对话框
const passwordIssue = ref<'' | 'default' | 'weak'>('')
// 加固提示的暂缓记录与当前时间（响应式，点击“暂缓”后立即隐藏）
const secSnooze = ref(localStorage.getItem(SEC_SNOOZE_KEY) ?? '')
const secNow = ref(Date.now())
const bannerKind = computed(() => bannerLevel(secStatus.value, { snooze: secSnooze.value, now: secNow.value }))

// 暂缓 7 天：出现新的待加固问题时记录失效，会重新提示
function snoozeBanner() {
  if (!secStatus.value) {
    return
  }
  // 当前时间与到期时间用同一个时刻计算，否则到期时间会因略晚于页面载入时刻而超出暂缓上限，被当作被篡改的记录
  const now = Date.now()
  const v = JSON.stringify({ key: snoozeKey(secStatus.value), until: now + SEC_SNOOZE_MS })
  localStorage.setItem(SEC_SNOOZE_KEY, v)
  secNow.value = now
  secSnooze.value = v
}

// 跳到设置页对应的位置去处理
function goFix(id: string) {
  const t = fixTarget(id)
  router.push({ path: '/settings', query: { tab: t.tab, focus: t.anchor } })
}
const drawer = ref(false)
const collapsed = ref(localStorage.getItem('gately-collapsed') === '1')
const group = computed(() => groupByPath(route.path))
// 用户菜单与语言、皮肤弹出层一致：打开期间页面不随滚轮滚动
const lockScroll = useScrollLock('.user-popper')

function toggleCollapse() {
  collapsed.value = !collapsed.value
  localStorage.setItem('gately-collapsed', collapsed.value ? '1' : '0')
}

// 切换页面时关闭移动端抽屉，并让新页面淡入
const pageEl = ref<HTMLElement>()
watch(
  () => route.path,
  () => {
    drawer.value = false
    replayPageEnter()
  },
)

// replayPageEnter 重新播放页面进入动画：去掉类名、强制一次重排再加回，动画结束后移除类名，
// 不留下 transform（否则页面里 position: fixed 的元素会以容器为参照）；系统要求减少动态效果时动画时长为 0
function replayPageEnter() {
  const el = pageEl.value
  if (!el) {
    return
  }
  el.classList.remove('is-entering')
  void el.offsetWidth
  el.classList.add('is-entering')
}
function onPageAnimEnd(e: AnimationEvent) {
  if (e.target === pageEl.value) {
    pageEl.value?.classList.remove('is-entering')
  }
}

// 安装为应用：浏览器能直接弹出安装确认时直接弹出，否则打开按平台说明的引导
const installOpen = ref(false)
markUsed('install', () => installOpen.value)
const installGuideMode = ref<InstallGuide>('menu')
async function installApp() {
  const guide = currentGuide()
  if (guide === 'prompt') {
    if (await promptInstall()) {
      ElMessage.success(t('pwa.installed'))
    }
    return
  }
  installGuideMode.value = guide
  installOpen.value = true
}

async function onCommand(cmd: string) {
  if (cmd === 'logout') {
    // 退出前二次确认，避免误触
    try {
      await ElMessageBox.confirm(t('layout.logoutConfirm'), t('layout.logoutTitle'), {
        type: 'warning',
        confirmButtonText: t('layout.logoutOk'),
        cancelButtonText: t('common.cancel'),
      })
    } catch {
      return
    }
    await api.post('/api/logout').catch(() => undefined)
    router.replace({ name: 'login' })
  } else if (cmd === 'password') {
    router.push({ path: '/settings', query: { tab: 'account' } })
  } else if (cmd === 'settings') {
    router.push('/settings')
  } else if (cmd === 'apidocs') {
    router.push('/api-docs')
  } else if (cmd === 'install') {
    await installApp()
  } else if (cmd === 'docs') {
    // 官网文档：当前页面有对应的模块文档时打开它，否则打开文档首页
    window.open(docsUrl(locale.value, '/docs/' + (pageDoc() || 'guide/quick-start')), '_blank', 'noopener')
  }
}

// 从手机抽屉里的搜索框打开命令面板：先收起抽屉，避免两层遮罩叠在一起
function openPaletteFromDrawer() {
  drawer.value = false
  paletteOpen.value = true
}

// Ctrl/⌘+K 打开或关闭命令面板；焦点在 Web 终端里时只响应 ⌘K（Ctrl+K 留给 Shell）
function onGlobalKeydown(e: KeyboardEvent) {
  const inTerminal = e.target instanceof Element && !!e.target.closest('.xterm')
  if (!isPaletteShortcut(e, inTerminal)) {
    return
  }
  e.preventDefault()
  paletteOpen.value = !paletteOpen.value
}
onMounted(() => window.addEventListener('keydown', onGlobalKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onGlobalKeydown))

// skipToContent 把焦点移到正文（hash 路由下不能用锚点跳转）
const mainEl = ref<HTMLElement>()
function skipToContent() {
  mainEl.value?.focus()
  mainEl.value?.scrollIntoView()
}

// pageDoc 返回当前页面对应的文档路径（读取页头上的文档链接），没有时为空
function pageDoc(): string {
  const a = document.querySelector<HTMLAnchorElement>('.page-head-doc')
  const m = a?.href.match(/\/docs\/(.+)$/)
  return m ? m[1] : ''
}

// 顶部提醒区（默认密码、版本更新）高度变化时写入 CSS 变量；margin 由 flow-root 包含在内
const bannersEl = ref<HTMLElement>()
let bannersObserver: ResizeObserver | undefined
onMounted(() => {
  if (!bannersEl.value || typeof ResizeObserver === 'undefined') {
    return
  }
  bannersObserver = new ResizeObserver(() => {
    document.documentElement.style.setProperty('--g-banners-h', `${bannersEl.value?.offsetHeight ?? 0}px`)
  })
  bannersObserver.observe(bannersEl.value)
})
// 外壳存在期间页面滚动条固定留位（见 style.css「滚动条」），登录页等没有外壳的页面不留
onMounted(() => document.documentElement.classList.add('g-shell'))
onBeforeUnmount(() => document.documentElement.classList.remove('g-shell'))
onBeforeUnmount(() => {
  bannersObserver?.disconnect()
  document.documentElement.style.removeProperty('--g-banners-h')
})

// 读取会话信息；强制修改密码完成后也会再调用，刷新密码状态
async function loadSession() {
  const s = await api.get<{ username: string; role?: string; disabledModules?: string[]; absentModules?: string[]; passwordIssue?: '' | 'default' | 'weak'; serverName?: string }>('/api/session')
  username.value = s.username
  role.value = s.role ?? 'admin'
  sessionRole.value = role.value
  sessionUser.value = s.username
  instanceName.value = s.serverName ?? ''
  passwordIssue.value = s.passwordIssue ?? ''
  disabledModules.value = s.disabledModules ?? []
  absentModules.value = s.absentModules ?? []
  return s
}

// 密码已改好并重新登录：刷新会话与安全评分，随后引导提示（如首次引导）照常出现
async function afterPasswordFixed() {
  await loadSession()
  loadSecurity()
}

onMounted(async () => {
  await loadSession()
  // 主题偏好保存在服务端，其它设备改过的主题在这里同步过来
  syncThemeFromServer()
  if (role.value === 'admin') {
    loadSecurity()
    // 待确认的配置变更：重启后自动确认、提示别处留下的变更或刚发生的回滚
    loadConfirmStatus()
    // 第三方登录、飞牛桌面入口等整页跳转进入时后端拿不到界面语言，这里上报一次；语言没变时后端不写文件
    api.put('/api/account/ui-language', { language: locale.value }).catch(() => undefined)
  }
  // 直接通过链接打开了已关闭模块的页面时，加载模块状态后再换到汇总页里可见的标签或总览
  if (!pathEnabled(route.path)) {
    router.replace(fallbackPath(route.path))
  }
})
</script>

<style scoped>
.layout {
  --aside-w: 228px;
  display: flex;
  min-height: 100%;
}
.layout.collapsed {
  --aside-w: 68px;
}
.aside {
  position: fixed;
  inset: 0 auto 0 0;
  width: var(--aside-w);
  border-right: 1px solid var(--g-border);
  background: var(--g-sidebar-bg);
  transition: width var(--g-dur) var(--g-ease);
  z-index: 20;
  display: flex;
  flex-direction: column;
}
.aside > :first-child {
  flex: 1;
  min-height: 0;
}
.collapse-btn {
  height: 44px;
  border: none;
  border-top: 1px solid var(--g-border);
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}
.collapse-btn:hover {
  color: var(--g-text-primary);
  background: var(--g-hover-bg);
}
.collapse-btn:focus-visible,
.icon-btn:focus-visible,
.user-btn:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
.main {
  flex: 1;
  min-width: 0;
  margin-left: var(--aside-w);
  transition: margin-left var(--g-dur) var(--g-ease);
  display: flex;
  flex-direction: column;
}
.header {
  position: sticky;
  top: 0;
  z-index: 10;
  height: var(--g-header-h);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-5);
  padding: 0 var(--g-space-7);
  border-bottom: 1px solid var(--g-border);
  background: var(--g-header-bg);
  backdrop-filter: saturate(180%) blur(10px);
  -webkit-backdrop-filter: saturate(180%) blur(10px);
}
.header-left,
.header-right {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  min-width: 0;
}
/* 右侧按钮不压缩，空间不足时由左侧页面名省略显示 */
.header-right {
  flex-shrink: 0;
}
.crumb {
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}
.crumb-sep {
  color: var(--el-text-color-placeholder);
  flex-shrink: 0;
}
.header-title {
  font-weight: 600;
  font-size: var(--g-fs-base);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.icon-btn {
  width: 40px;
  height: 40px;
  border-radius: var(--g-radius-sm);
  border: none;
  background: transparent;
  color: var(--el-text-color-regular);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color var(--g-dur-fast) var(--g-ease), color var(--g-dur-fast) var(--g-ease);
}
.icon-btn:hover {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-primary);
}
.user-btn {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-3);
  height: 40px;
  padding: 0 var(--g-space-3) 0 var(--g-space-1);
  border-radius: var(--g-radius-pill);
  border: 1px solid var(--g-border);
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
  cursor: pointer;
  font-size: var(--g-fs-md);
  transition: border-color var(--g-dur-fast) var(--g-ease), background-color var(--g-dur-fast) var(--g-ease);
}
.user-btn:hover {
  border-color: var(--el-border-color);
  background: var(--g-hover-bg);
}
.avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--el-color-primary);
  color: var(--g-on-primary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: var(--g-fs-md);
}
.user-name {
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.skip-link {
  position: fixed;
  top: 8px;
  left: 8px;
  z-index: 3000;
  padding: var(--g-space-3) var(--g-space-5);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-base);
  color: var(--g-on-primary);
  background: var(--el-color-primary);
  text-decoration: none;
  transform: translateY(-200%);
}
.skip-link:focus {
  transform: none;
  outline: 2px solid var(--el-color-primary-dark-2);
  outline-offset: 2px;
}
.content:focus {
  outline: none;
}
.content {
  flex: 1;
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
  padding: var(--g-content-pt) var(--g-content-px) var(--g-content-pb);
  min-width: 0;
}
.top-banners {
  display: flow-root;
}
/* 页面进入动画：短距离上移淡入，结束后移除类名；减少动态效果时由全局规则把时长压到接近 0 */
.page-view.is-entering {
  animation: g-page-in var(--g-dur) var(--g-ease);
}
@keyframes g-page-in {
  from {
    opacity: 0;
    transform: translateY(var(--g-space-1));
  }
  to {
    opacity: 1;
    transform: none;
  }
}
@media (max-width: 767.98px) {
  .main {
    margin-left: 0;
  }
  .header {
    padding: 0 var(--g-space-3) 0 var(--g-space-1);
  }
}
</style>

<style>
.nav-drawer .el-drawer__body {
  padding: 0;
}
</style>
