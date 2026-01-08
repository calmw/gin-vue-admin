
<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
        <el-form-item label="主键ID:" prop="id">
    <el-input v-model.number="formData.id" :clearable="true" placeholder="请输入主键ID" />
</el-form-item>
        <el-form-item label="关联的AMM配置ID:" prop="ammConfigId">
    <el-input v-model.number="formData.ammConfigId" :clearable="true" placeholder="请输入关联的AMM配置ID" />
</el-form-item>
        <el-form-item label="EOA钱包地址:" prop="eoaAddress">
    <el-input v-model="formData.eoaAddress" :clearable="true" placeholder="请输入EOA钱包地址" />
</el-form-item>
        <el-form-item label="该地址上次扫描到的最大区块号，用于增量扫描:" prop="lastScannedBlock">
    <el-input v-model.number="formData.lastScannedBlock" :clearable="true" placeholder="请输入该地址上次扫描到的最大区块号，用于增量扫描" />
</el-form-item>
        <el-form-item label="是否激活监控:" prop="isActive">
    <el-switch v-model="formData.isActive" active-color="#13ce66" inactive-color="#ff4949" active-text="是" inactive-text="否" clearable ></el-switch>
</el-form-item>
        <el-form-item label="创建时间:" prop="createdAt">
    <el-date-picker v-model="formData.createdAt" type="date" style="width:100%" placeholder="选择日期" :clearable="true" />
</el-form-item>
        <el-form-item label="更新时间:" prop="updatedAt">
    <el-date-picker v-model="formData.updatedAt" type="date" style="width:100%" placeholder="选择日期" :clearable="true" />
</el-form-item>
        <el-form-item label="是否删除（软删除）:" prop="isDeleted">
    <el-switch v-model="formData.isDeleted" active-color="#13ce66" inactive-color="#ff4949" active-text="是" inactive-text="否" clearable ></el-switch>
</el-form-item>
        <el-form-item>
          <el-button :loading="btnLoading" type="primary" @click="save">保存</el-button>
          <el-button type="primary" @click="back">返回</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import {
  createAmmEoaMonitorAddress,
  updateAmmEoaMonitorAddress,
  findAmmEoaMonitorAddress
} from '@/api/example/ammEoaMonitorAddress'

defineOptions({
    name: 'AmmEoaMonitorAddressForm'
})

// 自动获取字典
import { getDictFunc } from '@/utils/format'
import { useRoute, useRouter } from "vue-router"
import { ElMessage } from 'element-plus'
import { ref, reactive } from 'vue'


const route = useRoute()
const router = useRouter()

// 提交按钮loading
const btnLoading = ref(false)

const type = ref('')
const formData = ref({
            id: undefined,
            ammConfigId: undefined,
            eoaAddress: '',
            lastScannedBlock: undefined,
            isActive: false,
            createdAt: new Date(),
            updatedAt: new Date(),
            isDeleted: false,
        })
// 验证规则
const rule = reactive({
})

const elFormRef = ref()

// 初始化方法
const init = async () => {
 // 建议通过url传参获取目标数据ID 调用 find方法进行查询数据操作 从而决定本页面是create还是update 以下为id作为url参数示例
    if (route.query.id) {
      const res = await findAmmEoaMonitorAddress({ ID: route.query.id })
      if (res.code === 0) {
        formData.value = res.data
        type.value = 'update'
      }
    } else {
      type.value = 'create'
    }
}

init()
// 保存按钮
const save = async() => {
      btnLoading.value = true
      elFormRef.value?.validate( async (valid) => {
         if (!valid) return btnLoading.value = false
            let res
           switch (type.value) {
             case 'create':
               res = await createAmmEoaMonitorAddress(formData.value)
               break
             case 'update':
               res = await updateAmmEoaMonitorAddress(formData.value)
               break
             default:
               res = await createAmmEoaMonitorAddress(formData.value)
               break
           }
           btnLoading.value = false
           if (res.code === 0) {
             ElMessage({
               type: 'success',
               message: '创建/更改成功'
             })
           }
       })
}

// 返回按钮
const back = () => {
    router.go(-1)
}

</script>

<style>
</style>
