<template>
  <div class="debtors-page">
    <div class="header-section">
      <div class="header-titles">
        <h2>จัดการลูกหนี้ (Debtors)</h2>
        <p>รายชื่อลูกหนี้ทั้งหมดในระบบและระบบติดตาม</p>
      </div>
      <Button label="เพิ่มลูกหนี้" icon="pi pi-plus" @click="openNew" class="p-button-primary" />
    </div>

    <Card>
      <template #content>
        <!-- Filter Toolbar -->
        <div class="filter-toolbar">
            <div class="filter-group">
                <span class="p-float-label" style="display: flex; flex-direction: column; gap: 0.5rem;">
                    <label for="branchFilter" style="font-size: 0.85rem; font-weight: 500; color: #64748b;">กรองตามสาขา</label>
                    <Dropdown id="branchFilter" v-model="selectedBranch" :options="branches" optionLabel="name" optionValue="id" showClear placeholder="เลือกสาขา" @change="fetchDebtors" class="w-full md:w-14rem" style="min-width: 200px" />
                </span>
            </div>
            <div class="filter-group">
                <span class="p-float-label" style="display: flex; flex-direction: column; gap: 0.5rem;">
                    <label for="statusFilter" style="font-size: 0.85rem; font-weight: 500; color: #64748b;">กรองตามสถานะ</label>
                    <Dropdown id="statusFilter" v-model="selectedStatus" :options="statuses" showClear placeholder="เลือกสถานะ" @change="fetchDebtors" class="w-full md:w-14rem" style="min-width: 200px" />
                </span>
            </div>
            <div class="filter-group">
                <span class="p-float-label" style="display: flex; flex-direction: column; gap: 0.5rem;">
                    <label for="installmentsFilter" style="font-size: 0.85rem; font-weight: 500; color: #64748b;">กรองตามงวดคงค้าง</label>
                    <InputNumber id="installmentsFilter" v-model="selectedInstallments" placeholder="ระบุจำนวนงวด" @keyup.enter="fetchDebtors" @blur="fetchDebtors" class="w-full md:w-14rem" style="min-width: 200px" />
                </span>
            </div>
            <div class="filter-group" style="align-self: flex-end;">
                 <Button icon="pi pi-refresh" outlined @click="resetFilters" label="ล้างตัวกรอง" />
            </div>
        </div>

        <!-- Data Table -->
        <DataTable :value="debtors" responsiveLayout="scroll" :paginator="true" :rows="10" 
                   class="p-datatable-lg custom-rounded-table" :rowHover="true">
          <Column field="full_name" header="ชื่อ-นามสกุล" :sortable="true"></Column>
          <Column field="agency" header="หน่วยงาน" :sortable="true"></Column>
          <Column header="สาขา">
            <template #body="slotProps">
              {{ slotProps.data.branch?.name || '-' }}
            </template>
          </Column>
          <Column field="outstanding_amount" header="ยอดคงค้าง" :sortable="true">
             <template #body="slotProps">
              <span class="font-bold text-primary">฿{{ formatCurrency(slotProps.data.outstanding_amount) }}</span>
            </template>
          </Column>
          <Column field="outstanding_installments" header="งวดคงค้าง" :sortable="true"></Column>
          <Column field="phone_number" header="เบอร์โทร"></Column>
          <Column field="follow_up_date" header="วันที่ติดตามถัดไป" :sortable="true">
            <template #body="slotProps">
              <Badge :value="formatDate(slotProps.data.follow_up_date)" :severity="getFollowUpSeverity(slotProps.data.follow_up_date)"></Badge>
            </template>
          </Column>
          <Column field="status" header="สถานะ">
            <template #body="slotProps">
               <Tag :value="slotProps.data.status" :severity="getStatusSeverity(slotProps.data.status)"></Tag>
            </template>
          </Column>
          <Column header="จัดการ">
            <template #body="slotProps">
              <Button icon="pi pi-history" outlined rounded severity="info" class="mr-2" @click="openNotices(slotProps.data)" style="margin-right: 0.5rem" title="ประวัติการติดตาม" />
              <Button icon="pi pi-pencil" outlined rounded class="mr-2" @click="editDebtor(slotProps.data)" style="margin-right: 0.5rem" title="แก้ไขข้อมูล" />
              <Button icon="pi pi-trash" outlined rounded severity="danger" @click="confirmDeleteDebtor(slotProps.data)" title="ลบข้อมูล" />
            </template>
          </Column>
          <template #empty>
            <div class="p-text-center p-p-4" style="text-align: center; padding: 2rem;">ไม่พบข้อมูลลูกหนี้</div>
          </template>
        </DataTable>
      </template>
    </Card>

    <!-- Debtor Dialog -->
    <Dialog v-model:visible="debtorDialog" :style="{width: '600px'}" header="รายละเอียดลูกหนี้" :modal="true" class="p-fluid">
      <div class="formgrid grid">
        <div class="field col">
            <label for="full_name">ชื่อ-นามสกุล</label>
            <InputText id="full_name" v-model.trim="debtor.full_name" required="true" autofocus :class="{'p-invalid': submitted && !debtor.full_name}" />
            <small class="p-error" v-if="submitted && !debtor.full_name" style="color: red;">จำเป็นต้องกรอกชื่อ</small>
        </div>
        <div class="field col">
            <label for="agency">หน่วยงาน</label>
            <InputText id="agency" v-model.trim="debtor.agency" />
        </div>
        <div class="field col">
            <label for="branch_id">สาขา</label>
            <Dropdown id="branch_id" v-model="debtor.branch_id" :options="branches" optionLabel="name" optionValue="id" placeholder="เลือกสาขา" :class="{'p-invalid': submitted && !debtor.branch_id}" />
            <small class="p-error" v-if="submitted && !debtor.branch_id" style="color: red;">จำเป็นต้องเลือกสาขา</small>
        </div>
      </div>
      
      <div class="formgrid grid">
        <div class="field col">
            <label for="outstanding_amount">ยอดหนี้คงค้าง</label>
            <InputNumber id="outstanding_amount" v-model="debtor.outstanding_amount" mode="currency" currency="THB" locale="th-TH" :class="{'p-invalid': submitted && !debtor.outstanding_amount}" />
            <small class="p-error" v-if="submitted && !debtor.outstanding_amount" style="color: red;">จำเป็นต้องกรอกยอดหนี้</small>
        </div>
        <div class="field col">
            <label for="outstanding_installments">งวดคงค้าง</label>
            <InputNumber id="outstanding_installments" v-model="debtor.outstanding_installments" />
        </div>
        <div class="field col">
            <label for="phone_number">เบอร์โทร</label>
            <InputText id="phone_number" v-model="debtor.phone_number" />
        </div>
      </div>

      <div class="formgrid grid">
        <div class="field col">
            <label for="follow_up_date">วันที่ต้องติดตามถัดไป</label>
            <Calendar id="follow_up_date" v-model="debtor.follow_up_date_obj" dateFormat="yy-mm-dd" :showIcon="true" :class="{'p-invalid': submitted && !debtor.follow_up_date_obj}" />
            <small class="p-error" v-if="submitted && !debtor.follow_up_date_obj" style="color: red;">จำเป็นต้องเลือกวันที่</small>
        </div>
        <div class="field col">
            <label for="status">สถานะ</label>
            <Dropdown id="status" v-model="debtor.status" :options="statuses" placeholder="เลือกสถานะ" />
        </div>
      </div>

      <template #footer>
        <Button label="ยกเลิก" icon="pi pi-times" class="p-button-text" @click="hideDialog" />
        <Button label="บันทึก" icon="pi pi-check" class="p-button-primary" @click="saveDebtor" />
      </template>
    </Dialog>

    <!-- Notice Dialog (Follow-ups) -->
    <Dialog v-model:visible="noticeDialog" :style="{width: '700px'}" header="ประวัติการติดตามหนี้" :modal="true" class="p-fluid">
      <div class="notice-container">
        <div class="new-notice-section">
          <h3 style="margin-top: 0;">บันทึกการติดตามล่าสุด</h3>
          <div class="formgrid grid">
            <div class="field col">
              <label>สถานะการโทร <span style="color:red">*</span></label>
              <Dropdown v-model="newNotice.status" :options="noticeStatuses" placeholder="เลือกสถานะ" />
            </div>
            <div class="field col">
              <label>วันที่นัดติดตามถัดไป</label>
              <Calendar v-model="newNotice.next_follow_up_date" dateFormat="yy-mm-dd" :showIcon="true" placeholder="ระบุวันที่" />
            </div>
          </div>
          <div class="field">
            <label>รายละเอียด/สิ่งที่คุย (Notes)</label>
            <Textarea v-model="newNotice.note" rows="3" placeholder="ระบุรายละเอียดการเจรจา..." />
          </div>
          <Button label="บันทึกการติดตาม" icon="pi pi-save" @click="saveNotice" :loading="savingNotice" />
        </div>

        <Divider />

        <div class="timeline-section" style="margin-top: 1.5rem;">
          <h3>ประวัติย้อนหลัง</h3>
          <Timeline :value="notices">
            <template #content="slotProps">
              <small style="color: #64748b;">{{ formatDateTime(slotProps.item.created_at) }}</small>
              <br />
              <Tag :value="slotProps.item.status" :severity="getStatusSeverity(slotProps.item.status)" style="margin: 0.5rem 0;"></Tag>
              <p v-if="slotProps.item.note" style="margin: 0; font-size: 0.95rem;">{{ slotProps.item.note }}</p>
              <p v-if="slotProps.item.next_follow_up_date" style="margin: 0.5rem 0 0 0; font-size: 0.85rem; color: #d97706; font-weight: 500;">
                  <i class="pi pi-calendar mr-1"></i> นัดโทรครั้งถัดไป: {{ formatDate(slotProps.item.next_follow_up_date) }}
              </p>
            </template>
          </Timeline>
          <div v-if="notices.length === 0" style="text-align: center; padding: 2rem; color: #94a3b8;">
            ยังไม่มีประวัติการติดตามสำหรับลูกหนี้รายนี้
          </div>
        </div>
      </div>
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
import InputNumber from 'primevue/inputnumber';
import Dropdown from 'primevue/dropdown';
import Calendar from 'primevue/calendar';
import Card from 'primevue/card';
import Tag from 'primevue/tag';
import Badge from 'primevue/badge';
import Textarea from 'primevue/textarea';
import Timeline from 'primevue/timeline';
import Divider from 'primevue/divider';

