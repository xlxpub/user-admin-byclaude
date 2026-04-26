<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  modelValue: { type: Boolean, default: false },
  user: { type: Object, default: null },
})

const emit = defineEmits(['update:modelValue', 'submit'])

// 表单数据
const form = ref({ name: '', email: '', phone: '' })
const formRef = ref(null)

// 表单校验规则
const rules = {
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '邮箱格式不正确', trigger: 'blur' },
  ],
}

// 编辑模式下填充数据
watch(
  () => props.user,
  (val) => {
    if (val) {
      form.value = { name: val.name, email: val.email, phone: val.phone || '' }
    } else {
      form.value = { name: '', email: '', phone: '' }
    }
  },
  { immediate: true }
)

// 弹窗标题
const title = () => (props.user ? '编辑用户' : '新增用户')

// 关闭弹窗
function handleClose() {
  emit('update:modelValue', false)
}

// 提交表单
async function handleSubmit() {
  try {
    await formRef.value.validate()
    emit('submit', { ...form.value })
  } catch {
    // 校验失败，不提交
  }
}
</script>

<template>
  <el-dialog :title="title()" :model-value="modelValue" width="480px" @close="handleClose" destroy-on-close>
    <el-form ref="formRef" :model="form" :rules="rules" label-width="70px">
      <el-form-item label="姓名" prop="name">
        <el-input v-model="form.name" placeholder="请输入姓名" />
      </el-form-item>
      <el-form-item label="邮箱" prop="email">
        <el-input v-model="form.email" placeholder="请输入邮箱" />
      </el-form-item>
      <el-form-item label="电话" prop="phone">
        <el-input v-model="form.phone" placeholder="请输入电话（可选）" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="handleSubmit">确定</el-button>
    </template>
  </el-dialog>
</template>
