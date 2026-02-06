<template>
  <div>
    <n-space style="margin-bottom: 16px;">
      <n-button @click="router.back()">返回</n-button>
      <n-h2 style="margin: 0;">会员详情</n-h2>
    </n-space>

    <n-spin :show="loading">
      <n-grid :cols="2" :x-gap="16" :y-gap="16" v-if="member">
        <n-gi>
          <n-card title="基本信息">
            <n-descriptions :column="1" label-placement="left">
              <n-descriptions-item label="会员编号">{{ member.member_no }}</n-descriptions-item>
              <n-descriptions-item label="姓名">{{ member.name }}</n-descriptions-item>
              <n-descriptions-item label="手机号">{{ member.phone }}</n-descriptions-item>
              <n-descriptions-item label="邮箱">{{ member.email || '-' }}</n-descriptions-item>
              <n-descriptions-item label="性别">
                {{ member.gender === 'male' ? '男' : member.gender === 'female' ? '女' : '-' }}
              </n-descriptions-item>
              <n-descriptions-item label="生日">
                {{ member.birthday ? new Date(member.birthday).toLocaleDateString() : '-' }}
              </n-descriptions-item>
              <n-descriptions-item label="状态">
                <n-tag :type="statusTypeMap[member.status]">{{ statusLabelMap[member.status] }}</n-tag>
              </n-descriptions-item>
            </n-descriptions>
          </n-card>
        </n-gi>

        <n-gi>
          <n-card title="其他信息">
            <n-descriptions :column="1" label-placement="left">
              <n-descriptions-item label="简介">{{ member.bio || '-' }}</n-descriptions-item>
              <n-descriptions-item label="地址">{{ member.address || '-' }}</n-descriptions-item>
              <n-descriptions-item label="最后活跃">
                {{ member.last_active_at ? new Date(member.last_active_at).toLocaleString() : '-' }}
              </n-descriptions-item>
              <n-descriptions-item label="注册时间">
                {{ new Date(member.created_at).toLocaleString() }}
              </n-descriptions-item>
              <n-descriptions-item label="备注">{{ member.remark || '-' }}</n-descriptions-item>
            </n-descriptions>
          </n-card>
        </n-gi>

        <n-gi :span="2">
          <n-card title="好友列表">
            <n-spin :show="friendsLoading">
              <n-empty v-if="friends.length === 0" description="暂无好友" />
              <n-space v-else>
                <n-tag v-for="friend in friends" :key="friend.id" size="large">
                  {{ friend.name }} ({{ friend.phone }})
                </n-tag>
              </n-space>
            </n-spin>
          </n-card>
        </n-gi>

        <n-gi :span="2">
          <n-card title="消息记录">
            <n-spin :show="messagesLoading">
              <n-empty v-if="messages.length === 0" description="暂无消息" />
              <n-list v-else>
                <n-list-item v-for="msg in messages" :key="msg.id">
                  <n-thing>
                    <template #header>
                      <n-space>
                        <span>{{ msg.from_member?.name || '未知' }}</span>
                        <n-icon>
                          <span>-></span>
                        </n-icon>
                        <span>{{ msg.to_member?.name || '未知' }}</span>
                      </n-space>
                    </template>
                    <template #description>
                      {{ new Date(msg.created_at).toLocaleString() }}
                    </template>
                    {{ msg.content }}
                  </n-thing>
                </n-list-item>
              </n-list>
            </n-spin>
          </n-card>
        </n-gi>
      </n-grid>
    </n-spin>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { memberApi, messageApi } from '@/api'
import type { Member, Message } from '@/api/types'

const route = useRoute()
const router = useRouter()
const message = useMessage()

const loading = ref(false)
const friendsLoading = ref(false)
const messagesLoading = ref(false)
const member = ref<Member | null>(null)
const friends = ref<Member[]>([])
const messages = ref<Message[]>([])

const statusTypeMap: Record<string, 'success' | 'warning' | 'error'> = {
  active: 'success',
  inactive: 'warning',
  cancelled: 'error'
}

const statusLabelMap: Record<string, string> = {
  active: '活跃',
  inactive: '非活跃',
  cancelled: '已注销'
}

async function loadMember() {
  const id = Number(route.params.id)
  if (!id) return

  loading.value = true
  try {
    member.value = await memberApi.get(id)
  } catch (e: any) {
    message.error(e.message || '加载会员信息失败')
  } finally {
    loading.value = false
  }
}

async function loadFriends() {
  const id = Number(route.params.id)
  if (!id) return

  friendsLoading.value = true
  try {
    const res = await memberApi.getFriends(id)
    friends.value = res.friends || []
  } catch (e: any) {
    console.error('Failed to load friends:', e)
  } finally {
    friendsLoading.value = false
  }
}

async function loadMessages() {
  const id = Number(route.params.id)
  if (!id) return

  messagesLoading.value = true
  try {
    const res = await messageApi.list({ member_id: id, page_size: 20 })
    messages.value = res.messages || []
  } catch (e: any) {
    console.error('Failed to load messages:', e)
  } finally {
    messagesLoading.value = false
  }
}

onMounted(() => {
  loadMember()
  loadFriends()
  loadMessages()
})
</script>
