<template>
  <!-- 继续会话：服务端仍保留、本页未打开的会话（最多 3 个），显示目标、备注、最近活动与其他客户端附着数。
       「继续」附着原会话，「新建会话」对同一连接开新会话，两者分开 -->
  <section class="cont" :aria-label="t('terminal.cont.title')">
    <div class="cont-head">
      <span class="cont-title"><History :size="16" />{{ t('terminal.cont.title') }}</span>
      <span class="meta">{{ t('terminal.cont.hint') }}</span>
    </div>
    <div v-for="s in sessions" :key="s.id" class="cont-item">
      <div class="cont-main">
        <div class="cont-name ellipsis">{{ s.connName || s.connKey }}</div>
        <div v-if="addrOf(s)" class="cont-addr mono ellipsis">{{ addrOf(s) }}</div>
        <div v-if="s.remark" class="cont-remark ellipsis">{{ s.remark }}</div>
        <div class="cont-meta">
          {{ t('terminal.cont.lastActive', { time: fmtTime(s.lastActive) }) }}
          <template v-if="s.attached > 0"> · {{ t('terminal.cont.attached', { count: s.attached }) }}</template>
        </div>
      </div>
      <div class="cont-ops">
        <el-button type="primary" size="small" :icon="Link2" @click="$emit('resume', s)">{{ t('terminal.cont.resume') }}</el-button>
        <el-button v-if="connOf(s)" size="small" :icon="Plus" @click="$emit('create', connOf(s)!)">{{ t('terminal.cont.create') }}</el-button>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { History, Link2, Plus } from 'lucide-vue-next'
import { connAddr, fmtTime, typeLabel, type Conn, type SessionInfo } from './types'

const props = defineProps<{ sessions: SessionInfo[]; conns: Conn[] }>()
defineEmits<{ resume: [s: SessionInfo]; create: [c: Conn] }>()
const { t } = useI18n()

function connOf(s: SessionInfo): Conn | undefined {
  return props.conns.find((c) => c.key === s.connKey && c.enable)
}

function addrOf(s: SessionInfo): string {
  const c = props.conns.find((x) => x.key === s.connKey)
  return c ? `${typeLabel[c.type] ?? c.type} · ${connAddr(c)}` : ''
}
</script>

<style scoped>
.cont {
  width: 100%;
  max-width: 560px;
  text-align: left;
}
.cont-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--g-space-3);
  flex-wrap: wrap;
  margin-bottom: var(--g-space-2);
}
.cont-title {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  font-weight: 600;
  color: var(--el-text-color-primary);
}
.cont-item {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  padding: var(--g-space-4);
  margin-top: var(--g-space-2);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
}
.cont-main {
  flex: 1;
  min-width: 0;
}
.cont-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
}
.cont-addr,
.cont-remark,
.cont-meta {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.cont-ops {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: var(--g-space-2);
}
.cont-ops .el-button + .el-button {
  margin-left: 0;
}
@media (max-width: 767.98px) {
  .cont {
    max-width: none;
  }
  .cont-item {
    flex-direction: column;
    align-items: stretch;
  }
  .cont-ops {
    justify-content: flex-start;
  }
}
</style>
