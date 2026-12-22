<template>
  <div class="g-card conn-card">
    <div class="g-card-head">
      <div class="g-card-title"><Cable :size="16" />{{ t('termConn.list.title') }} <span class="meta">{{ t('termConn.list.count', { count: conns.length }) }}</span></div>
      <div class="head-ops">
        <CompactToggle v-model="compact" size="small" />
        <ListTools :gl="gl" size="small" />
      </div>
    </div>
    <GroupedList :gl="gl" flush :compact="compact" :empty-text="t('termConn.list.empty')" :empty-image-size="60" class="list">
      <template #item="{ it, item: c, sorting, bind }">
        <div
          v-bind="bind"
          class="conn"
          :class="{ disabled: !c.enable, open: openCount(c.key) > 0, current: c.key === activeKey }"
          :aria-current="c.key === activeKey ? 'true' : undefined"
          :title="fullTip(c)"
          @click="onTap(c)"
          @dblclick="onDblClick(c)"
        >
          <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
          <div class="conn-icon" :class="c.type"><component :is="iconOf(c)" :size="18" /></div>
          <div class="conn-main">
            <!-- 第一行：名称（同前缀时保留可区分的尾段）与本页打开的标签数 -->
            <div class="conn-name">
              <DistinctName class="name" :name="c.name" :others="names" />
              <span v-if="openCount(c.key)" class="open-dot" :title="t('termConn.list.openTabs', { count: openCount(c.key) })" :aria-label="t('termConn.list.openTabs', { count: openCount(c.key) })">{{ openCount(c.key) }}</span>
              <el-tag v-if="!c.enable" class="tag-off" size="small" type="info">{{ t('termConn.list.disabledTag') }}</el-tag>
            </div>
            <!-- 第二行：协议、用户与地址；第三行：备注 -->
            <div class="conn-addr"><span class="proto">{{ protoText(c) }}</span><span class="mono addr">{{ connAddr(c) }}</span></div>
            <div v-if="c.remark" class="conn-remark">{{ c.remark }}</div>
          </div>
          <div class="conn-ops" @click.stop>
            <SortMoves v-if="sorting" :gl="gl" :it="it" />
            <template v-else>
              <el-button v-if="!isMobile" size="small" type="primary" plain :icon="Play" :disabled="!c.enable" @click="$emit('connect', c)"><span class="btn-text">{{ t('termConn.list.connect') }}</span></el-button>
              <el-dropdown trigger="click" @command="(cmd: string) => onCommand(c, cmd)">
                <el-button class="op" text :icon="Ellipsis" :loading="!!loadingKey && loadingKey === c.key" :aria-label="t('termConn.list.more')" />
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="edit" :icon="Pencil">{{ t('termConn.list.edit') }}</el-dropdown-item>
                    <el-dropdown-item command="duplicate" :icon="Copy">{{ t('termConn.list.duplicate') }}</el-dropdown-item>
                    <el-dropdown-item v-if="c.type !== 'telnet'" command="sftp" :icon="FolderOpen">{{ t('termConn.list.sftp') }}</el-dropdown-item>
                    <el-dropdown-item v-if="c.type !== 'telnet'" command="quick" :icon="Star">{{ t('termConn.list.quick') }}</el-dropdown-item>
                    <el-dropdown-item v-if="c.type !== 'local'" command="test" :icon="Plug">{{ t('termConn.list.test') }}</el-dropdown-item>
                    <el-dropdown-item v-if="c.type === 'ssh'" command="resetkey" :icon="KeyRound">{{ t('termConn.list.resetKey') }}</el-dropdown-item>
                    <el-dropdown-item command="logs" :icon="ScrollText">{{ t('logx.object.menu') }}</el-dropdown-item>
                    <el-dropdown-item command="delete" :icon="Trash2" divided>{{ t('common.delete') }}</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </template>
          </div>
        </div>
      </template>
    </GroupedList>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Cable, Copy, Ellipsis, FolderOpen, KeyRound, Network, Pencil, Play, Plug, ScrollText, Server, Star, Terminal as TerminalIcon, Trash2,
} from 'lucide-vue-next'
import { objectTarget, openObjectLogs } from '../../objectLogs'
import { api } from '../../api'
import CompactToggle from '../CompactToggle.vue'
import GroupedList from '../GroupedList.vue'
import ListTools from '../ListTools.vue'
import SortCheck from '../SortCheck.vue'
import SortMoves from '../SortMoves.vue'
import { useGroupedList } from '../../composables/useGroupSort'
import { useCompactView } from '../../composables/useCompactView'
import { connAddr, typeLabel, type Conn } from './types'
import DistinctName from './DistinctName.vue'
import { isCancel, withAccess } from './security'

