<template>
  <!-- 导航面板：面板库的管理页面。Web 服务中类型为“导航面板”的站点引用这里的面板，在站点根路径输出汇总页面 -->
  <div class="panels-page">
    <PageHeader :title="t('panels.title')" doc="modules/web#nav-panel" :desc="t('panels.desc')" :icon="LayoutGrid">
      <template v-if="!notFound && panels.length">
        <CompactToggle v-model="compact" />
        <ListTools :gl="gl" :placeholder="t('panels.searchPlaceholder')" />
      </template>
      <el-button :icon="RefreshCw" :loading="loading" @click="load">{{ t('common.refresh') }}</el-button>
      <!-- 不常用的 Sun-Panel 导入收进页头「更多」，窄屏下页头保持一行 -->
      <MoreActions v-if="!isReadonly && !notFound" header :items="headerMore" />
      <el-button v-if="!isReadonly && !notFound" type="primary" :icon="Plus" data-test="panel-add" @click="openEditor()">{{ t('panels.add') }}</el-button>
    </PageHeader>

    <!-- 轮询或刷新失败但已有数据时保留数据，只显示一行提示 -->
    <LoadError v-if="!moduleOff && !unsupported && loadError && panels.length" bar :error="loadError" class="panels-load-error" @retry="load" />
    <el-alert v-if="moduleOff" type="warning" :closable="false" show-icon :title="t('panels.moduleDisabled')" class="unsupported" data-test="panels-module-off" />
    <el-alert v-else-if="unsupported" type="error" :closable="false" show-icon :title="t('panels.unsupported')" class="unsupported" data-test="panels-unsupported" />
    <div v-else-if="!loading && loadError && !panels.length" class="g-card empty-card">
      <LoadError :error="loadError" @retry="load" />
    </div>
    <!-- 首次加载显示卡片骨架，刷新时保留已有列表 -->
    <ListSkeleton v-else-if="loading && !panels.length" grid :rows="2" />
    <div v-else-if="!panels.length" class="g-card empty-card">
      <EmptyState :icon="LayoutGrid" :title="t('panels.empty')" :description="t('panels.emptyHelp')">
        <template v-if="!isReadonly" #actions>
          <el-button type="primary" :icon="Plus" @click="openEditor()">{{ t('panels.add') }}</el-button>
          <el-button :icon="Import" data-test="sp-open-empty" @click="openSunPanel('new')">{{ t('sunpanelImport.button') }}</el-button>
        </template>
      </EmptyState>
    </div>

    <!-- 面板列表：可分组、搜索；「排序与批量」中可拖动排序、批量移到分组、批量启停与删除（被站点引用的面板不能删除） -->
    <GroupedList v-else :gl="gl" :error="loadError" @retry="load" :compact="compact" grid :empty-text="t('panels.empty')">
      <template #item="{ it, item: p, sorting, bind }">
        <!-- 点卡片空白处或聚焦后按 Enter/空格直接打开编辑（#202，只读账号为查看）；开关、链接与按钮保持各自的作用，排序模式下不打开 -->
        <EntityCard
          v-bind="bind"
          :off="!p.enable"
          :compact="compact || sorting"
          :clickable="!sorting"
          :click-label="`${isReadonly ? t('viewState.view') : t('common.edit')} ${p.name}`"
          data-test="panel-card"
          @open="openEditor(p)"
        >
          <template #lead>
            <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
            <PanelIcon v-else-if="p.icon" :icon="p.icon" :name="p.title || p.name" :size="36" />
            <span v-else class="grid-icon"><LayoutGrid :size="18" /></span>
          </template>
          <template #title>{{ p.name }}</template>
          <template v-if="p.title || p.subtitle" #sub>{{ [p.title, p.subtitle].filter(Boolean).join(' · ') }}</template>
          <template #status>
            <el-switch v-if="!isReadonly" :model-value="p.enable" :aria-label="t('common.toggleItem', { name: p.name || '-' })" size="small" :loading="toggling[p.key ?? '']" @change="(v: string | number | boolean) => toggle(p, !!v)" />
            <StatusBadge v-else :type="p.enable ? 'running' : 'off'" :text="p.enable ? t('common.enabled') : t('common.disabled')" />
          </template>
          <Field :label="t('panels.links')">
            {{ t('panels.linkCount', { n: visibleCount(p), groups: groupLinks(p.links ?? []).length }) }}
            <span v-if="hiddenCount(p)" class="muted">{{ t('panels.hiddenCount', { n: hiddenCount(p) }) }}</span>
          </Field>
          <Field :label="t('panels.usedBy')">
            <template v-if="usage(p).length">
              <div v-for="u in usage(p)" :key="u.label" class="usage">
                <UrlLink v-if="u.url" :href="u.url" />
                <span v-else>{{ u.label }}</span>
                <span v-if="u.url" class="muted usage-label">{{ u.label }}</span>
              </div>
            </template>
            <span v-else class="muted">{{ t('panels.unused') }}</span>
          </Field>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <template v-else #actions>
            <template v-if="!isReadonly">
              <el-button text size="small" :icon="Pencil" @click="openEditor(p)">{{ t('common.edit') }}</el-button>
              <el-button text size="small" :icon="CopyPlus" @click="openEditor(p, true)">{{ t('common.duplicate') }}</el-button>
              <el-popconfirm :title="t('panels.confirmDelete')" @confirm="remove(p)">
                <template #reference>
                  <el-button text size="small" type="danger" :icon="Trash2" :disabled="!!p.usedBy?.length" :title="p.usedBy?.length ? t('panels.deleteUsed') : ''">{{ t('common.delete') }}</el-button>
                </template>
              </el-popconfirm>
            </template>
            <el-button v-else text size="small" :icon="Eye" @click="openEditor(p)">{{ t('panels.view') }}</el-button>
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <!-- 编辑面板 -->
    <el-dialog
      v-model="editorVisible"
      :title="editingKey ? t('panels.edit') : t('panels.add')"
      width="960px"
      top="5vh"
      :fullscreen="isMobile"
      :close-on-click-modal="false"
      class="panel-dialog"
      data-test="panel-dialog"
    >
      <CopyHint :from="copyFrom" />
      <el-tabs v-model="tab">
        <el-tab-pane :label="t('panels.tabLinks', { n: editing.links.length })" name="links">
          <div class="links-toolbar">
            <el-button v-if="!isReadonly" type="primary" :icon="Plus" data-test="link-add" @click="openLink(-1)">{{ t('panels.addLink') }}</el-button>
            <el-button v-if="!isReadonly" :icon="Import" data-test="link-import" @click="openImport">{{ t('panels.importSites') }}</el-button>
            <el-button v-if="!isReadonly" :icon="FileInput" data-test="link-sp" @click="openSunPanel('append')">{{ t('sunpanelImport.button') }}</el-button>
            <el-button v-if="!isReadonly && editing.links.length > 1" :type="selecting ? 'primary' : 'default'" :icon="ListChecks" data-test="link-select" @click="toggleSelecting">
              {{ selecting ? t('panels.selectDone') : t('panels.multiSelect') }}
            </el-button>
            <span class="muted count">{{ editing.links.length }} / {{ MAX_LINKS }}</span>
          </div>
          <!-- 多选：勾选的链接（可跨分组）可一起拖动、移到分组或删除 -->
          <div v-if="selecting" class="select-bar" data-test="link-select-bar">
            <div class="select-hint">{{ t('panels.selectHint') }}</div>
            <div class="select-ops">
              <span class="select-count" data-test="link-selected-count">{{ t('groupSort.selectedCount', { count: selectedIds.size }) }}</span>
              <el-button link type="primary" :disabled="selectedIds.size === editing.links.length" data-test="link-select-all" @click="selectAllLinks">{{ t('groupSort.selectAll') }}</el-button>
              <el-button link :disabled="!selectedIds.size" @click="selectedIds = new Set()">{{ t('groupSort.clearSelection') }}</el-button>
              <div class="select-group">
                <el-autocomplete
                  v-model="moveTarget"
                  size="small"
                  clearable
                  class="select-group-input"
                  :maxlength="MAX_GROUP_LEN"
                  :fetch-suggestions="(q: string, cb: (v: { value: string }[]) => void) => cb(groupSuggestions(groupNames, q))"
                  :placeholder="t('groupSort.targetPlaceholder')"
                  data-test="link-move-target"
                  @keyup.enter="moveSelectedToGroup"
                />
                <el-button size="small" type="primary" :icon="FolderInput" :disabled="!selectedIds.size" data-test="link-move-group" @click="moveSelectedToGroup">
                  {{ moveTarget.trim() ? t('groupSort.moveToGroup') : t('groupSort.removeFromGroup') }}
                </el-button>
                <el-button size="small" type="danger" plain :icon="Trash2" :disabled="!selectedIds.size" data-test="link-delete-selected" @click="removeSelected">{{ t('panels.deleteSelected') }}</el-button>
              </div>
            </div>
          </div>
          <div v-if="!editing.links.length" class="links-empty">{{ t('panels.noLinks') }}</div>
          <div ref="linksRoot" class="links-list" :class="{ 'is-dragging': linkDrag.dragIds.value.length }">
            <div v-for="(g, gi) in linkGroups" :key="g.name" class="link-group" data-test="link-group">
              <div class="group-head" :class="linkDrag.dropClass(groupDropId(g.name))" :data-drop-id="groupDropId(g.name)" data-drop-kind="group">
                <el-checkbox
                  v-if="selecting"
                  :model-value="groupChecked(g.items) === 'all'"
                  :indeterminate="groupChecked(g.items) === 'some'"
                  :aria-label="t('panels.selectGroup', { name: g.name || t('panels.ungrouped') })"
                  data-test="group-check"
                  @change="(v: string | number | boolean) => setLinksSelected(g.items, !!v)"
                />
                <FolderClosed :size="14" />
                <span class="group-name">{{ g.name || t('panels.ungrouped') }}</span>
                <span class="group-count">{{ g.items.length }}</span>
                <el-tag v-if="isAuthGroup(g.name)" size="small" type="warning" data-test="group-auth-tag" :title="t('panels.authOnlyTag')"><Lock :size="11" /><span class="group-tag-text"> {{ t('panels.authOnlyTag') }}</span></el-tag>
                <span class="flex1" />
                <el-button
                  v-if="!isReadonly && g.name"
                  text
                  size="small"
                  :icon="Pencil"
                  :aria-label="t('groupSort.rename')"
                  :title="t('groupSort.rename')"
                  data-test="group-rename"
                  @click="renameGroup(g.name)"
                />
                <!-- 分组可见性：设为登录后可见后，分组中的链接（包括之后加入的）都只对已登录访客显示 -->
                <el-button
                  v-if="!isReadonly"
                  text
                  size="small"
                  :type="isAuthGroup(g.name) ? 'warning' : undefined"
                  :icon="isAuthGroup(g.name) ? Lock : LockOpen"
                  :aria-pressed="isAuthGroup(g.name)"
                  :aria-label="isAuthGroup(g.name) ? t('panels.groupAuthOff') : t('panels.groupAuthOn')"
                  :title="isAuthGroup(g.name) ? t('panels.groupAuthOff') : t('panels.groupAuthOn')"
                  data-test="group-auth"
                  @click="toggleAuthGroup(g.name)"
                />
                <template v-if="!isReadonly && linkGroups.length > 1">
                  <el-button text size="small" :icon="ArrowUp" :disabled="gi === 0" :aria-label="t('panels.moveUp')" :title="t('panels.groupUp')" @click="shiftGroup(g.name, -1)" />
                  <el-button text size="small" :icon="ArrowDown" :disabled="gi === linkGroups.length - 1" :aria-label="t('panels.moveDown')" :title="t('panels.groupDown')" @click="shiftGroup(g.name, 1)" />
                </template>
              </div>
              <div
                v-for="(i, pos) in g.items"
                :key="rowKey(i)"
                class="link-row"
                :class="[{ hidden: editing.links[i].hide, selected: selecting && selectedIds.has(rowKey(i)) }, linkDrag.dropClass(rowDropId(i))]"
                :data-drop-id="rowDropId(i)"
                data-test="link-row"
              >
                <el-checkbox
                  v-if="selecting"
                  :model-value="selectedIds.has(rowKey(i))"
                  :aria-label="t('groupSort.selectItem')"
                  data-test="link-check"
                  @change="(v: string | number | boolean) => setLinksSelected([i], !!v)"
                />
                <span
                  v-if="!isReadonly && editing.links.length > 1"
                  class="link-grip"
                  :title="t('panels.dragHandle')"
                  :aria-label="t('panels.dragHandle')"
                  data-test="link-grip"
                  @pointerdown="startLinkDrag($event, i)"
                ><GripVertical :size="16" /></span>
                <PanelIcon :icon="editing.links[i].icon" :name="editing.links[i].name" :color="editing.links[i].color" :size="32" />
                <div class="link-main" @click="!isReadonly && openLink(i)">
                  <div class="link-name">
                    <span class="ellipsis">{{ editing.links[i].name }}</span>
                    <el-tag v-if="editing.links[i].hide" size="small" type="info">{{ t('panels.hiddenTag') }}</el-tag>
                    <el-tag v-if="editing.links[i].mdns" size="small" data-test="mdns-tag">{{ t('panels.mdnsTag') }}</el-tag>
                    <el-tag v-if="editing.links[i].authOnly && !isAuthGroup(editing.links[i].group)" size="small" type="warning" data-test="auth-tag"><Lock :size="11" /> {{ t('panels.authOnlyTag') }}</el-tag>
                    <el-tag v-if="editing.links[i].size" size="small" type="info" data-test="size-tag">{{ sizeLabel(sizeChoice(editing.links[i].size, editing.cardStyle)) }}</el-tag>
                    <el-tag v-if="editing.links[i].sameTab" size="small" type="info">{{ t('panels.sameTabTag') }}</el-tag>
                    <el-tag v-if="editing.links[i].alts?.length" size="small" :title="editing.links[i].alts.map((a) => a.name).join(' / ')">{{ t('panels.altCount', { n: editing.links[i].alts.length }) }}</el-tag>
                  </div>
                  <div class="link-url mono ellipsis" :title="editing.links[i].url">{{ editing.links[i].url }}</div>
                  <div v-if="editing.links[i].lanUrl" class="link-url mono ellipsis lan" :title="editing.links[i].lanUrl">
                    <span class="lan-tag">{{ t('panels.lanShort') }}</span>{{ editing.links[i].lanUrl }}
                  </div>
                </div>
                <div v-if="!isReadonly" class="link-actions">
                  <el-button text size="small" :icon="ArrowUp" :disabled="pos === 0" :aria-label="t('panels.moveUp')" :title="t('panels.moveUp')" @click="shiftLink(i, -1)" />
                  <el-button text size="small" :icon="ArrowDown" :disabled="pos === g.items.length - 1" :aria-label="t('panels.moveDown')" :title="t('panels.moveDown')" @click="shiftLink(i, 1)" />
                  <el-button text size="small" :icon="Pencil" :aria-label="t('common.edit')" :title="t('common.edit')" data-test="link-edit" @click="openLink(i)" />
                  <el-button text size="small" type="danger" :icon="Trash2" :aria-label="t('common.delete')" :title="t('common.delete')" data-test="link-delete" @click="removeLink(i)" />
                </div>
              </div>
            </div>
          </div>
          <!-- 拖动时跟随指针的标签：显示链接名称或一起移动的数量 -->
          <Teleport to="body">
            <div v-if="linkDrag.ghost.show" class="link-drag-ghost" :style="{ left: linkDrag.ghost.x + 'px', top: linkDrag.ghost.y + 'px' }" data-test="link-drag-ghost">{{ linkDrag.ghost.label }}</div>
          </Teleport>
        </el-tab-pane>

        <!-- 搜索：页面搜索框旁的下拉框可选“本站”（过滤本页链接）或这里配置的搜索引擎 -->
        <el-tab-pane :label="t('panels.tabSearch')" name="search" data-test="tab-search">
          <div class="form-help engines-help">{{ t('panels.enginesHelp') }}</div>
          <div class="engine-default">
            <span class="engine-default-label">{{ t('panels.engineDefault') }}</span>
            <el-select v-model="editing.defaultEngine" class="engine-default-select" :disabled="isReadonly" data-test="engine-default">
              <el-option :value="0" :label="t('panels.engineLocal')" />
              <el-option v-for="(e, i) in editing.engines" :key="i" :value="i + 1" :label="e.name || t('panels.engineUnnamed')" />
            </el-select>
          </div>
          <div v-for="(e, i) in editing.engines" :key="i" class="engine-row" data-test="engine-row">
            <el-input v-model="e.name" maxlength="20" class="engine-name" :placeholder="t('panels.engineName')" :disabled="isReadonly" data-test="engine-name" />
            <el-input v-model="e.url" class="mono engine-url" :placeholder="engineUrlExample" :disabled="isReadonly" data-test="engine-url" />
            <el-checkbox v-model="e.authOnly" class="engine-auth" :disabled="isReadonly" data-test="engine-auth-only">{{ t('panels.authOnly') }}</el-checkbox>
            <div v-if="!isReadonly" class="engine-actions">
              <el-button text size="small" :icon="ArrowUp" :disabled="i === 0" :aria-label="t('panels.moveUp')" @click="shiftEngine(i, -1)" />
              <el-button text size="small" :icon="ArrowDown" :disabled="i === editing.engines.length - 1" :aria-label="t('panels.moveDown')" @click="shiftEngine(i, 1)" />
              <el-button text size="small" type="danger" :icon="Trash2" :aria-label="t('common.delete')" data-test="engine-delete" @click="dropEngine(i)" />
            </div>
          </div>
          <div v-if="!editing.engines.length" class="links-empty">{{ t('panels.noEngines') }}</div>
          <div v-if="!isReadonly" class="engine-add">
            <el-button size="small" :icon="Plus" :disabled="editing.engines.length >= MAX_ENGINES" data-test="engine-add" @click="addBlankEngine">{{ t('panels.addEngine') }}</el-button>
            <el-dropdown trigger="click" :disabled="editing.engines.length >= MAX_ENGINES" @command="(n: number) => pickPreset(n)">
              <el-button size="small" data-test="engine-preset">{{ t('panels.enginePreset') }}</el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-for="(pr, pi) in ENGINE_PRESETS" :key="pr.name" :command="pi" :disabled="hasEngine(pr.name)" :data-test="'preset-' + pi">{{ pr.name }}</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <span class="muted count">{{ editing.engines.length }} / {{ MAX_ENGINES }}</span>
          </div>
        </el-tab-pane>

        <!-- 布局：链接样式（卡片或桌面 App 图标）与图标大小、每行数量、间距、内容宽度；数值留空为默认 -->
        <el-tab-pane :label="t('panels.tabLayout')" name="layout" data-test="tab-layout">
          <el-form :model="editing" label-width="130px" :label-position="labelPosition" :disabled="isReadonly">
            <el-form-item :label="t('panels.cardStyle')">
              <div class="style-pick" role="radiogroup" :aria-label="t('panels.cardStyle')">
                <button
                  v-for="o in styleOptions"
                  :key="o.value"
                  type="button"
                  role="radio"
                  class="style-opt"
                  :class="{ on: editing.cardStyle === o.value }"
                  :aria-checked="editing.cardStyle === o.value"
                  :disabled="isReadonly"
                  :data-test="'layout-style-' + (o.value || 'card')"
                  @click="editing.cardStyle = o.value"
                >
                  <span class="style-sketch" :class="o.value || 'card'" aria-hidden="true">
                    <i v-for="n in o.value ? 8 : 4" :key="n"><b /><em /></i>
                  </span>
                  <span class="style-name">{{ o.label }}</span>
                  <span class="style-desc">{{ o.desc }}</span>
                </button>
              </div>
            </el-form-item>
            <el-form-item v-for="f in layoutFields" :key="f.key" :label="f.label">
              <div class="layout-row">
                <el-input-number
                  :model-value="editing[f.key] || undefined"
                  :min="LAYOUT_LIMITS[f.key].min"
                  :max="LAYOUT_LIMITS[f.key].max"
                  :step="LAYOUT_LIMITS[f.key].step"
                  :placeholder="layoutPlaceholder(f.key)"
                  :value-on-clear="null"
                  controls-position="right"
                  class="layout-num"
                  :data-test="'layout-' + f.key"
                  @update:model-value="(v: number | null | undefined) => (editing[f.key] = normalizeLayoutValue(f.key, v))"
                />
                <span v-if="f.unit" class="muted">{{ f.unit }}</span>
              </div>
              <div class="form-help">{{ f.help }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.groupCount')">
              <el-switch v-model="editing.groupCount" data-test="layout-group-count" />
              <div class="form-help">{{ t('panels.groupCountHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.altBadge')">
              <el-switch v-model="editing.altBadge" data-test="layout-alt-badge" />
              <div class="form-help">{{ t('panels.altBadgeHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.altClick')">
              <el-radio-group v-model="editing.altClick" data-test="layout-alt-click">
                <el-radio-button value="">{{ t('panels.altClickChooser') }}</el-radio-button>
                <el-radio-button value="direct">{{ t('panels.altClickDirect') }}</el-radio-button>
              </el-radio-group>
              <div class="form-help">{{ editing.altClick === 'direct' ? t('panels.altClickDirectHelp') : t('panels.altClickChooserHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.appName')">
              <el-switch :model-value="!editing.hideAppName" data-test="layout-app-name" @update:model-value="(v: string | number | boolean) => (editing.hideAppName = !v)" />
              <div class="form-help">{{ t('panels.appNameHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.lockMark')">
              <el-switch :model-value="!editing.hideLock" data-test="layout-lock" @update:model-value="(v: string | number | boolean) => (editing.hideLock = !v)" />
              <div class="form-help">{{ t('panels.lockMarkHelp') }}</div>
            </el-form-item>
            <el-form-item label=" ">
              <el-button :icon="RotateCcw" data-test="layout-reset" @click="resetLayout">{{ t('panels.layoutReset') }}</el-button>
              <div class="form-help">{{ t('panels.layoutHelp') }}</div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane :label="t('panels.tabPage')" name="page">
          <el-form :model="editing" label-width="130px" :label-position="labelPosition" :disabled="isReadonly">
            <el-form-item :label="t('panels.name')" required>
              <el-input v-model="editing.name" maxlength="64" data-test="panel-name" />
              <div class="form-help">{{ t('panels.nameHelp') }}</div>
            </el-form-item>
            <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
            <el-form-item :label="t('panels.pageTitle')">
              <el-input v-model="editing.title" maxlength="100" :placeholder="editing.name" />
            </el-form-item>
            <el-form-item :label="t('panels.subtitle')"><el-input v-model="editing.subtitle" maxlength="200" /></el-form-item>
            <el-form-item :label="t('panels.icon')">
              <PanelIconInput v-model="editing.icon" :name="editing.title || editing.name" />
            </el-form-item>
            <el-form-item :label="t('panels.tabTitle')">
              <el-input v-model="editing.tabTitle" maxlength="100" :placeholder="editing.title || editing.name" data-test="panel-tab-title" />
              <div class="form-help">{{ t('panels.tabTitleHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.favicon')">
              <PanelIconInput v-model="editing.favicon" :name="editing.title || editing.name" />
              <div class="form-help">{{ t('panels.faviconHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.homeIcon')">
              <PanelHomeIconInput v-model="editing.homeIcon" :fallbacks="[editing.icon, editing.favicon]" />
            </el-form-item>
            <el-form-item :label="t('panels.pageDesc')">
              <el-input v-model="editing.description" type="textarea" :rows="2" maxlength="400" data-test="panel-desc" />
              <div class="form-help">{{ t('panels.pageDescHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.footer')">
              <el-switch v-model="editing.hideFooter" :active-text="t('panels.hideFooter')" data-test="panel-hide-footer" />
              <template v-if="!editing.hideFooter">
                <el-input v-model="editing.footer" maxlength="200" class="footer-input" placeholder="Gately" data-test="panel-footer" />
                <el-input v-model="editing.footerUrl" class="mono footer-input" placeholder="https://example.com" data-test="panel-footer-url" />
                <div class="form-help">{{ t('panels.footerHelp') }}</div>
              </template>
            </el-form-item>
            <!-- 皮肤：与管理界面右上角的主题配色相同的色系，访客可在面板页面上自行换肤 -->
            <el-form-item :label="t('components.themePicker.title')">
              <el-select v-model="skinValue" class="skin-select" data-test="panel-skin">
                <el-option-group v-for="g in skinGroups" :key="g.id" :label="t(g.key)">
                  <el-option v-for="f in g.items" :key="f.id" :value="f.id" :label="skinName(f)">
                    <span class="skin-opt">
                      <span class="skin-sw" :style="skinSwatch(f)"><i /></span>
                      <span>{{ skinName(f) }}</span>
                      <span class="skin-desc">{{ t(f.descKey) }}</span>
                    </span>
                  </el-option>
                </el-option-group>
              </el-select>
              <div class="form-help">{{ t('panels.skinHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('components.themePicker.mode')">
              <el-radio-group v-model="editing.theme">
                <el-radio-button value="">{{ t('components.themePicker.modeAuto') }}</el-radio-button>
                <el-radio-button value="light">{{ t('components.themePicker.modeLight') }}</el-radio-button>
                <el-radio-button value="dark">{{ t('components.themePicker.modeDark') }}</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item :label="t('panels.skinSwitch')">
              <el-switch :model-value="!editing.hideSkin" data-test="panel-skin-switch" @update:model-value="(v: string | number | boolean) => (editing.hideSkin = !v)" />
              <div class="form-help">{{ t('panels.skinSwitchHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.langSwitch')">
              <el-switch v-model="editing.showLang" data-test="panel-lang-switch" />
              <div class="form-help">{{ t('panels.langSwitchHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.header')">
              <div class="panel-header-opts">
                <el-checkbox v-model="editing.hideBrand" data-test="panel-hide-brand">{{ t('panels.hideBrand') }}</el-checkbox>
                <el-checkbox v-model="editing.hideGo" data-test="panel-hide-go">{{ t('panels.hideGo') }}</el-checkbox>
                <el-checkbox v-model="editing.foldNet" data-test="panel-fold-net">{{ t('panels.foldNet') }}</el-checkbox>
              </div>
              <div class="form-help">{{ t('panels.headerHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('panels.background')">
              <PanelBackgroundInput v-model="editing.background" @uploaded="onBgUploaded" />
            </el-form-item>
            <template v-if="editing.background">
              <el-form-item :label="t('panels.bgBlur')">
                <el-slider v-model="editing.bgBlur" :min="0" :max="MAX_BG_BLUR" :step="1" show-input :show-input-controls="false" class="bg-dim" data-test="bg-blur" />
              </el-form-item>
              <el-form-item :label="t('panels.bgDim')">
                <el-slider v-model="editing.bgDim" :min="0" :max="MAX_BG_DIM" :step="5" show-input :show-input-controls="false" class="bg-dim" data-test="bg-dim" />
                <div class="form-help">{{ t('panels.bgDimHelp') }}</div>
              </el-form-item>
              <el-form-item :label="t('panels.bgPreview')">
                <PanelBgPreview
                  :background="editing.background"
                  :blur="editing.bgBlur"
                  :dim="editing.bgDim"
                  :skin="editing.skin"
                  :theme="editing.theme"
                  :card-style="editing.cardStyle"
                  :title="editing.title || editing.name"
                  :links="editing.links"
                />
                <div class="form-help">{{ t('panels.bgPreviewHelp') }}</div>
              </el-form-item>
              <el-form-item label=" ">
                <el-button :icon="RotateCcw" data-test="bg-reset" @click="resetBackground">{{ t('panels.bgReset') }}</el-button>
              </el-form-item>
            </template>
            <el-form-item :label="t('panels.lanCidrs')">
              <el-input v-model="lanText" type="textarea" :rows="2" class="mono" placeholder="100.64.0.0/10" />
              <div class="form-help">{{ t('panels.lanCidrsHelp') }}</div>
              <div class="form-help">{{ t('panels.lanDetectNote') }}</div>
            </el-form-item>
            <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
            <el-form-item :label="t('common.remark')"><el-input v-model="editing.remark" /></el-form-item>
          </el-form>
        </el-tab-pane>

        <!-- 预览接口为 POST，只读账号没有权限调用，不显示该页签 -->
        <el-tab-pane v-if="!isReadonly" :label="t('panels.tabPreview')" name="preview">
          <div class="preview-bar">
            <el-radio-group v-model="previewLAN" size="small" @change="renderPreview">
              <el-radio-button :value="false">{{ t('panels.previewWan') }}</el-radio-button>
              <el-radio-button :value="true">{{ t('panels.previewLan') }}</el-radio-button>
            </el-radio-group>
            <el-radio-group v-model="previewDevice" size="small" data-test="preview-device">
              <el-radio-button value="desktop">{{ t('panels.previewDesktop') }}</el-radio-button>
              <el-radio-button value="mobile">{{ t('panels.previewMobile') }}</el-radio-button>
            </el-radio-group>
            <el-button size="small" :icon="RefreshCw" :loading="previewing" @click="renderPreview">{{ t('common.refresh') }}</el-button>
            <span class="form-help preview-help">{{ t('panels.previewHelp') }}</span>
          </div>
          <el-alert v-if="previewError" type="error" :closable="false" show-icon :title="previewError" />
          <!-- 预览页面不含脚本，sandbox 也不允许脚本；允许点开链接（新标签页打开，不带管理界面的地址） -->
          <iframe v-else class="preview-frame" :class="{ mobile: previewDevice === 'mobile' }" sandbox="allow-popups allow-popups-to-escape-sandbox" referrerpolicy="no-referrer" :srcdoc="previewHtml" :title="t('panels.tabPreview')" data-test="panel-preview" />
        </el-tab-pane>
      </el-tabs>
      <template #footer>
        <el-button @click="editorVisible = false">{{ isReadonly ? t('common.close') : t('common.cancel') }}</el-button>
        <el-button v-if="!isReadonly" type="primary" :loading="saving" data-test="panel-save" @click="save">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>

    <!-- 编辑链接 -->
    <el-dialog v-model="linkVisible" :title="linkIndex >= 0 ? t('panels.editLink') : t('panels.addLink')" width="620px" :fullscreen="isMobile" append-to-body data-test="link-dialog">
      <el-form :model="link" label-width="110px" :label-position="labelPosition">
        <el-form-item :label="t('panels.linkName')" required><el-input v-model="link.name" maxlength="64" data-test="link-name" /></el-form-item>
        <GroupInput v-model="link.group" :groups="groupNames" />
        <el-form-item :label="t('panels.url')" required>
          <el-input v-model="link.url" class="mono" placeholder="https://nas.example.com" data-test="link-url" />
        </el-form-item>
        <el-form-item :label="t('panels.lanUrl')">
          <el-input v-model="link.lanUrl" class="mono" placeholder="http://192.168.1.2:5000" data-test="link-lan-url" />
          <div class="form-help">{{ t('panels.lanUrlHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('panels.alts')">
          <div class="alts">
            <div v-for="(a, ai) in link.alts" :key="ai" class="alt-row" data-test="alt-row">
              <el-input v-model="a.name" maxlength="20" class="alt-name" :placeholder="t('panels.altNamePlaceholder')" data-test="alt-name" />
              <el-input v-model="a.url" class="mono alt-url" :placeholder="altUrlExample" data-test="alt-url" />
              <el-button text type="danger" :icon="Trash2" :aria-label="t('common.delete')" @click="link.alts.splice(ai, 1)" />
            </div>
            <el-button :icon="Plus" :disabled="link.alts.length >= MAX_ALTS" data-test="alt-add" @click="link.alts.push({ name: '', url: '' })">{{ t('panels.addAlt') }}</el-button>
            <div class="form-help">{{ t('panels.altsHelp') }}</div>
            <div class="form-help">{{ t('panels.varsHelp') }}</div>
          </div>
        </el-form-item>
        <el-form-item :label="t('panels.description')"><el-input v-model="link.description" maxlength="200" /></el-form-item>
        <el-form-item :label="t('panels.icon')">
          <PanelIconInput :model-value="link.icon" :name="link.name" :color="link.color" :urls="faviconUrls(link)" @update:model-value="setLinkIcon" />
        </el-form-item>
        <el-form-item :label="t('panels.color')" data-test="link-color">
          <el-color-picker v-model="colorModel" :predefine="palette" />
          <span class="form-help inline-help">{{ link.color || t(COLOR_HINT[iconKind(link.icon)]) }}</span>
        </el-form-item>
        <el-form-item :label="t('panels.cardSize')">
          <el-radio-group :model-value="linkSize" data-test="link-size" @update:model-value="(v: string | number | boolean | undefined) => (link.size = sizeValue(v as SizeChoice, editing.cardStyle))">
            <el-radio-button v-for="c in SIZE_CHOICES" :key="c" :value="c" :data-test="'link-size-' + c">{{ sizeLabel(c) }}</el-radio-button>
          </el-radio-group>
          <div class="form-help size-help">{{ sizeHelp }}</div>
          <div v-if="!(linkSize === '1x1' && editing.cardStyle !== 'app')" class="size-opts">
            <el-checkbox :model-value="!link.hideName" data-test="link-show-name" @change="(v: string | number | boolean) => (link.hideName = !v)">{{ t('panels.showName') }}</el-checkbox>
            <el-checkbox v-if="linkSize !== '1x1'" :model-value="!link.hideDesc" data-test="link-show-desc" @change="(v: string | number | boolean) => (link.hideDesc = !v)">{{ t('panels.showDesc') }}</el-checkbox>
          </div>
        </el-form-item>
        <el-form-item :label="t('panels.options')">
          <el-checkbox v-model="link.sameTab">{{ t('panels.sameTab') }}</el-checkbox>
          <el-checkbox v-model="link.hide">{{ t('panels.hide') }}</el-checkbox>
          <!-- 所在分组已设为登录后可见时链接自动跟随，复选框显示为勾选且不可改 -->
          <el-checkbox v-if="isAuthGroup(link.group)" :model-value="true" disabled data-test="link-auth-only">{{ t('panels.authOnly') }}</el-checkbox>
          <el-checkbox v-else v-model="link.authOnly" data-test="link-auth-only">{{ t('panels.authOnly') }}</el-checkbox>
          <div v-if="isAuthGroup(link.group)" class="form-help auth-help" data-test="link-auth-group-help">{{ t('panels.authOnlyByGroup', { name: link.group.trim() || t('panels.ungrouped') }) }}</div>
          <div v-if="link.authOnly || isAuthGroup(link.group)" class="form-help auth-help">{{ t('panels.authOnlyHelp') }}</div>
          <el-checkbox v-model="link.mdns" data-test="link-mdns">{{ t('panels.mdns') }}</el-checkbox>
          <div v-if="link.mdns" class="form-help auth-help" data-test="link-mdns-help">
            {{ link.authOnly || isAuthGroup(link.group) ? t('panels.mdnsAuthOnly') : t('panels.mdnsHelp') }}
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="linkVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" data-test="link-ok" @click="saveLink">{{ t('common.confirm') }}</el-button>
      </template>
    </el-dialog>

    <!-- 从 Web 服务站点添加 -->
    <el-dialog v-model="importVisible" :title="t('panels.importSites')" width="640px" :fullscreen="isMobile" append-to-body data-test="import-dialog">
      <el-input v-model="importQuery" clearable :prefix-icon="Search" :placeholder="t('panels.importSearch')" class="import-search" />
      <div class="import-opts">
        <el-checkbox v-model="importNoPort" data-test="import-no-port">{{ t('panels.importNoPort') }}</el-checkbox>
        <div class="muted import-opts-help">{{ t('panels.importNoPortHelp') }}</div>
      </div>
      <div v-if="!importList.length" class="links-empty">{{ t('panels.importEmpty') }}</div>
      <div class="import-list">
        <label v-for="s in importList" :key="s.id" class="import-row" :class="{ added: existingUrls.has(s.url), sub: !!s.path }" data-test="import-row">
          <el-checkbox :model-value="existingUrls.has(s.url) || importSel.has(s.id)" :disabled="existingUrls.has(s.url)" @change="(v: string | number | boolean) => toggleImport(s.id, !!v)" />
          <div class="import-main">
            <div class="ellipsis">
              <b>{{ s.name }}</b>
              <span v-if="s.source" class="import-tag" data-test="import-tag">{{ s.source === 'location' ? t('web.locations') : t('siteAccess.pathRules') }}</span>
              <span v-if="s.group" class="muted"> · {{ s.group }}</span>
            </div>
            <div class="mono muted ellipsis">{{ s.url }}</div>
          </div>
          <span class="muted import-listener">{{ existingUrls.has(s.url) ? t('panels.importAdded') : s.listener }}</span>
        </label>
      </div>
      <template #footer>
        <el-button @click="importVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :disabled="!importSel.size" data-test="import-ok" @click="doImport">{{ t('panels.importN', { n: importSel.size }) }}</el-button>
      </template>
    </el-dialog>

    <!-- 从 Sun-Panel 导入：新建面板，或并入正在编辑的面板 -->
    <SunPanelImport v-model="spVisible" :mode="spMode" :existing="spMode === 'append' ? editing.links : undefined" @done="onSunPanel" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import EmptyState from '../components/EmptyState.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useI18n } from 'vue-i18n'
import MoreActions, { type MoreItem } from '../components/MoreActions.vue'
import { ArrowDown, ArrowUp, CopyPlus, RotateCcw, Eye, FileInput, FolderClosed, FolderInput, GripVertical, Import, LayoutGrid, ListChecks, Lock, LockOpen, Pencil, Plus, RefreshCw, Search, Trash2 } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import LoadError from '../components/LoadError.vue'
import EntityCard from '../components/EntityCard.vue'
import Field from '../components/Field.vue'
import StatusBadge from '../components/StatusBadge.vue'
import UrlLink from '../components/UrlLink.vue'
import CopyHint from '../components/CopyHint.vue'
import GroupInput from '../components/GroupInput.vue'
import GroupedList from '../components/GroupedList.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import CompactToggle from '../components/CompactToggle.vue'
import { useGroupRename, useGroupedList } from '../composables/useGroupSort'
import { useCompactView } from '../composables/useCompactView'
import PanelIcon from '../components/PanelIcon.vue'
import PanelIconInput from '../components/PanelIconInput.vue'
import PanelHomeIconInput from '../components/PanelHomeIconInput.vue'
import PanelBackgroundInput from '../components/PanelBackgroundInput.vue'
import PanelBgPreview from '../components/PanelBgPreview.vue'
import SunPanelImport from '../components/SunPanelImport.vue'
import { api, ApiError, errorText } from '../api'
import { isReadonly, moduleEnabled } from '../nav'
import { useFormLayout } from '../composables/useIsMobile'
import { usePointerSort } from '../composables/usePointerSort'
import { MAX_GROUP_LEN, groupSuggestions, type DropOver } from '../groupSort'
import { splitLinesOrCommas, useListText } from '../composables/useListText'
import { createItem, uniqueName, type CopySource } from '../copyDraft'
import { forwardedEntry, siteLink, withoutPort, type ForwardSource } from '../siteUrl'
import { DEFAULT_FAMILY, resolveTheme, themeFamilies, type ThemeFamily } from '../themes'
import { loadForwardSources } from '../forwardSources'
import {
  DEFAULT_BG_DIM,
  LAYOUT_LIMITS,
  SIZE_CHOICES,
  faviconUrls,
  sizeChoice,
  sizeValue,
  type SizeChoice,
  layoutDefaults,
  normalizeLayoutValue,
  type LayoutField,
  ENGINE_PRESETS,
  MAX_ALTS,
  MAX_BG_BLUR,
  MAX_BG_DIM,
  MAX_ENGINES,
  MAX_LINKS,
  addEngine,
  emptyLink,
  emptyPanel,
  freeName,
  groupLinks,
  colorForIcon,
  iconKind,
  importPath,
  importableSites,
  insertLink,
  linksFromSites,
  mergeLinks,
  engineUrlProblem,
  moveEngine,
  moveGroup,
  renameLinkGroup,
  moveLink,
  moveLinks,
  removeEngine,
  toPanel,
  withPath,
  type ImportListener,
  type Panel,
  type PanelLink,
  type PanelView,
} from '../panels'

// 监听只取生成访问地址与列出站点需要的字段
interface ListenerLite extends ImportListener {
  tls: boolean
  accessScheme?: string
  accessPort?: number
  sites: (ImportListener['sites'][number] & { panel?: string })[]
  default: { enable: boolean; type: string; panel?: string; locations?: ImportListener['sites'][number]['locations'] }
}

const { t } = useI18n()

// 页头「更多」菜单：从 Sun-Panel 导入为新面板（只读账号整个菜单不显示）
const headerMore = computed<MoreItem[]>(() => [{ key: 'sunpanel', label: t('sunpanelImport.button'), icon: Import, run: () => openSunPanel('new') }])
// 列表最近一次加载失败的原因，空为成功；接口出错时显示错误而不是空状态
const loadError = ref('')

// 皮肤选择：空串表示默认色系，选中默认色系时仍保存为空串，保持旧配置不变
const skinValue = computed<string>({
  get: () => editing.value.skin || DEFAULT_FAMILY,
  set: (v) => {
    editing.value.skin = v === DEFAULT_FAMILY ? '' : v
  },
})
const skinGroups = [
  { id: 'original', key: 'components.themePicker.groupOriginal', items: themeFamilies.filter((f) => f.group === 'original') },
  { id: 'classic', key: 'components.themePicker.groupClassic', items: themeFamilies.filter((f) => f.group === 'classic') },
]
function skinName(f: ThemeFamily): string {
  return f.label ?? t(f.nameKey!)
}
// skinSwatch 为选项前的色块：页面底色上画主色，按面板的亮暗模式取调色板（跟随系统时取亮色）
function skinSwatch(f: ThemeFamily): Record<string, string> {
  const p = resolveTheme(f, editing.value.theme === 'dark')
  return { '--sw-bg': p.page, '--sw-fg': p.primary, '--sw-line': p.border }
}
const { isMobile, labelPosition } = useFormLayout()

const panels = ref<PanelView[]>([])
const listeners = ref<ListenerLite[]>([])
const forwards = ref<ForwardSource[]>([])
const loading = ref(true)
// notFound 为面板接口返回 404：Web 服务模块已关闭（接口不注册）时提示开启模块，
// 模块开启却仍为 404 时才是连接的后端为不含此功能的旧版本
const notFound = ref(false)
const moduleOff = computed(() => notFound.value && !moduleEnabled('webservice'))
const unsupported = computed(() => notFound.value && moduleEnabled('webservice'))
const toggling = reactive<Record<string, boolean>>({})
// 面板列表的视图、搜索、分组与排序；修改分组与顺序只影响管理界面，不影响访客页面
const compact = useCompactView('webpanels.list')
const gl = useGroupedList<PanelView>({
  storageKey: 'webpanels.groups',
  items: () => panels.value,
  base: '/api/webservice/panels',
  reload: load,
  matches: (p, q) => [p.name, p.title, p.subtitle, p.group ?? '', p.remark].join('\n').toLowerCase().includes(q),
})

async function load() {
  loading.value = true
  try {
    panels.value = await api.get<PanelView[]>('/api/webservice/panels')
    notFound.value = false
    try {
      listeners.value = await api.get<ListenerLite[]>('/api/webservice/listeners')
    } catch {
      listeners.value = []
    }
    loadError.value = ''
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) {
      notFound.value = true
      return
    }
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

function visibleCount(p: Panel) {
  return (p.links ?? []).filter((l) => !l.hide).length
}
function hiddenCount(p: Panel) {
  return (p.links ?? []).length - visibleCount(p)
}

// linkFor 按监听的访问协议与端口拼出域名的地址；未手动填写访问端口时，经协议分流或端口转发进入的监听用转发的入口端口
function linkFor(l: ListenerLite, domain: string): string | null {
  const entry = l.accessPort ? null : forwardedEntry(l, domain, forwards.value)
  return siteLink(domain, entry ? { ...l, accessPort: entry.port } : l)?.href ?? null
}

// usage 列出引用面板的站点与可打开的地址；默认站点没有具体域名，只显示名称
function usage(p: PanelView): { label: string; url: string | null }[] {
  const out: { label: string; url: string | null }[] = []
  for (const l of listeners.value) {
    const ln = l.name || `:${l.port}`
    for (const s of l.sites ?? []) {
      if (s.type === 'panel' && s.panel === p.key) {
        const d = (s.domains ?? []).find((x) => linkFor(l, x))
        out.push({ label: `${ln} / ${s.name || (s.domains ?? [])[0] || ''}`, url: d ? linkFor(l, d) : null })
      }
      // 分路径规则中的面板（#237）：地址带上路径
      for (const loc of s.type === 'close' ? [] : (s.locations ?? [])) {
        if (!loc.deny && loc.action === 'panel' && loc.panel === p.key) {
          const d = (s.domains ?? []).find((x) => linkFor(l, x))
          const root = d ? linkFor(l, d) : null
          out.push({ label: `${ln} / ${s.name || (s.domains ?? [])[0] || ''} ${loc.prefix}`, url: root && withPath(root, importPath(loc.prefix) ?? '/') })
        }
      }
    }
    if (l.default?.type === 'panel' && l.default.panel === p.key) {
      out.push({ label: `${ln} / ${t('web.defaultSite')}`, url: null })
    }
    for (const loc of !l.default || l.default.type === 'close' ? [] : (l.default.locations ?? [])) {
      if (!loc.deny && loc.action === 'panel' && loc.panel === p.key) {
        out.push({ label: `${ln} / ${t('web.defaultSite')} ${loc.prefix}`, url: null })
      }
    }
  }
  // 监听列表读取失败时退回接口给出的引用方
  if (!out.length && p.usedBy?.length) {
    return p.usedBy.map((u) => ({ label: u.replace('@default', t('web.defaultSite')), url: null }))
  }
  return out
}

async function toggle(p: PanelView, enable: boolean) {
  const k = p.key ?? ''
  toggling[k] = true
  try {
    await api.put(`/api/webservice/panels/${k}/enable`, { enable })
    p.enable = enable
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    toggling[k] = false
  }
}

async function remove(p: PanelView) {
  try {
    await api.del(`/api/webservice/panels/${p.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// ---- 编辑面板 ----

const editorVisible = ref(false)
const editing = ref<Panel>(emptyPanel())
const editingKey = ref('')
const copyFrom = ref<CopySource | null>(null)
const tab = ref('links')
const saving = ref(false)
const lanText = useListText(() => editing.value.lanCidrs, (v) => (editing.value.lanCidrs = v), { split: splitLinesOrCommas })

// rowIds 为链接行的稳定 id（链接没有 key，移动、删除后用对象身份找回原来的 id，避免整列表重绘）
const rowIds = new WeakMap<PanelLink, number>()
let nextRowId = 1
function rowKey(i: number) {
  const l = editing.value.links[i]
  let id = rowIds.get(l)
  if (id === undefined) {
    id = nextRowId++
    rowIds.set(l, id)
  }
  return id
}

const linkGroups = computed(() => groupLinks(editing.value.links))
const groupNames = computed(() => linkGroups.value.map((g) => g.name).filter(Boolean))

function openEditor(p?: PanelView, copy = false) {
  editing.value = p ? toPanel(JSON.parse(JSON.stringify(p))) : emptyPanel()
  editingKey.value = p && !copy ? (p.key ?? '') : ''
  copyFrom.value = null
  if (p && copy) {
    copyFrom.value = { key: p.key ?? '', name: p.name }
    editing.value.name = uniqueName(p.name, panels.value.map((x) => x.name))
  }
  // 新建时先填写名称，已有面板直接编辑链接
  tab.value = p ? 'links' : 'page'
  selecting.value = false
  selectedIds.value = new Set()
  moveTarget.value = ''
  previewHtml.value = ''
  previewError.value = ''
  editorVisible.value = true
}

async function save() {
  if (!editing.value.name.trim()) {
    tab.value = 'page'
    ElMessage.error(t('panels.nameRequired'))
    return
  }
  if (!checkEngines()) {
    return
  }
  saving.value = true
  try {
    const body = toPanel(editing.value)
    if (editingKey.value) {
      await api.put(`/api/webservice/panels/${editingKey.value}`, body)
    } else {
      await createItem('/api/webservice/panels', body, copyFrom.value)
    }
    editorVisible.value = false
    ElMessage.success(t('common.saved'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

// ---- 搜索引擎 ----

function hasEngine(name: string) {
  return editing.value.engines.some((e) => e.name.trim().toLowerCase() === name.toLowerCase())
}
// 添加第一个搜索引擎时把它设为默认：回车直接用它搜索（默认为本站时回车只过滤本页链接）
function pickPreset(i: number) {
  const first = !editing.value.engines.length
  editing.value.engines = addEngine(editing.value.engines, ENGINE_PRESETS[i])
  if (first && editing.value.engines.length) {
    editing.value.defaultEngine = 1
  }
}
function addBlankEngine() {
  const first = !editing.value.engines.length
  editing.value.engines.push({ name: '', url: '', authOnly: false })
  if (first) {
    editing.value.defaultEngine = 1
  }
}
function dropEngine(i: number) {
  const r = removeEngine(editing.value.engines, editing.value.defaultEngine, i)
  editing.value.engines = r.engines
  editing.value.defaultEngine = r.def
}
function shiftEngine(i: number, delta: -1 | 1) {
  const r = moveEngine(editing.value.engines, editing.value.defaultEngine, i, delta)
  editing.value.engines = r.engines
  editing.value.defaultEngine = r.def
}
// 选好背景图后遮罩还是 0 时给一个默认值，文字在大多数图片上仍清晰
// 链接样式的选项与布局输入框；占位文字显示当前样式下的默认值
const styleOptions = computed(() => [
  { value: '' as const, label: t('panels.styleCard'), desc: t('panels.styleCardDesc') },
  { value: 'app' as const, label: t('panels.styleApp'), desc: t('panels.styleAppDesc') },
])
const layoutFields = computed<{ key: LayoutField; label: string; help: string; unit: string }[]>(() => [
  { key: 'iconSize', label: t('panels.iconSize'), help: t('panels.iconSizeHelp'), unit: 'px' },
  { key: 'columns', label: t('panels.columns'), help: t('panels.columnsHelp'), unit: '' },
  { key: 'mobileColumns', label: t('panels.mobileColumns'), help: t('panels.mobileColumnsHelp'), unit: '' },
  { key: 'gap', label: t('panels.gap'), help: t('panels.gapHelp'), unit: 'px' },
  { key: 'maxWidth', label: t('panels.maxWidth'), help: t('panels.maxWidthHelp'), unit: 'px' },
])
function layoutPlaceholder(key: LayoutField): string {
  const d = layoutDefaults(editing.value.cardStyle)[key]
  return d ? t('panels.layoutDefault', { n: d }) : t('panels.layoutAuto')
}
function resetLayout() {
  Object.assign(editing.value, { cardStyle: '', iconSize: 0, columns: 0, mobileColumns: 0, gap: 0, maxWidth: 0, groupCount: false, altBadge: false, altClick: '', hideAppName: false, hideLock: false })
}
// sizeLabel 把尺寸写成 1×2 的形式（行×列）
function sizeLabel(c: SizeChoice): string {
  return c.replace('x', '×')
}

function resetBackground() {
  editing.value.background = ''
  editing.value.bgDim = 0
  editing.value.bgBlur = 0
}
function onBgUploaded() {
  if (!editing.value.bgDim) {
    editing.value.bgDim = DEFAULT_BG_DIM
  }
}

// checkEngines 保存前的快速检查：名称必填、地址含 {q}；完整规则由后端校验
function checkEngines(): boolean {
  for (const e of editing.value.engines) {
    e.name = e.name.trim()
    e.url = e.url.trim()
    const bad = !e.name ? 'name' : engineUrlProblem(e.url)
    if (bad) {
      tab.value = 'search'
      ElMessage.error(bad === 'name' ? t('panels.engineNameRequired') : bad === 'q' ? t('panels.engineNeedQ') : t('panels.engineUrlInvalid'))
      return false
    }
  }
  return true
}

// ---- 拖动排序与多选 ----
// 行的放置 id：链接为 l<行 id>，分组标题为 g:<分组名>（分组名可为任意文字，前缀不同不会与链接冲突）
function rowDropId(i: number) {
  return `l${rowKey(i)}`
}
function groupDropId(name: string) {
  return `g:${name}`
}
// indexOfRow 由行 id 找回链接当前的下标，找不到（已删除）时为 -1
function indexOfRow(id: number) {
  return editing.value.links.findIndex((l) => rowIds.get(l) === id)
}

const linksRoot = ref<HTMLElement | null>(null)
const selecting = ref(false)
// selectedIds 为选中链接的行 id；行 id 跟随链接对象，移动与改分组后仍保持选中
const selectedIds = ref(new Set<number>())
const moveTarget = ref('')

function toggleSelecting() {
  selecting.value = !selecting.value
  selectedIds.value = new Set()
  moveTarget.value = ''
}
function setLinksSelected(indices: number[], v: boolean) {
  const next = new Set(selectedIds.value)
  for (const i of indices) {
    if (v) {
      next.add(rowKey(i))
    } else {
      next.delete(rowKey(i))
    }
  }
  selectedIds.value = next
}
function selectAllLinks() {
  setLinksSelected(editing.value.links.map((_, i) => i), true)
}
// groupChecked 返回分组的勾选状态：全部、部分或没有选中
function groupChecked(indices: number[]): 'all' | 'some' | 'none' {
  const n = indices.filter((i) => selectedIds.value.has(rowKey(i))).length
  return n === 0 ? 'none' : n === indices.length ? 'all' : 'some'
}
// selectedIndices 为选中链接的下标，按显示顺序（分组顺序）排列
function selectedIndices() {
  return linkGroups.value.flatMap((g) => g.items).filter((i) => selectedIds.value.has(rowKey(i)))
}

function moveSelectedToGroup() {
  const picked = selectedIndices()
  const name = moveTarget.value.trim()
  if (!picked.length) {
    return
  }
  if ([...name].length > MAX_GROUP_LEN) {
    ElMessage.error(t('groupSort.nameTooLong', { max: MAX_GROUP_LEN }))
    return
  }
  const next = moveLinks(editing.value.links, picked, { group: name })
  if (next) {
    editing.value.links = next
  }
}

async function removeSelected() {
  const picked = new Set(selectedIndices())
  if (!picked.size) {
    return
  }
  try {
    await ElMessageBox.confirm(t('panels.confirmDeleteSelected', { n: picked.size }), { type: 'warning', confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel') })
  } catch {
    return
  }
  editing.value.links = editing.value.links.filter((_, j) => !picked.has(j))
  selectedIds.value = new Set()
}

// onLinkDrop 把拖动的链接放到目标位置：放在分组标题上移到该分组末尾，放在链接上插到它之前或之后（并改为它的分组）
function onLinkDrop(ids: string[], over: DropOver) {
  const picked = ids.map((id) => indexOfRow(Number(id.slice(1)))).filter((i) => i >= 0)
  let next: PanelLink[] | null = null
  if (over.id.startsWith('g:')) {
    next = moveLinks(editing.value.links, picked, { group: over.id.slice(2) })
  } else {
    const j = indexOfRow(Number(over.id.slice(1)))
    if (j < 0) {
      return
    }
    const group = editing.value.links[j].group
    next = moveLinks(editing.value.links, picked, over.after ? { group, after: j } : { group, before: j })
  }
  if (next) {
    editing.value.links = next
  }
}
const linkDrag = usePointerSort({ root: linksRoot, onDrop: onLinkDrop })

// startLinkDrag 从把手开始拖动：多选模式下拖动选中的链接时，所有选中的链接一起移动
function startLinkDrag(e: PointerEvent, i: number) {
  const id = rowKey(i)
  const group = selecting.value && selectedIds.value.has(id) ? selectedIndices() : [i]
  const label = group.length > 1 ? t('panels.dragCount', { n: group.length }) : editing.value.links[i].name
  linkDrag.start(
    e,
    group.map((k) => rowDropId(k)),
    label,
  )
}

function shiftLink(i: number, delta: -1 | 1) {
  editing.value.links = moveLink(editing.value.links, i, delta)
}
function shiftGroup(name: string, delta: -1 | 1) {
  editing.value.links = moveGroup(editing.value.links, name, delta)
}

// renameGroup 重命名链接分组：组内链接一起改名，与已有分组同名时确认后合并，登录后可见设置随之迁移
const askGroupName = useGroupRename()
async function renameGroup(name: string) {
  const to = await askGroupName(name, linkGroups.value.map((g) => g.name).filter((n) => n !== name))
  if (to === null) {
    return
  }
  const r = renameLinkGroup(editing.value.links, editing.value.authGroups, name, to)
  if (r) {
    editing.value.links = r.links
    editing.value.authGroups = r.authGroups
  }
}

// isAuthGroup 判断链接分组是否设为登录后可见（分组名按去掉首尾空白比较，与服务端一致）
function isAuthGroup(name: string) {
  return editing.value.authGroups.includes(name.trim())
}
// toggleAuthGroup 切换分组可见性；分组改名或清空后留下的旧名称由服务端保存时去掉
function toggleAuthGroup(name: string) {
  const g = name.trim()
  const list = editing.value.authGroups
  editing.value.authGroups = list.includes(g) ? list.filter((x) => x !== g) : [...list, g]
}

async function removeLink(i: number) {
  const l = editing.value.links[i]
  try {
    await ElMessageBox.confirm(t('panels.confirmDeleteLink', { name: l.name }), { type: 'warning', confirmButtonText: t('common.delete'), cancelButtonText: t('common.cancel') })
  } catch {
    return
  }
  if (selectedIds.value.has(rowKey(i))) {
    const next = new Set(selectedIds.value)
    next.delete(rowKey(i))
    selectedIds.value = next
  }
  editing.value.links = editing.value.links.filter((_, j) => j !== i)
}

// ---- 编辑链接 ----

const linkVisible = ref(false)
// altUrlExample 为其他访问方式地址的示例（写在模板属性里时方括号会干扰模板解析）
const altUrlExample = 'https://[2001:db8::2]:8443'
// engineUrlExample 为搜索地址的示例（花括号写在模板属性里会干扰模板解析）
const engineUrlExample = 'https://www.google.com/search?q={q}'
const link = ref<PanelLink>(emptyLink())
// linkSize 为编辑中的链接在面板当前样式下的尺寸
const linkSize = computed(() => sizeChoice(link.value.size, editing.value.cardStyle))
// sizeHelp 说明所选尺寸在面板当前样式下的显示方式
const sizeHelp = computed(() => {
  const app = editing.value.cardStyle === 'app'
  switch (linkSize.value) {
    case '1x1':
      return app ? t('panels.sizeHelp1x1App') : t('panels.sizeHelp1x1')
    case '1x2':
      return app ? t('panels.sizeHelp1x2App') : t('panels.sizeHelp1x2')
    default:
      return app ? t('panels.sizeHelp2x2App') : t('panels.sizeHelp2x2')
  }
})
const linkIndex = ref(-1)
const palette = ['#0e7c66', '#2563eb', '#7c3aed', '#db2777', '#ea580c', '#b45309', '#15803d', '#0e7490', '#4f46e5', '#dc2626']
// 没有设置颜色时的说明，随图标类型不同
const COLOR_HINT = { none: 'panels.colorAuto', text: 'panels.colorAuto', builtin: 'panels.colorBuiltin', image: 'panels.colorImage' } as const
function setLinkIcon(icon: string) {
  link.value.color = colorForIcon(link.value.icon, icon, link.value.color)
  link.value.icon = icon
}
// el-color-picker 清空时给 null，这里换成空字符串（使用默认底色）
const colorModel = computed<string | null>({
  get: () => link.value.color || null,
  set: (v) => {
    link.value.color = (v ?? '').toLowerCase()
  },
})

function openLink(i: number) {
  if (i < 0 && editing.value.links.length >= MAX_LINKS) {
    ElMessage.error(t('panels.tooManyLinks', { n: MAX_LINKS }))
    return
  }
  linkIndex.value = i
  // 新链接默认放进最后一个分组
  const lastGroup = linkGroups.value.at(-1)?.name ?? ''
  link.value = i >= 0 ? { ...editing.value.links[i], alts: (editing.value.links[i].alts ?? []).map((a) => ({ ...a })) } : emptyLink(lastGroup)
  linkVisible.value = true
}

// looksLikeUrl 粗略检查地址带协议，具体规则（允许的协议、变量）由后端在保存时校验
function looksLikeUrl(v: string) {
  return /^[a-z][a-z0-9+.-]*:/i.test(v.trim())
}

function saveLink() {
  const l = link.value
  l.name = l.name.trim()
  l.url = l.url.trim()
  l.lanUrl = l.lanUrl.trim()
  l.group = l.group.trim()
  if (!l.name) {
    ElMessage.error(t('panels.linkNameRequired'))
    return
  }
  // 其他访问方式：去掉名称与地址都空的行，其余必须两项都填
  l.alts = l.alts.map((a) => ({ name: a.name.trim(), url: a.url.trim() })).filter((a) => a.name || a.url)
  if (l.alts.some((a) => !a.name)) {
    ElMessage.error(t('panels.altNameRequired'))
    return
  }
  if (!looksLikeUrl(l.url) || (l.lanUrl && !looksLikeUrl(l.lanUrl)) || l.alts.some((a) => !looksLikeUrl(a.url))) {
    ElMessage.error(t('panels.urlInvalid'))
    return
  }
  const links = editing.value.links
  if (linkIndex.value >= 0) {
    const old = links[linkIndex.value]
    if (old.group.trim() === l.group) {
      links[linkIndex.value] = { ...l }
    } else {
      // 换了分组：移到新分组的末尾
      const rest = links.filter((_, j) => j !== linkIndex.value)
      editing.value.links = insertLink(rest, { ...l }).links
    }
  } else {
    editing.value.links = insertLink(links, { ...l }).links
  }
  linkVisible.value = false
}

// ---- 从站点添加 ----

// readFlag/writeFlag 读写本机浏览器里的开关，隐私模式等无法访问存储时按关闭处理、只在本次会话生效
function readFlag(key: string): boolean {
  try {
    return localStorage.getItem(key) === '1'
  } catch {
    return false
  }
}
function writeFlag(key: string, on: boolean) {
  try {
    localStorage.setItem(key, on ? '1' : '0')
  } catch {
    // 写入失败时仅本次会话生效
  }
}

const importVisible = ref(false)
const importQuery = ref('')
const importSel = reactive(new Set<string>())
// importNoPort 为生成的链接不带端口号（按访问协议的默认端口 80/443），记在本机浏览器，下次打开沿用
const NO_PORT_KEY = 'gately.webpanels.importNoPort'
const importNoPort = ref(readFlag(NO_PORT_KEY))
watch(importNoPort, (v) => writeFlag(NO_PORT_KEY, v))
const allImport = computed(() => importableSites(listeners.value, (l, d) => linkFor(importNoPort.value ? withoutPort(l) : l, d)))
const importList = computed(() => {
  const q = importQuery.value.trim().toLowerCase()
  return q ? allImport.value.filter((s) => [s.name, s.group, s.url, s.listener].join(' ').toLowerCase().includes(q)) : allImport.value
})
const existingUrls = computed(() => new Set(editing.value.links.map((l) => l.url)))

async function openImport() {
  importSel.clear()
  importQuery.value = ''
  importVisible.value = true
  // 站点可能在打开本页后才添加，打开时重新读取
  try {
    listeners.value = await api.get<ListenerLite[]>('/api/webservice/listeners')
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function toggleImport(id: string, on: boolean) {
  if (on) {
    importSel.add(id)
  } else {
    importSel.delete(id)
  }
}

function doImport() {
  const picked = allImport.value.filter((s) => importSel.has(s.id))
  const add = linksFromSites(picked, editing.value.links)
  if (editing.value.links.length + add.length > MAX_LINKS) {
    ElMessage.error(t('panels.tooManyLinks', { n: MAX_LINKS }))
    return
  }
  let links = editing.value.links
  for (const l of add) {
    links = insertLink(links, l).links
  }
  editing.value.links = links
  importVisible.value = false
  ElMessage.success(t('panels.imported', { n: add.length }))
}

// ---- 从 Sun-Panel 导入 ----

const spVisible = ref(false)
const spMode = ref<'new' | 'append'>('new')

function openSunPanel(mode: 'new' | 'append') {
  spMode.value = mode
  spVisible.value = true
}

// onSunPanel 接收转换得到的链接：新建时打开新面板的编辑框（未保存，确认后点保存），编辑中时并入当前面板
function onSunPanel(links: PanelLink[], skipDuplicates: boolean) {
  if (spMode.value === 'new') {
    openEditor()
    editing.value.name = freeName('Sun-Panel', panels.value.map((x) => x.name))
    editing.value.links = mergeLinks([], links, false).links
    tab.value = 'links'
    ElMessage.success(t('sunpanelImport.created', { n: editing.value.links.length }))
    return
  }
  const r = mergeLinks(editing.value.links, links, skipDuplicates)
  editing.value.links = r.links
  if (r.overflow) {
    ElMessage.warning(t('sunpanelImport.overflow', { n: r.added, rest: r.overflow, max: MAX_LINKS }))
  } else {
    ElMessage.success(t('panels.imported', { n: r.added }))
  }
}

// ---- 预览 ----

const previewHtml = ref('')
const previewError = ref('')
const previewLAN = ref(false)
// 预览的设备宽度：手机时 iframe 按常见手机宽度显示，页面按手机布局排版
const previewDevice = ref<'desktop' | 'mobile'>('desktop')
const previewing = ref(false)

async function renderPreview() {
  previewing.value = true
  try {
    const r = await api.post<{ html: string }>('/api/webservice/panels/preview', { panel: toPanel(editing.value), lan: previewLAN.value })
    previewHtml.value = r.html
    previewError.value = ''
  } catch (e) {
    previewError.value = (e as Error).message
  } finally {
    previewing.value = false
  }
}

watch(tab, (v) => {
  if (v === 'preview') {
    renderPreview()
  }
})

onMounted(async () => {
  await load()
  forwards.value = await loadForwardSources()
})
</script>

<style scoped>
.panel-header-opts {
  display: flex;
  flex-wrap: wrap;
  column-gap: var(--g-space-7);
  width: 100%;
}
.panel-header-opts .el-checkbox {
  margin-right: 0;
}
.skin-select {
  width: 240px;
  max-width: 100%;
}
.skin-opt {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  min-width: 0;
}
.skin-sw {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 22px;
  height: 16px;
  border-radius: var(--g-radius-xs);
  background: var(--sw-bg);
  border: 1px solid var(--sw-line);
}
.skin-sw i {
  width: 8px;
  height: 8px;
  border-radius: var(--g-radius-xs);
  background: var(--sw-fg);
}
.skin-desc {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
  overflow: hidden;
  text-overflow: ellipsis;
}
.panel-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: var(--g-space-5);
}
.empty-card {
  padding: var(--g-space-5) 0;
}
/* 卡片空白处可点击进入编辑 */
.grid-icon {
  width: 36px;
  height: 36px;
  border-radius: var(--g-radius);
  display: grid;
  place-items: center;
  background: var(--el-color-primary-light-9);
  color: var(--g-text-primary);
}
.muted {
  color: var(--el-text-color-secondary);
}
.usage {
  display: flex;
  align-items: baseline;
  gap: var(--g-space-3);
  flex-wrap: wrap;
  min-width: 0;
}
.usage-label {
  font-size: var(--g-fs-sm);
}
.links-toolbar {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  flex-wrap: wrap;
  margin-bottom: var(--g-space-5);
}
.links-toolbar .el-button + .el-button {
  margin-left: 0;
}
.count {
  margin-left: auto;
  font-size: var(--g-fs-sm);
}
.links-empty {
  padding: var(--g-space-8) 0;
  text-align: center;
  color: var(--el-text-color-secondary);
}
.link-group {
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius);
  margin-bottom: var(--g-space-5);
  overflow: hidden;
}
.group-head {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  padding: var(--g-space-2) var(--g-space-3) var(--g-space-2) var(--g-space-5);
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-size: var(--g-fs-md);
  font-weight: 600;
}
.group-count {
  min-width: 20px;
  padding: 0 var(--g-space-2);
  border-radius: var(--g-radius-pill);
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-xs);
  font-weight: 500;
  text-align: center;
}
.flex1 {
  flex: 1;
}
.group-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.group-head > :not(.group-name):not(.flex1) {
  flex-shrink: 0;
}
/* 手机上分组标题放不下：标签只留锁图标，按钮收紧，给分组名留出位置 */
@media (max-width: 600px) {
  .group-tag-text {
    display: none;
  }
  .group-head .el-button {
    padding-left: var(--g-space-2);
    padding-right: var(--g-space-2);
  }
}
.group-head .el-button + .el-button,
.link-actions .el-button + .el-button {
  margin-left: 0;
}
.link-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  padding: var(--g-space-3) var(--g-space-3) var(--g-space-3) var(--g-space-5);
  border-top: 1px solid var(--g-border);
  min-width: 0;
}
.link-row.hidden {
  opacity: 0.55;
}
.link-row.selected {
  background: var(--el-color-primary-light-9);
}
/* 拖动把手：触屏上按住把手拖动时不滚动页面 */
.link-grip {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 32px;
  margin: 0 -6px 0 -4px;
  color: var(--el-text-color-secondary);
  cursor: grab;
  touch-action: none;
  user-select: none;
  -webkit-user-select: none;
  -webkit-touch-callout: none;
}
.link-grip:hover {
  color: var(--g-text-primary);
}
.links-list.is-dragging,
.links-list.is-dragging .link-grip,
.links-list.is-dragging .link-main {
  cursor: grabbing;
}
.link-row.dragging {
  opacity: 0.4;
}
.link-row.drop-before {
  box-shadow: inset 0 3px 0 var(--el-color-primary);
}
.link-row.drop-after {
  box-shadow: inset 0 -3px 0 var(--el-color-primary);
}
.group-head.drop-before,
.group-head.drop-after {
  background: var(--el-color-primary-light-8);
  box-shadow: inset 0 0 0 2px var(--el-color-primary);
}
.select-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-3) var(--g-space-6);
  margin-bottom: var(--g-space-5);
  padding: var(--g-space-3) var(--g-space-5);
  border: 1px dashed var(--el-color-primary-light-5);
  border-radius: var(--g-radius);
  background: var(--el-color-primary-light-9);
  font-size: var(--g-fs-md);
}
.select-hint {
  color: var(--el-text-color-regular);
}
.select-ops,
.select-group {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3);
}
.select-ops .el-button + .el-button,
.select-group .el-button + .el-button {
  margin-left: 0;
}
.select-count {
  font-weight: 600;
}
/* el-autocomplete 的根元素不带 scoped 属性，要从父元素用 :deep 选中 */
.select-group :deep(.select-group-input) {
  width: 200px;
}
.link-main {
  flex: 1;
  min-width: 0;
  cursor: pointer;
}
.link-name {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  font-weight: 600;
  min-width: 0;
}
.link-url {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.link-url.lan {
  color: var(--el-text-color-placeholder);
}
.lan-tag {
  display: inline-block;
  margin-right: var(--g-space-2);
  padding: 0 var(--g-space-1);
  border-radius: var(--g-radius-xs);
  background: var(--el-fill-color);
  font-family: var(--el-font-family);
  font-size: var(--g-fs-xs);
}
.link-actions {
  display: flex;
  flex: none;
}
.ellipsis {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.preview-bar {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  flex-wrap: wrap;
  margin-bottom: var(--g-space-4);
}
.preview-help {
  margin: 0;
}
.preview-frame {
  display: block;
  width: 100%;
  height: 560px;
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius);
  background: #fff;
}
.preview-frame.mobile {
  width: 390px;
  max-width: 100%;
  margin: 0 auto;
}
.style-pick {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 220px));
  gap: var(--g-space-5);
  width: 100%;
}
.style-opt {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--g-space-1);
  padding: var(--g-space-4);
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius);
  background: var(--g-card, transparent);
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s, box-shadow 0.15s;
}
.style-opt:hover:not(:disabled) {
  border-color: var(--el-color-primary);
}
.style-opt.on {
  border-color: var(--el-color-primary);
  box-shadow: 0 0 0 3px var(--el-color-primary-light-8);
}
.style-opt:disabled {
  cursor: not-allowed;
  opacity: 0.7;
}
.style-name {
  font-weight: 600;
}
.style-desc {
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
  line-height: 1.5;
}
/* 样式示意图：卡片为左图标右文字的两列，图标为 4 列小方块加名称 */
.style-sketch {
  display: grid;
  width: 100%;
  height: 74px;
  margin-bottom: var(--g-space-1);
  padding: var(--g-space-3);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  gap: var(--g-space-2);
}
.style-sketch.card {
  grid-template-columns: 1fr 1fr;
}
.style-sketch.app {
  grid-template-columns: repeat(4, 1fr);
  gap: var(--g-space-1) var(--g-space-2);
}
.style-sketch i {
  display: flex;
  align-items: center;
  gap: var(--g-space-1);
  min-width: 0;
}
.style-sketch.card i {
  padding: var(--g-space-1);
  border-radius: var(--g-radius-xs);
  background: var(--el-bg-color);
}
.style-sketch.app i {
  flex-direction: column;
  justify-content: center;
  gap: var(--g-space-1);
}
.style-sketch b {
  flex: none;
  width: 14px;
  height: 14px;
  border-radius: var(--g-radius-xs);
  background: var(--el-color-primary);
  opacity: 0.85;
}
.style-sketch.app b {
  width: 16px;
  height: 16px;
  border-radius: var(--g-radius-xs);
}
.style-sketch em {
  display: block;
  flex: 1;
  height: 4px;
  border-radius: var(--g-radius-xs);
  background: var(--el-text-color-placeholder);
}
.style-sketch.app em {
  flex: none;
  width: 18px;
  height: 3px;
}
.layout-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
}
.layout-num {
  width: 160px;
}
.panels-load-error {
  margin-bottom: var(--g-space-5);
}
.unsupported {
  margin-bottom: var(--g-space-5);
}
.alts {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-2);
  width: 100%;
}
.alts > .el-button {
  align-self: flex-start;
}
.alt-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
}
.alt-name {
  width: 120px;
  flex: none;
}
.alt-url {
  flex: 1;
  min-width: 0;
}
.inline-help {
  margin: 0 0 0 var(--g-space-4);
}
.engines-help {
  margin: 0 0 var(--g-space-5);
}
.engine-default {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  margin-bottom: var(--g-space-5);
}
.engine-default-label {
  flex: none;
  font-size: var(--g-fs-md);
}
.engine-default-select {
  width: 220px;
  max-width: 100%;
}
.engine-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  margin-bottom: var(--g-space-3);
}
.engine-name {
  width: 150px;
  flex: none;
}
.engine-url {
  flex: 1;
  min-width: 0;
}
.engine-auth {
  flex: none;
  margin-right: 0;
}
.engine-actions {
  display: flex;
  flex: none;
}
.engine-add {
  display: flex;
  align-items: center;
  gap: var(--g-space-3);
  margin-top: var(--g-space-1);
}
.bg-dim {
  width: 100%;
  max-width: 420px;
  padding: 0 var(--g-space-3);
}
.auth-help {
  width: 100%;
}
.footer-input {
  display: block;
  width: 100%;
  margin-top: var(--g-space-3);
}
.size-help {
  width: 100%;
}
.size-opts {
  display: flex;
  flex-wrap: wrap;
  gap: 0 var(--g-space-6);
  width: 100%;
  margin-top: var(--g-space-2);
}
.import-search {
  margin-bottom: var(--g-space-2);
}
.import-opts {
  margin-bottom: var(--g-space-3);
}
.import-opts-help {
  font-size: var(--g-fs-sm);
  line-height: 1.5;
}
.import-list {
  max-height: 55vh;
  overflow: auto;
}
.import-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-4);
  padding: var(--g-space-3) var(--g-space-1);
  border-bottom: 1px solid var(--g-border);
  cursor: pointer;
  min-width: 0;
}
/* 站点的路径条目缩进显示在站点根地址下方 */
.import-row.sub {
  padding-left: 28px;
}
.import-tag {
  display: inline-block;
  margin-left: var(--g-space-2);
  padding: 0 var(--g-space-2);
  border-radius: var(--g-radius-xs);
  font-size: var(--g-fs-xs);
  line-height: 18px;
  vertical-align: 1px;
  color: var(--g-text-primary);
  background: var(--el-color-primary-light-9);
}
.import-row.added {
  cursor: default;
  opacity: 0.6;
}
.import-main {
  flex: 1;
  min-width: 0;
  font-size: var(--g-fs-md);
}
.import-listener {
  flex: none;
  font-size: var(--g-fs-sm);
}
@media (max-width: 768px) {
  /* 移动端多选工具栏：分组输入框占满一行，按钮在下一行 */
  .select-group {
    width: 100%;
  }
  .select-group :deep(.select-group-input) {
    width: 100%;
  }
  /* 把手在手机上加宽，便于手指按住 */
  .link-grip {
    width: 28px;
    height: 40px;
    margin: -4px -6px -4px -6px;
  }
  .panel-grid {
    grid-template-columns: 1fr;
  }
  .link-row {
    gap: var(--g-space-4);
    padding: var(--g-space-3) var(--g-space-1) var(--g-space-3) var(--g-space-4);
  }
  /* 移动端只保留上下移动与删除按钮，点链接本身进入编辑 */
  .link-actions [data-test='link-edit'] {
    display: none;
  }
  /* 移动端：名称与删除按钮一行、地址占满第二行，各组之间用分隔线区分 */
  .alt-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: var(--g-space-2);
    padding-bottom: var(--g-space-3);
    border-bottom: 1px dashed var(--g-border);
  }
  .alt-name {
    width: auto;
  }
  .engine-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: var(--g-space-2);
    padding-bottom: var(--g-space-3);
    border-bottom: 1px dashed var(--g-border);
  }
  .engine-name {
    width: auto;
  }
  .engine-url {
    grid-column: 1 / -1;
    grid-row: 2;
  }
  .engine-auth {
    grid-column: 1 / -1;
    grid-row: 3;
  }
  .engine-default {
    flex-wrap: wrap;
  }
  .alt-url {
    grid-column: 1 / -1;
    grid-row: 2;
  }
  .preview-frame {
    height: calc(100vh - 260px);
    min-height: 360px;
  }
  /* 手机上地址允许折行，路径条目的路径部分不被省略号截掉 */
  .import-main .mono.ellipsis {
    white-space: normal;
    word-break: break-all;
  }
  .import-row.sub {
    padding-left: var(--g-space-7);
  }
  .import-listener {
    max-width: 30%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>

<style>
/* 拖动链接时跟随指针的标签（传送到 body，不能用 scoped 样式） */
.link-drag-ghost {
  position: fixed;
  z-index: 10000;
  max-width: 240px;
  padding: var(--g-space-1) var(--g-space-4);
  border-radius: var(--g-radius);
  background: var(--el-color-primary);
  color: var(--g-on-primary);
  font: 600 13px/1.4 var(--el-font-family, sans-serif);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  pointer-events: none;
  transform: translate(12px, -50%);
  box-shadow: 0 4px 12px rgb(0 0 0 / 18%);
}
/* 拖动中不选中文字 */
html.g-pointer-sorting,
html.g-pointer-sorting * {
  user-select: none !important;
  -webkit-user-select: none !important;
}
</style>
