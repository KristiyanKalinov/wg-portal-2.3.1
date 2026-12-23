<script setup>
import Modal from "./Modal.vue";
import { groupStore } from "@/stores/groups";
import { computed, ref, watch } from "vue";
import { useI18n } from 'vue-i18n';
import { notify } from "@kyvg/vue3-notification";

const { t } = useI18n()

const groups = groupStore()

const props = defineProps({
  groupName: String,
  visible: Boolean,
})

const emit = defineEmits(['close'])

const isNew = computed(() => props.groupName === '#NEW#')
const title = computed(() => isNew.value ? t('groups.modal.new') : t('groups.modal.edit'))

const formData = ref({ Name: "", Description: "" })
const isSaving = ref(false)
const isDeleting = ref(false)

watch(() => props.visible, (newValue, oldValue) => {
  if (oldValue === false && newValue === true) {
    const existing = isNew.value ? undefined : groups.Find(props.groupName)
    formData.value = {
      Name: existing ? existing.Name : "",
      Description: existing ? existing.Description : "",
    }
  }
})

function close() {
  formData.value = { Name: "", Description: "" }
  emit('close')
}

async function save() {
  if (isSaving.value) return
  isSaving.value = true
  try {
    if (isNew.value) {
      await groups.CreateGroup(formData.value)
    } else {
      await groups.UpdateGroup(props.groupName, formData.value)
    }
    close()
  } catch (e) {
    notify({
      title: t('groups.modal.save-failed'),
      text: String(e),
      type: 'error',
    })
  } finally {
    isSaving.value = false
  }
}

async function del() {
  if (isDeleting.value) return
  if (!confirm(t('groups.confirm-delete', { name: props.groupName }))) return
  isDeleting.value = true
  try {
    await groups.DeleteGroup(props.groupName)
    close()
  } catch (e) {
    notify({
      title: t('groups.modal.delete-failed'),
      text: String(e),
      type: 'error',
    })
  } finally {
    isDeleting.value = false
  }
}
</script>

<template>
  <Modal :title="title" :visible="visible" @close="close">
    <template #default>
      <div class="form-group">
        <label class="form-label mt-4" for="groupName">{{ $t('groups.modal.name.label') }}</label>
        <input id="groupName" type="text" class="form-control" :placeholder="$t('groups.modal.name.placeholder')"
          maxlength="64" required v-model="formData.Name">
      </div>
      <div class="form-group">
        <label class="form-label mt-4" for="groupDescription">{{ $t('groups.modal.description.label') }}</label>
        <input id="groupDescription" type="text" class="form-control"
          :placeholder="$t('groups.modal.description.placeholder')" maxlength="255" v-model="formData.Description">
      </div>
    </template>
    <template #footer>
      <div class="flex-fill text-start">
        <button v-if="!isNew" class="btn btn-danger me-1" type="button" @click.prevent="del" :disabled="isDeleting">
          <span v-if="isDeleting" class="spinner-border spinner-border-sm me-1" role="status" aria-hidden="true"></span>
          {{ $t('general.delete') }}
        </button>
      </div>
      <button class="btn btn-primary me-1" type="button" @click.prevent="save" :disabled="isSaving || !formData.Name.trim()">
        <span v-if="isSaving" class="spinner-border spinner-border-sm me-1" role="status" aria-hidden="true"></span>
        {{ $t('general.save') }}
      </button>
      <button class="btn btn-secondary" type="button" @click.prevent="close">{{ $t('general.close') }}</button>
    </template>
  </Modal>
</template>
