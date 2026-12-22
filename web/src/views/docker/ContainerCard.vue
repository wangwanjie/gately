<template>
  <EntityCard :off="c.state !== 'running'" :compact="compact">
    <template #lead>
      <el-checkbox v-if="!readonly && selectable !== false" :model-value="selected" class="sel" :aria-label="c.name" @update:model-value="(v: unknown) => emit('select', c.id, !!v)" />
    </template>
    <template #title>
      <!-- 点击名称打开详情，替代原来操作栏里的「详情」按钮 -->
      <NameLink :text="c.name" :hint="t('common.details')" @open="emit('command', c, 'detail')" />
      <el-tag v-if="c.project && !hideProject" size="small" type="info">{{ c.project }}</el-tag>
    </template>
    <template #sub>{{ c.status }}</template>
    <template #status>
      <span class="stat">
        <!-- 升级流程与检查更新的状态放在标题右侧：紧凑视图下镜像一栏会被截断，这里始终可见 -->
        <template v-if="flow">
          <StatusBadge v-if="flow.state === 'pending'" type="pending" :text="t('dockerUpdate.pending')" />
          <StatusBadge v-else-if="flow.state === 'running'" type="running" :text="t('dockerUpdate.running')" />
          <StatusBadge v-else-if="flow.state === 'done'" type="ok" :text="t('dockerUpdate.done')" />
          <StatusBadge v-else-if="flow.state === 'skipped'" type="warn" :text="t('dockerUpdate.skipped')" :title="flow.error" />
          <StatusBadge v-else type="error" :text="t('dockerUpdate.failed')" :title="flow.error" />
        </template>
        <template v-else-if="c.update">
          <StatusBadge v-if="c.update.skipped" type="info" :text="t(`docker.container.card.skipped.${c.update.skipped}`)" :title="t(`docker.container.card.skippedHint.${c.update.skipped}`)" />
          <StatusBadge v-else-if="c.update.error" type="error" :text="t('docker.container.card.checkFailed')" :title="c.update.error" />
          <StatusBadge v-else-if="c.update.hasUpdate" type="warn" :text="t('docker.container.card.hasUpdate')" />
          <StatusBadge v-else type="ok" :text="t('docker.container.card.upToDate')" />
        </template>
        <!-- 非零退出码单独强调，便于从列表直接去查上次日志 -->
        <StatusBadge v-if="exitCode !== undefined && exitCode !== 0" type="error" :text="t('dockerUx.action.exitCode', { code: exitCode })" />
        <StatusBadge v-bind="containerBadge(c.state, c.status)" :title="unhealthy ? t('dockerUx.action.unhealthyHint') : undefined" />
      </span>
    </template>
    <!-- 紧凑视图（桌面宽度）隐藏镜像一栏，把一行的空间留给端口映射；镜像在卡片视图与详情里仍可查看 -->
    <Field :label="t('docker.container.card.image')" mono class="f-image">
      <span class="img" :title="c.image">{{ shortImage(c.image) }}</span>
      <!-- 检查更新的结果徽标在标题右侧，不放在这里：紧凑视图下镜像一栏会被截断 -->
      <div v-if="flow && !!flow.error && (flow.state === 'failed' || flow.state === 'skipped')" class="upd">
        <div class="upd-err">{{ flow.error }}</div>
      </div>
    </Field>
    <Field :label="t('docker.container.card.ports')" mono>
      <div v-for="p in showAllPorts ? c.ports ?? [] : ports.shown" :key="p">
        <a v-if="isTcpPort(p)" href="javascript:void(0)" class="port" @click.prevent="openPort(p)">{{ p }}</a>
        <span v-else>{{ p }}</span>
      </div>
      <button v-if="ports.more && !showAllPorts" type="button" class="more-ports" @click="showAllPorts = true">{{ t('dockerUx.list.morePorts', { count: ports.more }) }}</button>
      <span v-if="!(c.ports ?? []).length" class="muted">-</span>
    </Field>
    <template #actions>
      <!-- 行内动作与「更多」菜单都由状态矩阵（containerActions.ts）决定：运行中给日志、终端，已暂停给日志、恢复，
           已停止给启动、日志；重启、停止等变更动作在「更多」里，单击日志或名称不会触发任何写请求 -->
      <el-button v-for="a in actions.inline" :key="a.key" text :type="a.key === 'start' || a.key === 'unpause' ? 'primary' : undefined" :icon="ICONS[a.key]" class="btn" :data-action="a.key" :disabled="a.disabled" :title="hintText(a)" :loading="pending && (a.key === 'start' || a.key === 'unpause')" @click="emit('command', c, a.key)">{{ labelOf(a.key) }}</el-button>
      <el-dropdown v-if="actions.menu.length" trigger="click" @command="(cmd: string) => emit('command', c, cmd)">
        <el-button text :icon="Ellipsis" class="btn" data-action="more">{{ t('common.more') }}</el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item v-for="a in actions.menu" :key="a.key" :command="a.key" :icon="ICONS[a.key]" :divided="a.divided" :disabled="a.disabled" :title="hintText(a)">{{ labelOf(a.key) }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </template>
  </EntityCard>
</template>

<script setup lang="ts">
import { computed, ref, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowUpCircle, Ellipsis, FolderOpen, GitCommitHorizontal, Info, Pause, Pencil, Play, RotateCw, ScrollText, SearchCheck, Square, SquareTerminal, TextCursorInput, Trash2, Zap } from 'lucide-vue-next'
import EntityCard from '../../components/EntityCard.vue'
import Field from '../../components/Field.vue'
import StatusBadge from '../../components/StatusBadge.vue'
import NameLink from './NameLink.vue'
import { containerActions, exitCodeOf, type ActionItem, type ActionKey } from './containerActions'
import { containerBadge, isTcpPort, isUnhealthy, openPort } from './format'
import { foldPorts, shortImage } from './engineError'
import type { ContainerView } from './types'
import type { FlowItem } from './upgradeFlow'

const { t } = useI18n()

// readonly 为只读账号；online 为引擎可用；pending 为本行有提交中的请求；selectable 为 false 时不显示勾选框（手机未进入批量选择）
const props = defineProps<{ c: ContainerView; selected: boolean; hideProject?: boolean; compact?: boolean; flow?: FlowItem; readonly?: boolean; online?: boolean; pending?: boolean; selectable?: boolean }>()
const emit = defineEmits<{ command: [c: ContainerView, cmd: string]; select: [id: string, v: boolean] }>()

const actions = computed(() => containerActions(props.c, { readonly: !!props.readonly, online: props.online !== false, pending: !!props.pending }))
const exitCode = computed(() => (props.c.state === 'exited' ? exitCodeOf(props.c.status) : undefined))
const ports = computed(() => foldPorts(props.c.ports, 2))
const showAllPorts = ref(false)
const unhealthy = computed(() => props.c.state === 'running' && isUnhealthy(props.c.status))

const ICONS: Record<ActionKey, Component> = {
  logs: ScrollText,
  term: SquareTerminal,
  detail: Info,
  start: Play,
  unpause: Play,
  restart: RotateCw,
  stop: Square,
  pause: Pause,
  kill: Zap,
  files: FolderOpen,
  edit: Pencil,
  rename: TextCursorInput,
  commit: GitCommitHorizontal,
  check: SearchCheck,
  upgrade: ArrowUpCircle,
  delete: Trash2,
}

const LABELS: Record<ActionKey, string> = {
  logs: 'docker.container.card.logs',
  term: 'docker.container.card.terminal',
  detail: 'common.details',
  start: 'common.start',
  unpause: 'docker.container.card.unpause',
  restart: 'common.restart',
  stop: 'common.stop',
  pause: 'docker.container.card.pause',
  kill: 'docker.container.card.kill',
  files: 'docker.container.card.files',
  edit: 'common.edit',
  rename: 'docker.container.card.rename',
  commit: 'docker.container.card.commit',
  check: 'docker.container.card.checkUpdate',
  upgrade: 'docker.container.card.upgrade',
  delete: 'common.delete',
}

function labelOf(key: ActionKey): string {
  return t(LABELS[key])
}

// hintText 返回动作不可用的原因，作为悬停提示
function hintText(a: ActionItem): string {
  switch (a.hint) {
    case 'self':
      return t('docker.container.card.selfHint')
    case 'selfRebuild':
      return t('docker.container.card.selfRebuildHint')
    case 'busy':
      return t('dockerUx.action.hintBusy')
    case 'offline':
      return t('dockerUx.action.hintOffline')
    case 'pending':
      return t('dockerUx.action.hintPending')
    default:
      return ''
  }
}
</script>

<style scoped>
.sel {
  height: auto;
}
.upd {
  margin-top: var(--g-space-1);
}
.stat {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: var(--g-space-2);
}
.upd-err {
  margin-top: var(--g-space-1);
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  word-break: break-all;
}
.port {
  color: var(--g-text-primary);
  text-decoration: none;
}
.port:hover {
  text-decoration: underline;
}
.img {
  display: block;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.more-ports {
  padding: 0;
  border: none;
  background: none;
  font: inherit;
  font-size: var(--g-fs-sm);
  color: var(--g-text-primary);
  cursor: pointer;
}
.more-ports:focus-visible {
  outline: none;
  box-shadow: var(--g-focus-ring);
}
@media (min-width: 768px) {
  /* .is-compact 在 EntityCard 根节点上，Field 根节点同样带本组件的 scoped 标记 */
  .is-compact .f-image {
    display: none;
  }
  /* 卡片视图：镜像一栏占两列（宽屏三列），用足右侧空间 */
  .f-image {
    grid-column: span 2;
  }
}
@media (min-width: 1100px) {
  .f-image {
    grid-column: span 3;
  }
}
@media (max-width: 767.98px) {
  /* 手机上镜像列窄：省略后的引用允许折行，镜像名与标签始终可见 */
  .img {
    white-space: normal;
    word-break: break-all;
  }
  .btn {
    min-height: 40px;
    padding: 0 var(--g-space-3);
  }
  .sel {
    min-width: 28px;
    min-height: 40px;
  }
}
</style>