const debtors = ref([]);
const branches = ref([]);
const debtorDialog = ref(false);
const debtor = ref({});
const submitted = ref(false);
const selectedBranch = ref(null);
const selectedStatus = ref(null);
const selectedInstallments = ref(null);

const noticeDialog = ref(false);
const notices = ref([]);
const newNotice = ref({});
const savingNotice = ref(false);
const activeDebtorForNotice = ref(null);

const noticeStatuses = ref([
    'รับสาย - ยืนยันชำระ (ระบุวันชัดเจน)',
    'รับสาย - ขอเลื่อน/บ่ายเบี่ยง (ระบุเหตุผล)',
    'ไม่รับสาย (ครั้งที่ 1-2)',
    'ไม่รับสายเกิน 3 ครั้ง (เตรียมส่งจดหมาย Notice / ลงพื้นที่)',
    'เบอร์ผิด / ยกเลิกบริการ / บล็อคเบอร์',
    'ฝากข้อความผ่านบุคคลที่ 3 (คนอื่นรับสายแทน)',
    'ปิดบัญชี / ชำระเรียบร้อยแล้ว'
]);

const statuses = ref([
    'ชำระหนี้ปกติ',
    'หนี้ค้างชำระ',
    'ค้าง 1 เดือน', 
    'ค้าง 2 เดือน', 
    'ค้างเกิน 3 เดือน',
    'ปรับปรุงโครงสร้างตามศักยภาพ',
    'ยื่น Notice ภายใน 30 วัน',
    'ยื่นฟ้อง ภายใน 7 วัน',
    'ขึ้นศาล ภายใน 30 วัน',
    'สืบทรัพย์ ภายใน 7 วัน',
    'บังคับคดี (ยึด/อายัด)',
    'งดบังคับคดี (กรณีผ่อนชำระ)',
    'ถอนบังคับคดี (กรณีปิดบัญชี)'
]);

