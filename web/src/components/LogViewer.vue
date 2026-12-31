<template>
  <!-- full 为全屏查看：盖住整个页面（含导航与弹窗），z-index 取 Element Plus 的下一层，之后打开的下拉框仍在其上 -->
  <div class="log-viewer" :class="{ fill, full, mobile: isMobile }" :style="full ? { zIndex: fullZ } : undefined" data-test="log-viewer">
    <div class="toolbar">
      <!-- 手机上级别、来源与「不包含」收进「更多筛选」，关键词始终可见，日志区域不被工具栏挤到屏幕下方 -->
      <el-select v-if="!isMobile" v-model="filters.level" size="small" class="f-level" :aria-label="t('logx.levelLabel')">
        <el-option :label="t('components.logViewer.levelAll')" value="all" />
        <el-option :label="t('components.logViewer.levelInfo')" value="info" />
        <el-option :label="t('components.logViewer.levelWarn')" value="warn" />
        <el-option :label="t('components.logViewer.levelError')" value="error" />
      </el-select>
      <!-- 来源列表由后端给出（配置中的全部来源与日志中出现过的来源，包括已落盘的），展开时刷新，并合并已加载日志中的来源；
           也可以直接输入。清除时置为空串（默认是 undefined，拼查询参数时会出错） -->
      <el-select
        v-if="!isMobile"
        v-model="filters.source"
        size="small"
        class="f-source"
        clearable
        value-on-clear=""
        filterable
        allow-create
        default-first-option
        :placeholder="t('components.logViewer.source')"
        :aria-label="t('components.logViewer.source')"
        @visible-change="(open: boolean) => open && loadSources()"
      >
        <el-option v-for="s in sourceOptions" :key="s" :label="s" :value="s" />
      </el-select>
      <el-input v-model="filters.q" size="small" class="f-q" clearable :prefix-icon="Search" :placeholder="t('components.logViewer.keyword')" :aria-label="t('components.logViewer.keyword')" data-test="log-keyword">
        <template #suffix>
          <el-tooltip :content="t('components.logViewer.keywordTip')" placement="top">
            <CircleHelp :size="13" class="tip" />
          </el-tooltip>
        </template>
      </el-input>
      <!-- 不包含的关键词：包含其中任意一个即排除，与上面的关键词同时生效 -->
      <el-input v-if="!isMobile" v-model="filters.exclude" size="small" class="f-q" clearable :prefix-icon="SearchX" :placeholder="t('components.logViewer.exclude')" :aria-label="t('components.logViewer.exclude')">
        <template #suffix>
          <el-tooltip :content="t('components.logViewer.excludeTip')" placement="top">
            <CircleHelp :size="13" class="tip" />
          </el-tooltip>
        </template>
      </el-input>
      <el-button size="small" :type="advCount ? 'primary' : 'default'" :plain="!!advCount" :icon="Filter" :aria-label="t('components.logViewer.moreFilters')" data-test="log-more-filters" @click="toggleAdvanced">
        <span class="btn-label">{{ t('components.logViewer.moreFilters') }}</span><span v-if="advCount" class="count">{{ advCount }}</span>
      </el-button>
      <!-- 站点条件按名称完整匹配，由拓扑页等入口带入或点击日志中的站点标签设置 -->
      <el-tag v-if="kinds.access && filters.site" closable size="small" class="f-site" @close="filters.site = ''">
        {{ t('components.logViewer.siteChip', { site: filters.site }) }}
      </el-tag>
      <!-- 监听器条件按 key 匹配，由站点日志入口带入：同名站点分在 IPv4、IPv6 两个监听器时只看本监听器的日志 -->
      <el-tag v-if="kinds.access && filters.listener" closable size="small" class="f-site" :title="filters.listenerLabel" @close="clearListener">
        {{ t('components.logViewer.listenerChip', { listener: filters.listenerLabel || filters.listener }) }}
      </el-tag>
      <!-- 对象条件：从对象卡片「更多 → 日志」带入，按稳定 ID（旧日志按名称）只看这个对象；可明确移除以扩大范围 -->
      <el-tag v-if="filters.objKey || filters.objName" closable size="small" class="f-site" data-test="log-object-chip" @close="clearChip(filters, 'objKey')">
        {{ t('logx.object.chip', { name: filters.objName || filters.objKey }) }}
      </el-tag>
      <!-- 关联 ID：同一个请求或同一次执行的记录 -->
      <el-tag v-if="filters.rid" closable size="small" class="f-site" data-test="log-rid-chip" @close="filters.rid = ''">
        {{ t('logx.object.ridChip', { rid: filters.rid }) }}
      </el-tag>
      <el-button v-if="active" size="small" text :icon="RotateCcw" data-test="log-reset" @click="doReset">{{ t('components.logViewer.reset') }}</el-button>
      <!-- 访问日志的显示开关：只影响页面显示，日志照常保存；选择记在浏览器里 -->
      <template v-if="kinds.access && !isMobile">
        <el-tooltip :content="t('components.logViewer.hideBannedTip')" placement="top">
          <el-checkbox v-model="hide.banned" size="small">{{ t('components.logViewer.hideBanned') }}</el-checkbox>
        </el-tooltip>
        <el-tooltip :content="t('components.logViewer.hideAdminTip')" placement="top">
          <el-checkbox v-model="hide.admin" size="small">{{ t('components.logViewer.hideAdmin') }}</el-checkbox>
        </el-tooltip>
      </template>
      <span class="actions">
        <!-- 实时状态：实时跟随 / 浏览中 / 已暂停 / 历史查询 / 更新失败，点击暂停或恢复 -->
        <button type="button" :class="['live', status]" :title="liveTitle" :aria-label="liveTitle" :aria-pressed="paused" data-test="log-live" @click="togglePause">
          <component :is="status === 'paused' ? Play : status === 'error' ? TriangleAlert : status === 'history' ? History : Pause" :size="13" aria-hidden="true" />
          <span class="live-text">{{ liveText }}</span>
        </button>
        <el-button v-if="!boundary" size="small" text :icon="TimerReset" :title="t('logx.boundary.startTip')" :aria-label="t('logx.boundary.start')" data-test="log-from-now" :loading="settingBoundary" @click="startBoundary">
          <span class="btn-label">{{ t('logx.boundary.start') }}</span>
        </el-button>
        <!-- 更多：导出、显示方式、分隔线与复制；永久删除放在最底部的危险操作区 -->
        <el-dropdown trigger="click" placement="bottom-end" :hide-on-click="true" @command="onMore" @visible-change="(open: boolean) => open && canDebug && loadDebug()">
          <el-button size="small" text :icon="Ellipsis" :aria-label="t('common.more')" :title="t('common.more')" data-test="log-more"><span class="btn-label">{{ t('common.more') }}</span></el-button>
          <template #dropdown>
            <el-dropdown-menu class="log-more-menu">
              <el-dropdown-item command="export" :icon="Download" :disabled="!!error" :title="t('components.logViewer.exportTip')" data-test="log-export">{{ t('logx.export.menu') }}</el-dropdown-item>
              <el-dropdown-item command="copy:view" :icon="Copy" :disabled="!entries.length" divided>{{ t('logx.more.copyView') }}</el-dropdown-item>
              <el-dropdown-item command="marker" :icon="SeparatorHorizontal">{{ t('logx.marker.add') }}</el-dropdown-item>
              <el-dropdown-item v-for="d in densities" :key="d" :command="`density:${d}`" :icon="density === d ? Check : undefined" :divided="d === 'comfortable'" :class="{ 'no-icon': density !== d }">
                {{ t(`logx.density.${d}`) }}
              </el-dropdown-item>
              <el-dropdown-item command="toggle:wrap" :icon="view.wrap ? Check : undefined" :class="{ 'no-icon': !view.wrap }" divided>{{ t('logx.view.wrap') }}</el-dropdown-item>
              <el-dropdown-item command="toggle:ms" :icon="view.ms ? Check : undefined" :class="{ 'no-icon': !view.ms }">{{ t('logx.view.ms') }}</el-dropdown-item>
              <el-dropdown-item command="toggle:merge" :icon="view.merge ? Check : undefined" :class="{ 'no-icon': !view.merge }">{{ t('logx.view.merge') }}</el-dropdown-item>
              <template v-if="kinds.access && isMobile">
                <el-dropdown-item command="toggle:hideBanned" :icon="hide.banned ? Check : undefined" :class="{ 'no-icon': !hide.banned }" divided>{{ t('components.logViewer.hideBanned') }}</el-dropdown-item>
                <el-dropdown-item command="toggle:hideAdmin" :icon="hide.admin ? Check : undefined" :class="{ 'no-icon': !hide.admin }">{{ t('components.logViewer.hideAdmin') }}</el-dropdown-item>
              </template>
              <!-- 临时调试：只给有写权限的身份；到期由服务端自动恢复 -->
              <el-dropdown-item v-if="canDebug" :command="debugUntil ? 'debug:stop' : 'debug:start'" :icon="Bug" divided data-test="log-debug">
                {{ debugUntil ? t('logx.debug.stop', { time: formatTime(debugUntil) }) : t('logx.debug.start', { n: 30 }) }}
              </el-dropdown-item>
              <el-dropdown-item v-for="(it, i) in extraMore ?? []" :key="it.key" :command="`extra:${it.key}`" :icon="it.icon as Component" :divided="i === 0">{{ it.label }}</el-dropdown-item>
              <el-dropdown-item v-if="canClear" command="clear" :icon="Trash2" divided class="more-danger" data-test="log-clear">{{ t('logx.clear.menu', { module: moduleTitle }) }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <!-- 全屏查看：日志区占满整个窗口，Esc 或再次点击退出 -->
        <el-button
          size="small"
          text
          class="full-btn"
          :icon="full ? Minimize2 : Maximize2"
          :title="full ? t('components.logViewer.exitFullscreen') : t('components.logViewer.fullscreen')"
          :aria-label="full ? t('components.logViewer.exitFullscreen') : t('components.logViewer.fullscreen')"
          :aria-pressed="full"
          @click="toggleFull"
        />
      </span>
    </div>
    <!-- 访问日志按 HTTP 结果快速筛选：状态码与日志级别相互独立，502 也可能是 INFO 级别的访问记录 -->
    <div v-if="kinds.status" class="quick-status" role="group" :aria-label="t('logx.web.quick')" data-test="log-quick-status">
      <button v-for="q in quickStatus" :key="q.key" type="button" :class="['qs', { active: q.active }]" :aria-pressed="q.active" @click="q.toggle()">{{ q.label }}</button>
    </div>
    <div v-if="!isMobile" v-show="showAdvanced" class="toolbar advanced">
      <el-input v-model="filters.ip" size="small" class="f-ip" clearable :placeholder="t('components.logViewer.ip')" :aria-label="t('logx.field.ip')" />
      <el-input v-if="kinds.host" v-model="filters.host" size="small" class="f-host" clearable :placeholder="t('components.logViewer.host')" :aria-label="t('logx.field.host')" />
      <el-input v-if="kinds.status" v-model="filters.status" size="small" class="f-status" clearable :placeholder="t('components.logViewer.status')" :aria-label="t('logx.field.status')" />
      <el-select v-model="filters.range" size="small" class="f-range" :aria-label="t('logx.rangeLabel')">
        <el-option v-for="r in RANGES" :key="r" :label="t(`components.logViewer.range.${r}`)" :value="r" />
      </el-select>
      <el-date-picker
        v-if="filters.range === 'custom'"
        v-model="filters.custom"
        type="datetimerange"
        size="small"
        class="f-custom"
        :start-placeholder="t('components.logViewer.from')"
        :end-placeholder="t('components.logViewer.to')"
      />
      <span class="hint">{{ t('components.logViewer.fieldTip') }}</span>
    </div>
    <!-- 手机：高级筛选用底部抽屉，底部固定「查看结果」，避开软键盘与安全区；应用后回到结果 -->
    <el-drawer v-if="isMobile" v-model="showAdvanced" direction="btt" size="auto" :with-header="true" :title="t('components.logViewer.moreFilters')" append-to-body class="log-filter-drawer" data-test="log-filter-drawer">
      <div class="drawer-fields">
        <el-select v-model="filters.level" class="d-field" :aria-label="t('logx.levelLabel')">
          <el-option :label="t('components.logViewer.levelAll')" value="all" />
          <el-option :label="t('components.logViewer.levelInfo')" value="info" />
          <el-option :label="t('components.logViewer.levelWarn')" value="warn" />
          <el-option :label="t('components.logViewer.levelError')" value="error" />
        </el-select>
        <el-select
          v-model="filters.source"
          class="d-field"
          clearable
          value-on-clear=""
          filterable
          allow-create
          default-first-option
          :placeholder="t('components.logViewer.source')"
          :aria-label="t('components.logViewer.source')"
          @visible-change="(open: boolean) => open && loadSources()"
        >
          <el-option v-for="src in sourceOptions" :key="src" :label="src" :value="src" />
        </el-select>
        <el-input v-model="filters.exclude" class="d-field" clearable :prefix-icon="SearchX" :placeholder="t('components.logViewer.exclude')" :aria-label="t('components.logViewer.exclude')" />
        <el-input v-model="filters.ip" class="d-field" clearable :placeholder="t('components.logViewer.ip')" :aria-label="t('logx.field.ip')" />
        <el-input v-if="kinds.host" v-model="filters.host" class="d-field" clearable :placeholder="t('components.logViewer.host')" :aria-label="t('logx.field.host')" />
        <el-input v-if="kinds.status" v-model="filters.status" class="d-field" clearable :placeholder="t('components.logViewer.status')" :aria-label="t('logx.field.status')" />
        <el-select v-model="filters.range" class="d-field" :aria-label="t('logx.rangeLabel')">
          <el-option v-for="r in RANGES" :key="r" :label="t(`components.logViewer.range.${r}`)" :value="r" />
        </el-select>
        <el-date-picker v-if="filters.range === 'custom'" v-model="filters.custom" type="datetimerange" class="d-field" :start-placeholder="t('components.logViewer.from')" :end-placeholder="t('components.logViewer.to')" />
        <template v-if="kinds.access">
          <el-checkbox v-model="hide.banned">{{ t('components.logViewer.hideBanned') }}</el-checkbox>
          <el-checkbox v-model="hide.admin">{{ t('components.logViewer.hideAdmin') }}</el-checkbox>
        </template>
      </div>
      <template #footer>
        <div class="drawer-foot">
          <el-button v-if="active" :icon="RotateCcw" @click="doReset">{{ t('components.logViewer.reset') }}</el-button>
          <el-button type="primary" data-test="log-filter-apply" @click="applyDrawer">{{ t('logx.filter.apply') }}</el-button>
        </div>
      </template>
    </el-drawer>
    <!-- 已生效条件的摘要：可逐项移除；Web 访问日志的隐藏项也列出，便于检查为什么看不到某些请求 -->
    <div v-if="(chips.length && (!showAdvanced || isMobile)) || (isMobile && kinds.access && (hide.admin || hide.banned))" class="chips" data-test="log-chips">
      <el-tag v-for="c in chips" :key="c.key" size="small" closable :disable-transitions="true" @close="removeChip(c.key)">{{ chipText(c) }}</el-tag>
      <el-tag v-if="kinds.access && hide.admin" size="small" type="info" closable :disable-transitions="true" @close="hide.admin = false">{{ t('components.logViewer.hideAdmin') }}</el-tag>
      <el-tag v-if="kinds.access && hide.banned" size="small" type="info" closable :disable-transitions="true" @close="hide.banned = false">{{ t('components.logViewer.hideBanned') }}</el-tag>
    </div>
    <!-- 查看边界：只看边界之后的日志，可随时恢复历史；边界失效（服务重启）时改按时间并提示 -->
    <div v-if="boundary" class="bar boundary" role="status" data-test="log-boundary">
      <TimerReset :size="14" aria-hidden="true" />
      <span>{{ t('logx.boundary.active', { time: boundaryTime }) }}</span>
      <span v-if="boundary.reset" class="warn-text">{{ t('logx.boundary.reset') }}</span>
      <el-button size="small" link type="primary" data-test="log-show-history" @click="clearBoundary">{{ t('logx.boundary.showHistory') }}</el-button>
      <el-button size="small" link @click="addMarker">{{ t('logx.marker.add') }}</el-button>
    </div>
    <!-- 临时调试开启中：到期时间与恢复后的级别 -->
    <div v-if="debugUntil" class="bar boundary" role="status" data-test="log-debug-bar">
      <Bug :size="14" aria-hidden="true" />
      <span>{{ t('logx.debug.active', { time: formatTime(debugUntil), level: debugRestore }) }}</span>
      <el-button v-if="canDebug" size="small" link type="primary" @click="stopDebug">{{ t('logx.debug.end') }}</el-button>
    </div>
    <!-- 更新失败：保留上次成功的数据，显示最后成功时间与重试 -->
    <div v-if="failing && loaded" class="bar failing" role="status" data-test="log-failing">
      <TriangleAlert :size="14" aria-hidden="true" />
      <span>{{ t('logx.live.failed', { time: lastOkText, error: lastError }) }}</span>
      <el-button size="small" link type="primary" @click="retry">{{ t('common.retry') }}</el-button>
    </div>
    <div v-if="error" class="error-tip">{{ error }}</div>
    <div v-if="selected.size" class="bar selection" role="status" data-test="log-selection">
      <span>{{ t('logx.select.count', { n: selected.size }) }}</span>
      <el-button size="small" link type="primary" data-test="log-copy-selected" @click="copySelected(false)">{{ t('logx.select.copy') }}</el-button>
      <el-button size="small" link type="primary" :loading="ctxCopying" data-test="log-copy-context" @click="copySelected(true)">{{ t('logx.select.copyContext') }}</el-button>
      <el-button size="small" link type="primary" data-test="log-share" @click="openShare">{{ t('logx.select.redacted') }}</el-button>
      <el-button size="small" link @click="clearSelection">{{ t('logx.select.clear') }}</el-button>
    </div>
    <div class="box-wrap">
      <div
        ref="box"
        :class="['box', 'mono', { nowrap: !view.wrap }]"
        :style="boxStyle"
        @scroll.passive="onScroll"
        @wheel.passive="onUserScroll"
        @touchstart.passive="onUserScroll"
        @keydown="onUserScroll"
        @pointerdown="onUserScroll"
      >
        <!-- 内容容器：观察其高度变化（新日志、懒渲染的行显示出真实高度），贴底时保持贴底 -->
        <div ref="inner">
          <div v-if="hasMore" class="more">
            <el-button size="small" text :loading="loadingMore" data-test="log-load-earlier" @click="loadEarlier">{{ t('components.logViewer.loadEarlier') }}</el-button>
          </div>
          <LogLines
            v-if="entries.length"
            :items="items"
            :density="density"
            :wrap="view.wrap"
            :mobile="isMobile"
            :expanded-groups="expandedGroups"
            :gap-loading="gapLoading"
            :selected="selected"
            @field="applyField"
            @open="openDetail"
            @copy="copyRow"
            @copy-group="copyGroup"
            @toggle-group="toggleGroup"
            @marker-rename="renameMarker"
            @marker-remove="removeMarker"
            @gap-load="loadGap"
            @select="onSelect"
          />
          <div v-else class="empty" data-test="log-empty" :data-kind="emptyState">
            <span>{{ emptyText }}</span>
            <el-button v-if="emptyState === 'error'" size="small" link type="primary" @click="retry">{{ t('common.retry') }}</el-button>
            <el-button v-if="emptyState === 'boundary'" size="small" link type="primary" @click="clearBoundary">{{ t('logx.boundary.showHistory') }}</el-button>
            <el-button v-if="emptyState === 'noMatch' && active" size="small" link type="primary" @click="doReset">{{ t('components.logViewer.reset') }}</el-button>
          </div>
        </div>
      </div>
      <!-- 翻看历史（离开底部）或暂停时有新日志到达，显示回到最新的按钮 -->
      <button v-if="showJump" type="button" class="jump" data-test="log-jump" @click="jumpLatest">
        <ArrowDownToLine :size="13" />
        <span>{{ jumpText }}</span>
      </button>
    </div>
    <!-- 拖动条：调整日志区高度（鼠标与触摸），双击恢复默认，获得焦点后可用方向键调整；撑满父容器与全屏时不需要 -->
    <div
      v-if="resizable"
      class="resizer"
      :class="{ dragging }"
      role="separator"
      aria-orientation="horizontal"
      tabindex="0"
      :aria-valuemin="MIN_HEIGHT"
      :aria-valuemax="maxHeight(viewportH)"
      :aria-valuenow="boxHeightNow"
      :aria-label="t('components.logViewer.resizeTip')"
      :title="t('components.logViewer.resizeTip')"
      @pointerdown="startDrag"
      @dblclick="resetHeight"
      @keydown="onResizeKey"
    >
      <span class="grip" />
    </div>
    <LogDetail
      :entry="detail"
      :mobile="isMobile"
      :module-label="moduleTitle"
      :url="url"
      :scope="detailScope"
      :filter="detailFilter"
      :raw="density === 'raw'"
      @close="detail = null"
      @field="onDetailField"
      @navigate="(e: LogEntry) => (detail = e)"
    />
    <LogShareDialog v-model="shareOpen" :entries="shareEntries" :module="moduleTitle" />
    <LogExportDialog
      v-model="exportOpen"
      :url="url"
      :module="moduleId || 'system'"
      :module-label="moduleTitle"
      :query="currentQuery()"
      :view-entries="entries"
      :selected-count="selected.size"
      :load-selected="selectedWithContext"
    />
    <LogClearDialog v-if="canClear" v-model="clearOpen" :url="url" :module-title="moduleTitle" @cleared="onCleared" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref, shallowRef, watch, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, useZIndex } from 'element-plus'
