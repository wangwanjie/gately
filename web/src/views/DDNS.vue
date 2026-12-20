<template>
  <div>
    <PageHeader :title="t('ddns.title')" doc="modules/ddns" :desc="t('ddns.desc')" :icon="Globe">
      <el-button v-if="tasks.length" :icon="allTasksCollapsed ? ChevronsUpDown : ChevronsDownUp" @click="setAll(tasks.map((tk) => tk.key), !allTasksCollapsed)">
        {{ allTasksCollapsed ? t('common.expandAll') : t('common.collapseAll') }}
      </el-button>
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('ddns.filterPlaceholder')" />
      <el-button v-if="!readonly" :icon="SlidersHorizontal" @click="openSettings">{{ t('ddns.globalSettings') }}</el-button>
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('ddns.addTask') }}</el-button>
    </PageHeader>

    <ModuleBanner v-if="moduleOff && !readonly" :title="t('ddns.moduleOffTitle')" :desc="t('ddns.moduleOffDesc')" :loading="enabling" @enable="enableModule" />

    <GroupedList :gl="gl" :error="loadError" @retry="settingsLoaded ? load() : init()" :loading="loading" :compact="compact" :empty-text="t('ddns.empty')" :empty-image-size="120" :count-text="(n: number) => t('ddns.groupCount', { count: n })">
      <template #empty>
        <div class="tpl-empty">
          <div class="tpl-empty-title">{{ t('ddns.templates.title') }}</div>
          <div class="tpl-empty-list">
            <el-button v-for="tp in DDNS_TEMPLATES" :key="tp.id" :data-tpl="tp.id" @click="openTemplate(tp)">{{ t(`ddns.templates.${tp.id}`) }}</el-button>
          </div>
        </div>
      </template>
      <template #item="{ it, item: tk, sorting, bind }">
        <EntityCard
          v-bind="bind"
          dense
          :compact="compact || sorting"
          :off="!tk.enable || moduleOff"
          :collapsible="!sorting"
          :collapsed="isCollapsed(tk.key) && !recordsFiltered(tk)"
          :collapsed-hint="t('ddns.recordsCollapsed', { count: tk.records.length })"
          @update:collapsed="(v: boolean) => setCollapsed(tk.key, v)"
        >
          <template #lead>
            <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
            <el-switch v-else :model-value="tk.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: tk.name || '-' })" @change="(v: string | number | boolean) => toggle(tk, Boolean(v))" />
          </template>
          <template #title>
            <span>{{ tk.name || t('ddns.unnamedTask') }}</span>
            <el-tag size="small" effect="plain">{{ providerTitle(tk.provider) }}</el-tag>
          </template>
          <template v-if="tk.remark" #sub><span :title="tk.remark">{{ tk.remark }}</span></template>
          <template #status>
            <StatusBadge v-bind="taskStatus(tk)" />
          </template>
          <Field label="IPv4" mono>{{ tk.ipv4.enable ? tk.state.ipv4 || (taskActive(tk) ? t('ddns.fetching') : '-') : t('ddns.notEnabled') }}</Field>
          <Field label="IPv6" mono>{{ tk.ipv6.enable ? tk.state.ipv6 || (taskActive(tk) ? t('ddns.fetching') : '-') : t('ddns.notEnabled') }}</Field>
          <Field :label="t('ddns.lastCheck')">{{ tk.state.lastRun ? fmtTime(tk.state.lastRun) : '-' }}</Field>
          <Field :label="t('ddns.nextCheck')">{{ taskActive(tk) && tk.state.nextRun ? fmtTime(tk.state.nextRun) : '-' }}</Field>
          <template v-if="!sorting" #extra>
            <el-alert v-if="tk.state.ipError && taskActive(tk)" type="error" :closable="false" show-icon class="ip-error">
              <template #title><ClampText :text="tk.state.ipError" /></template>
            </el-alert>
            <div class="records">
              <template v-for="sec in recordSections(tk)" :key="sec.name">
                <!-- 记录有分组时按分组显示，每组可单独收起；没有分组时直接列出 -->
                <GroupHeader
                  v-if="sec.grouped"
                  class="rec-group"
                  :name="sec.name"
                  :count-text="t('ddns.recordCount', { count: sec.items.length })"
                  :collapsed="recordGroupCollapsed(tk, sec.name)"
                  @toggle="toggleRecordGroup(tk, sec.name)"
                  @rename="renameRecordGroup(tk, sec.name)"
                />
                <template v-if="!sec.grouped || !recordGroupCollapsed(tk, sec.name)">
                  <div v-for="rec in sec.items" :key="rec.key" class="rec" :class="{ 'is-off': !rec.enable, 'is-grouped': sec.grouped }">
                    <div class="rec-name">
                      <span class="mono rec-domain">{{ fqdn(rec) }}</span>
                      <el-tag size="small" type="info" class="mono">{{ rec.type }}</el-tag>
                      <!-- 生效的代理状态为开启（Cloudflare 橙色云朵）时标出，记录未指定时按任务设置 -->
                      <el-tag v-if="recordProxied(tk, rec)" size="small" type="warning" class="rec-proxied">{{ t('ddns.proxiedTag') }}</el-tag>
                      <!-- 备注单独占一行，不挤占域名的宽度 -->
                      <span v-if="rec.remark" class="meta rec-remark" :title="rec.remark">{{ rec.remark }}</span>
                    </div>
                    <div class="rec-value mono">{{ (rec.key && tk.state.records?.[rec.key]?.value) || '-' }}</div>
                    <div class="rec-status">
                      <StatusBadge v-bind="recordStatus(tk, rec)" />
                      <span v-if="recordSync(tk, rec)" class="meta">{{ recordSync(tk, rec) }}</span>
                    </div>
                    <!-- 不进入编辑页直接删除单条记录；任务至少保留一条记录，最后一条时禁用 -->
                    <div class="rec-ops">
                      <el-button
                        v-if="!readonly && rec.key && tk.records.length > 1"
                        text
                        type="danger"
                        size="small"
                        class="rec-del"
                        :icon="Trash2"
                        :aria-label="t('ddns.deleteRecord')"
                        :title="t('ddns.deleteRecord')"
                        @click="removeRecord(tk, rec)"
                      />
                      <el-button
                        v-else-if="!readonly"
                        text
                        size="small"
                        class="rec-del"
                        :icon="Trash2"
                        disabled
                        :aria-label="t('ddns.deleteRecord')"
                        :title="t('ddns.lastRecordHint')"
                      />
                    </div>
                  </div>
                </template>
              </template>
              <div v-if="!tk.records.length" class="meta">{{ t('ddns.noRecords') }}</div>
            </div>
          </template>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <!-- 手机：只保留检查与编辑，其余收进「更多」；只读账号只看到查看 -->
          <template v-else-if="isMobile" #actions>
            <el-button v-if="!readonly" text size="small" :icon="RefreshCw" :disabled="!taskActive(tk) || !tk.state.running" @click="sync(tk, false)">{{ t('ddns.check') }}</el-button>
            <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openEditor(tk)">{{ editText }}</el-button>
            <MoreActions v-if="moreItems(tk).length" :items="moreItems(tk)" />
          </template>
          <template v-else #actions>
            <el-button v-if="!readonly" text size="small" :icon="RefreshCw" :disabled="!taskActive(tk) || !tk.state.running" @click="sync(tk, false)">{{ t('ddns.check') }}</el-button>
            <el-button v-if="!readonly" text size="small" :icon="Zap" :disabled="!taskActive(tk) || !tk.state.running" @click="sync(tk, true)">{{ t('ddns.forceSync') }}</el-button>
            <el-button v-if="!readonly && tk.records.length > 1" text size="small" :icon="ArrowUpDown" @click="openRecordSort(tk)">{{ t('ddns.sortRecords') }}</el-button>
            <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openEditor(tk)">{{ editText }}</el-button>
            <el-button v-if="!readonly" text size="small" :icon="CopyPlus" @click="openEditor(tk, true)">{{ t('common.duplicate') }}</el-button>
            <el-button v-if="!readonly" text size="small" type="danger" :icon="Trash2" @click="remove(tk)">{{ t('common.delete') }}</el-button>
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <DDNSBatchRecords
      v-model="batchVisible"
      :existing="editing.records"
      :known-zones="batchKnownZones"
      :supports-line="currentProvider?.supportsLine"
      :default-types="batchDefaultTypes"
      @add="addBatchRecords"
    />

    <SortDialog v-model="recordSort.visible" :title="recordSort.title" :entries="recordSort.entries" :save="recordSort.save" mono />

    <LogCard url="/api/ddns/logs" :clearable="!readonly" />

    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('ddns.editTask') : t('ddns.addTask')" width="900px" top="5vh" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" secrets />
      <!-- 标签宽 150px：服务商凭据的标签（如 AccessKey Secret）在 120px 下会换行压到下一行 -->
      <el-form ref="formRef" :model="editing" :rules="rules" label-width="150px" :label-position="labelPosition" :disabled="readonly">
        <el-tabs v-model="tab">
          <el-tab-pane :label="t('ddns.tabBasic')" name="basic">
            <el-form-item :label="t('ddns.taskName')"><el-input v-model="editing.name" /></el-form-item>
            <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
            <el-form-item :label="t('ddns.dnsProvider')">
              <el-select v-model="editing.provider" filterable class="w-260" @change="onProviderChange">
                <el-option v-for="p in providers" :key="p.name" :label="p.title" :value="p.name" />
              </el-select>
              <el-link v-if="currentProvider?.docUrl" :href="currentProvider.docUrl" target="_blank" type="primary" class="doc">{{ t('ddns.getCredentials') }}</el-link>
            </el-form-item>
            <el-form-item v-if="currentProvider?.idLabel" :label="currentProvider.idLabel">
              <el-input v-model="editing.credentials.id" />
            </el-form-item>
            <el-form-item v-if="currentProvider?.secretLabel" :label="currentProvider.secretLabel" prop="credentials.secret" required>
              <SecretInput v-model="editing.credentials.secret" :placeholder="t('ddns.secretPlaceholder')" :reveal="secretOf(secretKey && `/api/ddns/tasks/${secretKey}/secrets`, 'secret')" />
            </el-form-item>
            <el-form-item v-for="f in currentProvider?.extra ?? []" :key="f.key" :label="f.label" :required="f.required">
              <!-- 空字符串是有效选项（如「不修改」），不能当作未选择；未设置时按空字符串显示 -->
              <el-select
                v-if="f.options?.length"
                :model-value="extra[f.key] ?? ''" class="w-260"
                :empty-values="[null, undefined]"
                @update:model-value="(v: string) => (extra[f.key] = v)"
              >
                <el-option v-for="o in f.options" :key="o.value" :label="o.label" :value="o.value" />
              </el-select>
              <el-input v-else v-model="extra[f.key]" :type="f.multiline ? 'textarea' : 'text'" :rows="3" :placeholder="f.placeholder" />
              <span v-if="f.key === 'proxied' && currentProvider?.supportsProxied" class="help">{{ t('ddns.proxiedTaskHelp') }}</span>
            </el-form-item>
            <el-form-item :label="t('ddns.interval')">
              <el-input-number v-model="editing.interval" :min="30" :max="86400" />
            </el-form-item>
            <el-form-item :label="t('ddns.forceInterval')">
              <el-input-number v-model="editing.forceInterval" :min="0" :max="604800" />
              <span class="help">{{ t('ddns.forceHelp') }}</span>
            </el-form-item>
            <el-form-item :label="t('ddns.httpTimeout')">
              <el-input-number v-model="editing.httpTimeout" :min="1" :max="120" />
            </el-form-item>
            <el-form-item :label="t('common.remark')">
              <el-input v-model="editing.remark" />
              <span v-if="currentProvider?.supportsRemark" class="help">{{ t('ddns.taskRemarkHelp') }}</span>
            </el-form-item>
            <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
          </el-tab-pane>

          <el-tab-pane :label="t('ddns.tabRecords')" name="records">
            <div class="rec-edit-head">
              <span>{{ t('common.enable') }}</span><span>{{ t('ddns.host') }}</span><span>{{ t('ddns.zone') }}</span><span>{{ t('ddns.type') }}</span><span>{{ t('ddns.value') }}</span><span>TTL</span>
              <span>{{ t('common.remark') }}</span><span>{{ currentProvider?.supportsLine ? t('ddns.line') : currentProvider?.supportsProxied ? t('ddns.proxied') : '' }}</span><span />
            </div>
            <div v-for="(row, i) in editing.records" :key="i" class="rec-edit">
              <div class="re-cell re-enable"><label class="re-label">{{ t('common.enable') }}</label><el-switch v-model="row.enable" size="small" /></div>
              <div class="re-cell"><label class="re-label">{{ t('ddns.host') }}</label><el-input v-model="row.sub" size="small" placeholder="@" /></div>
              <div class="re-cell" :class="{ 'is-error-cell': zoneErrors.has(i) }">
                <label class="re-label">{{ t('ddns.zone') }}</label>
                <el-input v-model="row.zone" size="small" placeholder="example.com" :aria-invalid="zoneErrors.has(i) || undefined" @input="zoneErrors.delete(i)" />
              </div>
              <div class="re-cell">
                <label class="re-label">{{ t('ddns.type') }}</label>
                <el-select v-model="row.type" size="small" @change="onTypeChange(row)">
                  <el-option v-for="ty in ['A', 'AAAA', 'CNAME', 'TXT']" :key="ty" :label="ty" :value="ty" />
                </el-select>
              </div>
              <div class="re-cell"><label class="re-label">{{ t('ddns.value') }}</label><el-input v-model="row.value" size="small" class="mono" /></div>
              <div class="re-cell"><label class="re-label">TTL</label><el-input-number v-model="row.ttl" size="small" :min="0" :controls="false" class="re-ttl" /></div>
              <div class="re-cell">
                <label class="re-label">{{ t('common.remark') }}</label>
                <el-input v-model="row.remark" size="small" :maxlength="100" :placeholder="editing.remark || t('ddns.remarkPlaceholder')" />
              </div>
              <div class="re-cell">
                <template v-if="currentProvider?.supportsLine">
                  <label class="re-label">{{ t('ddns.line') }}</label>
                  <el-input v-model="row.line" size="small" :placeholder="t('ddns.default')" />
                </template>
                <!-- 逐条设置代理状态（Cloudflare）：跟随任务 / 代理 / 仅 DNS；TXT 等不能代理的类型禁用 -->
                <template v-else-if="currentProvider?.supportsProxied">
                  <label class="re-label">{{ t('ddns.proxied') }}</label>
                  <el-select
                    :model-value="proxyMode(row)"
                    size="small"
                    :empty-values="[null, undefined]"
                    :disabled="!proxiable(row.type)"
                    data-test="ddns-rec-proxied"
                    @update:model-value="(v: string) => setProxyMode(row, v)"
                  >
                    <el-option value="" :label="t('ddns.proxiedFollow')" />
                    <el-option value="on" :label="t('ddns.proxiedOn')" />
                    <el-option value="off" :label="t('ddns.proxiedOff')" />
                  </el-select>
                </template>
              </div>
              <div class="re-cell re-del">
                <el-button text size="small" :icon="CopyPlus" :aria-label="t('ddns.copyRecord')" :title="t('ddns.copyRecord')" @click="copyRecord(i)" />
                <el-button text type="danger" size="small" :icon="Trash2" :aria-label="t('ddns.deleteRecord')" @click="(editing.records.splice(i, 1), zoneErrors.clear())" />
              </div>
            </div>
            <el-empty v-if="!editing.records.length" :description="t('ddns.noRecordsYet')" :image-size="60" />
            <div class="records-ops">
              <el-button size="small" :icon="Plus" @click="addRecord('A')">{{ t('ddns.addV4') }}</el-button>
              <el-button size="small" :icon="Plus" @click="addRecord('AAAA')">{{ t('ddns.addV6') }}</el-button>
              <el-button size="small" :icon="ListPlus" data-test="ddns-batch-open" @click="batchVisible = true">{{ t('ddns.batchAdd') }}</el-button>
              <el-button v-if="editing.records.length > 1" size="small" :icon="ArrowUpDown" @click="openEditingRecordSort">{{ t('ddns.sortRecords') }}</el-button>
            </div>
            <div v-if="editing.records.length" class="form-help">
              {{ currentProvider?.supportsRemark ? t('ddns.remarkHelp') : t('ddns.remarkLocalOnly') }}
            </div>
            <div v-if="editing.records.length && currentProvider?.supportsProxied" class="form-help">{{ t('ddns.proxiedHelp') }}</div>
            <div class="form-help">
              <i18n-t keypath="ddns.recordValueHelp" tag="span">
                <template #v4><span class="mono">{ipv4Addr}</span></template>
                <template #v6><span class="mono">{ipv6Addr}</span></template>
                <template #stun>
                  <span class="mono">{{ `{STUN_${t('ddns.stunRuleName')}_PORT} {STUN_${t('ddns.stunRuleName')}_IP} {STUN_${t('ddns.stunRuleName')}_ADDR}` }}</span>
                </template>
              </i18n-t>
            </div>
          </el-tab-pane>

          <el-tab-pane :label="t('ddns.tabIp')" name="ip">
            <IPSourceEditor v-model="editing.ipv4" :family="4" :interfaces="interfaces" />
            <el-divider />
            <IPSourceEditor v-model="editing.ipv6" :family="6" :interfaces="interfaces" />
          </el-tab-pane>

          <el-tab-pane label="Webhook" name="webhook">
            <WebhookEditor
              v-model="editing.webhook"
              :variables="['ipAddr', 'ipv4Addr', 'ipv6Addr', 'successDomains', 'failedDomains', 'successDomainsLine', 'failedDomainsLine', 'taskName', 'time']"
              :test="testWebhook"
            />
          </el-tab-pane>
        </el-tabs>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>

    <el-dialog v-model="settingsVisible" :title="t('ddns.settingsTitle')" width="560px" :fullscreen="isMobile" :before-close="settingsGuard.beforeClose">
      <el-form :model="settingsForm" label-width="180px" :label-position="labelPosition">
        <el-form-item :label="t('ddns.enableModule')">
          <el-switch v-model="settingsForm.enable" />
          <span class="help">{{ t('ddns.moduleOffDesc') }}</span>
        </el-form-item>
        <el-form-item :label="t('ddns.deleteRemoteDefault')">
          <el-switch v-model="settingsForm.deleteRemote" />
          <span class="help">{{ t('ddns.deleteRemoteDefaultHelp') }}</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="settingsSaving" @cancel="settingsGuard.close()" @save="submitSettings" />
      </template>
    </el-dialog>

    <!-- 删除记录或任务的确认框：服务商支持时可勾选同时删除服务商处的解析，默认值取全局设置 -->
    <el-dialog v-model="delDlg.visible" :title="delDlg.title" width="480px" :fullscreen="isMobile" append-to-body>
      <p class="del-msg">{{ delDlg.message }}</p>
      <ul v-if="delDlg.domains.length" class="del-list mono">
        <li v-for="d in delDlg.domains" :key="d">{{ d }}</li>
      </ul>
      <template v-if="delDlg.canRemote">
        <el-checkbox v-model="delDlg.remote">{{ t('ddns.deleteRemote') }}</el-checkbox>
        <div class="form-help">{{ delDlg.remote ? t('ddns.deleteRemoteHint') : t('ddns.deleteLocalOnly') }}</div>
      </template>
      <div v-else class="form-help">{{ t('ddns.deleteRemoteUnsupported', { provider: delDlg.provider }) }}</div>
      <template #footer>
        <el-button @click="delDlg.visible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="danger" :loading="delDlg.loading" @click="confirmDelete">{{ delDlg.confirmText }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { ArrowUpDown, ChevronsDownUp, ChevronsUpDown, CopyPlus, Eye, Globe, ListPlus, Pencil, Plus, RefreshCw, SlidersHorizontal, Trash2, Zap } from 'lucide-vue-next'