const fetchDebtors = async () => {
    try {
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
        let url = `${apiUrl}/api/debtors?`;
        if (selectedBranch.value) url += `branch_id=${selectedBranch.value}&`;
        if (selectedStatus.value) url += `status=${selectedStatus.value}&`;
        if (selectedInstallments.value !== null && selectedInstallments.value !== '') url += `outstanding_installments=${selectedInstallments.value}&`;
        const response = await axios.get(url);
        debtors.value = response.data;
    } catch (error) {
        console.error("Error fetching debtors", error);
    }
};

const fetchBranches = async () => {
    try {
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
        const response = await axios.get(`${apiUrl}/api/branches`);
        branches.value = response.data;
    } catch (error) {
        console.error("Error fetching branches", error);
    }
};

const resetFilters = () => {
    selectedBranch.value = null;
    selectedStatus.value = null;
    selectedInstallments.value = null;
    fetchDebtors();
};

const formatCurrency = (value) => {
    if(value == null) return "0.00";
    return value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
};

const formatDate = (dateString) => {
    if (!dateString) return '-';
    return dateString.split('T')[0];
};

const formatDateTime = (dateString) => {
    if (!dateString) return '-';
    const d = new Date(dateString);
    return `${d.toLocaleDateString('th-TH')} ${d.toLocaleTimeString('th-TH')}`;
};