import {
  ArrowDownToLine,
  Bug,
  Check,
  CircleHelp,
  Copy,
  Download,
  Ellipsis,
  Filter,
  History,
  Maximize2,
  Minimize2,
  Pause,
  Play,
  RotateCcw,
  Search,
  SearchX,
  SeparatorHorizontal,
  TimerReset,
  Trash2,
  TriangleAlert,
} from 'lucide-vue-next'
import LogLines from './LogLines.vue'
import LogDetail from './LogDetail.vue'
import LogClearDialog from './LogClearDialog.vue'
import LogShareDialog from './LogShareDialog.vue'
import LogExportDialog from './LogExportDialog.vue'
import { api, ApiError, errorText, type LogEntry } from '../api'
import { usePolling } from '../composables/usePolling'
import { useIsMobile } from '../composables/useIsMobile'
import { useScrollLock } from '../composables/useScrollLock'
import { copyText } from '../composables/useClipboard'
import { useSnugScroll } from '../composables/useSnugScroll'
import { MIN_HEIGHT, atBottom, clampHeight, keyHeight, loadHeight, loadView, maxHeight, saveHeight, saveView, type LogViewPrefs } from '../logView'
import {
  RANGES,
  advancedCount,
  applyFilters,
  clearChip,
  emptyFilters,
  filterChips,
  filterQuery as buildQuery,
  filtersActive,
  isPastFixedRange,
  kindsOf,
  moduleIdOf,
  rangeStart,
  resetFilters,
  scopeQuery,
  type FilterChip,
  type LogApply,
  type LogFilters,
  type LogMoreItem,
} from '../logFilters'
import { appendUnique, boundaryParams, checkBoundary, emptyKind, hasOutageGap, liveStatus, makeBoundary, mergeBySeq, parseLogMeta, pruneBefore, pushPending, type Boundary, type LogMeta, type PendingState } from '../logLive'
import { FIELD_KEYS, displayItems, formatTime, highlightTerms, termsRegExp, toRow, toRows, type Gap, type Marker, type Row } from '../logRows'
import { entriesText, entryLine, groupText } from '../logCopy'
import { isReadonly, navByModule } from '../nav'

