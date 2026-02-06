<template>
  <n-layout has-sider style="height: 100vh">
    <n-layout-sider
      bordered
      collapse-mode="width"
      :collapsed-width="64"
      :width="240"
      :collapsed="collapsed"
      show-trigger
      @collapse="collapsed = true"
      @expand="collapsed = false"
    >
      <div class="logo">
        <span v-if="!collapsed">会员管理系统</span>
        <span v-else>会员</span>
      </div>
      <n-menu
        :collapsed="collapsed"
        :collapsed-width="64"
        :collapsed-icon-size="22"
        :options="menuOptions"
        :value="activeKey"
        @update:value="handleMenuClick"
      />
    </n-layout-sider>
    <n-layout>
      <n-layout-header bordered style="height: 64px; padding: 0 24px; display: flex; align-items: center; justify-content: space-between;">
        <div></div>
        <n-space align="center">
          <span>{{ authStore.admin?.name || authStore.admin?.username }}</span>
          <n-button text @click="handleLogout">退出登录</n-button>
        </n-space>
      </n-layout-header>
      <n-layout-content style="padding: 24px; background: #f5f7f9;">
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<script setup lang="ts">
import { h, ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { NIcon, useMessage } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import type { MenuOption } from 'naive-ui'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const message = useMessage()
const collapsed = ref(false)

const activeKey = computed(() => {
  const path = route.path
  if (path.startsWith('/members')) return 'members'
  if (path.startsWith('/announcements')) return 'announcements'
  if (path.startsWith('/friendships')) return 'friendships'
  if (path.startsWith('/messages')) return 'messages'
  return 'dashboard'
})

function renderIcon(icon: string) {
  return () => h(NIcon, null, { default: () => h('span', { innerHTML: icon }) })
}

const menuOptions: MenuOption[] = [
  {
    label: '仪表盘',
    key: 'dashboard',
    icon: renderIcon('&#x1F4CA;')
  },
  {
    label: '会员管理',
    key: 'members',
    icon: renderIcon('&#x1F465;')
  },
  {
    label: '公告管理',
    key: 'announcements',
    icon: renderIcon('&#x1F4E2;')
  },
  {
    label: '好友关系',
    key: 'friendships',
    icon: renderIcon('&#x1F91D;')
  },
  {
    label: '消息监控',
    key: 'messages',
    icon: renderIcon('&#x1F4AC;')
  }
]

function handleMenuClick(key: string) {
  router.push(`/${key}`)
}

async function handleLogout() {
  authStore.logout()
  message.success('已退出登录')
  router.push('/login')
}
</script>

<style scoped>
.logo {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: bold;
  border-bottom: 1px solid #e8e8e8;
}
</style>