// loadingKey 为正在准备打开编辑框的连接，该连接的更多操作按钮显示加载中；activeKey 为当前活动标签所属的连接
const props = defineProps<{ conns: Conn[]; isMobile: boolean; openCounts: Record<string, number>; loadingKey?: string; activeKey?: string }>()
const emit = defineEmits<{
  connect: [c: Conn]
  edit: [c: Conn | null]
  // copy 以该连接为模板新建连接
  copy: [c: Conn]
  sftp: [c: Conn]
  quick: [c: Conn]
  reload: []
}>()

const { t } = useI18n()
const compact = useCompactView('terminal.connections')
// 连接列表的分组与排序；顺序与分组的修改不影响已打开的会话
const gl = useGroupedList<Conn>({
  storageKey: 'terminal.connections.groups',
  items: () => props.conns,
  base: '/api/webterminal/connections',
  reload: async () => emit('reload'),
  matches: (c, q) => [c.name, c.group ?? '', c.remark, connAddr(c)].join('\n').toLowerCase().includes(q),
})

function iconOf(c: Conn) {
  if (c.type === 'local') {
    return TerminalIcon
  }
  return c.type === 'telnet' ? Network : Server
}

// names 为全部连接名称，用来判断同前缀名称需要保留的尾段
const names = computed(() => props.conns.map((c) => c.name))

// protoText 为协议的紧凑文字（SSH、Telnet、本机）
function protoText(c: Conn): string {
  return typeLabel[c.type] ?? c.type
}

// fullTip 为悬停提示：完整名称、地址与备注，名称被截断时也能看到全貌
function fullTip(c: Conn): string {
  return [c.name, `${protoText(c)} · ${connAddr(c)}`, c.remark].filter(Boolean).join('\n')
}

function openCount(key: string): number {
  return props.openCounts[key] ?? 0
}

// 点击卡片即连接（选择条目时不触发）
function onTap(c: Conn) {
  if (gl.selecting.value || !c.enable) {
    return
  }
  if (props.isMobile) {
    emit('connect', c)
  }
}

// 桌面端双击卡片连接
function onDblClick(c: Conn) {
  if (gl.selecting.value || !c.enable || props.isMobile) {
    return
  }
  emit('connect', c)
}

// 复制连接：交给页面以该连接为模板打开编辑框，脱敏的密码与私钥保持占位符，保存时由后端沿用模板的值
function duplicate(c: Conn) {
  emit('copy', c)
}

async function onCommand(c: Conn, cmd: string) {
  try {
    if (cmd === 'edit') {
      emit('edit', c)
    } else if (cmd === 'duplicate') {
      duplicate(c)
    } else if (cmd === 'sftp') {
      emit('sftp', c)
    } else if (cmd === 'quick') {
      emit('quick', c)
    } else if (cmd === 'logs') {
      // 打开这个连接的对象日志（按连接 key 精确匹配，旧日志按名称关联）
      openObjectLogs(objectTarget('webterminal', c))
    } else if (cmd === 'test') {
      const loading = ElMessage({ message: t('termConn.list.testing'), duration: 0, type: 'info' })
      try {
        // 测试会用已保存的密码登录，需先通过门禁（协议与二次验证）
        const r = await withAccess(() => api.post<{ message?: string } | null>(`/api/webterminal/connections/${encodeURIComponent(c.key)}/test`))
        ElMessage.success(r?.message || t('termConn.list.testOk', { name: c.name }))
      } finally {
        loading.close()
      }
    } else if (cmd === 'resetkey') {
      await ElMessageBox.confirm(t('termConn.list.resetConfirm'), t('termConn.list.resetTitle', { name: c.name }), { type: 'warning' })
      await api.del(`/api/webterminal/connections/${encodeURIComponent(c.key)}/hostkey`)
      ElMessage.success(t('termConn.list.resetDone'))
      emit('reload')
    } else if (cmd === 'delete') {
      await ElMessageBox.confirm(t('termConn.list.deleteConfirm', { name: c.name }), t('termConn.list.confirmTitle'), { type: 'warning' })
      await api.del(`/api/webterminal/connections/${encodeURIComponent(c.key)}`)
      emit('reload')
    }
  } catch (e) {
    if (e !== 'cancel' && e !== 'close' && !isCancel(e)) {
      ElMessage.error((e as Error).message)
    }
  }
}
</script>