const { t } = useI18n()

// height 可覆盖默认高度；fill 时组件撑满父容器，日志区占据工具栏以外的全部高度（独立日志页用）；
// initial 为打开时的过滤条件（入口约束），例如拓扑页按站点与访客 IP 查看访问日志（site 为站点名称，完整匹配）；
// listener 为监听器 key（完整匹配），listenerLabel 只用于在标签上显示；
// clearable 表示当前身份可以清空该模块日志（系统日志、只读账号、仅查看的入口不传）；
// title 为模块名称，缺省按导航取
const props = defineProps<{
  url: string
  clearable?: boolean
  height?: string
  fill?: boolean
  initial?: Partial<LogFilters>
  title?: string
  // 从外部套用的筛选条件（切换模块带上的公共条件、常用查询、查询链接），token 变化时生效
  apply?: LogApply
  // 追加到「更多」菜单里的页面操作
  extraMore?: LogMoreItem[]
}>()
const emit = defineEmits<{ filters: [f: LogFilters] }>()

// 首次只拉最近 PAGE 条，更早的日志点“加载更早的日志”按页补充；轮询追加后最多保留 MAX 条；
// 暂停时新日志最多缓存 MAX 条，超过后只记录溢出，恢复时按游标补取
const PAGE = 200
const MAX = 2000

const moduleId = computed(() => moduleIdOf(props.url))
const kinds = computed(() => kindsOf(moduleId.value))
const moduleTitle = computed(() => {
  if (props.title) {
    return props.title
  }
  const nav = moduleId.value ? navByModule(moduleId.value) : undefined
  return nav ? t(nav.titleKey) : t('logs.system')
})
// 清空入口：系统日志、只读账号与未声明可清空的入口（如仅查看的站点弹窗）都不显示；后端仍独立鉴权
const canClear = computed(() => !!props.clearable && !!moduleId.value && !isReadonly.value)

const filters = reactive<LogFilters>({ ...emptyFilters(), ...(props.apply?.filters ?? {}), ...(props.initial ?? {}) })
let appliedToken = props.apply?.token ?? 0
// 外部条件变化（切回已缓存的查看器、套用常用查询）：与当前条件不同才修改，修改后由查询条件的监听统一触发一次查询
watch(
  () => props.apply,
  (a) => {
    if (!a || a.token === appliedToken) {
      return
    }
    appliedToken = a.token
    applyFilters(filters, a, props.initial ?? {})
  },
)
// 带入了 IP、域名、状态码或时间条件时展开高级过滤，让用户看到当前生效的条件
const showAdvanced = ref(false)
// 立即发出一次：页面（常用查询、切换模块带条件）在用户改动之前也能拿到当前条件
watch(filters, (f) => emit('filters', { ...f }), { deep: true, immediate: true })

// 访问日志的显示开关，保存在 localStorage，不随“重置”清除。
// 管理员自己的请求（尤其是日志页每 2 秒的轮询）默认隐藏，避免“看日志产生日志”；被封禁来源的请求默认显示，便于审计
const hideKey = 'gately.logs.hide'
function loadHide() {
  const out = { banned: false, admin: true }
  try {
    const v = JSON.parse(localStorage.getItem(hideKey) ?? '{}')
    if (typeof v?.banned === 'boolean') {
      out.banned = v.banned
    }
    if (typeof v?.admin === 'boolean') {
      out.admin = v.admin
    }
  } catch {
    // 存储不可用或内容损坏时使用默认值
  }
  return out
}
const hide = reactive(loadHide())
watch(hide, (v) => {
  try {
    localStorage.setItem(hideKey, JSON.stringify(v))
  } catch {
    // 存储不可用时只在本页生效
  }
})

const isMobile = useIsMobile()
// 显示偏好：舒适/紧凑/原始文本、换行、毫秒、合并重复；手机与桌面分开记，手机默认两行摘要（舒适）
// 请求表格只对 Web 访问日志可用；其他模块选过它时按紧凑显示
const densities = computed(() => (kindsOf(moduleIdOf(props.url)).access ? (['comfortable', 'compact', 'requests', 'raw'] as const) : (['comfortable', 'compact', 'raw'] as const)))
const view = reactive<LogViewPrefs>(loadView(storage(), isMobile.value))
const density = computed(() => (view.density === 'requests' && !kindsOf(moduleIdOf(props.url)).access ? 'compact' : view.density))
watch(view, (v) => saveView(storage(), isMobile.value, v))