import { api, errorText } from '../api'
import GroupHeader from '../components/GroupHeader.vue'
import GroupedList from '../components/GroupedList.vue'
import { DDNS_TEMPLATES, type DDNSTemplate } from '../emptyTemplates'
import GroupInput from '../components/GroupInput.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortDialog from '../components/SortDialog.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupRename, useGroupedList } from '../composables/useGroupSort'
import { buildSections, renameSection, type SortEntry } from '../groupSort'
import SecretInput from '../components/SecretInput.vue'
import { secretOf } from '../secrets'
import PageHeader from '../components/PageHeader.vue'
import ModuleBanner from '../components/ModuleBanner.vue'
import CompactToggle from '../components/CompactToggle.vue'
import EntityCard from '../components/EntityCard.vue'
import { useCompactView } from '../composables/useCompactView'
import { useCollapsed } from '../composables/useCollapsed'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import ClampText from '../components/ClampText.vue'
import MoreActions, { type MoreItem } from '../components/MoreActions.vue'
import CopyHint from '../components/CopyHint.vue'
import DDNSBatchRecords, { type BatchNewRecord } from '../components/DDNSBatchRecords.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import WebhookEditor, { type WebhookConfig } from '../components/WebhookEditor.vue'
import type { HookTestResult } from '../hookTest'
import IPSourceEditor, { type IPSource, type NetInterface } from '../components/IPSourceEditor.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'
import { isReadonly as readonly } from '../nav'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { validateForm } from '../composables/useFormValidate'

