<template>
  <!-- DDNS 任务编辑框「解析记录」页：逐行编辑记录（桌面为表格式网格，手机为卡片），新增、复制、删除、批量添加与排序 -->
  <div class="rec-editor">
    <div class="rec-edit-head">
      <span>{{ t('common.enable') }}</span><span>{{ t('ddns.host') }}</span><span>{{ t('ddns.zone') }}</span><span>{{ t('ddns.type') }}</span><span>{{ t('ddns.value') }}</span><span>TTL</span>
      <span>{{ t('common.remark') }}</span><span>{{ provider?.supportsLine ? t('ddns.line') : provider?.supportsProxied ? t('ddns.proxied') : '' }}</span><span />
    </div>
    <div v-for="(row, i) in records" :key="i" class="rec-edit">
      <div class="re-cell re-enable"><label class="re-label">{{ t('common.enable') }}</label><el-switch v-model="row.enable" size="small" /></div>
      <div class="re-cell"><label class="re-label">{{ t('ddns.host') }}</label><el-input v-model="row.sub" size="small" placeholder="@" /></div>
      <div class="re-cell" :class="{ 'is-error-cell': zoneErrors.has(i) }">
        <label class="re-label">{{ t('ddns.zone') }}</label>
        <el-input v-model="row.zone" size="small" placeholder="example.com" :aria-invalid="zoneErrors.has(i) || undefined" @input="zoneErrors.delete(i)" />
      </div>
      <div class="re-cell">
        <label class="re-label">{{ t('ddns.type') }}</label>
        <el-select v-model="row.type" size="small" @change="row.value = valueForType(row.type, row.value)">
          <el-option v-for="ty in RECORD_TYPES" :key="ty" :label="ty" :value="ty" />
        </el-select>
      </div>
      <div class="re-cell"><label class="re-label">{{ t('ddns.value') }}</label><el-input v-model="row.value" size="small" class="mono" /></div>
      <div class="re-cell"><label class="re-label">TTL</label><el-input-number v-model="row.ttl" size="small" :min="0" :controls="false" class="re-ttl" /></div>
      <div class="re-cell">
        <label class="re-label">{{ t('common.remark') }}</label>
        <el-input v-model="row.remark" size="small" :maxlength="100" :placeholder="taskRemark || t('ddns.remarkPlaceholder')" />
      </div>
      <div class="re-cell">
        <template v-if="provider?.supportsLine">
          <label class="re-label">{{ t('ddns.line') }}</label>
          <el-input v-model="row.line" size="small" :placeholder="t('ddns.default')" />
        </template>
        <!-- 逐条设置代理状态（Cloudflare）：跟随任务 / 代理 / 仅 DNS；TXT 等不能代理的类型禁用 -->
        <template v-else-if="provider?.supportsProxied">
          <label class="re-label">{{ t('ddns.proxied') }}</label>
          <el-select
            :model-value="proxyMode(row)"
            size="small"
            :empty-values="[null, undefined]"
            :disabled="!proxiable(row.type)"
            data-test="ddns-rec-proxied"
            @update:model-value="(v: string) => applyProxyMode(row, v)"
          >
            <el-option value="" :label="t('ddns.proxiedFollow')" />
            <el-option value="on" :label="t('ddns.proxiedOn')" />
            <el-option value="off" :label="t('ddns.proxiedOff')" />
          </el-select>
        </template>
      </div>
      <div class="re-cell re-del">
        <el-button text size="small" :icon="CopyPlus" :aria-label="t('ddns.copyRecord')" :title="t('ddns.copyRecord')" @click="copyRecord(i)" />
        <el-button text type="danger" size="small" :icon="Trash2" :aria-label="t('ddns.deleteRecord')" @click="removeRow(i)" />
      </div>
    </div>
    <EmptyState v-if="!records.length" size="sm" :description="t('ddns.noRecordsYet')" />
    <div class="records-ops">
      <el-button size="small" :icon="Plus" @click="emit('add', 'A')">{{ t('ddns.addV4') }}</el-button>
      <el-button size="small" :icon="Plus" @click="emit('add', 'AAAA')">{{ t('ddns.addV6') }}</el-button>
      <el-button size="small" :icon="ListPlus" data-test="ddns-batch-open" @click="emit('batch')">{{ t('ddns.batchAdd') }}</el-button>
      <el-button v-if="records.length > 1" size="small" :icon="ArrowUpDown" @click="emit('sort')">{{ t('ddns.sortRecords') }}</el-button>
    </div>
    <div v-if="records.length" class="form-help">
      {{ provider?.supportsRemark ? t('ddns.remarkHelp') : t('ddns.remarkLocalOnly') }}
    </div>
    <div v-if="records.length && provider?.supportsProxied" class="form-help">{{ t('ddns.proxiedHelp') }}</div>
    <div class="form-help">
      <i18n-t keypath="ddns.recordValueHelp" tag="span">
        <template #v4><span class="mono">{ipv4Addr}</span></template>
        <template #v6><span class="mono">{ipv6Addr}</span></template>
        <template #stun>
          <span class="mono">{{ `{STUN_${t('ddns.stunRuleName')}_PORT} {STUN_${t('ddns.stunRuleName')}_IP} {STUN_${t('ddns.stunRuleName')}_ADDR}` }}</span>
        </template>
      </i18n-t>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowUpDown, CopyPlus, ListPlus, Plus, Trash2 } from 'lucide-vue-next'