const entries = shallowRef<Row[]>([])
const box = ref<HTMLElement>()
const inner = ref<HTMLElement>()
useSnugScroll(box, inner)
// 缓冲中可能还有更早的日志
const hasMore = ref(false)
const loadingMore = ref(false)
// 首次加载失败的原因（过滤参数无效、无权限等）；status 为 HTTP 状态码
const error = ref('')
const errorStatus = ref(0)
// 首次加载完成
const loaded = ref(false)
// 轮询失败：保留上次成功的数据，显示最后成功时间与重试
const failing = ref(false)
const lastError = ref('')
const lastOk = ref(0)
// 已加载日志中出现过的来源；切换过滤条件后仍保留
const seenSources = ref<string[]>([])
// 后端给出的来源：配置中的全部来源（例如还没有访问记录的监听器）与日志中出现过的来源（包括已挤出内存、只在文件里的）
const apiSources = ref<string[]>([])
// away：用户离开了底部在翻看历史，此时新日志照常追加，但不再自动滚到底部打断浏览；
// newCount：离开底部后到达的新日志条数，显示在“回到最新”按钮上
const away = ref(false)
const newCount = ref(0)
// 暂停：冻结可见内容与选区，新日志放进有界缓存
const paused = ref(false)
const pending = shallowRef<PendingState<Row>>({ items: [], overflow: false })
// 已拉取到的最大序号（增量拉取的游标）；暂停时会领先于已显示的最后一条
let lastSeq = 0
// 轮询裁剪上限：用户每加载一页历史就放宽相应条数，避免刚加载的旧日志被下一次轮询裁掉
let keep = MAX
// 清空或修改过滤条件时递增，丢弃之前发出、之后才返回的请求结果；同时取消进行中的请求
let generation = 0
let controller = new AbortController()
// 正在进行首次拉取的 generation，-1 表示没有。reload 直接调用 poll，绕过了 usePolling 的防重入，
// 首次拉取未返回时轮询触发的 poll 据此跳过，避免同一组条件重复发出首次查询
let initialGen = -1
// 最近一次响应的元数据（水位、内存最早序号、进程标识）
let meta: LogMeta | null = null

// 查看边界（从现在看）
const boundary = shallowRef<Boundary | null>(null)
const settingBoundary = ref(false)
const boundaryTime = computed(() => (boundary.value ? formatTime(boundary.value.time) : ''))
// 测试分隔线与缺口：只属于本次视图
const markers = ref<Marker[]>([])
const gaps = ref<Gap[]>([])
let nextId = 1
const gapLoading = ref(0)
// 已展开的合并组
const expandedGroups = reactive(new Set<number>())
// 多选
const selected = reactive(new Set<number>())
let anchorSeq = 0
// 详情
const detail = shallowRef<LogEntry | null>(null)
// 脱敏分享
const shareOpen = ref(false)
const shareEntries = shallowRef<LogEntry[]>([])
const ctxCopying = ref(false)
// 详情前后文：默认只保留对象范围，勾选后按当前完整条件
const detailScope = computed(() => scopeQuery(filters, kinds.value))
const detailFilter = computed(() => buildQuery(filters, { kinds: kinds.value, hide }))
// 已生效条件的摘要
const chips = computed(() => filterChips(filters, kinds.value, props.initial ?? {}))
// 访问日志快速筛选：4xx、5xx、慢请求（≥ 1 秒）；与手工填写的状态码条件共用同一个字段
const SLOW_MS = '1000'
const quickStatus = computed(() => [
  { key: '4xx', label: '4xx', active: filters.status === '4xx', toggle: () => (filters.status = filters.status === '4xx' ? '' : '4xx') },
  { key: '5xx', label: '5xx', active: filters.status === '5xx', toggle: () => (filters.status = filters.status === '5xx' ? '' : '5xx') },
  { key: 'slow', label: t('logx.web.slow'), active: filters.minDur === SLOW_MS, toggle: () => (filters.minDur = filters.minDur === SLOW_MS ? '' : SLOW_MS) },
])
const clearOpen = ref(false)
const exportOpen = ref(false)

// ---- 临时调试日志：有写权限的身份可以临时把该模块的级别调到调试，到期由服务端恢复 ----
const canDebug = computed(() => !isReadonly.value)
const debugUntil = ref('')
const debugRestore = ref('')
let debugTimer = 0
async function loadDebug() {
  try {
    const v = await api.get<{ until?: string; restore: string }>(`${props.url}/debug`)
    setDebug(v)
  } catch {
    // 旧版本后端没有该接口，不显示
  }
}
// setDebug 记下到期时间，并在到期后清除提示（服务端已自动恢复级别）
function setDebug(v: { until?: string; restore: string }) {
  debugUntil.value = v.until ?? ''
  debugRestore.value = v.restore
  window.clearTimeout(debugTimer)
  if (debugUntil.value) {
    const ms = Date.parse(debugUntil.value) - Date.now()
    debugTimer = window.setTimeout(() => void loadDebug(), Math.max(1000, Math.min(ms + 1000, 2 ** 31 - 1)))
  }
}
onBeforeUnmount(() => window.clearTimeout(debugTimer))
async function startDebug() {
  try {
    const v = await api.post<{ until?: string; restore: string }>(`${props.url}/debug`, { minutes: 30 })
    setDebug(v)
    ElMessage.success(t('logx.debug.started', { time: formatTime(debugUntil.value) }))
  } catch (e) {
    ElMessage.error(errorText(e))
  }
}
async function stopDebug() {
  try {
    const v = await api.del<{ until?: string; restore: string }>(`${props.url}/debug`)
    setDebug(v)
  } catch (e) {
    ElMessage.error(errorText(e))
  }
}

const sourceOptions = computed(() => {
  const list = [...new Set([...apiSources.value, ...seenSources.value])].sort((a, b) => a.localeCompare(b))
  if (filters.source && !list.includes(filters.source)) {
    list.unshift(filters.source)
  }
  return list
})

const advCount = computed(() => advancedCount(filters, kinds.value, isMobile.value))
const active = computed(() => filtersActive(filters, kinds.value))
const pastRange = computed(() => isPastFixedRange(filters))
const status = computed(() => liveStatus({ loaded: loaded.value, paused: paused.value, away: away.value, pastRange: pastRange.value, failing: failing.value }))
const lastOkText = computed(() => (lastOk.value ? formatTime(new Date(lastOk.value).toISOString()) : '-'))
const liveText = computed(() => {
  switch (status.value) {
    case 'paused':
      return pending.value.overflow ? t('logx.live.pausedOverflow', { n: MAX }) : pending.value.items.length ? t('logx.live.pausedCount', { n: pending.value.items.length }) : t('logx.live.paused')
    case 'history':
      return t('logx.live.history')
    case 'error':
      return t('logx.live.error')
    case 'browsing':
      return t('logx.live.browsing')
    case 'loading':
      return t('logx.live.loading')
    default:
      return t('logx.live.live')
  }
})
const liveTitle = computed(() => (paused.value ? t('logx.live.resumeTip') : t('logx.live.pauseTip')))

const emptyState = computed(() => emptyKind({ loaded: loaded.value, status: errorStatus.value, error: error.value, filtered: active.value, boundary: !!boundary.value }))
const emptyText = computed(() => {
  switch (emptyState.value) {
    case 'loading':
      return t('logx.empty.loading')
    case 'forbidden':
      return t('logx.empty.forbidden')
    case 'error':
      return t('logx.empty.error')
    case 'boundary':
      return t('logx.empty.boundary', { time: boundaryTime.value })
    case 'noMatch':
      return t('components.logViewer.noMatch')
    default:
      return t('components.logViewer.empty')
  }
})

const items = computed(() =>
  displayItems(entries.value, {
    merge: view.merge && density.value !== 'raw' && density.value !== 'requests',
    expanded: expandedGroups,
    markers: markers.value,
    gaps: gaps.value,
    days: density.value !== 'raw',
  }),
)

const showJump = computed(() => entries.value.length > 0 && (away.value || newCount.value > 0 || (paused.value && (pending.value.items.length > 0 || pending.value.overflow))))
const jumpText = computed(() => {
  if (paused.value && pending.value.overflow) {
    return t('logx.live.pausedOverflow', { n: MAX })
  }
  const n = paused.value ? pending.value.items.length : newCount.value
  return n > 0 ? t('components.logViewer.newLogs', { n: n > 999 ? '999+' : n }) : t('components.logViewer.jumpLatest')
})

// loadSources 拉取来源列表；失败时保留上次的结果，下拉里仍有已加载日志中的来源
let sourcesLoading = false
async function loadSources() {
  if (sourcesLoading) {
    return
  }
  sourcesLoading = true
  try {
    const list = await api.get<string[]>(`${props.url}/sources`)
    apiSources.value = Array.isArray(list) ? list : []
  } catch {
    // 来源列表只是辅助，失败不提示
  } finally {
    sourcesLoading = false
  }
}

// currentQuery 当前视图的查询参数（筛选条件 + 边界 + 原始文本），查询、翻页与导出共用
function currentQuery(): string {
  return buildQuery(filters, { kinds: kinds.value, hide, ...boundaryParams(boundary.value) }) + (density.value === 'raw' ? '&raw=1' : '')
}

// arr 把接口返回值规范为数组：旧版本后端没有命中时返回 null
function arr(v: LogEntry[] | null | undefined): LogEntry[] {
  return Array.isArray(v) ? v : []
}

function rowsOf(list: LogEntry[]): Row[] {
  const rows = toRows(list, filters.q, { ms: view.ms })
  // 记下出现过的来源，供来源下拉使用
  const sources = new Set(seenSources.value)
  for (const r of rows) {
    if (r.source) {
      sources.add(r.source)
    }
  }
  if (sources.size !== seenSources.value.length) {
    seenSources.value = [...sources].sort()
  }
  return rows
}