<style scoped>
.conn-card {
  overflow: auto;
}
.head-ops {
  display: flex;
  gap: var(--g-space-2);
}
.conn {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  padding: var(--g-space-4) var(--g-space-5);
  border-bottom: 1px solid var(--g-border);
  cursor: default;
}
.list :deep(.gl-block:last-child .gl-item:last-child) {
  border-bottom: none;
}
.conn.disabled {
  opacity: 0.55;
}
/* 本页有打开标签的连接用浅色底，当前活动标签所属的连接再加左侧选中条 */
.conn.open {
  background: var(--el-color-primary-light-9);
}
.conn.current {
  box-shadow: inset 3px 0 0 var(--el-color-primary);
}
.conn-icon {
  width: 36px;
  height: 36px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  flex-shrink: 0;
}
.conn-icon.telnet {
  background: var(--el-color-warning-light-9);
  color: var(--el-color-warning);
}
.conn-icon.local {
  background: var(--el-color-info-light-9);
  color: var(--el-color-info);
}
.conn-main {
  flex: 1;
  min-width: 0;
}
.conn-name {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  min-width: 0;
  font-weight: 500;
}
.conn-name .name {
  flex: 0 1 auto;
}
.proto {
  margin-right: var(--g-space-2);
  color: var(--el-text-color-regular);
}
.conn-addr {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.conn-remark {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-placeholder);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.open-dot {
  flex-shrink: 0;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 9px;
  background: var(--el-color-success);
  color: #fff;
  font-size: var(--g-fs-xs);
  line-height: 18px;
  text-align: center;
}
.conn-ops {
  display: flex;
  gap: var(--g-space-0);
  align-items: center;
}
.op {
  padding: var(--g-space-3);
}
/* 紧凑视图：图标缩小，名称与地址同行，备注收进悬停提示（仅桌面宽度） */
@media (min-width: 768px) {
  .is-compact .conn {
    gap: var(--g-space-3);
    padding: var(--g-space-1) var(--g-space-4);
  }
  .is-compact .conn-icon {
    width: 26px;
    height: 26px;
    border-radius: 7px;
  }
  .is-compact .conn-icon :deep(svg) {
    width: 15px;
    height: 15px;
  }
  .is-compact .conn-main {
    display: flex;
    align-items: center;
    gap: var(--g-space-4);
  }
  .is-compact .conn-name {
    flex: 0 1 auto;
    min-width: 0;
    max-width: 60%;
    font-size: var(--g-fs-md);
  }
  /* 侧栏较窄：类型由图标颜色区分，标签和按钮文字收起，把空间留给名称与地址 */
  .is-compact .conn-name {
    flex: 1 1 0;
    max-width: none;
  }
  .is-compact .proto,
  .is-compact .tag-off,
  .is-compact .btn-text {
    display: none;
  }
  .is-compact .conn-ops :deep(.el-button--small) {
    padding: 5px var(--g-space-3);
  }
  .is-compact .conn-ops :deep(.el-button--small .el-icon) {
    margin-right: 0;
  }
  .is-compact .conn-addr {
    flex: 0 1 38%;
    min-width: 0;
    margin-top: 0;
    text-align: right;
  }
  .is-compact .conn-remark {
    display: none;
  }
}
@media (max-width: 767.98px) {
  .conn {
    padding: var(--g-space-5);
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
  }
  .conn:active {
    background: var(--el-fill-color-light);
  }
  .op {
    min-width: 40px;
    height: 40px;
    padding: 0;
  }
}
</style>
