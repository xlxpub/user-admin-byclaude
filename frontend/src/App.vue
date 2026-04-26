<script setup>
import UserList from './views/UserList.vue'
</script>

<template>
  <div class="app-container">
    <el-container>
      <el-header class="app-header">
        <h1>用户管理系统</h1>
      </el-header>
      <el-main>
        <UserList />
      </el-main>
    </el-container>
  </div>
</template>

<style scoped>
.app-header {
  background: #409eff;
  color: #fff;
  display: flex;
  align-items: center;
  font-size: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.app-header h1 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}
</style>