function chipText(c: FilterChip): string {
  switch (c.key) {
    case 'level':
      return t(`components.logViewer.level${c.value === 'warn' ? 'Warn' : c.value === 'error' ? 'Error' : 'Info'}`)
    case 'range':
      return t(`components.logViewer.range.${c.value}`)
    case 'q':
      return `${t('components.logViewer.keyword')}：${c.value}`
    case 'exclude':
      return `${t('components.logViewer.exclude')}：${c.value}`
    case 'source':
      return `${t('logx.detail.source')}：${c.value}`
    case 'minDur':
      return t('logx.web.slowChip', { ms: c.value })
    default: {
      if (c.key.startsWith('field:')) {
        const idx = c.value.indexOf(':')
        const fk = idx >= 0 ? c.value.slice(0, idx) : c.value
        const fv = idx >= 0 ? c.value.slice(idx + 1) : ''
        const label = FIELD_KEYS.includes(fk) ? t(`logx.field.${fk}`) : fk
        return `${label}：${fv}`
      }
      return `${t(`logx.field.${c.key}`)}：${c.value}`
    }
  }
}

function removeChip(key: FilterChip['key']) {
  clearChip(filters, key)
}

// 桌面展开或收起高级筛选；手机打开底部抽屉
function toggleAdvanced() {
  showAdvanced.value = !showAdvanced.value
}

// applyDrawer 手机筛选抽屉点「查看结果」：关闭抽屉，回到最新结果
function applyDrawer() {
  showAdvanced.value = false
  away.value = false
  void scrollToEnd(true)
}

// applyField 点击来源或字段标签时按该值过滤；没有专门过滤项的字段作为关键词追加
function applyField(key: string, value: string) {
  if (key === 'source') {
    filters.source = value
    return
  }
  if (key === 'deny' || key === 'admin') {
    return
  }
  if (key === 'ip') {
    filters.ip = value
  } else if (key === 'listener' && kinds.value.access) {
    // 监听器按 key 完整匹配，区分同名站点所在的 IPv4、IPv6 监听器
    filters.listener = value
    filters.listenerLabel = ''
    return
  } else if (key === 'site' && kinds.value.access) {
    // 站点名称按完整匹配过滤，不会混入名称相近的其他站点
    filters.site = value
    return
  } else if ((key === 'host' || key === 'site') && kinds.value.host) {
    filters.host = value
  } else if (key === 'status' && kinds.value.status) {
    filters.status = value
  } else if (key === 'rule') {
    // 规则 ID 精确匹配，不会混入 ID 相近的规则
    filters.rule = value
    return
  } else if (key === 'rid') {
    filters.rid = value
    return
  } else {
    // 自定义或未在顶部工具栏提供专用输入框的结构化字段（如 req.x-client-id），走 ?field=k:v 精确匹配，避免短值子串误命中
    const cond = `${key}:${value}`
    const prefix = `${key}:`
    const next = filters.fields.filter((x) => !x.startsWith(prefix))
    if (!filters.fields.includes(cond) && next.length < 8) {
      next.push(cond)
    }
    filters.fields = next
    return
  }
  if (!isMobile.value) {
    showAdvanced.value = true
  }
}

function onDetailField(key: string, value: string) {
  detail.value = null
  applyField(key, value)
}

// clearListener 去掉监听器条件，显示用的名称一并清除
function clearListener() {
  clearChip(filters, 'listener')
}

// doReset 清除用户输入的筛选，保留入口约束（站点、监听器等，需要时点标签上的 × 明确扩大范围）
function doReset() {
  Object.assign(filters, resetFilters(props.initial ?? {}))
}

// scrollToEnd 跟随时滚到最新一条。行使用 content-visibility: auto，未渲染的行按估算高度计算；
// 长行换行（移动端尤其明显）后实际更高，滚到底后底部的行按真实高度布局，总高度随之变大，只滚一次会停在中间。
// 每次滚到底后等两帧（第一帧的回调早于这一帧的布局），布局更新后若仍未贴底就再滚，最多几次
// 用户离开底部或暂停时不自动滚动；force 用于“回到最新”按钮。
// 滚动期间 autoScrolling 为真，onScroll 忽略这些由程序触发的滚动；用户在此期间滚轮、触摸或按下滚动条时
// （onUserScroll）递增 autoToken 中止循环，避免与用户的操作抢滚动位置
let autoToken = 0
let autoScrolling = false
async function scrollToEnd(force = false) {
  if (!force && (paused.value || away.value)) {
    return
  }
  await nextTick()
  const el = box.value
  if (!el) {
    return
  }
  const token = ++autoToken
  autoScrolling = true
  try {
    for (let i = 0; i < 8; i++) {
      if (token !== autoToken) {
        return
      }
      el.scrollTop = el.scrollHeight
      await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)))
      if (token !== autoToken || (!force && paused.value) || el.scrollHeight - el.scrollTop - el.clientHeight < 2) {
        break
      }
    }
  } finally {
    if (token === autoToken) {
      autoScrolling = false
      away.value = !atBottom(el)
      if (!away.value) {
        newCount.value = 0
      }
    }
  }
}

// onUserScroll 用户开始滚动（滚轮、触摸、按下滚动条）时中止正在进行的自动滚动
function onUserScroll() {
  if (autoScrolling) {
    autoToken++
    autoScrolling = false
  }
}

// onScroll 记录用户是否离开了底部；回到底部时清零新日志计数，恢复跟随
function onScroll() {
  const el = box.value
  // 被 KeepAlive 移出页面时浏览器会把滚动位置归零，不能据此判断用户回到了底部
  if (autoScrolling || !el || inactive) {
    return
  }
  away.value = !atBottom(el)
  if (!away.value) {
    newCount.value = 0
  }
}

// jumpLatest 回到最新一条并恢复实时跟随：暂停时先恢复（放出缓存的新日志）
function jumpLatest() {
  if (paused.value) {
    void resume()
    return
  }
  away.value = false
  newCount.value = 0
  void scrollToEnd(true)
}

function togglePause() {
  if (status.value === 'error') {
    retry()
    return
  }
  if (paused.value) {
    void resume()
  } else {
    paused.value = true
  }
}

// resume 恢复实时：缓存未溢出时直接接上；溢出时按游标拉取最新一页，中间放一个可补取的缺口
async function resume() {
  const p = pending.value
  paused.value = false
  pending.value = { items: [], overflow: false }
  away.value = false
  newCount.value = 0
  if (!p.overflow) {
    if (p.items.length) {
      append(p.items)
    }
    await scrollToEnd(true)
    return
  }
  const gen = generation
  const shown = entries.value.length ? entries.value[entries.value.length - 1].seq : 0
  try {
    const list = arr(await api.get<LogEntry[] | null>(`${props.url}?since=${shown}&limit=${PAGE}${currentQuery()}`, controller.signal))
    if (gen !== generation) {
      return
    }
    if (list.length >= PAGE) {
      gaps.value = [...gaps.value, { id: nextId++, after: shown, before: list[0].seq }]
    }
    // 请求期间常规轮询可能已接上更新的日志，按序号并入，不能只往末尾追加
    append(rowsOf(list), true)
    if (list.length) {
      lastSeq = Math.max(lastSeq, list[list.length - 1].seq)
    }
  } catch {
    // 下一轮轮询会继续拉取
  }
  await scrollToEnd(true)
}

// append 把新行接到列表末尾（按序号去重），超出上限时丢掉最旧的部分；merge 为真时按序号插入（新行可能早于已显示的行）
function append(rows: Row[], merge = false) {
  const r = merge ? mergeBySeq(entries.value, rows, keep) : appendUnique(entries.value, rows, keep)
  if (r.trimmed) {
    // 超出上限时丢掉最旧的部分，仍可通过“加载更早的日志”找回
    hasMore.value = true
  }
  entries.value = r.list
}

// 被 KeepAlive 缓存、当前不在页面上
let inactive = false