interface ProviderMeta {
  name: string
  title: string
  idLabel?: string
  secretLabel?: string
  supportsLine?: boolean
  // supportsRemark 表示记录备注会写到服务商处，supportsDelete 表示删除时可同时删除服务商处的解析
  supportsRemark?: boolean
  supportsDelete?: boolean
  docUrl?: string
  // supportsProxied 表示可以逐条记录设置代理状态（Cloudflare 的橙色/灰色云朵）
  supportsProxied?: boolean
  extra?: { key: string; label: string; placeholder?: string; multiline?: boolean; required?: boolean; options?: { value: string; label: string }[] }[]
}

interface DNSRecord {
  key?: string
  enable: boolean
  zone: string
  sub: string
  type: string
  value: string
  ttl: number
  line: string
  remark: string
  // group 为任务内记录列表中的分组名称，只影响展示
  group?: string
  // proxied 为这条记录的代理状态，未设置（null）时跟随任务的“代理状态”
  proxied?: boolean | null
}

interface Task {
  key?: string
  name: string
  enable: boolean
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  ipv4: IPSource
  ipv6: IPSource
  provider: string
  credentials: { id: string; secret: string; extra?: Record<string, string> }
  records: DNSRecord[]
  interval: number
  forceInterval: number
  httpTimeout: number
  webhook: WebhookConfig
  remark: string
}

