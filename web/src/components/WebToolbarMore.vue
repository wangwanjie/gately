<template>
  <!-- Web 服务页头部的次要操作：全部收起/展开、请求路由试匹配、导入 nginx、全局设置、添加监听；桌面与手机共用。
       手机上页头不放其他按钮，菜单里另有网络拓扑（mobile） -->
  <el-dropdown trigger="click" placement="bottom-end" @command="(c: string) => emit('command', c)">
    <el-button :icon="Ellipsis" :aria-label="t('ux3.moreActions')" data-test="web-toolbar-more">{{ t('common.more') }}</el-button>
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item v-if="mobile" command="topology" :icon="Workflow">{{ t('webTopology.title') }}</el-dropdown-item>
        <el-dropdown-item v-if="canCollapse" command="toggleAll" :icon="allCollapsed ? ChevronsUpDown : ChevronsDownUp">{{ allCollapsed ? t('common.expandAll') : t('common.collapseAll') }}</el-dropdown-item>
        <el-dropdown-item command="routeMatch" :icon="RouteIcon">{{ t('explain.route.button') }}</el-dropdown-item>
        <el-dropdown-item v-if="!readonly" command="importNginx" :icon="FileInput">{{ t('web.importNginx') }}</el-dropdown-item>
        <el-dropdown-item v-if="!readonly" command="settings" :icon="SlidersHorizontal">{{ t('web.globalSettings') }}</el-dropdown-item>
        <el-dropdown-item v-if="!readonly" command="addListener" :icon="Plus">{{ t('web.addListener') }}</el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ChevronsDownUp, ChevronsUpDown, FileInput, Ellipsis, Plus, Route as RouteIcon, SlidersHorizontal, Workflow } from 'lucide-vue-next'

// canCollapse 为是否有监听可收起；allCollapsed 为全部已收起（此时菜单项变为「全部展开」）
// readonly 为只读账号，隐藏导入、全局设置与添加监听；mobile 为手机布局，菜单额外包含网络拓扑
defineProps<{ canCollapse?: boolean; allCollapsed?: boolean; readonly?: boolean; mobile?: boolean }>()
const emit = defineEmits<{ command: [command: string] }>()
const { t } = useI18n()
</script>