// 首次拉取最近一页，之后按序号增量拉取，只追加新日志
async function poll() {
  const gen = generation
  const fq = currentQuery()
  if (!loaded.value && initialGen === gen) {
    return
  }
  // 固定的历史时间范围已经结束：首屏加载后不再轮询
  if (loaded.value && pastRange.value) {
    return
  }
  const signal = controller.signal
  try {
    if (!loaded.value) {
      initialGen = gen
      const { data, headers } = await api.getWithHeaders<LogEntry[] | null>(`${props.url}?since=0&limit=${PAGE}${fq}`, signal)
      const list = Array.isArray(data) ? data : []
      if (gen !== generation) {
        return
      }
      meta = parseLogMeta(headers)
      if (boundary.value) {
        const nb = checkBoundary(boundary.value, meta)
        if (nb !== boundary.value) {
          boundary.value = nb
          reload()
          return
        }
      }
      loaded.value = true
      error.value = ''
      errorStatus.value = 0
      markOk()
      hasMore.value = list.length >= PAGE
      entries.value = rowsOf(list)
      // 没有命中时游标取查询前的水位：水位之前没有符合条件的日志，之后写入的会被增量拉取取到
      // 水位在查询之前取得，水位之前符合条件的日志都已在本次结果里，之后写入的会被增量拉取取到；
      // 游标取两者较大者，筛选命中很少时也不会每轮从很早的序号重新扫描
      lastSeq = Math.max(list.length ? list[list.length - 1].seq : 0, boundary.value?.seq ?? 0, meta?.head ?? 0)
      await scrollToEnd()
      return
    }
    const since = lastSeq
    const { data, headers } = await api.getWithHeaders<LogEntry[] | null>(`${props.url}?since=${since}${fq}`, signal)
    const list = Array.isArray(data) ? data : []
    if (gen !== generation) {
      return
    }
    const m = parseLogMeta(headers)
    markOk()
    // 服务重启（进程标识变化）或序号回退：序号边界与增量游标都不再可靠，边界改按时间，重新拉取
    if (meta && m && (m.epoch !== meta.epoch || m.head < since)) {
      meta = m
      if (boundary.value) {
        boundary.value = checkBoundary(boundary.value, m)
      }
      ElMessage.warning(t('logx.live.sourceReset'))
      reload()
      return
    }
    // 离线或暂停期间写入太多，上次游标之后有日志已挤出内存：放一个缺口，可点击从历史补取
    if (hasOutageGap(since, m)) {
      gaps.value = [...gaps.value, { id: nextId++, after: since, before: m!.oldest }]
    }
    meta = m
    if (list.length) {
      lastSeq = Math.max(lastSeq, list[list.length - 1].seq)
      const rows = rowsOf(list)
      if (paused.value) {
        pending.value = pushPending(pending.value, rows, MAX)
      } else {
        if (away.value) {
          newCount.value += list.length
        }
        append(rows)
        await scrollToEnd()
      }
    }
    // 游标推进到本次查询前的水位：水位之前符合条件的内存日志都已取到，缺口只记一次，下一轮不会重复扫描与提示
    if (m && m.head > lastSeq) {
      lastSeq = m.head
    }
    // 相对时间范围随时间滑动：移出已过期的记录
    const start = rangeStart(filters)
    if (start && !paused.value) {
      const pruned = pruneBefore(entries.value, start)
      if (pruned !== entries.value) {
        entries.value = pruned
      }
    }
  } catch (e) {
    if (signal.aborted || gen !== generation) {
      return
    }
    // 首次加载失败显示原因；之后的失败保留上次成功的数据，显示最后成功时间与重试
    if (!loaded.value) {
      error.value = errorText(e)
      errorStatus.value = e instanceof ApiError ? e.status : 0
      entries.value = []
      hasMore.value = false
    } else {
      failing.value = true
      lastError.value = errorText(e)
    }
  } finally {
    // 只清除自己设置的标记；条件已变化时新的首次拉取会设置新的 generation
    if (initialGen === gen) {
      initialGen = -1
    }
  }
}

function markOk() {
  failing.value = false
  lastError.value = ''
  lastOk.value = Date.now()
}

// retry 手动重试：首次加载失败时重新加载，否则立即拉取一次
function retry() {
  if (!loaded.value) {
    reload()
  } else {
    void poll()
  }
}

// loadEarlier 拉取当前最早一条之前的一页日志，并保持当前可见位置不跳动
async function loadEarlier() {
  const first = entries.value[0]
  if (!first || loadingMore.value) {
    return
  }
  loadingMore.value = true
  const gen = generation
  try {
    const list = arr(await api.get<LogEntry[] | null>(`${props.url}?before=${first.seq}&limit=${PAGE}${currentQuery()}`, controller.signal))
    if (gen !== generation) {
      return
    }
    hasMore.value = list.length >= PAGE
    if (!list.length) {
      return
    }
    const el = box.value
    const oldHeight = el?.scrollHeight ?? 0
    const oldTop = el?.scrollTop ?? 0
    // 用户在翻看历史：放宽裁剪上限保住刚加载的这一页；视为离开底部，新日志不再把位置拉到底部
    away.value = true
    keep = Math.max(keep, entries.value.length + list.length)
    entries.value = rowsOf(list).concat(entries.value)
    await nextTick()
    if (el) {
      el.scrollTop = oldTop + el.scrollHeight - oldHeight
      away.value = !atBottom(el)
    }
  } catch {
    // 失败时保留按钮，用户可再次点击
  } finally {
    loadingMore.value = false
  }
}

// loadGap 补取缺口：取缺口区间内最新的一页插到缺口位置，区间还有更早的日志时缺口上移继续保留
async function loadGap(g: Gap) {
  if (gapLoading.value) {
    return
  }
  gapLoading.value = g.id
  const gen = generation
  try {
    const list = arr(await api.get<LogEntry[] | null>(`${props.url}?since=${g.after}&before=${g.before}&limit=${PAGE}${currentQuery()}`, controller.signal))
    if (gen !== generation) {
      return
    }
    const rows = rowsOf(list)
    const at = entries.value.findIndex((r) => r.seq >= g.before)
    const next = entries.value.slice()
    next.splice(at < 0 ? next.length : at, 0, ...rows)
    keep = Math.max(keep, next.length)
    entries.value = next
    gaps.value = gaps.value
      .map((x) => (x.id === g.id ? (list.length >= PAGE ? { ...x, before: list[0].seq } : null) : x))
      .filter((x): x is Gap => !!x)
  } catch (e) {
    ElMessage.error(errorText(e))
  } finally {
    gapLoading.value = 0
  }
}

// reload 丢弃已加载的日志，按当前条件重新拉取最近一页；取消上一组条件仍在进行的请求
let lastLoadedQuery = ''
function reload() {
  generation++
  controller.abort()
  controller = new AbortController()
  lastLoadedQuery = currentQuery()
  loaded.value = false
  lastSeq = 0
  keep = MAX
  hasMore.value = false
  away.value = false
  newCount.value = 0
  failing.value = false
  paused.value = false
  pending.value = { items: [], overflow: false }
  gaps.value = []
  expandedGroups.clear()
  selected.clear()
  anchorSeq = 0
  void poll()
}

// startBoundary 「从现在看」：取服务端该模块未套筛选条件的最新序号作为边界，此后只看边界之后的日志。
// 请求返回（拿到水位）即为边界建立的时点，界面显示「只看 hh:mm:ss 之后」
async function startBoundary() {
  if (settingBoundary.value) {
    return
  }
  settingBoundary.value = true
  try {
    const { headers } = await api.getWithHeaders<LogEntry[]>(`${props.url}?since=${lastSeq}&limit=1`)
    const m = parseLogMeta(headers)
    if (!m) {
      ElMessage.warning(t('logx.boundary.unsupported'))
      return
    }
    boundary.value = makeBoundary(m)
    markers.value = []
    reload()
  } catch (e) {
    ElMessage.error(errorText(e))
  } finally {
    settingBoundary.value = false
  }
}

// clearBoundary 「显示历史」：移除临时边界，保留筛选条件与入口约束
function clearBoundary() {
  boundary.value = null
  reload()
}

// addMarker 在当前最新一条之后插入测试分隔线，只存在于本次视图
function addMarker() {
  const now = new Date().toISOString()
  markers.value = [...markers.value, { id: nextId++, afterSeq: lastSeq, label: t('logx.marker.default', { n: markers.value.length + 1, time: formatTime(now) }), time: now }]
  void scrollToEnd()
}

async function renameMarker(id: number) {
  const m = markers.value.find((x) => x.id === id)
  if (!m) {
    return
  }
  try {
    const { value } = await ElMessageBox.prompt(t('logx.marker.renamePrompt'), t('logx.marker.rename'), {
      inputValue: m.label,
      inputValidator: (v: string) => (v.trim().length > 0 && v.length <= 80) || t('logx.marker.renameInvalid'),
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
    })
    markers.value = markers.value.map((x) => (x.id === id ? { ...x, label: value.trim() } : x))
  } catch {
    // 取消
  }
}

function removeMarker(id: number) {
  markers.value = markers.value.filter((x) => x.id !== id)
}

function toggleGroup(seq: number) {
  if (expandedGroups.has(seq)) {
    expandedGroups.delete(seq)
  } else {
    expandedGroups.add(seq)
  }
}

function openDetail(r: Row) {
  detail.value = r
}

function copyRow(r: Row) {
  void copyText(entryLine(r))
}

function copyGroup(rows: Row[], whole: boolean) {
  void copyText(groupText(rows, whole))
}

// onSelect 多选：Shift 连选从上次选中的行到当前行，Ctrl/Cmd 或多选模式下点按切换，手机长按进入多选
function onSelect(r: Row, mode: 'toggle' | 'range' | 'long') {
  if (mode === 'range' && anchorSeq) {
    const lo = Math.min(anchorSeq, r.seq)
    const hi = Math.max(anchorSeq, r.seq)
    for (const e of entries.value) {
      if (e.seq >= lo && e.seq <= hi) {
        selected.add(e.seq)
      }
    }
    return
  }
  if (selected.has(r.seq)) {
    selected.delete(r.seq)
  } else {
    selected.add(r.seq)
  }
  anchorSeq = r.seq
}

// selectedWithContext 选中的记录，context 时再加上第一条之前、最后一条之后各 5 条（只保留对象范围，放宽关键词与级别）
async function selectedWithContext(context: boolean): Promise<LogEntry[]> {
  const list: LogEntry[] = entries.value.filter((e) => selected.has(e.seq))
  if (!context || !list.length) {
    return list
  }
  const first = list[0].seq
  const last = list[list.length - 1].seq
  const raw = density.value === 'raw' ? '&raw=1' : ''
  type Ctx = { entries: LogEntry[] }
  const [a, b] = await Promise.all([
    api.get<Ctx>(`${props.url}/context?seq=${first}&before=5&after=0${detailScope.value}${raw}`),
    api.get<Ctx>(`${props.url}/context?seq=${last}&before=0&after=5${detailScope.value}${raw}`),
  ])
  const all = new Map<number, LogEntry>()
  for (const e of [...a.entries, ...list, ...b.entries]) {
    all.set(e.seq, e)
  }
  return [...all.values()].sort((x, y) => x.seq - y.seq)
}

// copySelected 复制选中的记录（按时间顺序）；context 时带上下各 5 条。失败时保留选择并提示
async function copySelected(context: boolean) {
  ctxCopying.value = context
  try {
    const list = await selectedWithContext(context)
    void copyText(entriesText(list, { module: moduleTitle.value }))
  } catch (e) {
    ElMessage.error(errorText(e))
  } finally {
    ctxCopying.value = false
  }
}

