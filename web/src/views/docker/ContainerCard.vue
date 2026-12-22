<template>
  <EntityCard :off="c.state !== 'running'" :compact="compact">
    <template #lead>
      <el-checkbox :model-value="selected" class="sel" @update:model-value="(v: unknown) => emit('select', c.id, !!v)" />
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
        <StatusBadge v-bind="containerBadge(c.state, c.status)" />
      </span>
    </template>
    <!-- 紧凑视图（桌面宽度）隐藏镜像一栏，把一行的空间留给端口映射；镜像在卡片视图与详情里仍可查看 -->
    <Field :label="t('docker.container.card.image')" mono class="f-image">
      {{ c.image }}
      <!-- 检查更新的结果徽标在标题右侧，不放在这里：紧凑视图下镜像一栏会被截断 -->
      <div v-if="flow && !!flow.error && (flow.state === 'failed' || flow.state === 'skipped')" class="upd">
        <div class="upd-err">{{ flow.error }}</div>
      </div>
    </Field>
    <Field :label="t('docker.container.card.ports')" mono>
      <div v-for="p in c.ports ?? []" :key="p">
        <a v-if="isTcpPort(p)" href="javascript:void(0)" class="port" @click.prevent="openPort(p)">{{ p }}</a>
        <span v-else>{{ p }}</span>
      </div>
      <span v-if="!(c.ports ?? []).length" class="muted">-</span>
    </Field>
    <template #actions>
      <!-- 行内放常用操作：启动/重启与日志；停止移入「更多」，避免误点 -->
      <el-button v-if="c.state !== 'running'" text type="primary" :icon="Play" class="btn" :loading="c.busy" @click="emit('command', c, 'start')">{{ t('common.start') }}</el-button>
      <el-button v-if="c.state === 'running'" text :icon="RotateCw" class="btn" @click="emit('command', c, 'restart')">{{ t('common.restart') }}</el-button>
      <el-button text :icon="ScrollText" class="btn" @click="emit('command', c, 'logs')">{{ t('docker.container.card.logs') }}</el-button>
      <el-dropdown trigger="click" @command="(cmd: string) => emit('command', c, cmd)">
        <el-button text :icon="Ellipsis" class="btn">{{ t('common.more') }}</el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item v-if="c.state === 'running'" command="term" :icon="SquareTerminal">{{ t('docker.container.card.terminal') }}</el-dropdown-item>
            <el-dropdown-item command="files" :icon="FolderOpen">{{ t('docker.container.card.files') }}</el-dropdown-item>
            <!-- 停止、暂停、强制停止是三个独立操作；自身容器的停止置灰并提示原因 -->
            <el-dropdown-item v-if="c.state === 'running'" command="stop" :icon="Square" divided :disabled="c.self" :title="c.self ? t('docker.container.card.selfHint') : ''">{{ t('common.stop') }}</el-dropdown-item>
            <el-dropdown-item v-if="c.state === 'running' && !c.self" command="pause" :icon="Pause">{{ t('docker.container.card.pause') }}</el-dropdown-item>
            <el-dropdown-item v-if="c.state === 'paused'" command="unpause" :icon="Play" divided>{{ t('docker.container.card.unpause') }}</el-dropdown-item>
            <el-dropdown-item v-if="(c.state === 'running' || c.state === 'paused') && !c.self" command="kill" :icon="Zap">{{ t('docker.container.card.kill') }}</el-dropdown-item>
            <el-dropdown-item command="edit" :icon="Pencil" divided :disabled="c.self" :title="c.self ? t('docker.container.card.selfRebuildHint') : ''">{{ t('common.edit') }}</el-dropdown-item>
            <el-dropdown-item command="rename" :icon="TextCursorInput">{{ t('docker.container.card.rename') }}</el-dropdown-item>
            <el-dropdown-item command="commit" :icon="GitCommitHorizontal">{{ t('docker.container.card.commit') }}</el-dropdown-item>
            <el-dropdown-item command="check" :icon="SearchCheck" divided>{{ t('docker.container.card.checkUpdate') }}</el-dropdown-item>
            <!-- 升级、编辑都会先停止旧容器，自身所在的容器只能在宿主机上更新 -->
            <el-dropdown-item v-if="c.update?.hasUpdate" command="upgrade" :icon="ArrowUpCircle">{{ t('docker.container.card.upgrade') }}</el-dropdown-item>
            <el-dropdown-item v-if="!c.self" command="delete" :icon="Trash2" divided>{{ t('common.delete') }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </template>
  </EntityCard>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowUpCircle, Ellipsis, FolderOpen, GitCommitHorizontal, Pause, Pencil, Play, RotateCw, ScrollText, SearchCheck, Square, SquareTerminal, TextCursorInput, Trash2, Zap } from 'lucide-vue-next'
import EntityCard from '../../components/EntityCard.vue'
import Field from '../../components/Field.vue'
import StatusBadge from '../../components/StatusBadge.vue'
import NameLink from './NameLink.vue'
import { containerBadge, isTcpPort, openPort } from './format'
import type { ContainerView } from './types'
import type { FlowItem } from './upgradeFlow'

const { t } = useI18n()

defineProps<{ c: ContainerView; selected: boolean; hideProject?: boolean; compact?: boolean; flow?: FlowItem }>()
const emit = defineEmits<{ command: [c: ContainerView, cmd: string]; select: [id: string, v: boolean] }>()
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
@media (min-width: 768px) {
  /* .is-compact 在 EntityCard 根节点上，Field 根节点同样带本组件的 scoped 标记 */
  .is-compact .f-image {
    display: none;
  }
}
@media (max-width: 767.98px) {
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