import EmptyState from '../EmptyState.vue'
import { RECORD_TYPES, applyProxyMode, proxiable, proxyMode, valueForType, type DNSRecord, type ProviderMeta } from '../../ddns'

// provider 为当前服务商（决定「线路」或「代理状态」列）；taskRemark 为任务备注（记录备注留空时的占位）；
// zoneErrors 为主域名未填的记录序号（由页面校验时填入，输入后移除对应序号）
defineProps<{ provider?: ProviderMeta; taskRemark: string; zoneErrors: Set<number> }>()
const records = defineModel<DNSRecord[]>('records', { required: true })
// add 为新增一条 A / AAAA 记录（页面同时启用对应的 IP 获取）；batch 打开批量添加；sort 打开排序
const emit = defineEmits<{ add: [type: 'A' | 'AAAA']; batch: []; sort: []; removed: [] }>()
const { t } = useI18n()

// copyRecord 在第 i 条记录后插入一份副本（不带 key，保存时由后端分配），主机记录需改成新的，否则保存时提示记录重复
function copyRecord(i: number) {
  const { key: _k, ...rec } = records.value[i]
  records.value.splice(i + 1, 0, JSON.parse(JSON.stringify(rec)))
}

// removeRow 删除第 i 条记录；序号变化后原有的主域名错误标记不再对应，交给页面清空
function removeRow(i: number) {
  records.value.splice(i, 1)
  emit('removed')
}
</script>

<style scoped>
/* 主域名未填的记录：输入框标红 */
.is-error-cell :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px var(--el-color-danger) inset;
}
/* 记录编辑行：桌面为表格式网格，移动端为卡片 */
.rec-edit-head,
.rec-edit {
  display: grid;
  grid-template-columns: 44px 100px minmax(0, 1.2fr) 80px minmax(0, 1.1fr) 60px minmax(0, 1fr) 96px 72px;
  gap: var(--g-space-3);
  align-items: center;
}
.rec-edit-head {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  padding: 0 var(--g-space-1) var(--g-space-2);
}
.rec-edit {
  padding: var(--g-space-2) var(--g-space-1);
  border-top: 1px solid var(--g-border);
}
.re-label {
  display: none;
}
.re-del {
  display: flex;
  gap: var(--g-space-0);
}
.re-del .el-button + .el-button {
  margin-left: 0;
}
.re-ttl {
  width: 100%;
}
.records-ops {
  margin-top: var(--g-space-5);
}
@media (max-width: 767.98px) {
  .rec-edit-head {
    display: none;
  }
  .rec-edit {
    grid-template-columns: 1fr 1fr;
    gap: var(--g-space-3) var(--g-space-4);
    padding: var(--g-space-5);
    margin-bottom: var(--g-space-4);
    border: 1px solid var(--g-border);
    border-radius: var(--g-radius-sm);
    position: relative;
  }
  .re-label {
    display: block;
    font-size: var(--g-fs-sm);
    color: var(--el-text-color-secondary);
    margin-bottom: var(--g-space-0);
  }
  .re-cell:empty {
    display: none;
  }
  .re-enable {
    grid-column: 1 / -1;
    display: flex;
    align-items: center;
    gap: var(--g-space-3);
  }
  .re-enable .re-label {
    margin: 0;
  }
  .re-del {
    position: absolute;
    top: var(--g-space-2);
    right: var(--g-space-2);
    display: flex;
  }
  .re-del + * {
    display: none;
  }
}
</style>
