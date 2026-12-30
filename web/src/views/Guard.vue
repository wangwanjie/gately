<template>
  <div>
    <PageHeader :title="t('guard.title')" doc="modules/guard" :desc="t('guard.desc')" :icon="ShieldBan">
      <el-button :icon="RefreshCw" @click="loadAll">{{ t('common.refresh') }}</el-button>
      <el-button v-if="!readonly" type="primary" :icon="Ban" @click="openBan">{{ t('guard.ban.add') }}</el-button>
    </PageHeader>

    <!-- 防火墙状态 -->
    <GuardFirewallCard v-if="status" :status="status" />

    <el-tabs v-model="tab" class="guard-tabs">
      <!-- 封禁列表 -->
      <el-tab-pane :label="t('guard.tabs.bans', { count: bans.length })" name="bans">
        <div ref="banBar" class="toolbar g-sticky-bar">
          <el-input v-model="filter" :placeholder="t('guard.ban.search')" clearable class="search" :prefix-icon="Search" />
        </div>
        <!-- 只渲染当前页：封禁积累到数千条时一次性渲染会让页面卡死（issue #73） -->
        <LoadError v-if="loadError && bans.length" bar :error="loadError" class="table-load-error" @retry="loadAll" />
        <ListSkeleton v-if="!loaded" :rows="3" />
        <el-table v-else :data="banPager.rows.value" :empty-text="t('guard.ban.empty')" size="small" class="ban-table" row-key="key">
          <template v-if="loadError" #empty>
            <LoadError compact :error="loadError" @retry="loadAll" />
          </template>
          <el-table-column :label="t('guard.ban.address')" min-width="170">
            <template #default="{ row }"><span class="mono">{{ row.key }}</span> <IpGeo :ip="row.key" /></template>
          </el-table-column>
          <el-table-column :label="t('guard.ban.source')" min-width="140">
            <template #default="{ row }">
              <el-tag size="small" :type="sourceTag(row).type" effect="plain">{{ sourceTag(row).text }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('guard.ban.reason')" prop="reason" min-width="180" show-overflow-tooltip />
          <el-table-column :label="t('guard.ban.count')" width="80" align="center">
            <template #default="{ row }">{{ row.count }}</template>
          </el-table-column>
          <el-table-column :label="t('guard.ban.created')" min-width="150">
            <template #default="{ row }">{{ formatTime(row.created) }}</template>
          </el-table-column>
          <el-table-column :label="t('guard.ban.until')" min-width="150">
            <template #default="{ row }">
              <span v-if="!row.until" class="text-danger">{{ t('guard.ban.permanent') }}</span>
              <span v-else :title="formatTime(row.until)">{{ remaining(row.until) }}</span>
            </template>
          </el-table-column>
          <!-- 操作列固定在右侧：手机上表格比屏幕宽，不固定时「解封」要横向滑到最右才看得到 -->
          <!-- 解封会改写防火墙，只读账号不显示操作列 -->
          <el-table-column :label="t('common.actions')" :width="readonly ? 90 : 150" align="center" fixed="right">
            <template #default="{ row }">
              <!-- 为什么被封禁：入侵防护日志里该地址的触发与封禁记录 -->
              <el-button text size="small" data-test="guard-ban-why" @click="openObjectLogs(banTarget(row))">{{ t('logx.guard.why') }}</el-button>
              <el-button v-if="!readonly" text size="small" type="primary" @click="unban(row.key)">{{ t('guard.ban.unban') }}</el-button>
            </template>
          </el-table-column>
        </el-table>
        <ListPager v-if="loaded" :pager="banPager" :anchor="banBar" />
      </el-tab-pane>

      <!-- 日志规则 -->
      <el-tab-pane :label="t('guard.tabs.jails')" name="jails">
        <div class="toolbar g-sticky-bar">
          <span class="help">{{ t('guard.jail.intro') }}</span>
          <div class="toolbar-actions">
            <ListTools :gl="gl" :placeholder="t('groupSort.search')" />
            <CompactToggle v-model="compact" />
            <el-dropdown v-if="!readonly" trigger="click" @command="addFromPreset">
              <el-button :icon="LayoutTemplate">{{ t('guard.jail.fromPreset') }}</el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-for="p in presets" :key="p.preset" :command="p.preset">
                    <div class="preset-item">
                      <span>{{ presetName(p) }}</span>
                      <span class="preset-desc">{{ t(`guard.presets.${p.preset}.desc`) }}</span>
                    </div>
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openJail()">{{ t('guard.jail.add') }}</el-button>
          </div>
        </div>
        <ListSkeleton v-if="!loaded" grid />
        <GroupedList v-else :gl="gl" :error="loadError" @retry="loadAll" :compact="compact" grid :empty-text="t('guard.jail.empty')">
          <template v-if="!readonly" #empty>
            <el-button type="primary" :icon="Plus" @click="openJail()">{{ t('guard.jail.add') }}</el-button>
          </template>
          <template #item="{ it, item: j, sorting, bind }">
            <EntityCard v-bind="bind" :off="!j.enable" :compact="compact || sorting" :clickable="!sorting" :click-label="t('common.edit')" @open="openJail(j)">
              <template #lead>
                <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
                <el-switch v-else :model-value="j.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: j.name || '-' })" @change="(v: string | number | boolean) => toggleJail(j, Boolean(v))" />
              </template>
              <template #title>
                <span>{{ j.name }}</span>
                <el-tag size="small" type="info" effect="plain">{{ t(`guard.source.${j.source}`) }}</el-tag>
                <el-tag v-if="jailIsObserve(j)" size="small" type="warning" effect="plain">{{ t('guard.jail.observeTag') }}</el-tag>
              </template>
              <template v-if="j.remark" #sub>{{ j.remark }}</template>
              <template #status><StatusBadge v-bind="jailBadge(j)" /></template>
              <Field :label="sourceLabel(j.source)" mono wide>
                <div v-for="line in targetLines(j)" :key="line" class="target-line">{{ line }}</div>
              </Field>
              <Field v-if="j.source === 'web'" :label="t('guard.jail.paths')" mono wide>
                <div v-for="line in pathLines(j)" :key="line" class="target-line">{{ line }}</div>
              </Field>
              <Field v-if="j.source === 'web'" :label="t('guard.jail.webCount')">{{ webScopeText(j) }}</Field>
              <Field v-if="j.source === 'tls'" :label="t('guard.jail.tlsKinds')" wide>
                <div v-for="k in tlsKindsOf(j)" :key="k" class="target-line">{{ t(`guard.tlsKind.${k}`) }}</div>
              </Field>
              <Field :label="t('guard.jail.condition')">{{ t('guard.jail.conditionValue', { window: humanDuration(j.findTime), count: j.maxRetry }) }}</Field>
              <Field :label="t('guard.jail.banTime')">{{ banTimeText(j.banTime) }}</Field>
              <Field :label="t('guard.jail.matches')">{{ j.matches }}</Field>
              <Field :label="t('guard.jail.bans')">{{ t('guard.jail.bansValue', { total: j.bans, active: j.active }) }}</Field>
              <template v-if="!sorting && (j.error && j.enable)" #extra>
                <div class="err-line">{{ j.error }}</div>
              </template>
              <template v-if="sorting" #actions>
                <SortMoves :gl="gl" :it="it" />
              </template>
              <template v-else #actions>
                <RowActions :items="actionsOf(j)" />
              </template>
            </EntityCard>
          </template>
        </GroupedList>
      </el-tab-pane>

      <!-- 诱饵端口与扫描检测 -->
      <el-tab-pane :label="t('guard.tabs.scan')" name="scan">
        <template v-if="settings && status">
          <el-alert v-if="!status.firewall.active" type="warning" :closable="false" show-icon class="block-gap" :title="t('guard.scan.needFirewall')" />
          <el-alert v-else-if="!status.firewall.redirect && (settings.trap.enable || settings.scan.enable)" type="warning" :closable="false" show-icon class="block-gap" :title="t('guard.scan.needRedirect')" />
          <div class="g-card">
            <div class="g-card-head">
              <div class="g-card-title"><Crosshair :size="16" />{{ t('guard.trap.title') }}</div>
              <el-button v-if="!readonly" type="primary" size="small" :icon="Save" :loading="saving" @click="saveSettings">{{ t('common.save') }}</el-button>
            </div>
            <div class="g-card-body">
              <div class="form-help top-help">{{ t('guard.trap.help') }} {{ t('guard.scan.handshakeHelp') }}</div>
              <el-form label-width="130px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
                <el-form-item :label="t('common.enable')"><el-switch v-model="settings.trap.enable" /></el-form-item>
                <!-- 未开启诱饵端口时收起下属设置 -->
                <template v-if="settings.trap.enable">
                  <el-form-item :label="t('guard.trap.ports')">
                    <el-input v-model="settings.trap.ports" class="mono w-420" :placeholder="defaultTrapPorts" />
                    <div class="form-help">{{ t('guard.trap.portsHelp') }}</div>
                  </el-form-item>
                  <el-form-item :label="t('guard.banTime')">
                    <BanTimeInput v-model="settings.trap.banSeconds" />
                  </el-form-item>
                  <el-form-item :label="t('common.status')">
                    <div class="rows">
                      <div v-if="status.firewall.active && status.firewall.redirect">{{ t('guard.trap.effective', { ports: status.firewall.trapPorts || t('common.none') }) }}</div>
                      <div v-else-if="status.userTrapPorts.length">{{ t('guard.trap.userspace', { ports: status.userTrapPorts.join(', ') }) }}</div>
                      <div v-if="status.firewall.trapSkipped?.length" class="text-warning">{{ t('guard.trap.skipped', { ports: status.firewall.trapSkipped.join(', ') }) }}</div>
                    </div>
                  </el-form-item>
                </template>
              </el-form>
            </div>
          </div>

          <div class="g-card">
            <div class="g-card-head">
              <div class="g-card-title"><Radar :size="16" />{{ t('guard.scan.title') }}</div>
              <el-button v-if="!readonly" type="primary" size="small" :icon="Save" :loading="saving" @click="saveSettings">{{ t('common.save') }}</el-button>
            </div>
            <div class="g-card-body">
              <div class="form-help top-help">{{ t('guard.scan.help') }} {{ t('guard.scan.handshakeHelp') }}</div>
              <el-form label-width="130px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
                <el-form-item :label="t('common.enable')"><el-switch v-model="settings.scan.enable" :disabled="!(status.firewall.active && status.firewall.redirect) && !settings.scan.enable" /></el-form-item>
                <!-- 未开启扫描检测时收起下属设置 -->
                <template v-if="settings.scan.enable">
                  <el-form-item :label="t('guard.scan.threshold')">
                    <el-input-number v-model="settings.scan.threshold" :min="3" :max="1000" />
                    <span class="unit">{{ t('guard.scan.perMinute') }}</span>
                    <div class="form-help">{{ t('guard.scan.thresholdHelp') }}</div>
                  </el-form-item>
                  <el-form-item :label="t('guard.scan.exclude')">
                    <el-input v-model="settings.scan.excludePorts" class="mono w-420" placeholder="8443,10000-10100" />
                    <div class="form-help">{{ t('guard.scan.excludeHelp', { count: status.firewall.openPorts }) }}</div>
                  </el-form-item>
                  <el-form-item :label="t('guard.scan.ipv6Strict')">
                    <el-switch v-model="settings.scan.ipv6Strict" />
                    <div class="form-help">{{ t('guard.scan.ipv6StrictHelp') }}</div>
                  </el-form-item>
                  <el-form-item :label="t('guard.banTime')">
                    <BanTimeInput v-model="settings.scan.banSeconds" />
                  </el-form-item>
                </template>
              </el-form>
            </div>
          </div>
        </template>
      </el-tab-pane>

      <!-- 全局设置 -->
      <el-tab-pane :label="t('guard.tabs.settings')" name="settings">
        <div v-if="settings && status" class="g-card">
          <div class="g-card-head">
            <div class="g-card-title"><SlidersHorizontal :size="16" />{{ t('guard.tabs.settings') }}</div>
            <el-button v-if="!readonly" type="primary" size="small" :icon="Save" :loading="saving" @click="saveSettings">{{ t('common.save') }}</el-button>
          </div>
          <div class="g-card-body">
            <el-form label-width="150px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
              <el-form-item :label="t('guard.settings.firewall')">
                <el-switch v-model="settings.firewall" />
                <div class="form-help">{{ t('guard.settings.firewallHelp') }}</div>
                <!-- 内核没有 nf_tables 时开启也不会生效，提示可以关闭 -->
                <div v-if="settings.firewall && status.firewall.reason === 'unsupported'" class="form-help text-warning">{{ t('guard.settings.firewallUnsupported') }}</div>
              </el-form-item>
              <el-form-item :label="t('guard.settings.banSeconds')">
                <DurationInput v-model="settings.banSeconds" />
              </el-form-item>
              <el-form-item :label="t('guard.settings.increment')">
                <el-switch v-model="settings.increment" />
                <div class="form-help">{{ t('guard.settings.incrementHelp') }}</div>
              </el-form-item>
              <el-form-item v-if="settings.increment" :label="t('guard.settings.maxBanSeconds')">
                <DurationInput v-model="settings.maxBanSeconds" />
              </el-form-item>
              <el-divider content-position="left">{{ t('guard.settings.whitelist') }}</el-divider>
              <el-form-item :label="t('guard.settings.ignorePrivate')">
                <el-switch v-model="settings.ignorePrivate" />
                <div class="form-help">{{ t('guard.settings.ignorePrivateHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('guard.settings.ignoreList')">
                <ListInput v-model="settings.ignoreList" type="textarea" :rows="4" class="mono w-420" placeholder="203.0.113.0/24&#10;2001:db8::/48&#10;home.example.com" />
                <div class="form-help">{{ t('guard.settings.ignoreListHelp') }}</div>
                <AllowHostList :hosts="status.allowHosts ?? []" />
              </el-form-item>
            </el-form>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <LogCard url="/api/guard/logs" :clearable="!readonly" />

    <!-- 手动封禁 -->
    <el-dialog v-model="banVisible" :title="t('guard.ban.add')" width="480px" :fullscreen="isMobile">
      <el-form label-width="100px" :label-position="labelPosition" @submit.prevent>
        <el-form-item :label="t('guard.ban.address')" required>
          <el-input v-model="banForm.key" class="mono" placeholder="203.0.113.7 / 198.51.100.0/24" />
        </el-form-item>
        <el-form-item :label="t('guard.banTime')">
          <BanTimeInput v-model="banForm.seconds" />
          <div class="form-help" data-test="guard-ban-hint">{{ banHint }}</div>
        </el-form-item>
        <el-form-item :label="t('guard.ban.reason')">
          <el-input v-model="banForm.reason" :placeholder="t('guard.ban.reasonPlaceholder')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" :save-disabled="!banForm.key.trim()" :save-text="t('guard.ban.submit')" @cancel="banVisible = false" @save="addBan" />
      </template>
    </el-dialog>

    <!-- 规则编辑：名称与来源 → 匹配 → 封禁条件 → 高级（忽略规则）→ 测试 -->
    <el-dialog v-model="jailVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('guard.jail.edit') : t('guard.jail.add')" width="760px" top="5vh" :fullscreen="isMobile" :before-close="jailGuard.beforeClose">
      <CopyHint :from="copyFrom" />
      <el-form ref="jailFormRef" :model="editing" :rules="jailRules" label-width="120px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
        <el-form-item :label="t('common.name')" prop="name"><el-input v-model="editing.name" /></el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('guard.jail.source')">
          <el-radio-group :model-value="editing.source" @update:model-value="setSource">
            <el-radio-button v-for="s in sources" :key="s" :value="s">{{ t(`guard.source.${s}`) }}</el-radio-button>
          </el-radio-group>
          <div class="form-help block">{{ sourceHelp }}</div>
        </el-form-item>
        <el-form-item :label="sourceLabel(editing.source)" prop="target" :required="jailNeedsTarget(editing.source)">
          <el-select v-if="editing.source === 'event'" v-model="editing.target" class="w-420">
            <el-option v-for="e in eventTypes" :key="e" :label="t(`guard.event.${eventKey(e)}`)" :value="e" />
          </el-select>
          <template v-else-if="editing.source === 'web' || editing.source === 'tls'">
            <el-select v-model="webListeners" multiple clearable class="w-420" :placeholder="t('guard.jail.allListeners')">
              <el-option v-for="l in listeners" :key="l.key" :label="listenerLabel(l)" :value="l.key" />
            </el-select>
            <div class="form-help block">{{ t('guard.jail.listenersHelp') }}</div>
          </template>
          <el-input
            v-else
            v-model="editing.target"
            :type="editing.source === 'file' || editing.source === 'journal' ? 'textarea' : 'text'"
            :rows="2"
            class="mono"
            :placeholder="targetPlaceholder"
          />
        </el-form-item>
        <el-form-item v-if="(editing.source === 'web' || editing.source === 'tls') && !editing.key" :label="t('guard.jail.webPreset')">
          <el-select :model-value="editing.preset ?? ''" class="w-420" @update:model-value="applyWebPreset" :empty-values="[null, undefined]">
            <el-option :label="t('guard.jail.webPresetNone')" value="" />
            <el-option v-for="p in sourcePresets" :key="p.preset" :label="presetName(p)" :value="p.preset!" />
          </el-select>
          <div v-if="editing.preset" class="form-help block">{{ t(`guard.presets.${editing.preset}.desc`) }}</div>
        </el-form-item>
        <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>
        <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>

        <el-divider content-position="left">{{ t('guard.jail.sectionMatch') }}</el-divider>
        <template v-if="editing.source === 'tls'">
          <el-form-item :label="t('guard.jail.tlsKinds')">
            <el-checkbox-group v-model="tlsKinds" class="tls-kinds">
              <el-checkbox v-for="k in tlsKindList" :key="k" :value="k" border>{{ t(`guard.tlsKind.${k}`) }}</el-checkbox>
            </el-checkbox-group>
            <div class="form-help block">{{ t('guard.jail.tlsKindsHelp') }}</div>
            <div v-for="k in tlsKinds" :key="k" class="form-help block">{{ t(`guard.tlsKind.${k}`) }}：{{ t(`guard.tlsKindHelp.${k}`) }}</div>
          </el-form-item>
        </template>
        <template v-else-if="editing.source === 'web'">
          <el-form-item :label="t('guard.jail.paths')">
            <el-input v-model="editing.filter" type="textarea" :rows="4" class="mono" :placeholder="t('guard.jail.pathsPlaceholder')" />
            <div class="form-help block">{{ t('guard.jail.pathsHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('guard.jail.anyStatus')">
            <el-switch v-model="editing.anyStatus" />
            <div class="form-help block">{{ t('guard.jail.anyStatusHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('guard.jail.unknownHost')">
            <el-switch v-model="editing.unknownHost" />
            <div class="form-help block">{{ t('guard.jail.unknownHostHelp') }}</div>
          </el-form-item>
        </template>
        <template v-else>
          <el-form-item :label="t('guard.jail.filter')" prop="filter" :required="jailNeedsFilter(editing.source)">
            <el-input v-model="editing.filter" type="textarea" :rows="4" class="mono" :placeholder="editing.source === 'event' ? t('guard.jail.filterEventPlaceholder') : 'Failed password for .* from <HOST>'" />
            <div class="form-help block">{{ t(jailFilterHelpKey(editing.source)) }}</div>
          </el-form-item>
        </template>

        <el-divider content-position="left">{{ t('guard.jail.sectionBan') }}</el-divider>
        <el-form-item :label="t('guard.jail.condition')">
          <div class="cond">
            <DurationInput v-model="editing.findTime" :max="7 * 86400" />
            <span>{{ editing.source === 'web' ? t('guard.jail.withinWeb') : editing.source === 'tls' ? t('guard.jail.withinTls') : t('guard.jail.within') }}</span>
            <el-input-number v-model="editing.maxRetry" :min="1" :max="1000" />
            <span>{{ t('guard.jail.timesThenBan') }}</span>
          </div>
        </el-form-item>
        <el-form-item :label="t('guard.banTime')">
          <BanTimeInput v-model="editing.banTime" />
        </el-form-item>
        <el-form-item :label="t('guard.jail.observe')">
          <el-switch v-model="editing.observe" data-test="jail-observe-switch" />
          <div class="form-help block">{{ t('guard.jail.observeHelp') }}</div>
        </el-form-item>

        <!-- 忽略规则很少需要填写，默认收起；已填写时打开编辑框自动展开。TLS 规则没有忽略规则 -->
        <template v-if="editing.source !== 'tls'">
          <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
          <div v-show="adv.open.value">
            <el-form-item v-if="editing.source === 'web'" :label="t('guard.jail.ignorePaths')">
              <el-input v-model="editing.ignore" type="textarea" :rows="2" class="mono" placeholder="/favicon.ico" />
              <div class="form-help block">{{ t('guard.jail.ignorePathsHelp') }}</div>
            </el-form-item>
            <el-form-item v-else :label="t('guard.jail.ignore')">
              <el-input v-model="editing.ignore" type="textarea" :rows="2" class="mono" />
              <div class="form-help block">{{ t(jailIgnoreHelpKey(editing.source)) }}</div>
            </el-form-item>
          </div>
        </template>

        <el-divider content-position="left">{{ t('guard.jail.testTitle') }}</el-divider>
        <el-form-item :label="testLabel">
          <el-input v-model="testLines" type="textarea" :rows="4" class="mono" :placeholder="testPlaceholder" />
          <div class="test-actions">
            <el-button size="small" :icon="FlaskConical" :loading="testing" :disabled="readonly || !jailCanTest(editing.source, editing.filter, testLines)" @click="runTest">{{ t('common.test') }}</el-button>
            <span v-if="testResults" class="help">{{ t('guard.jail.testSummary', { matched: testResults.filter((r) => r.matched).length, total: testResults.length }) }}</span>
          </div>
          <div v-if="testResults" class="test-results">
            <div v-for="(r, i) in testResults" :key="i" class="test-row" :class="{ hit: r.matched }">
              <el-tag size="small" :type="r.matched ? (r.ignored ? 'info' : 'danger') : 'info'" effect="plain">
                {{ r.matched ? (r.ignored ? t('guard.jail.testIgnored', { host: r.host }) : r.host || t('guard.jail.testHit')) : t('guard.jail.testNoMatch') }}
              </el-tag>
              <el-tag v-if="r.kind" size="small" type="info" effect="plain">{{ t(`guard.tlsKind.${r.kind}`) }}</el-tag>
              <span class="mono line">{{ r.line }}</span>
            </div>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="jailGuard.close()" @save="saveJail" />
      </template>
    </el-dialog>

  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { Ban, CopyPlus, Crosshair, Eye, FlaskConical, LayoutTemplate, Pencil, Plus, Radar, RefreshCw, Save, Search, ShieldBan, SlidersHorizontal, Trash2 } from 'lucide-vue-next'
import { api, errorText } from '../api'
import PageHeader from '../components/PageHeader.vue'
import ListPager from '../components/ListPager.vue'
import IpGeo from '../components/IpGeo.vue'
import { usePager } from '../composables/usePager'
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
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import CopyHint from '../components/CopyHint.vue'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import ListInput from '../components/ListInput.vue'
import DurationInput from '../components/DurationInput.vue'
import BanTimeInput from '../components/BanTimeInput.vue'
import { useFormLayout } from '../composables/useIsMobile'
import { usePolling } from '../composables/usePolling'
import ListSkeleton from '../components/ListSkeleton.vue'
import RowActions, { type RowAction } from '../components/RowActions.vue'
import { logAction, objectTarget, openObjectLogs } from '../objectLogs'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import EditFooter from '../components/EditFooter.vue'
import GuardFirewallCard from '../components/guard/GuardFirewallCard.vue'
import AllowHostList from '../components/guard/AllowHostList.vue'
import type { GuardStatus } from '../components/guard/types'
import { useEditGuard } from '../composables/useEditGuard'
import { useAdvancedFields } from '../composables/useAdvancedFields'
import { validateForm } from '../composables/useFormValidate'
import { isReadonly as readonly } from '../nav'
import { jailAdvancedDiffs, jailCanTest, jailFilterHelpKey, jailIgnoreHelpKey, jailIsObserve, jailNeedsFilter, jailNeedsTarget, jailTestLabelKey, jailTestPlaceholderKey } from '../guardJail'

interface Settings {
  firewall: boolean
  banSeconds: number
  increment: boolean
  maxBanSeconds: number
  ignorePrivate: boolean
  ignoreList: string[]
  trap: { enable: boolean; ports: string; banSeconds: number }
  scan: { enable: boolean; threshold: number; excludePorts: string; banSeconds: number; ipv6Strict?: boolean }
}

interface BanEntry {
  key: string
  until?: string
  created: string
  reason: string
  source: string
  count: number
  jail?: string
}

interface Jail {
  key?: string
  name: string
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  enable: boolean
  source: string
  target: string
  filter: string
  ignore: string
  maxRetry: number
  findTime: number
  banTime: number
  observe?: boolean
  // anyStatus、unknownHost 只用于 Web 路径探测
  anyStatus?: boolean
  unknownHost?: boolean
  preset?: string
  remark: string
}

interface WebListener {
  key: string
  name: string
  port: number
}

interface JailView extends Jail {
  key: string
  running: boolean
  matches: number
  bans: number
  active: number
  error?: string
  // 最近一次命中时间，规则命中过才有
  lastSeen?: string
}

interface TestResult {
  line: string
  matched: boolean
  host?: string
  // TLS 握手失败规则测试时该原因所属的类别
  kind?: string
  ignored?: boolean
}

const { t } = useI18n()
// 最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
// 首次加载完成前显示骨架屏
const loaded = ref(false)
const route = useRoute()
const router = useRouter()
const { isMobile, labelPosition } = useFormLayout()

const sources = ['file', 'journal', 'command', 'docker', 'event', 'web', 'tls']
// TLS 握手失败的原因类别，与后端 webprobe.TLSKinds 一致
const tlsKindList = ['eof', 'reset', 'timeout', 'protocol', 'negotiation', 'nocert', 'alert', 'other']
const eventTypes = ['auth.failed', 'waf.blocked', 'knock.failed', 'fileauth.failed']
const defaultTrapPorts = '23,135,1433,1521,3389,5900,6379,11211'

const tab = ref('bans')
const status = ref<GuardStatus>()
const settings = ref<Settings>()
const bans = ref<BanEntry[]>([])
const jails = ref<JailView[]>([])
const compact = useCompactView('guard.jails')
// 规则列表的搜索、分组与排序；顺序与分组的修改不会重启规则
const gl = useGroupedList<JailView>({
  storageKey: 'guard.jails.groups',
  items: () => jails.value,
  base: '/api/guard/jails',
  reload: loadJails,
  matches: (j, q) => [j.name, j.group ?? '', j.remark, ...targetLines(j)].join('\n').toLowerCase().includes(q),
})
const presets = ref<Jail[]>([])
// listeners 为 Web 服务的监听，供路径探测规则选择
const listeners = ref<WebListener[]>([])
const filter = ref('')
const saving = ref(false)
const banVisible = ref(false)
// 手动封禁默认永久（-1）：沿用默认时长时一小时后就会自动解封，容易被当成重启或升级后丢失
const banForm = ref({ key: '', seconds: -1, reason: '' })
const jailVisible = ref(false)
const editing = ref<Jail>(emptyJail())
// 复制条目时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
const jailFormRef = ref<FormInstance>()
// 规则编辑框的未保存保护；只读账号只查看，不提示
const jailGuard = useEditGuard({ visible: jailVisible, value: () => editing.value, disabled: () => readonly.value })
// 高级设置：忽略规则已填写时计数并自动展开
const adv = useAdvancedFields(() => jailAdvancedDiffs(editing.value), ['ignore'])
// 与后端校验一致：名称必填；文件、服务单元、命令、容器来源需填目标并至少一条过滤规则
const jailRules = computed<FormRules>(() => ({
  name: [{ required: true, whitespace: true, message: t('guard.jail.nameRequired'), trigger: 'blur' }],
  target: [{ trigger: 'blur', validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => cb(jailNeedsTarget(editing.value.source) && !editing.value.target.trim() ? new Error(t('guard.jail.targetRequired', { field: sourceLabel(editing.value.source) })) : undefined) }],
  filter: [{ trigger: 'blur', validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => cb(jailNeedsFilter(editing.value.source) && !editing.value.filter.trim() ? new Error(t('guard.jail.filterRequired')) : undefined) }],
}))
const testLines = ref('')
const testResults = ref<TestResult[]>()
const testing = ref(false)
// 定时刷新，标签页在后台时暂停
const polling = usePolling(refresh, 10000)

function emptyJail(): Jail {
  return { name: '', enable: true, source: 'file', target: '', filter: '', ignore: '', maxRetry: 5, findTime: 600, banTime: 0, observe: false, remark: '' }
}

const filteredBans = computed(() => {
  const q = filter.value.trim().toLowerCase()
  if (!q) {
    return bans.value
  }
  return bans.value.filter((b) => [b.key, b.reason, b.jail ?? '', sourceTag(b).text].some((s) => s.toLowerCase().includes(q)))
})
// 封禁列表分页；搜索词变化时回到第 1 页，定时刷新与解封后保持当前页
const banPager = usePager(() => filteredBans.value, { storageKey: 'guard.bans', resetOn: filter })
const banBar = ref<HTMLElement | null>(null)

function sourceTag(b: BanEntry): { type: 'danger' | 'warning' | 'info' | 'primary' | 'success'; text: string } {
  switch (b.source) {
    case 'manual':
      return { type: 'info', text: t('guard.ban.sourceManual') }
    case 'webservice':
      return { type: 'warning', text: t('guard.ban.sourceWeb') }
    case 'trap':
      return { type: 'danger', text: t('guard.ban.sourceTrap') }
    case 'scan':
      return { type: 'danger', text: t('guard.ban.sourceScan') }
  }
  if (b.source.startsWith('jail:')) {
    return { type: 'primary', text: b.jail || t('guard.ban.sourceJailDeleted') }
  }
  return { type: 'info', text: b.source }
}

function formatTime(s?: string) {
  return s ? new Date(s).toLocaleString() : '-'
}

// humanDuration 把秒数显示为最合适的单位
function humanDuration(sec: number) {
  if (sec % 86400 === 0) {
    return t('guard.unit.days', { n: sec / 86400 })
  }
  if (sec % 3600 === 0) {
    return t('guard.unit.hours', { n: sec / 3600 })
  }
  if (sec % 60 === 0) {
    return t('guard.unit.minutes', { n: sec / 60 })
  }
  return t('guard.unit.seconds', { n: sec })
}

// banHint 说明当前所选时长何时解封，「默认」显示设置中的实际时长
const banHint = computed(() => {
  const sec = banForm.value.seconds
  if (sec < 0) {
    return t('guard.ban.hintPermanent')
  }
  return t('guard.ban.hintExpires', { d: humanDuration(sec || (settings.value?.banSeconds ?? 3600)) })
})

function remaining(until: string) {
  const sec = Math.max(0, Math.round((new Date(until).getTime() - Date.now()) / 1000))
  if (sec >= 86400) {
    return t('guard.ban.remainDays', { d: Math.floor(sec / 86400), h: Math.floor((sec % 86400) / 3600) })
  }
  if (sec >= 3600) {
    return t('guard.ban.remainHours', { h: Math.floor(sec / 3600), m: Math.floor((sec % 3600) / 60) })
  }
  return t('guard.ban.remainMinutes', { m: Math.max(1, Math.ceil(sec / 60)) })
}

function banTimeText(sec: number) {
  if (sec === 0) {
    return t('guard.banTimeDefaultValue', { d: humanDuration(settings.value?.banSeconds ?? 3600) })
  }
  if (sec < 0) {
    return t('components.banTime.permanent')
  }
  return humanDuration(sec)
}

// webListeners 把以换行分隔的监听 key 映射为多选框的值，空数组表示全部监听
const webListeners = computed({
  get: () => editing.value.target.split('\n').filter(Boolean),
  set: (v: string[]) => {
    editing.value.target = v.join('\n')
  },
})

const webPresets = computed(() => presets.value.filter((p) => p.source === 'web'))
// sourcePresets 为当前来源（Web 路径探测或 TLS 握手失败）可套用的模板
const sourcePresets = computed(() => presets.value.filter((p) => p.source === editing.value.source))

// tlsKinds 把以换行分隔的原因类别映射为多选框的值
const tlsKinds = computed({
  get: () => editing.value.filter.split('\n').filter(Boolean),
  set: (v: string[]) => {
    // 按固定顺序保存，与后端一致
    editing.value.filter = tlsKindList.filter((k) => v.includes(k)).join('\n')
  },
})

function tlsKindsOf(j: Jail) {
  return tlsKindList.filter((k) => j.filter.split('\n').includes(k))
}

const testLabel = computed(() => t(jailTestLabelKey(editing.value.source)))

const testPlaceholder = computed(() => t(jailTestPlaceholderKey(editing.value.source)))

function listenerLabel(l: WebListener) {
  return `${l.name || t('web.unnamedListener')} (:${l.port})`
}

function listenerName(key: string) {
  const l = listeners.value.find((x) => x.key === key)
  return l ? listenerLabel(l) : key
}

function pathLines(j: Jail) {
  const lines = j.filter.split('\n').filter(Boolean)
  if (!lines.length) {
    return [t('guard.jail.allPaths')]
  }
  // 诱饵路径较多，卡片上只列前几条
  return lines.length > 4 ? [...lines.slice(0, 3), t('guard.jail.morePaths', { n: lines.length - 3 })] : lines
}

function webScopeText(j: Jail) {
  const status = j.anyStatus ? t('guard.jail.scopeAnyStatus') : t('guard.jail.scopeNotFound')
  return j.unknownHost ? `${status} · ${t('guard.jail.scopeUnknownHost')}` : status
}

// setSource 切换来源；涉及事件或 Web 来源时目标的含义不同，清空后重新选择
function setSource(v: string | number | boolean | undefined) {
  const next = String(v)
  const prev = editing.value.source
  if (prev !== next && [prev, next].some((s) => s === 'web' || s === 'tls' || s === 'event')) {
    editing.value.target = next === 'event' ? eventTypes[0] : ''
    editing.value.preset = undefined
    // 路径规则、日志正则与原因类别互不通用，切换来源时清空
    if (prev === 'tls' || next === 'tls') {
      editing.value.filter = ''
      editing.value.ignore = ''
    }
  }
  editing.value.source = next
}

// applyWebPreset 套用 Web 路径探测模板，保留已选的监听
function applyWebPreset(id: string) {
  const target = editing.value.target
  const source = editing.value.source === 'tls' ? 'tls' : 'web'
  const p = sourcePresets.value.find((x) => x.preset === id) ?? webPresets.value.find((x) => x.preset === id)
  if (!p) {
    editing.value = { ...emptyJail(), source, target, name: editing.value.name, remark: editing.value.remark }
    return
  }
  editing.value = { ...emptyJail(), ...JSON.parse(JSON.stringify(p)), target, name: presetName(p), enable: true, remark: editing.value.remark }
  testResults.value = undefined
}

// eventKey 把事件类型映射为 guard.event.* 文案键
function eventKey(e: string) {
  const keys: Record<string, string> = { 'auth.failed': 'authFailed', 'waf.blocked': 'wafBlocked', 'knock.failed': 'knockFailed', 'fileauth.failed': 'fileAuthFailed' }
  return keys[e] ?? e
}

function sourceLabel(source: string) {
  return t(`guard.target.${source}`)
}

function targetLines(j: Jail) {
  if (j.source === 'event') {
    return [t(`guard.event.${eventKey(j.target)}`)]
  }
  if (j.source === 'web' || j.source === 'tls') {
    const keys = j.target.split('\n').filter(Boolean)
    return keys.length ? keys.map(listenerName) : [t('guard.jail.allListeners')]
  }
  return j.target.split('\n').filter(Boolean)
}

const targetPlaceholder = computed(() => {
  switch (editing.value.source) {
    case 'file':
      return '/var/log/auth.log'
    case 'journal':
      return 'ssh.service'
    case 'command':
      return 'logread -f'
    default:
      return 'vaultwarden'
  }
})

// sourceHelp 说明当前来源在本机是否可用
const sourceHelp = computed(() => {
  const p = status.value?.platform
  switch (editing.value.source) {
    case 'file':
      return p?.inDocker ? t('guard.sourceHelp.fileDocker') : t('guard.sourceHelp.file')
    case 'journal':
      return p?.journal ? t('guard.sourceHelp.journal') : t('guard.sourceHelp.journalMissing')
    case 'command':
      return t('guard.sourceHelp.command')
    case 'docker':
      return t('guard.sourceHelp.docker')
    case 'web':
      return t('guard.sourceHelp.web')
    case 'tls':
      return t('guard.sourceHelp.tls')
    default:
      return t('guard.sourceHelp.event')
  }
})

function presetName(p: Jail) {
  return t(`guard.presets.${p.preset}.name`)
}

function jailBadge(j: JailView): { type: StatusType; text: string; title?: string } {
  if (!j.enable) {
    return { type: 'off', text: t('guard.jail.statusOff') }
  }
  if (j.error) {
    return { type: 'error', text: t('guard.jail.statusError'), title: j.error }
  }
  return { type: 'running', text: t('guard.jail.statusRunning') }
}

async function loadStatus() {
  status.value = await api.get<GuardStatus>('/api/guard/status')
}

async function loadBans() {
  bans.value = await api.get<BanEntry[]>('/api/guard/bans')
}

async function loadJails() {
  jails.value = await api.get<JailView[]>('/api/guard/jails')
}

async function loadAll() {
  try {
    const [s] = await Promise.all([api.get<Settings>('/api/guard/settings'), loadStatus(), loadBans(), loadJails()])
    settings.value = s
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loaded.value = true
  }
}

// actionsOf 返回规则卡片的行内操作；只读账号只保留查看
function actionsOf(j: JailView): RowAction[] {
  if (readonly.value) {
    return [{ key: 'view', label: t('viewState.view'), icon: Eye, primary: true, run: () => openJail(j) }, logAction(() => objectTarget('guard', j))]
  }
  return [
    { key: 'edit', label: t('common.edit'), icon: Pencil, primary: true, run: () => openJail(j) },
    { key: 'copy', label: t('common.duplicate'), icon: CopyPlus, run: () => openJail(j, true) },
    logAction(() => objectTarget('guard', j)),
    { key: 'delete', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('guard.jail.deleteConfirm'), run: () => removeJail(j) },
  ]
}

// refresh 定时刷新状态、封禁与规则统计，不覆盖正在编辑的设置
async function refresh() {
  try {
    await Promise.all([loadStatus(), loadBans(), loadJails()])
    loadError.value = ''
  } catch (e) {
    // 定时刷新失败时保持原内容，只显示一行提示
    loadError.value = errorText(e)
  }
}

async function saveSettings() {
  if (readonly.value || !settings.value) {
    return
  }
  saving.value = true
  try {
    settings.value = await api.put<Settings>('/api/guard/settings', settings.value)
    ElMessage.success(t('guard.savedApplied'))
    await loadStatus()
    if (status.value?.allowHosts?.some((h) => !h.updatedAt && !h.error)) {
      // 新加入白名单的域名在后台解析，稍后刷新一次，不必等下一轮定时刷新
      setTimeout(() => void refresh(), 1500)
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

function openBan() {
  banForm.value = { key: '', seconds: -1, reason: '' }
  banVisible.value = true
}

async function addBan() {
  if (readonly.value) {
    return
  }
  saving.value = true
  try {
    await api.post('/api/guard/bans', banForm.value)
    banVisible.value = false
    ElMessage.success(t('guard.ban.added'))
    await Promise.all([loadBans(), loadStatus()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

// banTarget 为什么被封禁：入侵防护日志按该地址筛选（封禁记录带 IP 字段，旧记录按消息中的地址识别）
function banTarget(b: BanEntry) {
  return { module: 'guard', title: b.key, scope: { ip: b.key }, note: t('logx.guard.whyNote') }
}

async function unban(key: string) {
  try {
    await api.del('/api/guard/bans', { key })
    ElMessage.success(t('guard.ban.removed', { key }))
    await Promise.all([loadBans(), loadStatus()])
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// openJail 打开编辑框：copy 为 true 时以 j 为模板新建副本
function openJail(j?: JailView, copy = false) {
  if (j) {
    // 去掉只读的运行状态字段，后端拒绝未知字段
    const { running: _r, matches: _m, bans: _b, active: _a, error: _e, lastSeen: _l, ...jail } = j
    editing.value = { ...JSON.parse(JSON.stringify(jail)), observe: Boolean(jail.observe) }
  } else {
    editing.value = emptyJail()
  }
  testLines.value = ''
  testResults.value = undefined
  copyFrom.value = null
  if (j && copy) {
    copyFrom.value = { key: j.key ?? '', name: j.name }
    editing.value.key = ''
    editing.value.name = uniqueName(j.name, jails.value.map((x) => x.name))
  }
  showJailEditor()
}

// showJailEditor 打开规则编辑框：按是否填写了忽略规则决定高级区展开，清掉上次的校验提示
function showJailEditor() {
  adv.reset()
  jailVisible.value = true
  jailFormRef.value?.clearValidate()
}

function addFromPreset(id: string) {
  const p = presets.value.find((x) => x.preset === id)
  if (!p) {
    return
  }
  editing.value = { ...emptyJail(), ...JSON.parse(JSON.stringify(p)), name: presetName(p), enable: true, remark: '' }
  testLines.value = ''
  testResults.value = undefined
  showJailEditor()
}

async function saveJail() {
  if (readonly.value || !(await validateForm(jailFormRef.value, adv.reveal))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = editing.value
    if (key) {
      await api.put(`/api/guard/jails/${key}`, body)
    } else {
      await createItem('/api/guard/jails', body, copyFrom.value)
    }
    jailVisible.value = false
    ElMessage.success(t('guard.savedApplied'))
    await loadJails()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggleJail(j: JailView, enable: boolean) {
  try {
    await api.put(`/api/guard/jails/${j.key}/enable`, { enable })
    await loadJails()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function removeJail(j: JailView) {
  try {
    await api.del(`/api/guard/jails/${j.key}`)
    await loadJails()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function runTest() {
  testing.value = true
  try {
    testResults.value = await api.post<TestResult[]>('/api/guard/jails/test', { source: editing.value.source, filter: editing.value.filter, ignore: editing.value.ignore, lines: testLines.value })
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    testing.value = false
  }
}

async function loadListeners() {
  try {
    listeners.value = await api.get<WebListener[]>('/api/webservice/listeners')
  } catch {
    // Web 服务未开启时只能选择全部监听
    listeners.value = []
  }
}

// openWebProbe 处理从 Web 服务监听卡片跳转过来的快捷创建：预选该监听并套用诱饵路径模板
function openWebProbe(key: string) {
  tab.value = 'jails'
  openJail()
  editing.value = { ...editing.value, source: 'web', target: key }
  applyWebPreset('web-decoy')
}

onMounted(async () => {
  await Promise.all([loadAll(), loadListeners()])
  try {
    presets.value = await api.get<Jail[]>('/api/guard/presets')
  } catch {
    presets.value = []
  }
  const key = route.query.webProbe
  if (typeof key === 'string' && key) {
    // 去掉查询参数，刷新页面时不再重复打开
    void router.replace({ query: {} })
    openWebProbe(key)
  }
  polling.start()
})
</script>

<style scoped>
.guard-tabs {
  margin-top: var(--g-space-6);
}
.table-load-error {
  margin-bottom: var(--g-space-3);
}
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-5);
  flex-wrap: wrap;
  margin-bottom: var(--g-space-5);
}
.toolbar-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.search {
  width: 280px;
}
.ban-table {
  width: 100%;
}
.preset-item {
  display: flex;
  flex-direction: column;
  line-height: 1.4;
  padding: var(--g-space-0) 0;
}
.preset-desc {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.target-line {
  word-break: break-all;
}
.err-line {
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  word-break: break-all;
}
.rows {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-1);
}
.top-help {
  margin-bottom: var(--g-space-5);
}
.unit {
  margin-left: var(--g-space-3);
  color: var(--el-text-color-secondary);
}
.w-420 {
  width: 420px;
  max-width: 100%;
}
.tls-kinds {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.tls-kinds .el-checkbox {
  margin-right: 0;
}
.cond {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-3);
}
.test-actions {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  margin-top: var(--g-space-3);
}
.test-results {
  width: 100%;
  margin-top: var(--g-space-3);
  max-height: 240px;
  overflow: auto;
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-xs);
  padding: var(--g-space-2) var(--g-space-3);
}
.test-row {
  display: flex;
  align-items: flex-start;
  gap: var(--g-space-3);
  padding: var(--g-space-0) 0;
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.test-row.hit {
  color: var(--el-text-color-primary);
}
.test-row .line {
  flex: 1;
  min-width: 0;
  line-height: 22px;
  word-break: break-all;
}
.text-danger {
  color: var(--el-color-danger);
}
.text-warning {
  color: var(--el-color-warning);
}
@media (max-width: 767.98px) {
  .search {
    width: 100%;
  }
}
</style>