const getStatusSeverity = (status) => {
    switch (status) {
        case 'ชำระหนี้ปกติ': case 'งดบังคับคดี (กรณีผ่อนชำระ)': case 'ถอนบังคับคดี (กรณีปิดบัญชี)': case 'ปิดบัญชี / ชำระเรียบร้อยแล้ว': case 'รับสาย - ยืนยันชำระ (ระบุวันชัดเจน)': return 'success';
        case 'ค้าง 1 เดือน': case 'ค้าง 2 เดือน': case 'ปรับปรุงโครงสร้างตามศักยภาพ': case 'หนี้ค้างชำระ': case 'รับสาย - ขอเลื่อน/บ่ายเบี่ยง (ระบุเหตุผล)': case 'ไม่รับสาย (ครั้งที่ 1-2)': return 'warning';
        case 'ค้างเกิน 3 เดือน': case 'ยื่น Notice ภายใน 30 วัน': case 'ยื่นฟ้อง ภายใน 7 วัน': case 'ขึ้นศาล ภายใน 30 วัน': case 'สืบทรัพย์ ภายใน 7 วัน': case 'บังคับคดี (ยึด/อายัด)': case 'ไม่รับสายเกิน 3 ครั้ง (เตรียมส่งจดหมาย Notice / ลงพื้นที่)': case 'เบอร์ผิด / ยกเลิกบริการ / บล็อคเบอร์': return 'danger';
        case 'ฝากข้อความผ่านบุคคลที่ 3 (คนอื่นรับสายแทน)': return 'info';
        default: return 'info';
    }
};

