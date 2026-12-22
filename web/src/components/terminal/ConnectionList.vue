<template>
  <div class="g-card conn-card">
    <div class="g-card-head">
      <div class="g-card-title"><Cable :size="16" />{{ t('termConn.list.title') }} <span class="meta">{{ t('termConn.list.count', { count: conns.length }) }}</span></div>
      <div class="head-ops">
        <CompactToggle v-model="compact" size="small" />
        <ListTools :gl="gl" size="small" />
      </div>
    </div>
    <!-- 搜索常驻：匹配名称、分组、备注与地址；上下键移动、回车打开、Esc 清空，输入法组词期间不处理 -->
    <div v-if="conns.length" class="search-row">
      <el-input
        ref="searchEl"
        v-model="gl.filterText.value"
        size="small"
        clearable
        :disabled="gl.sortMode.value"
        :prefix-icon="Search"
        :placeholder="t('termConn.list.searchPlaceholder')"
        :aria-label="t('termConn.list.searchPlaceholder')"
        @keydown="onSearchKey"
      />
      <el-button v-if="noMatch" link type="primary" size="small" @click="clearSearch">{{ t('termConn.list.clearSearch') }}</el-button>
    </div>
    <ListSkeleton v-if="loading && !conns.length" :rows="4" />
    <GroupedList v-else :gl="gl" flush :compact="compact" :error="error" :empty-text="t('termConn.list.empty')" :empty-image-size="60" class="list" @retry="$emit('reload')">
      <template #item="{ it, item: c, sorting, bind }">
        <div
          v-bind="bind"
          class="conn"
          :class="{ disabled: !c.enable, open: openCount(c.key) > 0, current: c.key === activeKey, kbd: c.key === kbdKey, ro: readonly }"
          :data-key="c.key"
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
          <!-- 只读账号不能连接或修改连接：不显示连接按钮与操作菜单 -->
          <div v-if="!readonly" class="conn-ops" @click.stop>
            <SortMoves v-if="sorting" :gl="gl" :it="it" />
            <template v-else>
              <el-button v-if="!isMobile" size="small" type="primary" plain :icon="Play" :disabled="!c.enable" @click="$emit('connect', c)"><span class="btn-text">{{ t('termConn.list.connect') }}</span></el-button>
              <el-dropdown trigger="click" @command="(cmd: string) => onCommand(c, cmd)">
                <el-button class="op" text :icon="Ellipsis" :loading="!!loadingKey && loadingKey === c.key" :aria-label="t('termConn.list.more')" />
                <template #dropdown>
                  <el-dropdown-menu>
                    <!-- 回到已开：本页已有该连接的标签时切过去，否则继续服务端仍保留的会话；原连接按钮继续新建 -->
                    <el-dropdown-item v-if="resumable(c.key)" command="resume" :icon="Undo2">{{ t('termConn.list.resume') }}</el-dropdown-item>
                    <el-dropdown-item command="edit" :icon="Pencil" :divided="resumable(c.key)">{{ t('termConn.list.edit') }}</el-dropdown-item>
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
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Cable, Copy, Ellipsis, FolderOpen, KeyRound, Network, Pencil, Play, Plug, ScrollText, Search, Server, Star, Terminal as TerminalIcon, Trash2, Undo2,
} from 'lucide-vue-next'
import { objectTarget, openObjectLogs } from '../../objectLogs'
import { api } from '../../api'
import CompactToggle from '../CompactToggle.vue'
import GroupedList from '../GroupedList.vue'
import ListTools from '../ListTools.vue'
import ListSkeleton from '../ListSkeleton.vue'
import SortCheck from '../SortCheck.vue'
import SortMoves from '../SortMoves.vue'
import { useGroupedList } from '../../composables/useGroupSort'
import { useCompactView } from '../../composables/useCompactView'
import { connAddr, typeLabel, type Conn } from './types'
import DistinctName from './DistinctName.vue'
import { matchTab } from './termIdentity'
import { isCancel, withAccess } from './security'

