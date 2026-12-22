// WebDAV、FTP、SMB 服务页共用的状态与读写：读取设置、保存、未保存修改检测、运行状态与共享用户摘要。
// 三个页面的表单字段不同，读写流程与状态判断一致，统一在这里维护。
import { computed, onMounted, ref, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { api } from '../api'
import type { FileUser } from '../components/FileUsers.vue'
import { useSharedFileUsers } from './useSharedFileUsers'
import { useLeaveGuard } from './useLeaveGuard'
import { serviceState, type FileServiceKind } from '../fileService'

// BaseSettings 是三个服务共有的字段
export interface BaseFileSettings {
  enable: boolean
  listenIp: string
  port: number
  users: FileUser[]
  // sharedUsers 为 true 时文件服务共享用户也可登录本服务
  sharedUsers: boolean
}

interface Reply<S> {
  settings: S & { users: FileUser[] | null }
  running: boolean
  error: string
  // supported 只有 SMB 返回：当前平台不支持时为 false
  supported?: boolean
}

export function useFileService<S extends BaseFileSettings>(kind: FileServiceKind, onLoaded?: (s: S) => void) {
  const { t } = useI18n()
  const base = `/api/${kind}/settings`
  // 文件服务共享用户：WebDAV、FTP、SMB 共用同一份列表，在共享用户页面维护，服务页只显示摘要
  const shared = useSharedFileUsers()
  const settings = ref<S>() as Ref<S | undefined>
  // saved 为已保存设置的快照：状态徽标、连接地址以它为准，不随表单中未保存的修改变化
  const saved = ref<S>() as Ref<S | undefined>
  const running = ref(false)
  const error = ref('')
  const supported = ref(true)
  const saving = ref(false)
  const loadError = ref('')
  const loading = ref(true)

  const dirty = computed(() => !!settings.value && !!saved.value && JSON.stringify(settings.value) !== JSON.stringify(saved.value))
  useLeaveGuard(() => dirty.value)

  const status = computed(() => {
    const st = serviceState(!!saved.value?.enable, error.value, running.value)
    return { type: st.type, text: st.key === 'running' ? t('common.running') : t(`${kind}.${st.key}`), title: st.type === 'error' ? error.value : undefined }
  })

  async function load() {
    try {
      const r = await api.get<Reply<S>>(base)
      const s = { ...r.settings, users: r.settings.users ?? [], sharedUsers: !!r.settings.sharedUsers } as S
      settings.value = s
      saved.value = JSON.parse(JSON.stringify(s))
      running.value = r.running
      error.value = r.error
      supported.value = r.supported ?? true
      loadError.value = ''
      onLoaded?.(s)
    } catch (e) {
      loadError.value = (e as Error).message
    } finally {
      loading.value = false
    }
  }

  async function reload() {
    await Promise.all([load(), shared.load().catch(() => undefined)])
  }

  async function save() {
    if (!settings.value) {
      return
    }
    saving.value = true
    try {
      const r = await api.put<{ running: boolean; error: string }>(base, settings.value)
      running.value = r.running
      error.value = r.error
      ElMessage.success(t('common.saved'))
      await reload()
    } catch (e) {
      ElMessage.error((e as Error).message)
    } finally {
      saving.value = false
    }
  }

  function reset() {
    if (saved.value) {
      settings.value = JSON.parse(JSON.stringify(saved.value))
    }
  }

  onMounted(reload)

  return { shared, settings, saved, running, error, supported, saving, loading, loadError, dirty, status, load, reload, save, reset }
}
