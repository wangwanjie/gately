// 设置页共享状态：全局设置表单、保存/撤销、系统信息。由 Settings.vue 创建并 provide，
// 各页签组件 inject 使用，保证一个保存栏覆盖所有页签的修改。
import { computed, inject, provide, ref, type InjectionKey } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { api, type SystemInfo, type SystemSettings } from '../../api'
import { changedKeys, dirtySections, editableSettings, mergeChanged, normalizedLogin } from '../../settingsForm'
import { confirmState } from '../../configConfirm'
import { confirmModulesOff, newlyDisabled } from '../../impactConfirm'
import { loadSecurity } from '../../composables/useSecurity'
import { navByModule } from '../../nav'

export function createSettingsStore() {
  const { t } = useI18n()
  const form = ref<SystemSettings>()
  // saved 为最近一次从服务端读到（或保存成功）的设置快照
  const saved = ref<SystemSettings>()
  const saving = ref(false)
  const info = ref<SystemInfo>()

  const changed = computed(() => (form.value && saved.value ? changedKeys(saved.value, form.value) : []))
  const dirty = computed(() => changed.value.length > 0)
  // 有未保存修改的分区锚点（sec-*）
  const dirtyIds = computed(() => new Set(dirtySections(changed.value)))

  // 第三方登录设置（模板中仅在表单加载后渲染）
  const login = computed(() => form.value?.thirdLogin ?? normalizedLogin())

  function applySettings(s: SystemSettings) {
    form.value = editableSettings(s)
    saved.value = JSON.parse(JSON.stringify(form.value))
  }

  async function loadSettings() {
    applySettings(await api.get<SystemSettings>('/api/system/settings'))
  }

  async function loadInfo() {
    try {
      info.value = await api.get<SystemInfo>('/api/system/info')
    } catch {
      // 忽略，相关提示显示为“-”
    }
  }

  // 模块显示名：有导航项的用导航名称（与侧边栏一致），其余用后端名称
  function moduleLabel(id: string): string {
    const nav = navByModule(id)
    return nav ? t(nav.titleKey) : (form.value?.modules?.find((m) => m.id === id)?.title ?? id)
  }

  async function save() {
    if (!form.value || !saved.value) {
      return
    }
    // 新停用的模块会在重启后停止服务，先说明影响并确认
    const off = newlyDisabled(saved.value.disabledModules ?? [], form.value.disabledModules ?? [])
    if (!(await confirmModulesOff(off.map(moduleLabel), t('settings.modules.separator')))) {
      return
    }
    saving.value = true
    try {
      // 只把本页改过的字段写到服务端最新值上，避免覆盖其他页面期间保存的设置
      const latest = await api.get<SystemSettings>('/api/system/settings')
      const r = await api.put<SystemSettings>('/api/system/settings', mergeChanged(saved.value, form.value, latest))
      applySettings(r)
      // 确认开关与时限保存后立即用于之后的保存
      confirmState.enabled = (r.confirmTimeout ?? 0) >= 0
      confirmState.timeout = (r.confirmTimeout ?? 0) > 0 ? r.confirmTimeout : 90
      ElMessage.success(r.restartRequired ? t('settings.save.savedNeedRestart') : t('settings.save.saved'))
      loadInfo()
      // 安全入口、锁定策略等会影响安全评分
      loadSecurity()
    } catch (e) {
      ElMessage.error((e as Error).message)
    } finally {
      saving.value = false
    }
  }

  function reset() {
    if (saved.value) {
      form.value = { ...JSON.parse(JSON.stringify(saved.value)), restartRequired: form.value?.restartRequired ?? false }
    }
  }

  return { form, saved, saving, info, changed, dirty, dirtyIds, login, loadSettings, loadInfo, save, reset, moduleLabel }
}

export type SettingsStore = ReturnType<typeof createSettingsStore>

const key: InjectionKey<SettingsStore> = Symbol('settings')

export function provideSettingsStore(store: SettingsStore) {
  provide(key, store)
}

// useSettingsStore 在页签组件中取得设置页共享状态
export function useSettingsStore(): SettingsStore {
  const s = inject(key)
  if (!s) {
    throw new Error('settings store not provided')
  }
  return s
}