const getFollowUpSeverity = (dateString) => {
    if(!dateString) return 'info';
    const followDate = new Date(dateString);
    const today = new Date();
    today.setHours(0,0,0,0);
    followDate.setHours(0,0,0,0);
    
    if (followDate.getTime() === today.getTime()) return 'warn';
    if (followDate < today) return 'danger';
    return 'success';
};

const openNew = () => {
    debtor.value = { status: 'ค้าง 1 เดือน', outstanding_installments: 1 };
    submitted.value = false;
    debtorDialog.value = true;
};

const hideDialog = () => {
    debtorDialog.value = false;
    submitted.value = false;
};

const saveDebtor = async () => {
    submitted.value = true;
    
    // Process date
    let formattedDate = '';
    if (debtor.value.follow_up_date_obj) {
        const d = debtor.value.follow_up_date_obj;
        formattedDate = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}T00:00:00Z`;
    }

    if (debtor.value.full_name && debtor.value.branch_id && debtor.value.outstanding_amount && formattedDate) {
        const payload = {
            ...debtor.value,
            follow_up_date: formattedDate
        };
        
        try {
            const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
            if (debtor.value.id) {
                await axios.put(`${apiUrl}/api/debtors/${debtor.value.id}`, payload);
            } else {
                await axios.post(`${apiUrl}/api/debtors`, payload);
            }
            debtorDialog.value = false;
            debtor.value = {};
            fetchDebtors();
        } catch (error) {
            console.error("Error saving debtor", error);
        }
    }
};

const editDebtor = (d) => {
    debtor.value = { ...d, follow_up_date_obj: new Date(d.follow_up_date) };
    debtorDialog.value = true;
};

const confirmDeleteDebtor = async (d) => {
    if(confirm(`ยืนยันการลบลูกหนี้ ${d.full_name}?`)) {
        try {
            const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
            await axios.delete(`${apiUrl}/api/debtors/${d.id}`);
            fetchDebtors();
        } catch (error) {
            console.error("Error deleting debtor", error);
        }
    }
};

const openNotices = async (d) => {
    activeDebtorForNotice.value = d;
    newNotice.value = { status: null, note: '', next_follow_up_date: null };
    await fetchNotices(d.id);
    noticeDialog.value = true;
};

const fetchNotices = async (debtorId) => {
    try {
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
        const response = await axios.get(`${apiUrl}/api/debtors/${debtorId}/notices`);
        notices.value = response.data || [];
    } catch (error) {
        console.error("Error fetching notices", error);
    }
};

const saveNotice = async () => {
    if (!newNotice.value.status) {
        alert("กรุณาเลือกสถานะการโทร");
        return;
    }
    savingNotice.value = true;
    
    let formattedDate = null;
    if (newNotice.value.next_follow_up_date) {
        const d = newNotice.value.next_follow_up_date;
        formattedDate = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}T00:00:00Z`;
    }

    const payload = {
        status: newNotice.value.status,
        note: newNotice.value.note,
        next_follow_up_date: formattedDate
    };

    try {
        const apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080';
        await axios.post(`${apiUrl}/api/debtors/${activeDebtorForNotice.value.id}/notices`, payload);
        await fetchNotices(activeDebtorForNotice.value.id);
        fetchDebtors(); // refresh table because status/follow_up_date might have changed
        newNotice.value = { status: null, note: '', next_follow_up_date: null };
    } catch (error) {
        console.error("Error saving notice", error);
    } finally {
        savingNotice.value = false;
    }
};

onMounted(() => {
    fetchBranches();
    fetchDebtors();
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

.filter-toolbar {
    display: flex;
    gap: 1.5rem;
    margin-bottom: 2rem;
    padding-bottom: 1.5rem;
    border-bottom: 1px solid #e2e8f0;
    align-items: center;
}

.grid {
    display: flex;
    gap: 1.5rem;
}
.col {
    flex: 1;
}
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

.font-bold { font-weight: 600; }
.text-primary { color: #4f46e5; }
</style>
