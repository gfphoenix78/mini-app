<template>
  <div>
    <n-space justify="space-between" style="margin-bottom: 16px;">
      <n-h2 style="margin: 0;">会员管理</n-h2>
      <n-button type="primary" @click="showCreateModal = true">新增会员</n-button>
    </n-space>

    <n-card>
      <n-space style="margin-bottom: 16px;">
        <n-input
          v-model:value="searchQuery"
          placeholder="搜索会员名/手机号/编号"
          clearable
          style="width: 250px;"
          @keyup.enter="handleSearch"
        />
        <n-select
          v-model:value="statusFilter"
          placeholder="状态筛选"
          :options="statusOptions"
          clearable
          style="width: 120px;"
          @update:value="handleSearch"
        />
        <n-select
          v-model:value="genderFilter"
          placeholder="性别筛选"
          :options="genderOptions"
          clearable
          style="width: 120px;"
          @update:value="handleSearch"
        />
        <n-button @click="handleSearch">搜索</n-button>
      </n-space>

      <n-data-table
        :columns="columns"
        :data="members"
        :loading="loading"
        :pagination="pagination"
        :row-key="(row: Member) => row.id"
        @update:page="handlePageChange"
      />
    </n-card>

    <n-modal v-model:show="showCreateModal" preset="dialog" title="新增会员">
      <n-form ref="createFormRef" :model="createForm" :rules="createRules" label-placement="left" label-width="80">
        <n-form-item label="姓名" path="name">
          <n-input v-model:value="createForm.name" placeholder="请输入姓名" />
        </n-form-item>
        <n-form-item label="手机号" path="phone">
          <n-input v-model:value="createForm.phone" placeholder="请输入手机号" />
        </n-form-item>
        <n-form-item label="邮箱" path="email">
          <n-input v-model:value="createForm.email" placeholder="请输入邮箱" />
        </n-form-item>
        <n-form-item label="性别" path="gender">
          <n-select v-model:value="createForm.gender" :options="genderOptions" placeholder="请选择性别" />
        </n-form-item>
        <n-form-item label="生日" path="birthday">
          <n-date-picker v-model:value="createForm.birthday" type="date" style="width: 100%;" />
        </n-form-item>
        <n-form-item label="简介" path="bio">
          <n-input v-model:value="createForm.bio" type="textarea" placeholder="请输入简介" />
        </n-form-item>
        <n-form-item label="地址" path="address">
          <n-input v-model:value="createForm.address" placeholder="请输入地址" />
        </n-form-item>
        <n-form-item label="备注" path="remark">
          <n-input v-model:value="createForm.remark" type="textarea" placeholder="请输入备注" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showCreateModal = false">取消</n-button>
        <n-button type="primary" :loading="creating" @click="handleCreate">确定</n-button>
      </template>
    </n-modal>

    <n-modal v-model:show="showEditModal" preset="dialog" title="编辑会员">
      <n-form ref="editFormRef" :model="editForm" label-placement="left" label-width="80">
        <n-form-item label="姓名">
          <n-input v-model:value="editForm.name" placeholder="请输入姓名" />
        </n-form-item>
        <n-form-item label="手机号">
          <n-input v-model:value="editForm.phone" placeholder="请输入手机号" />
        </n-form-item>
        <n-form-item label="邮箱">
          <n-input v-model:value="editForm.email" placeholder="请输入邮箱" />
        </n-form-item>
        <n-form-item label="性别">
          <n-select v-model:value="editForm.gender" :options="genderOptions" placeholder="请选择性别" />
        </n-form-item>
        <n-form-item label="状态">
          <n-select v-model:value="editForm.status" :options="statusOptions" placeholder="请选择状态" />
        </n-form-item>
        <n-form-item label="简介">
          <n-input v-model:value="editForm.bio" type="textarea" placeholder="请输入简介" />
        </n-form-item>
        <n-form-item label="地址">
          <n-input v-model:value="editForm.address" placeholder="请输入地址" />
        </n-form-item>
        <n-form-item label="备注">
          <n-input v-model:value="editForm.remark" type="textarea" placeholder="请输入备注" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showEditModal = false">取消</n-button>
        <n-button type="primary" :loading="updating" @click="handleUpdate">保存</n-button>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { h, ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NTag, NSpace, useMessage, useDialog } from 'naive-ui'
import { memberApi } from '@/api'
import type { Member } from '@/api/types'
import type { DataTableColumns, FormInst, FormRules } from 'naive-ui'

const router = useRouter()
const message = useMessage()
const dialog = useDialog()

const loading = ref(false)
const members = ref<Member[]>([])
const searchQuery = ref('')
const statusFilter = ref<string | null>(null)
const genderFilter = ref<string | null>(null)

