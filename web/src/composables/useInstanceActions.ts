import { useI18n } from 'vue-i18n'
import { CopyPlus, Eye, Pencil, RefreshCw, Trash2 } from 'lucide-vue-next'
import { isReadonly } from '../nav'
import type { RowAction } from '../components/RowActions.vue'
import { logAction, objectTarget } from '../objectLogs'

// 托管实例（Tailscale、NetBird、EasyTier、WireGuard）卡片的统一操作：重启、编辑、复制、日志、删除。
// 只读账号只保留「查看」与「日志」；手机上编辑为主操作，其余收进「更多」（由 RowActions 决定）。
export interface InstanceLike {
  key: string
  name: string
  enable: boolean
}

export interface InstanceActionHandlers<T> {
  // module 为模块 ID，用于打开实例的对象日志（/api/<module>/logs）
  module: string
  restart: (key: string) => unknown
  edit: (v: T, copy?: boolean) => unknown
  remove: (key: string) => unknown
  // confirmDelete 为删除确认文案
  confirmDelete: string
}

export function useInstanceActions<T extends InstanceLike>(h: InstanceActionHandlers<T>) {
  const { t } = useI18n()

  function actionsOf(v: T): RowAction[] {
    if (isReadonly.value) {
      return [{ key: 'view', label: t('viewState.view'), icon: Eye, primary: true, run: () => h.edit(v) }, logAction(() => objectTarget(h.module, v))]
    }
    return [
      { key: 'restart', label: t('common.restart'), icon: RefreshCw, disabled: !v.enable, run: () => h.restart(v.key) },
      { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => h.edit(v) },
      { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => h.edit(v, true) },
      logAction(() => objectTarget(h.module, v)),
      { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: h.confirmDelete, run: () => h.remove(v.key) },
    ]
  }

  return { actionsOf }
}
