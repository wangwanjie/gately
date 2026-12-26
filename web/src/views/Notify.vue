<template>
  <div>
    <PageHeader :title="t('notify.title')" doc="modules/notify" :desc="t('notify.desc')" :icon="Bell">
      <el-button v-if="!readonly" :icon="SlidersHorizontal" @click="openSettings">{{ t('notify.settings') }}</el-button>
      <el-button v-if="!readonly" :icon="Plus" @click="openRule()">{{ t('notify.addRule') }}</el-button>
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openChannel()">{{ t('notify.addChannel') }}</el-button>
    </PageHeader>

    <!-- 分区头吸顶范围限于本分区（issue #64） -->
    <section>
      <div class="section-head g-sticky-bar">
        <h3 class="section">{{ t('notify.channels') }}</h3>
        <div class="section-tools">
          <ListTools :gl="glChannels" size="small" />
          <CompactToggle v-model="compactChannels" size="small" />
        </div>
      </div>
      <GroupedList :gl="glChannels" :error="loadError" @retry="load" :compact="compactChannels" grid :empty-text="t('notify.noChannels')">
        <template #item="{ it, item: c, sorting, bind }">
          <EntityCard v-bind="bind" :off="!c.enable" :compact="compactChannels || sorting">
            <template #lead>
              <SortCheck v-if="sorting" :gl="glChannels" :id="it.id" />
              <el-switch v-else :model-value="c.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: c.name || '-' })" @change="(v: string | number | boolean) => toggleChannel(c, Boolean(v))" />
            </template>
            <template #title>{{ c.name }}</template>
            <template #sub>{{ kindLabel(c.kind) }}</template>
            <Field :label="t('notify.target')" mono>{{ channelTarget(c) }}</Field>
            <Field v-if="c.proxy" :label="t('notify.proxy')" mono>{{ proxyLabel(c.proxy) }}</Field>
            <Field v-if="c.remark" :label="t('common.remark')">{{ c.remark }}</Field>
            <template v-if="sorting" #actions>
              <SortMoves :gl="glChannels" :it="it" />
            </template>
            <template v-else #actions>
              <el-button v-if="!readonly" text size="small" :icon="Send" :loading="testing[c.key ?? '']" @click="test(c)">{{ t('common.test') }}</el-button>
              <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openChannel(c)">{{ editText }}</el-button>
              <el-button v-if="!readonly" text size="small" :icon="CopyPlus" @click="openChannel(c, true)">{{ t('common.duplicate') }}</el-button>
              <el-button text size="small" :icon="ScrollText" @click="openObjectLogs(objectTarget('notify', c, { text: true }))">{{ t('logx.object.menu') }}</el-button>
              <el-button v-if="!readonly" text size="small" type="danger" :icon="Trash2" @click="removeChannel(c)">{{ t('common.delete') }}</el-button>
            </template>
          </EntityCard>
        </template>
      </GroupedList>
    </section>

    <section>
      <div class="section-head g-sticky-bar">
        <h3 class="section">{{ t('notify.rules') }}</h3>
        <div class="section-tools">
          <ListTools :gl="glRules" size="small" />
          <CompactToggle v-model="compactRules" size="small" />
        </div>
      </div>
      <GroupedList :gl="glRules" :error="loadError" @retry="load" :compact="compactRules" grid :empty-text="t('notify.noRules')">
        <template #item="{ it, item: r, sorting, bind }">
          <EntityCard v-bind="bind" :off="!r.enable" :compact="compactRules || sorting">
            <template #lead>
              <SortCheck v-if="sorting" :gl="glRules" :id="it.id" />
              <el-switch v-else :model-value="r.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: r.name || '-' })" @change="(v: string | number | boolean) => toggleRule(r, Boolean(v))" />
            </template>
            <template #title>{{ r.name }}</template>
            <template #sub>{{ t('notify.levelAtLeast', { level: levelLabel(r.minLevel) }) }}<span v-if="r.silence">{{ t('notify.silenceSuffix', { seconds: r.silence }) }}</span></template>
            <Field :label="t('notify.events')">
              <div class="tags">
                <el-tag v-for="e in r.events" :key="e" size="small" effect="plain">{{ eventName(e) }}</el-tag>
              </div>
            </Field>
            <Field :label="t('notify.channel')">{{ r.channels.map(channelName).join(t('notify.separator')) || '-' }}</Field>
            <template v-if="sorting" #actions>
              <SortMoves :gl="glRules" :it="it" />
            </template>
            <template v-else #actions>
              <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openRule(r)">{{ editText }}</el-button>
              <el-button v-if="!readonly" text size="small" :icon="CopyPlus" @click="openRule(r, true)">{{ t('common.duplicate') }}</el-button>
              <el-button text size="small" :icon="ScrollText" @click="openObjectLogs(objectTarget('notify', r, { text: true }))">{{ t('logx.object.menu') }}</el-button>
              <el-button v-if="!readonly" text size="small" type="danger" :icon="Trash2" @click="removeRule(r)">{{ t('common.delete') }}</el-button>
            </template>
          </EntityCard>
        </template>
      </GroupedList>
    </section>

    <h3 class="section">{{ t('notify.recentDeliveries') }}</h3>
    <!-- 重试用尽仍失败、等待渠道恢复后补推的通知 -->
    <el-alert v-if="pending.length" type="warning" :closable="false" show-icon class="pending-alert">
      <template #title>
        <span>{{ t('notify.pendingCount', { n: pending.length }) }}</span>
        <span class="pending-channels">{{ pendingChannels }}</span>
        <el-popconfirm v-if="!readonly" :title="t('notify.clearPendingConfirm')" @confirm="clearPending">
          <template #reference>
            <el-button link type="primary" size="small">{{ t('notify.clearPending') }}</el-button>
          </template>
        </el-popconfirm>
      </template>
    </el-alert>
    <el-table :data="history" size="small" stripe :empty-text="t('notify.noDeliveries')">
      <template v-if="loadError" #empty>
        <LoadError compact :error="loadError" @retry="load" />
      </template>
      <el-table-column :label="t('notify.time')" width="170">
        <template #default="{ row }">{{ new Date(row.time).toLocaleString() }}</template>
      </el-table-column>
      <el-table-column :label="t('notify.event')" min-width="200" prop="title" show-overflow-tooltip />
      <el-table-column :label="t('notify.rule')" width="140" prop="rule" show-overflow-tooltip />
      <el-table-column :label="t('notify.channel')" width="140" prop="channel" show-overflow-tooltip />
      <!-- 结果列固定在右侧，手机上不用横向滑动就能看到是否发送成功 -->
      <el-table-column :label="t('logx.object.menu')" width="80" align="center">
        <template #default="{ row }">
          <el-button v-if="row.rid" text size="small" :icon="Link2" :title="t('logx.notify.relatedTip')" :aria-label="t('logx.notify.relatedTip')" data-test="notify-related" @click="openObjectLogs(relatedTarget(row.rid))" />
          <span v-else class="muted" :title="t('logx.notify.noRid')">-</span>
        </template>
      </el-table-column>
      <el-table-column :label="t('notify.result')" width="110" fixed="right">
        <template #default="{ row }">
          <StatusBadge v-if="row.ok" type="running" :text="row.backfill ? t('notify.backfilled') : t('notify.success')" :title="attemptsTitle(row)" />
          <StatusBadge v-else-if="row.queued" type="warn" :text="t('notify.queued')" :title="failTitle(row)" />
          <StatusBadge v-else type="error" :text="t('notify.failed')" :title="failTitle(row)" />
        </template>
      </el-table-column>
    </el-table>

    <LogCard url="/api/notify/logs" :clearable="!readonly" />

    <el-dialog v-model="channelVisible" :title="readonly ? t('viewState.viewItem') : editingChannel.key ? t('notify.editChannel') : t('notify.addChannel')" width="560px" :fullscreen="isMobile">
      <CopyHint :from="copyChannelFrom" :secrets="editingChannel.hasSecret" />
      <el-form :model="editingChannel" label-width="100px" :label-position="labelPosition" :disabled="readonly">
        <el-form-item :label="t('common.name')"><el-input v-model="editingChannel.name" /></el-form-item>
        <GroupInput v-model="editingChannel.group" :groups="glChannels.groupNames.value" />
        <el-form-item :label="t('notify.type')">
          <el-select v-model="editingChannel.kind" :disabled="!!editingChannel.key" style="width: 100%">
            <el-option v-for="k in kinds" :key="k.value" :label="k.label" :value="k.value" />
          </el-select>
        </el-form-item>

        <template v-if="editingChannel.kind === 'webhook'">
          <el-form-item :label="t('notify.requestUrl')"><el-input v-model="editingChannel.webhook.url" placeholder="https://example.com/hook" /></el-form-item>
          <el-form-item :label="t('notify.requestMethod')">
            <el-select v-model="editingChannel.webhook.method" style="width: 120px">
              <el-option v-for="m in ['GET', 'POST', 'PUT', 'PATCH']" :key="m" :label="m" :value="m" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('notify.requestHeaders')"><el-input v-model="headersText" type="textarea" :rows="2" :placeholder="t('notify.headersPlaceholder')" /></el-form-item>
          <el-form-item v-if="editingChannel.webhook.method !== 'GET'" :label="t('notify.requestBody')">
            <el-input v-model="editingChannel.webhook.body" type="textarea" :rows="4" class="mono" />
          </el-form-item>
          <el-form-item :label="t('notify.variables')">
            <div class="form-help mono">{title} {server} {message} {text} {type} {source} {level} {time}</div>
          </el-form-item>
          <el-form-item :label="t('hookTest.label')">
            <HookTestButton
              kind="webhook"
              :disabled="!editingChannel.webhook.url.trim()"
              :templates="webhookTemplates(editingChannel.webhook)"
              :run="testWebhook"
            />
            <div class="form-help">{{ t('notify.testWebhookHelp') }}</div>
          </el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'telegram'">
          <el-form-item label="Bot Token"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
          <el-form-item label="Chat ID"><el-input v-model="editingChannel.target" /></el-form-item>
          <el-form-item :label="t('notify.apiUrl')"><el-input v-model="editingChannel.url" :placeholder="t('notify.telegramUrlPlaceholder')" /></el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'bark'">
          <el-form-item :label="t('notify.deviceKey')"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
          <el-form-item :label="t('notify.serviceUrl')"><el-input v-model="editingChannel.url" :placeholder="t('notify.barkUrlPlaceholder')" /></el-form-item>
          <el-form-item :label="t('notify.barkCipher')">
            <el-select :model-value="editingChannel.cipherMode || 'off'" style="width: 180px" data-testid="bark-cipher-mode" @update:model-value="onCipherModeChange">
              <el-option :label="t('notify.barkCipherOff')" value="off" />
              <el-option label="GCM" value="GCM" />
              <el-option label="CBC" value="CBC" />
              <el-option label="ECB" value="ECB" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="editingChannel.cipherMode" :label="t('notify.barkCipherKey')">
            <SecretInput v-model="editingChannel.cipherKey" :reveal="cipherKeyReveal" :placeholder="cipherKeyHint || t('notify.barkCipherKeyPlaceholder')" />
            <div class="form-help" data-testid="bark-cipher-help">{{ barkCipherHelp }}</div>
            <!-- ECB 不使用 IV，相同明文得到相同密文：选中时提示风险 -->
            <el-alert v-if="editingChannel.cipherMode === 'ECB'" class="ecb-warn" type="warning" :closable="false" show-icon :title="t('notify.barkCipherEcbWarn')" data-testid="bark-ecb-warn" />
          </el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'ntfy'">
          <el-form-item :label="t('notify.serviceUrl')"><el-input v-model="editingChannel.url" :placeholder="t('notify.ntfyUrlPlaceholder')" /></el-form-item>
          <el-form-item :label="t('notify.topic')"><el-input v-model="editingChannel.target" /></el-form-item>
          <el-form-item :label="t('notify.accessToken')"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'gotify'">
          <el-form-item :label="t('notify.serviceUrl')"><el-input v-model="editingChannel.url" placeholder="https://gotify.example.com" /></el-form-item>
          <el-form-item :label="t('notify.appToken')"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'pushover'">
          <el-form-item :label="t('notify.appToken')"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
          <el-form-item :label="t('notify.userKey')"><el-input v-model="editingChannel.target" /></el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'discord' || editingChannel.kind === 'slack'">
          <el-form-item :label="t('notify.webhookUrl')"><el-input v-model="editingChannel.url" placeholder="https://..." /></el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'serverchan'">
          <el-form-item label="SendKey"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'pushplus'">
          <el-form-item label="Token"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'wpush'">
          <el-form-item label="API Key"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
          <el-form-item :label="t('notify.wpushChannels')">
            <el-select v-model="wpushChannels" multiple filterable allow-create default-first-option placeholder="wechat" style="width: 100%" data-testid="wpush-channels">
              <el-option v-for="c in WPUSH_CHANNELS" :key="c" :label="c" :value="c" />
            </el-select>
            <div class="form-help">{{ t('notify.wpushChannelsHelp') }}</div>
          </el-form-item>
        </template>

        <template v-else-if="editingChannel.kind === 'smtp'">
          <el-form-item :label="t('notify.server')"><el-input v-model="editingChannel.host" placeholder="smtp.example.com" /></el-form-item>
          <el-form-item :label="t('notify.security')">
            <el-select v-model="editingChannel.security" style="width: 180px">
              <el-option :label="t('notify.starttls')" value="starttls" />
              <el-option :label="t('notify.tls')" value="tls" />
              <el-option :label="t('notify.noEncryption')" value="none" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="editingChannel.security !== 'none'" label=" ">
            <el-checkbox v-model="editingChannel.insecureSkipVerify">{{ t('notify.skipVerify') }}</el-checkbox>
            <div class="form-help">{{ t('notify.skipVerifyHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('notify.port')"><el-input-number v-model="editingChannel.port" :min="0" :max="65535" /></el-form-item>
          <el-form-item :label="t('notify.user')"><el-input v-model="editingChannel.user" /></el-form-item>
          <el-form-item :label="t('notify.password')"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
          <el-form-item :label="t('notify.from')"><el-input v-model="editingChannel.from" :placeholder="t('notify.fromPlaceholder')" /></el-form-item>
          <el-form-item :label="t('notify.fromName')"><el-input v-model="editingChannel.fromName" maxlength="64" :placeholder="t('notify.fromNamePlaceholder')" /></el-form-item>
          <el-form-item :label="t('notify.to')"><el-input v-model="editingChannel.target" :placeholder="t('notify.toPlaceholder')" /></el-form-item>
        </template>

        <!-- 飞书企业自建应用机器人：用 App ID / App Secret 换取凭证后按接收者发送（issue #228） -->
        <template v-else-if="editingChannel.kind === 'feishuapp'">
          <el-form-item label="App ID"><el-input v-model="editingChannel.user" placeholder="cli_..." /></el-form-item>
          <el-form-item label="App Secret"><SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" /></el-form-item>
          <el-form-item :label="t('notify.feishuReceivers')">
            <el-input v-model="editingChannel.target" :placeholder="t('notify.feishuReceiversPlaceholder')" data-testid="feishu-receivers" />
            <div class="form-help">{{ t('notify.feishuReceiversHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('notify.apiUrl')"><el-input v-model="editingChannel.url" :placeholder="t('notify.feishuUrlPlaceholder')" /></el-form-item>
        </template>

        <template v-else>
          <el-form-item :label="t('notify.botUrl')"><el-input v-model="editingChannel.url" placeholder="https://..." /></el-form-item>
          <el-form-item v-if="editingChannel.kind !== 'wecom'" :label="t('notify.signSecret')">
            <SecretInput v-model="editingChannel.secret" :reveal="secretReveal" :placeholder="secretHint" />
            <div class="form-help">{{ t('notify.signHelp') }}</div>
          </el-form-item>
        </template>

        <el-form-item :label="t('notify.proxy')">
          <ProxyInput v-model="editingChannel.proxy" inherit :owner="editingChannel" />
          <div class="form-help">{{ editingChannel.kind === 'smtp' ? t('notify.proxySmtpHelp') : t('notify.proxyChannelHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editingChannel.remark" /></el-form-item>
        <el-form-item :label="t('common.enable')"><el-switch v-model="editingChannel.enable" /></el-form-item>
      </el-form>
      <template #footer>
        <EditFooter @cancel="channelVisible = false" @save="saveChannel" />
      </template>
    </el-dialog>

    <!-- 通知中心的全局设置：各渠道默认代理、重试与补推（服务器名称统一在概览页设置） -->
    <el-dialog v-model="settingsVisible" :title="t('notify.settings')" width="560px" :fullscreen="isMobile">
      <el-form label-width="110px" :label-position="labelPosition">
        <el-form-item :label="t('notify.proxy')">
          <ProxyInput v-model="settingsDraft.proxy" :owner="settingsDraft" />
          <div class="form-help">{{ t('notify.proxyGlobalHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('notify.retries')">
          <el-input-number v-model="settingsDraft.retries" :min="0" :max="10" :step="1" step-strictly controls-position="right" />
          <div class="form-help">{{ t('notify.retriesHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('notify.backfillHours')">
          <el-input-number v-model="settingsDraft.backfillHours" :min="0" :max="168" :step="1" step-strictly controls-position="right" />
          <div class="form-help">{{ t('notify.backfillHoursHelp') }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="settingsVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="savingSettings" @click="saveSettings">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="ruleVisible" :title="readonly ? t('viewState.viewItem') : editingRule.key ? t('notify.editRule') : t('notify.addRule')" width="560px" :fullscreen="isMobile">
      <CopyHint :from="copyRuleFrom" />
      <el-form :model="editingRule" label-width="100px" :label-position="labelPosition" :disabled="readonly">
        <el-form-item v-if="!editingRule.key" :label="t('notify.template')">
          <div class="tpl-list">
            <el-tooltip v-for="tpl in ruleTemplates" :key="tpl.id" :content="tpl.desc" placement="top">
              <el-button size="small" round @click="applyTemplate(tpl)">{{ tpl.name }}</el-button>
            </el-tooltip>
          </div>
        </el-form-item>
        <el-form-item :label="t('common.name')"><el-input v-model="editingRule.name" /></el-form-item>
        <GroupInput v-model="editingRule.group" :groups="glRules.groupNames.value" />
        <el-form-item :label="t('notify.events')">
          <el-select v-model="editingRule.events" multiple filterable allow-create default-first-option style="width: 100%" :placeholder="t('notify.eventsPlaceholder')">
            <el-option :label="t('notify.allEvents')" value="*" />
            <el-option v-for="et in eventTypes" :key="et.type" :label="et.name" :value="et.type" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('notify.minLevel')">
          <el-select v-model="editingRule.minLevel" style="width: 140px">
            <el-option :label="t('notify.levelInfo')" value="info" />
            <el-option :label="t('notify.levelWarn')" value="warn" />
            <el-option :label="t('notify.levelError')" value="error" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('notify.channel')">
          <el-select v-model="editingRule.channels" multiple style="width: 100%" :placeholder="t('notify.channelsPlaceholder')">
            <el-option v-for="c in channels" :key="c.key" :label="c.name" :value="c.key ?? ''" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('notify.silence')">
          <el-input-number v-model="editingRule.silence" :min="0" :step="60" />
          <div class="form-help">{{ t('notify.silenceHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('common.enable')"><el-switch v-model="editingRule.enable" /></el-form-item>
      </el-form>
      <template #footer>
        <EditFooter @cancel="ruleVisible = false" @save="saveRule" />
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Bell, CopyPlus, Eye, Link2, Pencil, Plus, ScrollText, Send, SlidersHorizontal, Trash2 } from 'lucide-vue-next'
import { objectTarget, openObjectLogs, relatedTarget } from '../objectLogs'
import { api, errorText } from '../api'
import { confirmImpact } from '../composables/useImpactConfirm'
import { SECRET_MASK, secretOf } from '../secrets'
import SecretInput from '../components/SecretInput.vue'
import ProxyInput from '../components/ProxyInput.vue'
import HookTestButton from '../components/HookTestButton.vue'
import { proxyLabel } from '../proxy'
import { webhookTemplates, type HookTestResult } from '../hookTest'
import PageHeader from '../components/PageHeader.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import LoadError from '../components/LoadError.vue'
import GroupInput from '../components/GroupInput.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupedList } from '../composables/useGroupSort'
import CompactToggle from '../components/CompactToggle.vue'
import { useCompactView } from '../composables/useCompactView'
import Field from '../components/Field.vue'
import StatusBadge from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import EditFooter from '../components/EditFooter.vue'
import { isReadonly as readonly } from '../nav'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import { useFormLayout } from '../composables/useIsMobile'
import { useListText, splitLines } from '../composables/useListText'
import { usePolling } from '../composables/usePolling'

interface WebhookCfg {
  enable: boolean
  url: string
  method: string
  headers: string[]
  body: string
  successContent: string[]
  timeout: number
  insecureSkipVerify: boolean
}

interface Channel {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  enable: boolean
  kind: string
  url: string
  secret: string
  hasSecret?: boolean
  // cipherMode 为 Bark 推送加密模式（GCM、CBC、ECB），留空不加密；cipherKey 的长度决定 AES-128/192/256
  cipherMode?: string
  cipherKey?: string
  hasCipherKey?: boolean
  target: string
  host: string
  port: number
  security: string
  // insecureSkipVerify 为 SMTP 不校验服务器证书
  insecureSkipVerify?: boolean
  user: string
  from: string
  fromName?: string
  webhook: WebhookCfg
  // proxy 为该渠道的代理：留空跟随通知设置，direct 直连，update 使用全局更新代理，或代理地址
  proxy: string
  remark: string
}

interface Rule {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  enable: boolean
  events: string[]
  minLevel: string
  channels: string[]
  silence: number
}

interface EventType {
  type: string
  name: string
  level: string
}

interface DeliveryRecord {
  time: string
  type: string
  title: string
  rule: string
  channel: string
  ok: boolean
  error?: string
  // attempts 为本次投递共尝试的次数；queued 为重试用尽后已排队等待补推；backfill 为补推的记录
  attempts?: number
  queued?: boolean
  backfill?: boolean
  // 触发通知的那次执行或请求的关联 ID
  rid?: string
}

interface PendingItem {
  id: string
  channel: string
  title: string
  queued: string
  attempts: number
  error?: string
}

const { t } = useI18n()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
// 渠道类型选项：标题随界面语言变化，因此用 computed
const kinds = computed(() => [
  { value: 'webhook', label: 'Webhook' },
  { value: 'telegram', label: 'Telegram' },
  { value: 'bark', label: 'Bark' },
  { value: 'wecom', label: t('notify.kindWecom') },
  { value: 'dingtalk', label: t('notify.kindDingtalk') },
  { value: 'feishu', label: t('notify.kindFeishu') },
  { value: 'feishuapp', label: t('notify.kindFeishuApp') },
  { value: 'smtp', label: t('notify.kindSmtp') },
  { value: 'ntfy', label: 'ntfy' },
  { value: 'gotify', label: 'Gotify' },
  { value: 'pushover', label: 'Pushover' },
  { value: 'discord', label: 'Discord' },
  { value: 'slack', label: 'Slack' },
  { value: 'serverchan', label: 'Server酱' },
  { value: 'pushplus', label: 'PushPlus' },
  { value: 'wpush', label: 'WPush' },
])

// WPush 的接收渠道代码，保存为逗号分隔的 target；sms、mail 按条扣 WPush 积分
const WPUSH_CHANNELS = ['wechat', 'app', 'sms', 'mail', 'webhook', 'dingtalk', 'feishu', 'wechat_work', 'clawbot', 'qqbot']
const wpushChannels = computed<string[]>({
  get: () => editingChannel.value.target.split(',').map((x) => x.trim()).filter(Boolean),
  set: (v) => {
    editingChannel.value.target = v.map((x) => x.trim().toLowerCase()).filter(Boolean).join(',')
  },
})

// 内置规则模板：点击后预填表单，仍需选择渠道后保存
const ruleTemplates = computed(() => [
  { id: 'critical', name: t('notify.tpl.critical.name'), desc: t('notify.tpl.critical.desc'), events: ['ddns.failed', 'ssl.renew_failed', 'ssl.deploy_failed', 'upstream.down', 'process.exited', 'backup.failed', 'docker.exited', 'cron.failed'], minLevel: 'warn', silence: 600 },
  { id: 'cert', name: t('notify.tpl.cert.name'), desc: t('notify.tpl.cert.desc'), events: ['ssl.expiring', 'ssl.renew_failed', 'ssl.deploy_failed'], minLevel: 'warn', silence: 86400 },
  { id: 'address', name: t('notify.tpl.address.name'), desc: t('notify.tpl.address.desc'), events: ['ddns.changed', 'stun.changed'], minLevel: 'info', silence: 0 },
  { id: 'health', name: t('notify.tpl.health.name'), desc: t('notify.tpl.health.desc'), events: ['upstream.down', 'upstream.up', 'docker.exited', 'process.exited'], minLevel: 'info', silence: 300 },
  { id: 'security', name: t('notify.tpl.security.name'), desc: t('notify.tpl.security.desc'), events: ['auth.failed', 'auth.banned', 'guard.banned', 'login.success', 'login.newip', 'audit.access'], minLevel: 'info', silence: 0 },
  { id: 'perf', name: t('notify.tpl.perf.name'), desc: t('notify.tpl.perf.desc'), events: ['perf.alert', 'perf.recovered'], minLevel: 'info', silence: 0 },
  { id: 'updates', name: t('notify.tpl.updates.name'), desc: t('notify.tpl.updates.desc'), events: ['system.security', 'system.update', 'program.update', 'docker.update'], minLevel: 'info', silence: 0 },
  { id: 'changes', name: t('notify.tpl.changes.name'), desc: t('notify.tpl.changes.desc'), events: ['audit.change', 'config.rolledback'], minLevel: 'info', silence: 0 },
])

function applyTemplate(tpl: { name: string; events: string[]; minLevel: string; silence: number }) {
  editingRule.value.name = tpl.name
  editingRule.value.events = [...tpl.events]
  editingRule.value.minLevel = tpl.minLevel
  editingRule.value.silence = tpl.silence
}

const { isMobile, labelPosition } = useFormLayout()
const channels = ref<Channel[]>([])
const rules = ref<Rule[]>([])
// 渠道与规则各自的视图、分组与排序
const compactChannels = useCompactView('notify.channels')
const compactRules = useCompactView('notify.rules')
const glChannels = useGroupedList<Channel>({
  storageKey: 'notify.channels.groups',
  items: () => channels.value,
  base: '/api/notify/channels',
  reload: load,
  matches: (c, q) => [c.name, c.group ?? '', c.remark, kindLabel(c.kind)].join('\n').toLowerCase().includes(q),
})
const glRules = useGroupedList<Rule>({
  storageKey: 'notify.rules.groups',
  items: () => rules.value,
  base: '/api/notify/rules',
  reload: load,
  matches: (r, q) => [r.name, r.group ?? ''].join('\n').toLowerCase().includes(q),
})
const eventTypes = ref<EventType[]>([])
const history = ref<DeliveryRecord[]>([])
const testing = reactive<Record<string, boolean>>({})
const channelVisible = ref(false)
const ruleVisible = ref(false)
const editingChannel = ref<Channel>(emptyChannel())
const editingRule = ref<Rule>(emptyRule())
// 复制通知渠道、通知规则时的模板，普通新增与编辑时为 null
const copyChannelFrom = ref<CopySource | null>(null)
const copyRuleFrom = ref<CopySource | null>(null)
// 定时刷新，标签页在后台时暂停
const polling = usePolling(load, 15000)
// 只读账号：编辑按钮改为「查看」，弹窗表单整体禁用、底部只留关闭（后端对写操作返回 403）
const editText = computed(() => (readonly.value ? t('viewState.view') : t('common.edit')))

// secretReveal 取回已保存渠道的密钥明文，新渠道没有可取回的内容
// 查看密钥明文时取自哪个渠道：复制时为模板，提交占位符即沿用模板的密钥
const channelSecretKey = computed(() => editingChannel.value.key || copyChannelFrom.value?.key)
const secretReveal = computed(() => secretOf(channelSecretKey.value && `/api/notify/channels/${channelSecretKey.value}/secrets`, 'secret'))
const secretHint = computed(() => (editingChannel.value.hasSecret ? t('notify.secretSet') : ''))
// Bark 加密密钥与设备 Key 一样用占位符表示“已设置”，点击显示时取回明文
const cipherKeyReveal = computed(() => secretOf(channelSecretKey.value && `/api/notify/channels/${channelSecretKey.value}/secrets`, 'cipherKey'))
const cipherKeyHint = computed(() => (editingChannel.value.hasCipherKey ? t('notify.secretSet') : ''))
// 按已输入的密钥长度提示当前对应的算法，长度不合法时给出要求
const barkCipherHelp = computed(() => {
  const key = editingChannel.value.cipherKey ?? ''
  if (key === SECRET_MASK) {
    return t('notify.barkCipherKeyHelp')
  }
  const bytes = new TextEncoder().encode(key).length
  const algo: Record<number, string> = { 16: 'AES-128', 24: 'AES-192', 32: 'AES-256' }
  if (!key) {
    return t('notify.barkCipherKeyHelp')
  }
  return algo[bytes] ? t('notify.barkCipherAlgo', { algo: algo[bytes], n: bytes }) : t('notify.barkCipherBadLen', { n: bytes })
})
// 下拉里「不加密」用 off 表示（空字符串会被显示成占位提示），写回渠道时转成空值；关闭加密时同时清掉密钥输入，
// 避免残留的占位符或旧值被提交
function onCipherModeChange(mode: string) {
  if (mode === 'off') {
    editingChannel.value.cipherMode = ''
    editingChannel.value.cipherKey = ''
    return
  }
  editingChannel.value.cipherMode = mode
}
// 输入框保留原始文本，回车可正常换行（见 useListText）
const headersText = useListText(() => editingChannel.value.webhook.headers, (v) => (editingChannel.value.webhook.headers = v), { split: splitLines })

function emptyChannel(): Channel {
  return {
    name: '',
    enable: true,
    kind: 'telegram',
    url: '',
    secret: '',
    target: '',
    host: '',
    port: 0,
    security: 'starttls',
    insecureSkipVerify: false,
    user: '',
    from: '',
    fromName: '',
    webhook: { enable: true, url: '', method: 'POST', headers: [], body: '{"text":"{title}\\n{text}"}', successContent: [], timeout: 0, insecureSkipVerify: false },
    proxy: '',
    remark: '',
    cipherMode: '',
    cipherKey: '',
  }
}

function emptyRule(): Rule {
  return { name: '', enable: true, events: [], minLevel: 'info', channels: [], silence: 300 }
}

function kindLabel(k: string) {
  return kinds.value.find((x) => x.value === k)?.label ?? k
}

function levelLabel(l: string) {
  return ({ info: t('notify.levelInfo'), warn: t('notify.levelWarn'), error: t('notify.levelError') } as Record<string, string>)[l] ?? l
}

function eventName(e: string) {
  if (e === '*') {
    return t('notify.allEvents')
  }
  return eventTypes.value.find((et) => et.type === e)?.name ?? e
}

function channelName(key: string) {
  return channels.value.find((c) => c.key === key)?.name ?? t('notify.deleted')
}

function channelTarget(c: Channel) {
  switch (c.kind) {
    case 'webhook':
      return c.webhook.url
    case 'telegram':
      return `Chat ${c.target}`
    case 'bark':
      return c.url || 'api.day.app'
    case 'smtp':
      return `${c.target} via ${c.host}:${c.port}`
    case 'ntfy':
      return `${c.url || 'ntfy.sh'}/${c.target}`
    case 'pushover':
    case 'serverchan':
    case 'pushplus':
      return kindLabel(c.kind)
    case 'feishuapp':
      return c.target
    case 'wpush':
      return `${kindLabel(c.kind)} · ${c.target || 'wechat'}`
    default:
      return c.url
  }
}

// ---- 通知设置 ----
const settingsVisible = ref(false)
const savingSettings = ref(false)
// 重试次数与补推保留时长：未设置时服务端使用默认值 3 次、24 小时
const DEFAULT_RETRIES = 3
const DEFAULT_BACKFILL_HOURS = 24
const settingsDraft = ref({ proxy: '', retries: DEFAULT_RETRIES, backfillHours: DEFAULT_BACKFILL_HOURS })

async function openSettings() {
  try {
    const s = await api.get<{ proxy?: string; retries?: number; backfillHours?: number }>('/api/notify/settings')
    settingsDraft.value = {
      proxy: s.proxy ?? '',
      retries: s.retries ?? DEFAULT_RETRIES,
      backfillHours: s.backfillHours ?? DEFAULT_BACKFILL_HOURS,
    }
    settingsVisible.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function saveSettings() {
  savingSettings.value = true
  try {
    const d = settingsDraft.value
    await api.put('/api/notify/settings', {
      proxy: d.proxy.trim(),
      retries: d.retries ?? DEFAULT_RETRIES,
      backfillHours: d.backfillHours ?? DEFAULT_BACKFILL_HOURS,
    })
    settingsVisible.value = false
    ElMessage.success(t('common.saved'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    savingSettings.value = false
  }
}

// ---- 投递结果与待补推 ----
const pending = ref<PendingItem[]>([])
// 积压通知所在的渠道及条数，例如「Telegram ×3、邮件 ×1」
const pendingChannels = computed(() => {
  const n = new Map<string, number>()
  for (const p of pending.value) {
    n.set(p.channel, (n.get(p.channel) ?? 0) + 1)
  }
  return [...n].map(([c, k]) => `${c} ×${k}`).join(t('notify.separator'))
})

function attemptsTitle(row: DeliveryRecord) {
  return row.attempts && row.attempts > 1 ? t('notify.attempts', { n: row.attempts }) : undefined
}

function failTitle(row: DeliveryRecord) {
  const a = attemptsTitle(row)
  return a ? `${a}\n${row.error ?? ''}` : row.error
}

async function clearPending() {
  try {
    await api.del('/api/notify/pending')
    pending.value = []
    ElMessage.success(t('notify.pendingCleared'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function load() {
  try {
    const [c, r, h, p] = await Promise.all([
      api.get<Channel[]>('/api/notify/channels'),
      api.get<Rule[]>('/api/notify/rules'),
      api.get<DeliveryRecord[]>('/api/notify/history'),
      api.get<PendingItem[]>('/api/notify/pending'),
    ])
    channels.value = c
    rules.value = r
    history.value = h
    pending.value = p
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  }
}

// openChannel 打开渠道编辑框：copy 为 true 时以 c 为模板新建副本，密钥沿用模板
function openChannel(c?: Channel, copy = false) {
  editingChannel.value = c ? { ...emptyChannel(), ...JSON.parse(JSON.stringify(c)) } : emptyChannel()
  // 接口不返回已保存的密钥（留空表示保持原值）；用占位符表示“已设置”，点击显示时再取回明文
  if (c?.hasSecret) {
    editingChannel.value.secret = SECRET_MASK
  }
  if (c?.hasCipherKey) {
    editingChannel.value.cipherKey = SECRET_MASK
  }
  copyChannelFrom.value = null
  if (c && copy) {
    copyChannelFrom.value = { key: c.key ?? '', name: c.name }
    editingChannel.value.key = ''
    editingChannel.value.name = uniqueName(c.name, channels.value.map((x) => x.name))
  }
  channelVisible.value = true
}

// openRule 打开规则编辑框：copy 为 true 时以 r 为模板新建副本
function openRule(r?: Rule, copy = false) {
  editingRule.value = r ? JSON.parse(JSON.stringify(r)) : emptyRule()
  copyRuleFrom.value = null
  if (r && copy) {
    copyRuleFrom.value = { key: r.key ?? '', name: r.name }
    editingRule.value.key = ''
    editingRule.value.name = uniqueName(r.name, rules.value.map((x) => x.name))
  }
  ruleVisible.value = true
}

// testWebhook 用对话框中尚未保存的 Webhook 渠道配置发送一条测试通知，返回请求与响应
function testWebhook() {
  return api.post<HookTestResult>('/api/notify/channels/test-webhook', { proxy: editingChannel.value.proxy, webhook: editingChannel.value.webhook })
}

async function saveChannel() {
  try {
    const { key, hasSecret: _h, hasCipherKey: _hc, ...body } = editingChannel.value
    // 未查看也未修改的密钥仍是占位符，按原接口约定提交空值以保持原值；
    // 复制时原样提交占位符由后端沿用模板的密钥，留空则表示副本不要密钥
    if (body.secret === SECRET_MASK && !copyChannelFrom.value) {
      body.secret = ''
    }
    if (body.cipherKey === SECRET_MASK && !copyChannelFrom.value) {
      body.cipherKey = ''
    }
    if (key) {
      await api.put(`/api/notify/channels/${key}`, body)
    } else {
      await createItem('/api/notify/channels', body, copyChannelFrom.value)
    }
    channelVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function saveRule() {
  try {
    const { key, ...body } = editingRule.value
    if (key) {
      await api.put(`/api/notify/rules/${key}`, body)
    } else {
      await createItem('/api/notify/rules', body, copyRuleFrom.value)
    }
    ruleVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function toggleChannel(c: Channel, enable: boolean) {
  if (!enable && !(await confirmImpact({ kind: 'channel', key: c.key ?? '', name: c.name, action: 'disable' }))) {
    return
  }
  try {
    await api.put(`/api/notify/channels/${c.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function toggleRule(r: Rule, enable: boolean) {
  // 停用前列出之后不再有任何规则推送的事件；没有这类事件时直接停用
  if (!enable && !(await confirmImpact({ kind: 'notifyRule', key: r.key ?? '', name: r.name, action: 'disable' }))) {
    return
  }
  try {
    await api.put(`/api/notify/rules/${r.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeChannel(c: Channel) {
  if (!(await confirmImpact({ kind: 'channel', key: c.key ?? '', name: c.name, action: 'delete', message: t('notify.confirmDeleteChannel') }))) {
    return
  }
  try {
    await api.del(`/api/notify/channels/${c.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeRule(r: Rule) {
  if (!(await confirmImpact({ kind: 'notifyRule', key: r.key ?? '', name: r.name, action: 'delete', message: t('notify.confirmDeleteRule') }))) {
    return
  }
  try {
    await api.del(`/api/notify/rules/${r.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function test(c: Channel) {
  const k = c.key ?? ''
  testing[k] = true
  try {
    await api.post(`/api/notify/channels/${k}/test`)
    ElMessage.success(t('notify.testSent'))
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    testing[k] = false
    await load()
  }
}

onMounted(async () => {
  try {
    eventTypes.value = await api.get('/api/notify/event-types')
  } catch {
    // 事件类型读取失败不阻止列表加载；列表本身失败时显示错误
  }
  await load()
  polling.start()
})
</script>

<style scoped>
.ecb-warn {
  margin-top: var(--g-space-2);
}
.pending-alert {
  margin-bottom: var(--g-space-4);
}
.pending-alert :deep(.el-alert__title) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-4);
}
.pending-channels {
  color: var(--el-text-color-secondary);
  word-break: break-all;
}
.section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3) var(--g-space-5);
}
.section-tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.tpl-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.section {
  margin: 22px 0 var(--g-space-4);
  font-size: 15px;
  font-weight: 600;
}
.tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-1);
}
</style>
