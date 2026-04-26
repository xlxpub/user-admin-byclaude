<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getUsers, createUser, updateUser, deleteUser } from '../api/user'
import UserForm from '../components/UserForm.vue'

// 列表数据
const tableData = ref([])
const total = ref(0)
const loading = ref(false)

// 分页参数
const page = ref(1)
const pageSize = ref(10)

// 搜索关键词
const keyword = ref('')

// 弹窗控制
const dialogVisible = ref(false)
const editingUser = ref(null)

// 行内编辑状态：{ [rowId]: { field: true/false } }
const editingCells = reactive({})
// 行内编辑暂存值：{ [rowId]: { field: value } }
const editingValues = reactive({})

// 进入行内编辑
function startCellEdit(row, field) {
  const key = row.id
  if (!editingCells[key]) editingCells[key] = {}
  if (!editingValues[key]) editingValues[key] = {}
  editingCells[key][field] = true
  editingValues[key][field] = row[field] || ''
}

// 取消行内编辑
function cancelCellEdit(row, field) {
  const key = row.id
  if (editingCells[key]) editingCells[key][field] = false
}

// 判断是否正在编辑
function isCellEditing(row, field) {
  return editingCells[row.id]?.[field] === true
}

// 获取编辑中的值
function getCellValue(row, field) {
  return editingValues[row.id]?.[field] ?? ''
}

// 设置编辑中的值
function setCellValue(row, field, val) {
  if (!editingValues[row.id]) editingValues[row.id] = {}
  editingValues[row.id][field] = val
}

// 保存行内编辑
async function saveCellEdit(row, field) {
  const newVal = getCellValue(row, field)
  // 值没变化则直接取消
  if (newVal === (row[field] || '')) {
    cancelCellEdit(row, field)
    return
  }
  // 构造更新请求（需要包含所有必填字段）
  const payload = {
    name: field === 'name' ? newVal : row.name,
    email: field === 'email' ? newVal : row.email,
    phone: field === 'phone' ? newVal : (row.phone || ''),
  }
  try {
    await updateUser(row.id, payload)
    ElMessage.success('更新成功')
    cancelCellEdit(row, field)
    loadUsers()
  } catch (err) {
    ElMessage.error(err.message)
  }
}

// 加载用户列表
async function loadUsers() {
  loading.value = true
  try {
    const res = await getUsers({
      page: page.value,
      page_size: pageSize.value,
      keyword: keyword.value,
    })
    tableData.value = res.data.list || []
    total.value = res.data.total || 0
  } catch (err) {
    ElMessage.error(err.message)
  } finally {
    loading.value = false
  }
}

// 搜索
function handleSearch() {
  page.value = 1
  loadUsers()
}

// 分页变化
function handlePageChange(val) {
  page.value = val
  loadUsers()
}

function handleSizeChange(val) {
  pageSize.value = val
  page.value = 1
  loadUsers()
}

// 打开新增弹窗
function handleAdd() {
  editingUser.value = null
  dialogVisible.value = true
}

// 打开编辑弹窗
function handleEdit(row) {
  editingUser.value = { ...row }
  dialogVisible.value = true
}