// openShare 脱敏复制：选中项加上下文，交给服务端脱敏后预览
async function openShare() {
  try {
    shareEntries.value = await selectedWithContext(true)
    shareOpen.value = true
  } catch (e) {
    ElMessage.error(errorText(e))
  }
}

function clearSelection() {
  selected.clear()
  anchorSeq = 0
}

function onMore(cmd: string | number | object) {
  const c = String(cmd)
  if (c === 'export') {
    exportOpen.value = true
  } else if (c === 'debug:start') {
    void startDebug()
  } else if (c === 'debug:stop') {
    void stopDebug()
  } else if (c === 'copy:view') {
    void copyText(entriesText(entries.value))
  } else if (c === 'marker') {
    addMarker()
  } else if (c.startsWith('density:')) {
    view.density = c.slice(8) as LogViewPrefs['density']
  } else if (c === 'toggle:wrap') {
    view.wrap = !view.wrap
  } else if (c === 'toggle:ms') {
    view.ms = !view.ms
  } else if (c === 'toggle:merge') {
    view.merge = !view.merge
  } else if (c === 'toggle:hideBanned') {
    hide.banned = !hide.banned
  } else if (c === 'toggle:hideAdmin') {
    hide.admin = !hide.admin
  } else if (c === 'clear') {
    clearOpen.value = true
  } else if (c.startsWith('extra:')) {
    props.extraMore?.find((x) => x.key === c.slice(6))?.run()
  }
}

// onCleared 清空成功：丢弃旧请求、重置增量与历史状态、刷新来源并重新获取，服务继续写入的新日志随后出现
function onCleared() {
  entries.value = []
  markers.value = []
  // 清空时后端一并清除了记录的来源，重新拉取（只剩配置中的来源）
  seenSources.value = []
  apiSources.value = []
  void loadSources()
  reload()
  ElMessage.success(t('logx.clear.done', { module: moduleTitle.value }))
}

// 显示毫秒切换后重新格式化时间；关键词高亮在重新查询时更新
watch(
  () => view.ms,
  (ms) => {
    const re = termsRegExp(highlightTerms(filters.q))
    entries.value = entries.value.map((r) => toRow(r, re, { ms }))
  },
)

// ---- 日志区高度：拖动条调整，按位置（页面卡片 / 弹窗）分别记在浏览器里 ----
const heightScope = props.height ? 'dialog' : 'card'
function storage() {
  try {
    return window.localStorage
  } catch {
    return undefined
  }
}
const viewportH = ref(window.innerHeight)
// 用户调整过的高度（px），null 表示默认高度（CSS 或 height 属性）
const customH = ref<number | null>(loadHeight(storage(), heightScope))
// 日志区当前的实际高度，供拖动条的 aria-valuenow 使用
const boxHeightNow = ref(0)
const full = ref(false)
const resizable = computed(() => !props.fill && !full.value)
const boxStyle = computed(() => {
  if (props.fill || full.value) {
    return undefined
  }
  if (customH.value != null) {
    // 视口变矮（例如旋转屏幕）时按当前视口收紧，保存的值不变
    return { height: `${clampHeight(customH.value, viewportH.value)}px` }
  }
  return props.height ? { height: props.height } : undefined
})

const dragging = ref(false)
let dragStartY = 0
let dragStartH = 0
let dragId = -1
let dragEl: HTMLElement | null = null

// startDrag 按下拖动条开始调整高度：捕获指针，鼠标移出拖动条也能继续拖；触摸时由 touch-action: none 阻止页面滚动
function startDrag(e: PointerEvent) {
  if (e.button !== 0 || !box.value || dragging.value) {
    return
  }
  e.preventDefault()
  dragEl = e.currentTarget as HTMLElement
  dragStartY = e.clientY
  dragStartH = box.value.getBoundingClientRect().height
  dragId = e.pointerId
  try {
    dragEl.setPointerCapture(e.pointerId)
  } catch {
    // 指针已失效时退化为普通事件
  }
  dragEl.addEventListener('pointermove', onDrag)
  dragEl.addEventListener('pointerup', endDrag)
  dragEl.addEventListener('pointercancel', endDrag)
  dragEl.addEventListener('lostpointercapture', endDrag)
  dragging.value = true
}

// onDrag 指针移动时更新高度；pointermove 每帧最多触发一次，只改一个响应式数值，开销很小
function onDrag(e: PointerEvent) {
  if (e.pointerId !== dragId) {
    return
  }
  customH.value = clampHeight(dragStartH + e.clientY - dragStartY, viewportH.value)
}

// endDrag 松开或指针被系统取消时结束拖动并保存高度
function endDrag(e?: PointerEvent) {
  if (e && e.pointerId !== dragId) {
    return
  }
  if (dragEl) {
    dragEl.removeEventListener('pointermove', onDrag)
    dragEl.removeEventListener('pointerup', endDrag)
    dragEl.removeEventListener('pointercancel', endDrag)
    dragEl.removeEventListener('lostpointercapture', endDrag)
    dragEl = null
  }
  if (!dragging.value) {
    return
  }
  dragging.value = false
  dragId = -1
  saveHeight(storage(), heightScope, customH.value)
}

// resetHeight 双击拖动条恢复默认高度
function resetHeight() {
  customH.value = null
  saveHeight(storage(), heightScope, null)
}

// onResizeKey 拖动条获得焦点时用方向键、PageUp/PageDown、Home/End 调整高度
function onResizeKey(e: KeyboardEvent) {
  const cur = box.value?.getBoundingClientRect().height ?? 0
  const h = keyHeight(e.key, cur, viewportH.value)
  if (h === undefined) {
    return
  }
  e.preventDefault()
  customH.value = h
  saveHeight(storage(), heightScope, h)
}

// 视口尺寸变化时按帧合并更新，供高度上限使用
let resizeRaf = 0
function onWindowResize() {
  if (resizeRaf) {
    return
  }
  resizeRaf = requestAnimationFrame(() => {
    resizeRaf = 0
    viewportH.value = window.innerHeight
  })
}

// 日志区尺寸变化（拖动、全屏、窗口缩放、筛选栏换行）或内容高度变化（content-visibility 跳过渲染的行
// 显示后按真实高度布局，长行换行时比估算的高）时：贴底跟随时保持贴底，避免最新日志被挤出视野。
// 滚动事件先于 ResizeObserver 回调处理，用户上翻时 away 已经更新，不会被拉回底部
let boxObserver: ResizeObserver | undefined
function observeBox() {
  const el = box.value
  if (!el || typeof ResizeObserver === 'undefined') {
    return
  }
  boxObserver = new ResizeObserver(() => {
    if (inactive) {
      return
    }
    boxHeightNow.value = Math.round(el.getBoundingClientRect().height)
    if (!paused.value && !away.value && !autoScrolling) {
      el.scrollTop = el.scrollHeight
    }
  })
  boxObserver.observe(el)
  if (inner.value) {
    boxObserver.observe(inner.value)
  }
}

// ---- 全屏查看：用固定定位盖住整个窗口（iOS Safari 不支持元素全屏 API），并锁住下方页面的滚动 ----
const { nextZIndex } = useZIndex()
const fullZ = ref(0)
// 全屏时工具栏里的级别、来源等下拉框弹出层挂在 body 下，同样放行其内部滚动，否则长列表滚不动
const lockScroll = useScrollLock(['.log-viewer.full', '.el-select__popper', '.el-picker__popper', '.el-dropdown__popper', '.el-popper', '.log-detail'])
function toggleFull() {
  setFull(!full.value)
}
function setFull(on: boolean) {
  if (on === full.value) {
    return
  }
  if (on) {
    fullZ.value = nextZIndex()
    window.addEventListener('keydown', onFullKey, true)
  } else {
    window.removeEventListener('keydown', onFullKey, true)
  }
  full.value = on
  lockScroll(on)
}
// onFullKey 全屏时按 Esc 退出。在捕获阶段处理并阻止传播，弹窗里的日志退出全屏时不会连带关闭弹窗；
// 下拉框、日期选择等弹出层或详情、确认框打开时先让 Esc 关闭它们
function onFullKey(e: KeyboardEvent) {
  if (e.key !== 'Escape' || e.isComposing) {
    return
  }
  const popper = Array.from(document.querySelectorAll<HTMLElement>('.el-select__popper, .el-picker__popper, .el-dropdown__popper')).some(
    (el) => el.style.display !== 'none' && el.getAttribute('aria-hidden') !== 'true',
  )
  if (popper || detail.value || clearOpen.value) {
    return
  }
  e.preventDefault()
  e.stopPropagation()
  setFull(false)
}

onMounted(() => {
  window.addEventListener('resize', onWindowResize)
  observeBox()
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', onWindowResize)
  window.removeEventListener('keydown', onFullKey, true)
  if (resizeRaf) {
    cancelAnimationFrame(resizeRaf)
  }
  boxObserver?.disconnect()
  endDrag()
  generation++
  controller.abort()
  if (full.value) {
    lockScroll(false)
  }
})

// 修改过滤条件后稍等片刻再查询，输入关键词时不必每个字都请求一次；与已加载的条件相同时不重复查询。
// 相对时间范围用到 Date.now()，它不是响应式依赖，只有过滤条件本身变化时才会重新计算并触发
let debounce: number | undefined
watch(
  () => currentQuery(),
  () => {
    window.clearTimeout(debounce)
    debounce = window.setTimeout(() => {
      if (currentQuery() !== lastLoadedQuery) {
        reload()
      }
    }, 350)
  },
)
watch(
  () => filters.range,
  (v) => {
    if (v === 'custom' && !filters.custom) {
      // 自定义范围默认最近一小时，便于在此基础上调整
      filters.custom = [new Date(Date.now() - 3600e3), new Date()]
    }
  },
)
onBeforeUnmount(() => window.clearTimeout(debounce))