interface RecordState {
  value?: string
  lastSync?: string
  lastAction?: string
  lastError?: string
}

interface TaskView extends Task {
  key: string
  state: {
    ipv4?: string
    ipv6?: string
    ipError?: string
    lastRun?: string
    nextRun?: string
    running: boolean
    records: Record<string, RecordState> | null
  }
}

type Badge = { type: StatusType; text: string; title?: string }

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
const compact = useCompactView('ddns')
const { isMobile, labelPosition } = useFormLayout()
const tasks = ref<TaskView[]>([])
// 每个任务的解析记录列表可单独收起，状态按任务 key 持久化
const { isCollapsed, setCollapsed, setAll, allCollapsed } = useCollapsed('ddns')
const allTasksCollapsed = allCollapsed(() => tasks.value.map((tk) => tk.key))
const providers = ref<ProviderMeta[]>([])
const interfaces = ref<NetInterface[]>([])
const defaults = reactive({ ipv4URLs: [] as string[], ipv6URLs: [] as string[] })
const settings = reactive({ enable: true, deleteRemote: false })
// 全局设置对话框的编辑副本，保存成功后才写回 settings
const settingsVisible = ref(false)
const settingsSaving = ref(false)
const settingsForm = reactive({ enable: true, deleteRemote: false })
const settingsLoaded = ref(false)
const loading = ref(true)
const editorVisible = ref(false)
const saving = ref(false)
const enabling = ref(false)
const tab = ref('basic')
// 编辑框的前端校验：服务商凭据的密钥必填（已保存的任务显示为掩码，不会为空）；每条记录的主域名必填
const formRef = ref<FormInstance>()
const rules = computed<FormRules>(() => ({
  'credentials.secret': [{ required: true, whitespace: true, message: t('ddns.secretRequired'), trigger: 'blur' }],
}))
// zoneErrors 为主域名未填的记录序号，对应单元格标红
const zoneErrors = reactive(new Set<number>())

// validateRecords 检查每条记录都填了主域名；没有时切到「解析记录」页、标红并聚焦第一条
async function validateRecords(): Promise<boolean> {
  zoneErrors.clear()
  editing.value.records.forEach((r, i) => {
    if (!(r.zone ?? '').trim()) {
      zoneErrors.add(i)
    }
  })
  if (!zoneErrors.size) {
    return true
  }
  tab.value = 'records'
  const first = Math.min(...zoneErrors)
  ElMessage.error(t('ddns.recordZoneRequired', { n: first + 1 }))
  await nextTick()
  const root = formRef.value?.$el as HTMLElement | undefined
  root?.querySelectorAll('.rec-edit')[first]?.querySelector<HTMLInputElement>('.is-error-cell input')?.focus()
  return false
}
const editing = ref<Task>(emptyTask())
// 复制条目时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
// 查看密钥明文时取自哪个条目：复制时为模板，提交占位符即沿用模板的密钥
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
const extra = ref<Record<string, string>>({})
// 定时刷新，标签页在后台时暂停
const polling = usePolling(load, 5000)
// 编辑弹窗的未保存保护：Esc、遮罩、关闭按钮、路由离开、刷新与搜索跳转都会先询问；只读查看不保护
// extra 是保存时写入 credentials.extra 的独立缓冲，一并纳入比较
const editorGuard = useEditGuard({ visible: editorVisible, value: () => [editing.value, extra.value], disabled: () => readonly.value })
const settingsGuard = useEditGuard({ visible: settingsVisible, value: () => settingsForm, disabled: () => readonly.value })
// 只读查看时编辑入口显示为「查看」
const editText = computed(() => (readonly.value ? t('viewState.view') : t('common.edit')))

