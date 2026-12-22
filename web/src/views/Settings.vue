<template>
  <div class="settings-page">
    <PageHeader :title="t('settings.title')" :desc="t('settings.desc')" :icon="Settings2" />

    <div v-if="form?.restartRequired" class="restart-banner">
      <RotateCw :size="18" class="rb-icon" />
      <div class="rb-text">
        <div class="rb-title">{{ t('settings.restartBanner.title') }}</div>
        <div class="rb-desc">{{ t('settings.restartBanner.desc') }}</div>
      </div>
      <el-button type="warning" :icon="RotateCw" @click="confirmRestart">{{ t('settings.restartBanner.action') }}</el-button>
    </div>

    <el-tabs v-model="tab" class="settings-tabs">
      <el-tab-pane v-for="p in panes" :key="p.name" :name="p.name" lazy>
        <template #label>
          <span class="tab-label">
            <component :is="p.icon" :size="15" />{{ t(`settings.tabs.${p.name}`) }}
            <!-- 该页签有未保存的修改 -->
            <span v-if="tabDirty(p.name)" class="tab-dot" :aria-label="t('settings.anchors.dirty')" />
          </span>
        </template>
        <div class="settings-layout" :class="{ 'has-anchors': anchors[p.name].length >= 3 }">
          <SettingsAnchors v-if="anchors[p.name].length >= 3" class="settings-anchors" :items="anchors[p.name]" :label="t('settings.anchors.label')" :dirty-label="t('settings.anchors.dirty')" />
          <div class="settings-main">
            <AccountTab v-if="p.name === 'account'" @go="goFix" />
            <AccessTab v-else-if="p.name === 'access'" @path="(v: boolean) => (hasPath = v)" />
            <RuntimeTab v-else-if="p.name === 'runtime'" :active="tab === 'runtime'" @restart="confirmRestart" />
            <ModulesTab v-else-if="p.name === 'modules'" ref="modulesTab" />
            <BackupTab v-else-if="p.name === 'backup'" @restored="overlay?.start(t('settings.restore.progress'))" />
            <!-- API 令牌与接口文档是独立页面，这里固定一个入口 -->
            <div v-else id="sec-apitoken" class="g-card">
              <div class="g-card-head">
                <div class="g-card-title"><Code2 :size="16" />{{ t('settings.apiToken.title') }}</div>
              </div>
              <div class="g-card-body">
                <p class="desc token-moved">{{ t('settings.apiToken.desc') }}</p>
                <div class="token-links">
                  <router-link to="/api-tokens"><el-button type="primary" :icon="KeyRound">{{ t('settings.apiToken.manage') }}</el-button></router-link>
                  <router-link to="/api-docs"><el-button :icon="BookOpen">{{ t('settings.apiToken.docs') }}</el-button></router-link>
                </div>
              </div>
            </div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 全页统一的保存栏：一份全局设置，一次保存覆盖所有页签的修改；在不含设置项的页签上只在有未保存修改时出现 -->
    <SaveBar v-if="!readonly && form && (formTabs.includes(tab) || dirty)" :dirty="dirty" :saving="saving" @save="save" @reset="reset" />

    <RestartOverlay ref="overlay" />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArchiveRestore,
  Blocks,
  BookOpen,
  Code2,
  DoorClosed,
  DownloadCloud,
  Eye,
  Fingerprint,
  Gauge,
  Globe,
  HardDrive,
  Import,
  KeyRound,
  LockKeyhole,
  LogOut,
  Network,
  RotateCw,
  Route,
  Settings2,
  ShieldCheck,
  SlidersHorizontal,
  Smartphone,
  CalendarClock,
  UploadCloud,
  UserRound,
} from 'lucide-vue-next'
import { api } from '../api'
import PageHeader from '../components/PageHeader.vue'
import SaveBar from '../components/SaveBar.vue'
import RestartOverlay from '../components/RestartOverlay.vue'
import { useLeaveGuard } from '../composables/useLeaveGuard'
import { fixTarget } from '../security'
import { isReadonly as readonly, moduleEnabled } from '../nav'
import { confirmState } from '../configConfirm'
import { createSettingsStore, provideSettingsStore } from './settings/settingsStore'
import SettingsAnchors, { type AnchorItem } from './settings/SettingsAnchors.vue'
import AccountTab from './settings/AccountTab.vue'
import type ModulesTabType from './settings/ModulesTab.vue'
import './settings/settings.css'

// 默认页签随页面加载，其余页签首次切换时才加载（el-tab-pane 设了 lazy），首屏 chunk 更小
const AccessTab = defineAsyncComponent(() => import('./settings/AccessTab.vue'))
const RuntimeTab = defineAsyncComponent(() => import('./settings/RuntimeTab.vue'))
const ModulesTab = defineAsyncComponent(() => import('./settings/ModulesTab.vue'))
const BackupTab = defineAsyncComponent(() => import('./settings/BackupTab.vue'))

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const store = createSettingsStore()
provideSettingsStore(store)
const { form, saving, dirty, dirtyIds, save, reset, loadSettings, loadInfo } = store
// 有未保存的修改时，离开设置页、刷新或经全局搜索跳到其他设置项前确认，避免修改被静默丢弃
useLeaveGuard(() => dirty.value)

const panes = [
  { name: 'account', icon: UserRound },
  { name: 'access', icon: ShieldCheck },
  { name: 'runtime', icon: SlidersHorizontal },
  { name: 'modules', icon: Blocks },
  { name: 'backup', icon: ArchiveRestore },
  { name: 'api', icon: Code2 },
] as const
type PaneName = (typeof panes)[number]['name']
const tabs: string[] = panes.map((p) => p.name)
// 含全局设置表单项的页签：这些页签始终显示保存栏
const formTabs = ['account', 'access', 'runtime', 'modules']
const tab = ref(typeof route.query.tab === 'string' && tabs.includes(route.query.tab) ? route.query.tab : 'account')
const overlay = ref<InstanceType<typeof RestartOverlay>>()
const modulesTab = ref<InstanceType<typeof ModulesTabType>[] | InstanceType<typeof ModulesTabType>>()
const hasPath = ref(false)