// loadingKey 为正在准备打开编辑框的连接，该连接的更多操作按钮显示加载中；activeKey 为当前活动标签所属的连接；
// loading / error 为列表加载中与加载失败原因；liveKeys 为服务端仍有存活会话的连接；readonly 为只读账号（不能连接与修改）
const props = defineProps<{
  conns: Conn[]
  isMobile: boolean
  openCounts: Record<string, number>
  loadingKey?: string
  activeKey?: string
  loading?: boolean
  error?: string
  liveKeys?: string[]
  readonly?: boolean
}>()
const emit = defineEmits<{
  connect: [c: Conn]
  // resume 回到该连接已打开的标签或存活会话
  resume: [c: Conn]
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
  // 按空白分词，每个词都要命中名称、分组、备注或地址之一（如「广州 03」）
  matches: (c, q) => matchTab(q, [c.name, c.group ?? '', c.remark, connAddr(c)]),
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

// resumable 判断连接是否有可回到的标签或会话
function resumable(key: string): boolean {
  return openCount(key) > 0 || !!props.liveKeys?.includes(key)
}

// ---- 搜索与键盘操作 ----
const searchEl = ref<{ focus: () => void }>()
// kbdKey 为键盘上下选中的连接，回车打开
const kbdKey = ref('')
// visibleConns 为当前筛选后显示的连接（折叠分组里的不算）
const visibleConns = computed(() => gl.items.value.filter((x) => x.kind === 'item').map((x) => (x as { item: Conn }).item))
const noMatch = computed(() => !!gl.filterText.value.trim() && props.conns.length > 0 && visibleConns.value.length === 0)

// 关键词变化后高亮第一个匹配项，清空后取消高亮
watch(
  () => gl.filterText.value,
  (q) => {
    kbdKey.value = q.trim() ? (visibleConns.value[0]?.key ?? '') : ''
  },
)

function clearSearch() {
  gl.filterText.value = ''
  kbdKey.value = ''
}

function onSearchKey(e: Event) {
  const ev = e as KeyboardEvent
  // 输入法组词期间的方向键、回车和 Esc 属于输入法
  if (ev.isComposing || ev.keyCode === 229) {
    return
  }
  const list = visibleConns.value
  if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
    ev.preventDefault()
    if (!list.length) {
      return
    }
    const i = list.findIndex((c) => c.key === kbdKey.value)
    const step = ev.key === 'ArrowDown' ? 1 : -1
    const next = i < 0 ? (step > 0 ? 0 : list.length - 1) : (i + step + list.length) % list.length
    kbdKey.value = list[next].key
    nextTick(() => document.querySelector(`.conn[data-key="${CSS.escape(kbdKey.value)}"]`)?.scrollIntoView({ block: 'nearest' }))
  } else if (ev.key === 'Enter') {
    const c = list.find((x) => x.key === kbdKey.value) ?? (list.length === 1 ? list[0] : undefined)
    if (c && c.enable && !props.readonly) {
      ev.preventDefault()
      emit('connect', c)
    }
  } else if (ev.key === 'Escape') {
    if (gl.filterText.value) {
      ev.preventDefault()
      ev.stopPropagation()
      clearSearch()
    }
  }
}

// focusSearch 供页面在空工作区点「新建会话」时把焦点移到搜索框
function focusSearch() {
  searchEl.value?.focus()
}
defineExpose({ focusSearch })

// 点击卡片即连接（选择条目时与只读账号不触发）
function onTap(c: Conn) {
  if (gl.selecting.value || !c.enable || props.readonly) {
    return
  }
  if (props.isMobile) {
    emit('connect', c)
  }
}

// 桌面端双击卡片连接
function onDblClick(c: Conn) {
  if (gl.selecting.value || !c.enable || props.isMobile || props.readonly) {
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
    if (cmd === 'resume') {
      emit('resume', c)
    } else if (cmd === 'edit') {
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
/* 键盘上下选中的连接 */
.conn.kbd {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
.conn.ro {
  cursor: default;
}
.search-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  padding: 0 var(--g-space-5) var(--g-space-3);
}
.search-row .el-input {
  flex: 1;
  min-width: 0;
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