// 列表的筛选、分组与排序；顺序与分组的修改不会重启任务
const gl = useGroupedList<TaskView>({
  storageKey: 'ddns.groups',
  items: () => tasks.value,
  base: '/api/ddns/tasks',
  reload: load,
  matches: (tk, q) => taskSelfMatches(tk, q) || tk.records.some((r) => recordMatches(tk, r, q)),
})

// recordQuery 为当前生效的搜索词（已转小写）；排序模式下不筛选
const recordQuery = computed(() => (gl.sortMode.value ? '' : gl.filterText.value.trim().toLowerCase()))

// taskSelfMatches 判断任务自身的名称、分组、备注或服务商是否符合搜索内容
function taskSelfMatches(tk: TaskView, q: string) {
  return [tk.name, tk.group ?? '', tk.remark, providerTitle(tk.provider)].join('\n').toLowerCase().includes(q)
}

// recordMatches 判断单条解析记录的域名、类型、分组、备注或当前解析值是否符合搜索内容
function recordMatches(tk: TaskView, r: DNSRecord, q: string) {
  const value = (r.key && tk.state.records?.[r.key]?.value) || ''
  return [fqdn(r), r.type, r.group ?? '', r.remark ?? '', value].join('\n').toLowerCase().includes(q)
}

// recordsFiltered 表示该任务的记录正按搜索词筛选：任务自身匹配时显示全部记录，否则只显示匹配的记录
function recordsFiltered(tk: TaskView) {
  const q = recordQuery.value
  return !!q && !taskSelfMatches(tk, q)
}

// 任务内解析记录的分组：分组的收起状态按 任务key/分组名 持久化
const recordFold = useCollapsed('ddns.records')
const askRecordGroup = useGroupRename()
// recordSort 为记录排序对话框的状态，卡片上与编辑对话框中共用
const recordSort = reactive<{ visible: boolean; title: string; entries: SortEntry[]; save: (entries: SortEntry[]) => Promise<void> | void }>({
  visible: false,
  title: '',
  entries: [],
  save: () => {},
})

// recordSections 把任务的记录按分组归类；没有任何分组时只有一节且不显示标题
// 搜索时只保留匹配的记录，没有匹配记录的分组不显示；分组标题按完整记录判断，筛选后标题保持一致
function recordSections(tk: TaskView) {
  const secs = buildSections(tk.records, (r) => r.group ?? '')
  const grouped = secs.some((s) => s.name)
  if (!recordsFiltered(tk)) {
    return secs.map((s) => ({ ...s, grouped }))
  }
  const q = recordQuery.value
  return secs.map((s) => ({ ...s, items: s.items.filter((r) => recordMatches(tk, r, q)), grouped })).filter((s) => s.items.length)
}

// 筛选记录时展开分组，避免匹配的记录藏在收起的分组里
function recordGroupCollapsed(tk: TaskView, name: string) {
  if (recordsFiltered(tk)) {
    return false
  }
  return recordFold.isCollapsed(`${tk.key}/${name}`)
}

function toggleRecordGroup(tk: TaskView, name: string) {
  recordFold.setCollapsed(`${tk.key}/${name}`, !recordGroupCollapsed(tk, name))
}

// saveRecordLayout 保存记录的新顺序与分组，只改配置，不重启任务
async function saveRecordLayout(tk: TaskView, records: { key: string; group: string }[]) {
  await api.put(`/api/ddns/tasks/${tk.key}/records-layout`, { records })
  await load()
}