// 每个页签的锚点导航项；卡片随数据加载才渲染时，对应项也只在加载后列出
const anchors = computed<Record<PaneName, AnchorItem[]>>(() => {
  const loaded = !!form.value
  const item = (id: string, label: string, icon: AnchorItem['icon']): AnchorItem => ({ id, label, icon, dirty: dirtyIds.value.has(id) })
  const mt = Array.isArray(modulesTab.value) ? modulesTab.value[0] : modulesTab.value
  return {
    account: [
      item('sec-score', t('security.center.title'), ShieldCheck),
      item('sec-account', t('settings.admin.title'), KeyRound),
      item('sec-twofactor', t('settings.totp.title'), Smartphone),
      item('sec-sessions', t('settings.sessions.title'), LogOut),
      item('sec-passkey', t('passkey.title'), Fingerprint),
      item('sec-readonly', t('users.title'), Eye),
      ...(loaded ? [item('sec-loginprotect', t('settings.loginProtect.title'), LockKeyhole), item('sec-thirdlogin', t('settings.thirdLogin.title'), KeyRound)] : []),
    ],
    access: [
      ...(hasPath.value ? [item('sec-accesspath', t('accessPath.cardTitle'), Route)] : []),
      ...(loaded ? [item('sec-listen', t('settings.listen.title'), Network), item('sec-restrict', t('settings.restrict.title'), DoorClosed)] : []),
    ],
    runtime: [
      ...(loaded ? [item('sec-network', t('settings.network.title'), Globe)] : []),
      item('sec-storage', t('settings.storageUsage.title'), HardDrive),
      ...(loaded ? [item('sec-runtime', t('settings.runtime.title'), Gauge)] : []),
      item('sec-restart', t('settings.restart.title'), RotateCw),
    ],
    modules: (mt?.groups ?? []).map((g) => ({ id: g.anchor, label: t(g.titleKey), dirty: false })),
    backup: [
      item('sec-import', t('settings.import.title'), Import),
      item('sec-backup', t('settings.backup.title'), DownloadCloud),
      item('sec-restore', t('settings.restore.title'), UploadCloud),
      ...(moduleEnabled('backup') ? [item('sec-backupschedule', t('backupSchedule.title'), CalendarClock)] : []),
    ],
    api: [],
  }
})

// tabDirty 判断页签内是否有未保存的分区
function tabDirty(name: string): boolean {
  if (name === 'modules') {
    return dirtyIds.value.has('sec-modules')
  }
  return (anchors.value[name as PaneName] ?? []).some((a) => a.dirty)
}

// “关于”已独立成页，兼容旧链接
if (route.query.tab === 'about') {
  router.replace('/about')
}
// 导出诊断包已移到「监控与诊断 › 诊断」，兼容旧链接
if (route.query.tab === 'diagnostics') {
  router.replace('/diagnostics/bundle')
}

// 标签页与地址栏同步，便于从用户菜单直接跳转
watch(tab, (v) => {
  router.replace({ query: { ...route.query, tab: v } })
})
// 已在设置页时再改地址栏的 ?tab=（如从用户菜单或其他页面的链接跳来），组件不会重新创建，需跟随切换
watch(
  () => route.query.tab,
  (q) => {
    if (typeof q === 'string' && tabs.includes(q) && q !== tab.value) {
      tab.value = q
    }
  },
)

// 安全评分的“去处理”：切换到对应页签，滚动到相关设置并短暂高亮
function goFix(id: string) {
  const target = fixTarget(id)
  focusAnchor(target.tab, target.anchor)
}

function focusAnchor(tabName: string, anchor: string) {
  tab.value = tabName
  // 页签内容在切换后才渲染，设置数据也可能还在加载（卡片带 v-if），每 150ms 重试一次，最多等约 3 秒
  let tries = 0
  const attempt = () => {
    const el = document.getElementById(anchor)
    if (!el) {
      if (++tries < 20) {
        setTimeout(attempt, 150)
      }
      return
    }
    el.scrollIntoView({ behavior: 'smooth', block: 'center' })
    el.classList.add('sec-flash')
    setTimeout(() => el.classList.remove('sec-flash'), 1800)
  }
  nextTick(() => {
    setTimeout(attempt, 120)
  })
}

async function confirmRestart() {
  try {
    await ElMessageBox.confirm(t('settings.restart.confirm'), t('settings.restart.button'), {
      type: 'warning',
      confirmButtonText: t('settings.restart.confirmButton'),
      cancelButtonText: t('common.cancel'),
    })
  } catch {
    return
  }
  try {
    await api.post('/api/system/restart')
    // 需要重启才生效的设置待确认时，新配置下连不上要等服务端超时回滚并再次重启
    overlay.value?.start(t('settings.restart.progress'), confirmState.enabled ? Math.max(120, confirmState.timeout + 90) * 1000 : 120000)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

onMounted(() => {
  loadInfo()
  loadSettings()
  // 顶部加固提示跳转时带有 focus 锚点：定位后移除参数，刷新页面不会重复滚动
  const focus = route.query.focus
  if (typeof focus === 'string' && focus.startsWith('sec-')) {
    focusAnchor(tab.value, focus)
    const { focus: _f, ...rest } = route.query
    router.replace({ query: rest })
  }
})
</script>