// 每 2 秒增量拉取，标签页在后台时暂停
const polling = usePolling(poll, 2000)

// 放在 KeepAlive 里（日志页切换模块）时：离开时停止轮询并记下滚动位置，回来时恢复位置、立即补拉一次再继续轮询
let savedScroll: { top: number; atBottom: boolean; away: boolean } | null = null
let mountedOnce = false
onDeactivated(() => {
  polling.stop()
  const el = box.value
  savedScroll = el ? { top: el.scrollTop, atBottom: atBottom(el), away: away.value } : null
  inactive = true
  // 详情、分享与清空确认挂在 body 上，离开时一并关闭，不会盖在另一个模块的日志上
  detail.value = null
  shareOpen.value = false
  clearOpen.value = false
  if (full.value) {
    setFull(false)
  }
})
onActivated(async () => {
  if (!mountedOnce) {
    return
  }
  emit('filters', { ...filters })
  await nextTick()
  const el = box.value
  if (el && savedScroll) {
    away.value = savedScroll.away
    if (savedScroll.atBottom && !savedScroll.away) {
      el.scrollTop = el.scrollHeight
    } else {
      el.scrollTop = savedScroll.top
    }
  }
  // 等布局稳定后再恢复对滚动与尺寸变化的处理
  await new Promise((r) => requestAnimationFrame(() => r(null)))
  inactive = false
  void poll()
  polling.start()
})

onMounted(async () => {
  void loadSources()
  if (canDebug.value) {
    void loadDebug()
  }
  lastLoadedQuery = currentQuery()
  // 首次拉取完成后再开始轮询，避免首屏请求较慢时重复拉取
  await poll()
  polling.start()
  mountedOnce = true
})

defineExpose({ reload, filters })
</script>

<style scoped>
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3) var(--g-space-5);
  align-items: center;
  margin-bottom: var(--g-space-4);
}
.advanced {
  padding: var(--g-space-3) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
}
.f-level {
  width: 110px;
}
.f-source {
  width: 150px;
}
.f-q {
  width: 240px;
}
.f-site {
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.f-ip {
  width: 300px;
}
.f-host {
  width: 180px;
}
.f-status {
  width: 130px;
}
.f-range {
  width: 130px;
}
.f-custom {
  max-width: 360px;
}
.tip {
  cursor: help;
}
.count {
  margin-left: var(--g-space-1);
  font-weight: 600;
}
.hint {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
/* 实时状态、从现在看、更多与全屏靠右排列 */
.actions {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  margin-left: auto;
}
.actions .el-button + .el-button {
  margin-left: 0;
}
.live {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  height: 24px;
  padding: 0 var(--g-space-3);
  border: 1px solid var(--el-border-color);
  border-radius: var(--g-radius-pill);
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: var(--g-fs-xs);
  cursor: pointer;
  white-space: nowrap;
}
.live::before {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--el-color-success);
}
.live.browsing::before,
.live.loading::before {
  background: var(--el-color-info);
}
.live.paused::before,
.live.history::before {
  background: var(--el-color-warning);
}
.live.error {
  color: var(--g-text-danger);
  border-color: var(--el-color-danger-light-5);
}
.live.error::before {
  background: var(--el-color-danger);
}
.live:hover,
.live:focus-visible {
  border-color: var(--el-color-primary-light-5);
  outline: none;
}
.quick-status {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-3);
}
.qs {
  height: 24px;
  padding: 0 var(--g-space-3);
  border: 1px solid var(--el-border-color);
  border-radius: var(--g-radius-pill);
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: var(--g-fs-xs);
  cursor: pointer;
}
.qs.active {
  border-color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
  font-weight: 600;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-3);
}
.drawer-fields {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-4);
}
.d-field {
  width: 100%;
}
.drawer-foot {
  display: flex;
  justify-content: flex-end;
  gap: var(--g-space-3);
  padding-bottom: env(safe-area-inset-bottom);
}
.bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-1) var(--g-space-3);
  margin-bottom: var(--g-space-3);
  padding: var(--g-space-2) var(--g-space-4);
  border-radius: var(--g-radius-sm);
  font-size: var(--g-fs-sm);
  background: var(--el-fill-color-light);
}
.bar.boundary {
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
}
.bar.failing {
  background: var(--el-color-danger-light-9);
  color: var(--g-text-danger);
}
.warn-text {
  color: var(--g-text-warning);
}
.error-tip {
  color: var(--el-color-danger);
  font-size: var(--g-fs-sm);
  margin-bottom: var(--g-space-3);
}
.box {
  height: 300px;
  overflow: auto;
  background: var(--el-fill-color-lighter);
  border-radius: var(--g-radius-sm);
  border: 1px solid var(--g-border);
  padding: var(--g-space-3) var(--g-space-4);
  font-size: var(--g-fs-sm);
  line-height: 1.6;
}
.more {
  text-align: center;
  margin-bottom: var(--g-space-1);
}
.empty {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-2);
  color: var(--el-text-color-secondary);
}
/* 日志区与“回到最新”按钮的定位容器 */
.box-wrap {
  position: relative;
}
.jump {
  position: absolute;
  right: 14px;
  bottom: 12px;
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  padding: var(--g-space-1) var(--g-space-4);
  border: 1px solid var(--el-color-primary-light-5);
  border-radius: var(--g-radius-pill);
  background: var(--el-bg-color-overlay);
  color: var(--g-text-primary);
  font-size: var(--g-fs-sm);
  line-height: 1.4;
  box-shadow: var(--el-box-shadow-light);
  cursor: pointer;
}
.jump:hover {
  background: var(--el-color-primary-light-9);
}
/* 拖动条：上下留出触摸区域，中间一条短横线作提示；拖动时页面不选中文字 */
.resizer {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 12px;
  margin-top: var(--g-space-0);
  cursor: ns-resize;
  touch-action: none;
  user-select: none;
  -webkit-user-select: none;
  border-radius: var(--g-radius-xs);
  outline: none;
}
.grip {
  width: 44px;
  height: 4px;
  border-radius: 2px;
  background: var(--el-border-color);
  transition: background-color 0.15s;
}
.resizer:hover .grip,
.resizer:focus-visible .grip,
.resizer.dragging .grip {
  background: var(--el-color-primary);
}
.resizer:focus-visible {
  box-shadow: 0 0 0 2px var(--el-color-primary-light-7);
}
.actions .full-btn {
  padding-left: var(--g-space-2);
  padding-right: var(--g-space-2);
}
/* 撑满父容器：工具栏高度随筛选条件换行变化，日志区自动占据剩余空间，页面本身不再滚动 */
.log-viewer.fill,
.log-viewer.full {
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.log-viewer.fill {
  height: 100%;
}
.log-viewer.fill .box-wrap,
.log-viewer.full .box-wrap {
  flex: 1 1 auto;
  display: flex;
  flex-direction: column;
  min-height: 160px;
}
.log-viewer.fill .box,
.log-viewer.full .box {
  flex: 1 1 auto;
  height: auto;
  min-height: 0;
}
/* 全屏：固定定位盖住整个视口，z-index 由脚本按 Element Plus 的层级给出；
   工具栏过高（窄屏筛选项折成多行）时整体可滚动，日志区至少保留半屏 */
.log-viewer.full {
  position: fixed;
  inset: 0;
  height: 100dvh;
  padding: calc(12px + env(safe-area-inset-top)) 16px calc(12px + env(safe-area-inset-bottom));
  overflow: auto;
  overscroll-behavior: contain;
  background: var(--el-bg-color);
}
.log-viewer.full .box-wrap {
  min-height: 50dvh;
}
@media (max-width: 767.98px) {
  .box {
    height: 240px;
    padding: var(--g-space-2) var(--g-space-3);
    font-size: var(--g-fs-xs);
  }
  /* 触摸设备上拖动条加高，便于手指按住 */
  .resizer {
    height: 20px;
  }
  .grip {
    width: 56px;
    height: 5px;
  }
  .log-viewer.full {
    padding: calc(8px + env(safe-area-inset-top)) 10px calc(8px + env(safe-area-inset-bottom));
  }
  .toolbar {
    gap: var(--g-space-2);
  }
  /* 手机：关键词占满剩余宽度，按钮只显示图标 */
  .f-q {
    flex: 1 1 9em;
    width: auto;
    min-width: 0;
  }
  .f-source,
  .f-ip,
  .f-host,
  .f-custom {
    width: 100%;
    max-width: none;
  }
  .btn-label,
  .live-text {
    display: none;
  }
  .actions {
    margin-left: 0;
  }
  .qs {
    height: 32px;
    padding: 0 var(--g-space-4);
  }
  .live {
    height: 40px;
    padding: 0 var(--g-space-3);
  }
  /* 手机工具栏的输入框与按钮至少 40px 高，便于手指点按 */
  .toolbar :deep(.el-input__wrapper),
  .toolbar :deep(.el-button) {
    min-height: 40px;
  }
}
</style>

<style>
/* 「更多」菜单：没有勾选图标的选项与有图标的选项文字对齐 */
.log-more-menu .el-dropdown-menu__item.no-icon {
  padding-left: calc(var(--g-space-5) + 14px + var(--g-space-1));
}
.log-more-menu .el-dropdown-menu__item.more-danger {
  color: var(--el-color-danger);
}
</style>