// 提交表单（新增或编辑）
async function handleFormSubmit(formData) {
  try {
    if (editingUser.value) {
      await updateUser(editingUser.value.id, formData)
      ElMessage.success('更新成功')
    } else {
      await createUser(formData)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    loadUsers()
  } catch (err) {
    ElMessage.error(err.message)
  }
}

// 删除用户
async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(`确定删除用户「${row.name}」吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await deleteUser(row.id)
    ElMessage.success('删除成功')
    loadUsers()
  } catch (err) {
    if (err !== 'cancel') {
      ElMessage.error(err.message)
    }
  }
}

// 格式化时间
function formatTime(val) {
  if (!val) return '-'
  return new Date(val).toLocaleString('zh-CN')
}

onMounted(() => {
  loadUsers()
})
</script>

<template>
  <div class="user-list">
    <!-- 搜索栏 -->
    <div class="toolbar">
      <el-input
        v-model="keyword"
        placeholder="搜索用户姓名..."
        clearable
        style="width: 260px"
        @keyup.enter="handleSearch"
        @clear="handleSearch"
      />
      <el-button type="primary" @click="handleSearch">搜索</el-button>
      <el-button type="success" @click="handleAdd">新增用户</el-button>
    </div>

    <!-- 用户表格 -->
    <el-table :data="tableData" v-loading="loading" border stripe style="width: 100%">
      <el-table-column prop="id" label="ID" width="80" align="center" />

      <!-- 姓名：可行内编辑 -->
      <el-table-column label="姓名" min-width="120">
        <template #default="{ row }">
          <div v-if="isCellEditing(row, 'name')" class="cell-edit">
            <el-input
              size="small"
              :model-value="getCellValue(row, 'name')"
              @update:model-value="(v) => setCellValue(row, 'name', v)"
              @keyup.enter="saveCellEdit(row, 'name')"
              @keyup.escape="cancelCellEdit(row, 'name')"
            />
            <el-button size="small" type="primary" link @click="saveCellEdit(row, 'name')">✓</el-button>
            <el-button size="small" type="info" link @click="cancelCellEdit(row, 'name')">✗</el-button>
          </div>
          <span v-else class="cell-text" @click="startCellEdit(row, 'name')">{{ row.name }}</span>
        </template>
      </el-table-column>

      <!-- 邮箱：可行内编辑 -->
      <el-table-column label="邮箱" min-width="200">
        <template #default="{ row }">
          <div v-if="isCellEditing(row, 'email')" class="cell-edit">
            <el-input
              size="small"
              :model-value="getCellValue(row, 'email')"
              @update:model-value="(v) => setCellValue(row, 'email', v)"
              @keyup.enter="saveCellEdit(row, 'email')"
              @keyup.escape="cancelCellEdit(row, 'email')"
            />
            <el-button size="small" type="primary" link @click="saveCellEdit(row, 'email')">✓</el-button>
            <el-button size="small" type="info" link @click="cancelCellEdit(row, 'email')">✗</el-button>
          </div>
          <span v-else class="cell-text" @click="startCellEdit(row, 'email')">{{ row.email }}</span>
        </template>
      </el-table-column>

      <!-- 电话：可行内编辑 -->
      <el-table-column label="电话" min-width="140">
        <template #default="{ row }">
          <div v-if="isCellEditing(row, 'phone')" class="cell-edit">
            <el-input
              size="small"
              :model-value="getCellValue(row, 'phone')"
              @update:model-value="(v) => setCellValue(row, 'phone', v)"
              @keyup.enter="saveCellEdit(row, 'phone')"
              @keyup.escape="cancelCellEdit(row, 'phone')"
            />
            <el-button size="small" type="primary" link @click="saveCellEdit(row, 'phone')">✓</el-button>
            <el-button size="small" type="info" link @click="cancelCellEdit(row, 'phone')">✗</el-button>
          </div>
          <span v-else class="cell-text" @click="startCellEdit(row, 'phone')">{{ row.phone || '-' }}</span>
        </template>
      </el-table-column>

      <el-table-column label="创建时间" min-width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="160" align="center" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="primary" @click="handleEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="pagination">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[5, 10, 20, 50]"
        layout="total, sizes, prev, pager, next, jumper"
        @current-change="handlePageChange"
        @size-change="handleSizeChange"
      />
    </div>

    <!-- 新增/编辑弹窗 -->
    <UserForm v-model="dialogVisible" :user="editingUser" @submit="handleFormSubmit" />
  </div>
</template>

<style scoped>
.user-list {
  padding: 20px;
}

.toolbar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

/* 行内编辑样式 */
.cell-text {
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: background 0.2s;
}

.cell-text:hover {
  background: #ecf5ff;
  color: #409eff;
}

.cell-edit {
  display: flex;
  align-items: center;
  gap: 4px;
}

.cell-edit .el-input {
  flex: 1;
}
</style>