const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
  showSizePicker: true,
  pageSizes: [10, 20, 50]
})

const statusOptions = [
  { label: '活跃', value: 'active' },
  { label: '非活跃', value: 'inactive' },
  { label: '已注销', value: 'cancelled' }
]

const genderOptions = [
  { label: '男', value: 'male' },
  { label: '女', value: 'female' }
]

const columns: DataTableColumns<Member> = [
  { title: '会员编号', key: 'member_no', width: 130 },
  { title: '姓名', key: 'name', width: 100 },
  { title: '手机号', key: 'phone', width: 130 },
  {
    title: '性别',
    key: 'gender',
    width: 80,
    render: (row) => row.gender === 'male' ? '男' : row.gender === 'female' ? '女' : '-'
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (row) => {
      const typeMap: Record<string, 'success' | 'warning' | 'error'> = {
        active: 'success',
        inactive: 'warning',
        cancelled: 'error'
      }
      const labelMap: Record<string, string> = {
        active: '活跃',
        inactive: '非活跃',
        cancelled: '已注销'
      }
      return h(NTag, { type: typeMap[row.status] }, { default: () => labelMap[row.status] })
    }
  },
  {
    title: '注册时间',
    key: 'created_at',
    width: 180,
    render: (row) => new Date(row.created_at).toLocaleString()
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render: (row) => {
      return h(NSpace, null, {
        default: () => [
          h(NButton, { size: 'small', onClick: () => router.push(`/members/${row.id}`) }, { default: () => '查看' }),
          h(NButton, { size: 'small', type: 'info', onClick: () => handleEdit(row) }, { default: () => '编辑' }),
          h(NButton, { size: 'small', type: 'error', onClick: () => handleDelete(row) }, { default: () => '注销' })
        ]
      })
    }
  }
]

// Create Modal
const showCreateModal = ref(false)
const createFormRef = ref<FormInst | null>(null)
const creating = ref(false)
const createForm = reactive({
  name: '',
  phone: '',
  email: '',
  gender: null as string | null,
  birthday: null as number | null,
  bio: '',
  address: '',
  remark: ''
})

const createRules: FormRules = {
  name: { required: true, message: '请输入姓名', trigger: 'blur' },
  phone: { required: true, message: '请输入手机号', trigger: 'blur' }
}

// Edit Modal
const showEditModal = ref(false)
const editFormRef = ref<FormInst | null>(null)
const updating = ref(false)
const editingId = ref<number | null>(null)
const editForm = reactive({
  name: '',
  phone: '',
  email: '',
  gender: null as string | null,
  status: '',
  bio: '',
  address: '',
  remark: ''
})

async function loadMembers() {
  loading.value = true
  try {
    const res = await memberApi.list({
      page: pagination.page,
      page_size: pagination.pageSize,
      search: searchQuery.value || undefined,
      status: statusFilter.value || undefined,
      gender: genderFilter.value || undefined
    })
    members.value = res.members
    pagination.itemCount = res.total
  } catch (e: any) {
    message.error(e.message || '加载会员列表失败')
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  loadMembers()
}

function handlePageChange(page: number) {
  pagination.page = page
  loadMembers()
}

async function handleCreate() {
  try {
    await createFormRef.value?.validate()
    creating.value = true
    await memberApi.create({
      ...createForm,
      birthday: createForm.birthday ? new Date(createForm.birthday).toISOString().split('T')[0] : undefined
    })
    message.success('创建成功')
    showCreateModal.value = false
    Object.assign(createForm, { name: '', phone: '', email: '', gender: null, birthday: null, bio: '', address: '', remark: '' })
    loadMembers()
  } catch (e: any) {
    message.error(e.message || '创建失败')
  } finally {
    creating.value = false
  }
}

function handleEdit(row: Member) {
  editingId.value = row.id
  Object.assign(editForm, {
    name: row.name,
    phone: row.phone,
    email: row.email,
    gender: row.gender,
    status: row.status,
    bio: row.bio,
    address: row.address,
    remark: row.remark
  })
  showEditModal.value = true
}

async function handleUpdate() {
  if (!editingId.value) return
  updating.value = true
  try {
    await memberApi.update(editingId.value, editForm)
    message.success('更新成功')
    showEditModal.value = false
    loadMembers()
  } catch (e: any) {
    message.error(e.message || '更新失败')
  } finally {
    updating.value = false
  }
}

function handleDelete(row: Member) {
  dialog.warning({
    title: '确认注销',
    content: `确定要注销会员 ${row.name} 吗？`,
    positiveText: '确定',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await memberApi.delete(row.id)
        message.success('注销成功')
        loadMembers()
      } catch (e: any) {
        message.error(e.message || '注销失败')
      }
    }
  })
}

onMounted(() => {
  loadMembers()
})
</script>
