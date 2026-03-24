<template>
  <div class="branches-page">
    <div class="header-section">
      <div class="header-titles">
        <h2>จัดการสาขา (Branches)</h2>
        <p>เพิ่มและดูรายชื่อสาขาทั้งหมดในระบบ</p>
      </div>
      <Button label="เพิ่มสาขาใหม่" icon="pi pi-plus" @click="openNew" class="p-button-primary" />
    </div>

    <Card>
      <template #content>
        <DataTable :value="branches" responsiveLayout="scroll" :paginator="true" :rows="10"
                   class="p-datatable-lg custom-rounded-table">
          <Column field="id" header="รหัสสาขา" :sortable="true" style="width: 15%"></Column>
          <Column field="name" header="ชื่อสาขา" :sortable="true" style="width: 60%"></Column>
          <Column header="จัดการ" style="width: 25%">
            <template #body="slotProps">
              <Button icon="pi pi-trash" outlined rounded severity="danger" @click="confirmDeleteBranch(slotProps.data)" title="ลบสาขา" />
            </template>
          </Column>
          <template #empty>
            <div class="p-text-center p-p-4" style="text-align: center; padding: 2rem;">ไม่พบข้อมูลสาขาในระบบ</div>
          </template>
        </DataTable>
      </template>
    </Card>

    <Dialog v-model:visible="branchDialog" :style="{width: '450px'}" header="รายละเอียดสาขา" :modal="true" class="p-fluid">
      <div class="field">
        <label for="name">ชื่อสาขา</label>
        <InputText id="name" v-model.trim="branch.name" required="true" autofocus :class="{'p-invalid': submitted && !branch.name}" />
        <small class="p-error" v-if="submitted && !branch.name" style="color: red;">จำเป็นต้องกรอกชื่อสาขา</small>
      </div>
      <template #footer>
        <Button label="ยกเลิก" icon="pi pi-times" class="p-button-text" @click="hideDialog" />
        <Button label="บันทึก" icon="pi pi-check" class="p-button-primary" @click="saveBranch" />
      </template>
    </Dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import axios from 'axios';
import Button from 'primevue/button';
import DataTable from 'primevue/datatable';
import Column from 'primevue/column';
import Dialog from 'primevue/dialog';
import InputText from 'primevue/inputtext';
import Card from 'primevue/card';

const branches = ref([]);
const branchDialog = ref(false);
const branch = ref({});
const submitted = ref(false);

const fetchBranches = async () => {
    try {
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
        const response = await axios.get(`${apiUrl}/api/branches`);
        branches.value = response.data;
    } catch (error) {
        console.error("Error fetching branches", error);
    }
};

const openNew = () => {
    branch.value = {};
    submitted.value = false;
    branchDialog.value = true;
};

const hideDialog = () => {
    branchDialog.value = false;
    submitted.value = false;
};

const saveBranch = async () => {
    submitted.value = true;
    if (branch.value.name && branch.value.name.trim()) {
        try {
            const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
            await axios.post(`${apiUrl}/api/branches`, branch.value);
            branchDialog.value = false;
            branch.value = {};
            fetchBranches();
        } catch (error) {
            console.error("Error saving branch", error);
        }
    }
};

const confirmDeleteBranch = async (b) => {
    if(confirm(`ยืนยันการลบสาขา ${b.name}?\nคำเตือน: การลบสาขาอาจส่งผลกระทบต่อข้อมูลลูกหนี้ที่อยู่ในสาขานี้`)) {
        try {
            const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
            await axios.delete(`${apiUrl}/api/branches/${b.id}`);
            fetchBranches();
        } catch (error) {
            console.error("Error deleting branch", error);
            alert("ไม่สามารถลบสาขาได้ อาจมีข้อมูลลูกหนี้ที่ผูกติดอยู่");
        }
    }
};

onMounted(() => {
    fetchBranches();
});
</script>

<style scoped>
.header-section {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  margin-bottom: 2.5rem;
}

.header-titles h2 { margin: 0 0 0.5rem 0; color: #0f172a; font-size: 1.875rem; font-weight: 700; }
.header-titles p { margin: 0; color: #64748b; font-size: 1.1rem; }

.field {
  margin-bottom: 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.field label {
    font-weight: 600;
    color: #1e293b;
}
</style>