// renameRecordGroup 重命名任务内的记录分组，位置与顺序不变；与已有分组同名时合并
async function renameRecordGroup(tk: TaskView, name: string) {
  const secs = buildSections(tk.records, (r) => r.group ?? '')
  const to = await askRecordGroup(
    name,
    secs.map((s) => s.name).filter(Boolean),
  )
  if (to === null) {
    return
  }
  const next = renameSection(secs, name, to)
  if (!next) {
    return
  }
  try {
    await saveRecordLayout(tk, next.flatMap((sec) => sec.items.map((r) => ({ key: r.key ?? '', group: sec.name }))))
    recordFold.setCollapsed(`${tk.key}/${to}`, recordGroupCollapsed(tk, name) || recordGroupCollapsed(tk, to))
    recordFold.setCollapsed(`${tk.key}/${name}`, false)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// recordEntry 把记录转换为排序对话框中的一项
function recordEntry(r: DNSRecord, id: string): SortEntry {
  return { id, label: fqdn(r) || '-', sub: `${r.type} · ${r.value}`, group: r.group ?? '', off: !r.enable }
}

// openRecordSort 在卡片上调整已保存任务的记录顺序与分组，保存后立即生效
function openRecordSort(tk: TaskView) {
  recordSort.title = t('ddns.sortRecordsTitle', { name: tk.name || t('ddns.unnamedTask') })
  recordSort.entries = tk.records.map((r) => recordEntry(r, r.key ?? ''))
  recordSort.save = (entries) => saveRecordLayout(tk, entries.map((e) => ({ key: e.id, group: e.group })))
  recordSort.visible = true
}

// openEditingRecordSort 在编辑对话框中调整记录顺序与分组，随任务一起保存；新记录还没有 key，用位置标识
function openEditingRecordSort() {
  const rows = editing.value.records
  const ids = rows.map((r, i) => r.key || `#${i}`)
  recordSort.title = t('ddns.sortRecordsTitle', { name: editing.value.name || t('ddns.unnamedTask') })
  recordSort.entries = rows.map((r, i) => recordEntry(r, ids[i]))
  recordSort.save = (entries) => {
    const byId = new Map(rows.map((r, i) => [ids[i], r]))
    editing.value.records = entries.map((e) => ({ ...byId.get(e.id)!, group: e.group }))
  }
  recordSort.visible = true
}

const currentProvider = computed(() => providers.value.find((p) => p.name === editing.value.provider))
const moduleOff = computed(() => settingsLoaded.value && !settings.enable)

function emptySource(urls: string[]): IPSource {
  return { enable: false, type: 'url', urls: [...urls], interface: '', regex: '', command: '' }
}

function emptyTask(): Task {
  return {
    name: '',
    enable: true,
    group: '',
    ipv4: { ...emptySource(defaults.ipv4URLs), enable: true },
    ipv6: emptySource(defaults.ipv6URLs),
    provider: 'alidns',
    credentials: { id: '', secret: '' },
    records: [],
    interval: 300,
    forceInterval: 3600,
    httpTimeout: 20,
    webhook: { enable: false, url: '', method: 'GET', headers: [], body: '', successContent: [], timeout: 0, insecureSkipVerify: false },
    remark: '',
  }
}

function providerTitle(name: string) {
  return providers.value.find((p) => p.name === name)?.title ?? name
}

function fqdn(r: DNSRecord) {
  return !r.sub || r.sub === '@' ? r.zone : `${r.sub}.${r.zone}`
}

function fmtTime(iso: string) {
  const d = new Date(iso)
  // 当天只显示时间，其余显示日期与时间
  return d.toDateString() === new Date().toDateString() ? d.toLocaleTimeString() : d.toLocaleString()
}

function actionText(a?: string) {
  return ({ created: t('ddns.actCreated'), updated: t('ddns.actUpdated'), unchanged: t('ddns.actUnchanged') } as Record<string, string>)[a ?? ''] ?? t('ddns.actSynced')
}

// taskActive 表示任务实际处于运行条件：模块与任务均已启用
function taskActive(tk: TaskView) {
  return !moduleOff.value && tk.enable
}

function recState(tk: TaskView, r: DNSRecord): RecordState | undefined {
  return r.key ? tk.state.records?.[r.key] : undefined
}

// taskStatus 汇总任务状态。停用的任务只显示“已停用”，不会显示“等待检查”
function taskStatus(tk: TaskView): Badge {
  if (moduleOff.value) {
    return { type: 'off', text: t('ddns.moduleOff') }
  }
  if (!tk.enable) {
    return { type: 'off', text: t('ddns.deactivated') }
  }
  if (tk.state.ipError) {
    return { type: 'error', text: t('ddns.ipFailed'), title: tk.state.ipError }
  }
  const enabled = tk.records.filter((r) => r.enable)
  const failed = enabled.filter((r) => recState(tk, r)?.lastError).length
  if (failed) {
    return { type: 'error', text: t('ddns.syncFailed', { count: failed }) }
  }
  if (!tk.state.running) {
    return { type: 'pending', text: t('ddns.starting') }
  }
  if (!enabled.length) {
    return { type: 'warn', text: t('ddns.noEnabledRecords') }
  }
  if (enabled.every((r) => recState(tk, r))) {
    return { type: 'ok', text: t('ddns.ok') }
  }
  return { type: 'pending', text: t('ddns.waiting') }
}

// recordStatus 计算单条记录状态：模块停用、任务停用、记录停用都显示为“已停用”
function recordStatus(tk: TaskView, r: DNSRecord): Badge {
  if (moduleOff.value) {
    return { type: 'off', text: t('ddns.moduleOff') }
  }
  if (!tk.enable) {
    return { type: 'off', text: t('ddns.deactivated'), title: t('ddns.taskDeactivated') }
  }
  if (!r.enable) {
    return { type: 'off', text: t('ddns.deactivated'), title: t('ddns.recordDeactivated') }
  }
  const st = recState(tk, r)
  if (st?.lastError) {
    return { type: 'error', text: st.lastError, title: st.lastError }
  }
  if (st) {
    return { type: 'ok', text: actionText(st.lastAction) }
  }
  return { type: 'pending', text: t('ddns.waiting') }
}

function recordSync(tk: TaskView, r: DNSRecord) {
  const st = recState(tk, r)
  if (!taskActive(tk) || !r.enable || !st?.lastSync) {
    return ''
  }
  return fmtTime(st.lastSync)
}

async function load() {
  try {
    tasks.value = await api.get<TaskView[]>('/api/ddns/tasks')
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// openEditor 打开编辑框：copy 为 true 时以 tk 为模板新建副本
function openEditor(tk?: TaskView, copy = false) {
  if (tk) {
    const { state: _state, ...task } = tk
    editing.value = JSON.parse(JSON.stringify(task))
  } else {
    editing.value = emptyTask()
    addRecord('A')
  }
  extra.value = { ...(editing.value.credentials.extra ?? {}) }
  tab.value = 'basic'
  copyFrom.value = null
  if (tk && copy) {
    copyFrom.value = { key: tk.key ?? '', name: tk.name }
    editing.value.key = ''
    editing.value.name = uniqueName(tk.name, tasks.value.map((x) => x.name))
  }
  zoneErrors.clear()
  editorVisible.value = true
  void nextTick(() => formRef.value?.clearValidate())
}

// openTemplate 按场景模板打开新建表单：预填服务商、IPv4 / IPv6 获取与对应类型的解析记录，域名与凭据由用户填写
function openTemplate(tp: DDNSTemplate) {
  openEditor()
  editing.value.name = t(`ddns.templates.${tp.id}`)
  if (providers.value.some((p) => p.name === tp.provider)) {
    editing.value.provider = tp.provider
  }
  editing.value.records = []
  editing.value.ipv4.enable = false
  editing.value.ipv6.enable = false
  for (const ty of tp.types) {
    addRecord(ty)
  }
  editing.value.ipv4.enable = tp.ipv4
  editing.value.ipv6.enable = tp.ipv6
}

// proxiable 判断记录类型能否开启代理：只有 A/AAAA/CNAME 可以
function proxiable(type: string) {
  return type === 'A' || type === 'AAAA' || type === 'CNAME'
}

// proxyMode 把记录的 proxied 映射成下拉选项：'' 跟随任务、'on' 代理、'off' 仅 DNS
function proxyMode(row: DNSRecord) {
  if (row.proxied == null || !proxiable(row.type)) {
    return ''
  }
  return row.proxied ? 'on' : 'off'
}

function setProxyMode(row: DNSRecord, v: string) {
  if (v === 'on' || v === 'off') {
    row.proxied = v === 'on'
  } else {
    delete row.proxied
  }
}

// recordProxied 返回记录生效的代理状态是否为开启：记录指定的优先，否则按任务凭据中的“代理状态”
function recordProxied(tk: TaskView, rec: DNSRecord) {
  if (!providers.value.find((p) => p.name === tk.provider)?.supportsProxied || !proxiable(rec.type)) {
    return false
  }
  if (rec.proxied != null) {
    return rec.proxied
  }
  return (tk.credentials.extra?.proxied ?? '').trim().toLowerCase() === 'true'
}

function onProviderChange() {
  extra.value = {}
}

// copyRecord 在第 i 条记录后插入一份副本（不带 key，保存时由后端分配），主机记录需改成新的，否则保存时提示记录重复
function copyRecord(i: number) {
  const { key: _k, ...rec } = editing.value.records[i]
  editing.value.records.splice(i + 1, 0, JSON.parse(JSON.stringify(rec)))
}

function addRecord(type: 'A' | 'AAAA') {
  const last = editing.value.records[editing.value.records.length - 1]
  editing.value.records.push({
    enable: true,
    zone: last?.zone ?? '',
    sub: '',
    type,
    value: type === 'A' ? '{ipv4Addr}' : '{ipv6Addr}',
    ttl: 0,
    line: '',
    remark: '',
  })
  if (type === 'AAAA') {
    editing.value.ipv6.enable = true
  } else {
    editing.value.ipv4.enable = true
  }
}

// 批量添加解析记录对话框
const batchVisible = ref(false)
// 同服务商其他任务的主域名，用来拆分批量输入的完整域名
const batchKnownZones = computed(() => [
  ...new Set(tasks.value.filter((tk) => tk.provider === editing.value.provider).flatMap((tk) => tk.records.map((r) => r.zone))),
])
// 默认勾选的记录类型：只启用了 IPv6 获取时为 AAAA，否则为 A
const batchDefaultTypes = computed(() => (editing.value.ipv6.enable && !editing.value.ipv4.enable ? ['AAAA'] : ['A']))

// addBatchRecords 追加批量解析出的记录；新建任务时自动带的空白记录一并去掉，并按需启用 IPv4/IPv6 获取
function addBatchRecords(records: BatchNewRecord[]) {
  editing.value.records = editing.value.records.filter((r) => r.key || r.zone.trim() || r.sub.trim())
  editing.value.records.push(...records)
  if (records.some((r) => r.value.includes('{ipv4Addr}'))) {
    editing.value.ipv4.enable = true
  }
  if (records.some((r) => r.value.includes('{ipv6Addr}'))) {
    editing.value.ipv6.enable = true
  }
  ElMessage.success(t('ddns.batchAdded', { count: records.length }))
}

function onTypeChange(r: DNSRecord) {
  if (r.type === 'A' && (r.value === '' || r.value === '{ipv6Addr}')) {
    r.value = '{ipv4Addr}'
  } else if (r.type === 'AAAA' && (r.value === '' || r.value === '{ipv4Addr}')) {
    r.value = '{ipv6Addr}'
  }
}

// testWebhook 用对话框中尚未保存的任务配置测试调用一次 Webhook：IP 按任务的 IP 来源现取，成功域名为已启用的记录
function testWebhook(cfg: WebhookConfig) {
  return api.post<HookTestResult>('/api/ddns/test-webhook', { ...editing.value, webhook: cfg })
}

async function save() {
  // 必填项先在前端检查：凭据在「基本」页，主域名在「解析记录」页，切到出错的页面后标红并聚焦
  if (!(await validateRecords()) || !(await validateForm(formRef.value, () => void (tab.value = 'basic')))) {
    return
  }
  // 编辑已保存的任务时删掉了已有记录：先确认是否同时从服务商删除，再保存
  const stored = editing.value.key ? tasks.value.find((tk) => tk.key === editing.value.key) : undefined
  const kept = new Set(editing.value.records.map((r) => r.key).filter(Boolean))
  const removed = stored?.records.filter((r) => r.key && !kept.has(r.key)) ?? []
  if (stored && removed.length) {
    askDelete({
      title: t('ddns.removeRecordsTitle'),
      message: t('ddns.removeRecordsMsg', { count: removed.length }),
      domains: removed.map((r) => `${r.type} ${fqdn(r)}`),
      provider: stored.provider,
      confirmText: t('common.save'),
      run: async (remote) => {
        if (remote) {
          // 带上待保存的配置，后端先校验，校验不通过时不删除服务商处的解析
          editing.value.credentials.extra = { ...extra.value }
          const { key: _key, ...task } = editing.value
          await api.post(`/api/ddns/tasks/${stored.key}/remote-delete`, { records: removed.map((r) => r.key), task })
        }
        await doSave()
      },
    })
    return
  }
  try {
    await doSave()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function doSave() {
  editing.value.credentials.extra = { ...extra.value }
  saving.value = true
  try {
    const { key, ...body } = editing.value
    if (key) {
      await api.put(`/api/ddns/tasks/${key}`, body)
    } else {
      await createItem('/api/ddns/tasks', body, copyFrom.value)
    }
    editorVisible.value = false
    ElMessage.success(body.enable && settings.enable ? t('ddns.savedChecking') : t('common.saved'))
    await load()
  } finally {
    saving.value = false
  }
}

async function toggle(tk: TaskView, enable: boolean) {
  try {
    await api.put(`/api/ddns/tasks/${tk.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function sync(tk: TaskView, force: boolean) {
  try {
    await api.post(`/api/ddns/tasks/${tk.key}/sync${force ? '?force=1' : ''}`)
    ElMessage.success(t('ddns.triggered'))
    window.setTimeout(load, 1500)
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// delDlg 为删除确认框的状态；run 按是否勾选“同时从服务商删除”执行删除，失败时保留对话框
const delDlg = reactive({
  visible: false,
  loading: false,
  title: '',
  message: '',
  domains: [] as string[],
  provider: '',
  canRemote: false,
  remote: false,
  confirmText: '',
  run: (async () => {}) as (remote: boolean) => Promise<void>,
})

function askDelete(o: { title: string; message: string; domains: string[]; provider: string; confirmText?: string; run: (remote: boolean) => Promise<void> }) {
  const meta = providers.value.find((p) => p.name === o.provider)
  Object.assign(delDlg, {
    ...o,
    provider: meta?.title ?? o.provider,
    canRemote: !!meta?.supportsDelete,
    remote: !!meta?.supportsDelete && settings.deleteRemote,
    confirmText: o.confirmText ?? t('common.delete'),
    loading: false,
    visible: true,
  })
}

async function confirmDelete() {
  if (delDlg.loading) {
    return
  }
  delDlg.loading = true
  try {
    await delDlg.run(delDlg.canRemote && delDlg.remote)
    delDlg.visible = false
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    delDlg.loading = false
  }
}

function remove(tk: TaskView) {
  askDelete({
    title: t('ddns.deleteTaskTitle'),
    message: t('ddns.confirmDeleteTask', { name: tk.name || t('ddns.unnamedTask'), count: tk.records.length }),
    domains: tk.records.map((r) => `${r.type} ${fqdn(r)}`),
    provider: tk.provider,
    run: async (remote) => {
      if (remote) {
        await api.post(`/api/ddns/tasks/${tk.key}/remote-delete`, { records: [] })
      }
      await api.del(`/api/ddns/tasks/${tk.key}`)
      ElMessage.success(remote ? t('ddns.deletedRemote') : t('common.deleted'))
      await load()
    },
  })
}

// 手机端卡片「更多」菜单里的次要操作，行为与桌面端按钮一致（删除沿用自带的确认对话框）；
// 这些都是写操作，只读账号返回空列表，菜单整个不渲染
function moreItems(tk: TaskView): MoreItem[] {
  if (readonly.value) {
    return []
  }
  const items: MoreItem[] = [{ key: 'force', label: t('ddns.forceSync'), icon: Zap, disabled: !taskActive(tk) || !tk.state.running, run: () => sync(tk, true) }]
  if (tk.records.length > 1) {
    items.push({ key: 'sort', label: t('ddns.sortRecords'), icon: ArrowUpDown, run: () => openRecordSort(tk) })
  }
  items.push({ key: 'dup', label: t('common.duplicate'), icon: CopyPlus, run: () => openEditor(tk, true) })
  items.push({ key: 'del', label: t('common.delete'), icon: Trash2, danger: true, run: () => remove(tk) })
  return items
}

function removeRecord(tk: TaskView, rec: DNSRecord) {
  if (!rec.key) {
    return
  }
  const key = rec.key
  askDelete({
    title: t('ddns.deleteRecord'),
    message: t('ddns.confirmDeleteRecord', { name: fqdn(rec) }),
    domains: [],
    provider: tk.provider,
    run: async (remote) => {
      if (remote) {
        await api.post(`/api/ddns/tasks/${tk.key}/remote-delete`, { records: [key] })
      }
      await api.del(`/api/ddns/tasks/${tk.key}/records/${encodeURIComponent(key)}`)
      ElMessage.success(remote ? t('ddns.deletedRemote') : t('common.deleted'))
      await load()
    },
  })
}

async function saveSettings() {
  try {
    await api.put('/api/ddns/settings', settings)
    await load()
  } catch (e) {
    settings.enable = !settings.enable
    ElMessage.error((e as Error).message)
  }
}

function openSettings() {
  Object.assign(settingsForm, settings)
  settingsVisible.value = true
}

async function submitSettings() {
  settingsSaving.value = true
  try {
    await api.put('/api/ddns/settings', settingsForm)
    Object.assign(settings, settingsForm)
    settingsVisible.value = false
    ElMessage.success(t('ddns.settingsSaved'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    settingsSaving.value = false
  }
}

async function enableModule() {
  enabling.value = true
  settings.enable = true
  await saveSettings()
  enabling.value = false
}

// init 首次加载：任务列表与元数据一起并行请求，首屏只需一次往返；数据一并赋值，避免服务商名称先显示内部名再跳成标题。
// 失败时列表显示错误与重试按钮（重试再次调用 init），轮询照常启动，网络恢复后自动刷新任务列表
async function init() {
  try {
    const [p, i, d, s, tk] = await Promise.all([
      api.get<ProviderMeta[]>('/api/ddns/providers'),
      api.get<NetInterface[]>('/api/ddns/netinterfaces'),
      api.get<{ ipv4URLs: string[]; ipv6URLs: string[] }>('/api/ddns/defaults'),
      api.get<{ enable: boolean; deleteRemote?: boolean }>('/api/ddns/settings'),
      api.get<TaskView[]>('/api/ddns/tasks'),
    ])
    providers.value = p
    interfaces.value = i
    Object.assign(defaults, d)
    settings.enable = s.enable
    settings.deleteRemote = !!s.deleteRemote
    settingsLoaded.value = true
    tasks.value = tk
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await init()
  polling.start()
})
</script>

<style scoped>
/* 空状态的场景模板按钮 */
.tpl-empty-title {
  margin-bottom: 10px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}
.tpl-empty-list {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}
.tpl-empty-list .el-button {
  margin-left: 0;
}
/* 主域名未填的记录：输入框标红 */
.is-error-cell :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px var(--el-color-danger) inset;
}
.del-msg {
  margin: 0 0 8px;
}
.del-list {
  margin: 0 0 12px;
  padding-left: 20px;
  max-height: 180px;
  overflow: auto;
  font-size: 13px;
}
.rec-remark {
  flex-basis: 100%;
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}
.ip-error {
  margin-bottom: 10px;
}
.records {
  border: 1px solid var(--g-border);
  border-radius: 8px;
  overflow: hidden;
}
.records > .meta {
  padding: 10px 12px;
}
.rec {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1.4fr) minmax(0, 1.6fr) auto;
  gap: 6px 16px;
  align-items: center;
  padding: 7px 12px;
  font-size: 13px;
}
.records > * + * {
  border-top: 1px solid var(--g-border);
}
.rec.is-grouped {
  padding-left: 32px;
}
.rec.is-off .rec-name,
.rec.is-off .rec-value {
  opacity: 0.55;
}
.rec-proxied {
  flex: none;
}
.rec-name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 8px;
  min-width: 0;
}
.rec-domain {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rec-value {
  color: var(--el-text-color-regular);
  word-break: break-all;
}
.rec-status {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.rec-status :deep(.status-badge) {
  max-width: 220px;
}
.rec-ops {
  display: flex;
  justify-content: flex-end;
}
.rec-del {
  margin: 0;
}
.doc {
  margin-left: 12px;
}
.w-260 {
  width: 260px;
}
/* 记录编辑行：桌面为表格式网格，移动端为卡片 */
.rec-edit-head,
.rec-edit {
  display: grid;
  grid-template-columns: 44px 100px minmax(0, 1.2fr) 80px minmax(0, 1.1fr) 60px minmax(0, 1fr) 96px 72px;
  gap: 8px;
  align-items: center;
}
.rec-edit-head {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  padding: 0 4px 6px;
}
.rec-edit {
  padding: 6px 4px;
  border-top: 1px solid var(--g-border);
}
.re-label {
  display: none;
}
.re-del {
  display: flex;
  gap: 2px;
}
.re-del .el-button + .el-button {
  margin-left: 0;
}
.re-ttl {
  width: 100%;
}
.records-ops {
  margin-top: 12px;
}
@media (max-width: 767.98px) {
  /* 移动端记录纵向排列，删除按钮固定在右上角 */
  /* 第一行域名与类型，第二行记录值与状态并排；删除按钮固定在右上角 */
  .rec {
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 2px 10px;
    position: relative;
    padding: 6px 40px 6px 12px;
  }
  .rec.is-grouped {
    padding-left: 24px;
  }
  .rec-name {
    grid-column: 1 / -1;
  }
  .rec-status {
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 2px 6px;
  }
  .rec-ops {
    position: absolute;
    top: 2px;
    right: 2px;
  }
  .w-260 {
    width: 100%;
  }
  .doc {
    margin: 6px 0 0;
  }
  .rec-edit-head {
    display: none;
  }
  .rec-edit {
    grid-template-columns: 1fr 1fr;
    gap: 8px 10px;
    padding: 12px;
    margin-bottom: 10px;
    border: 1px solid var(--g-border);
    border-radius: 8px;
    position: relative;
  }
  .re-label {
    display: block;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-bottom: 2px;
  }
  .re-cell:empty {
    display: none;
  }
  .re-enable {
    grid-column: 1 / -1;
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .re-enable .re-label {
    margin: 0;
  }
  .re-del {
    position: absolute;
    top: 6px;
    right: 6px;
    display: flex;
  }
  .re-del + * {
    display: none;
  }
}
</style>
