<script setup>
import {onMounted, ref} from "vue";
import {useI18n} from "vue-i18n";
import {notify} from "@kyvg/vue3-notification";
import { groupStore } from "@/stores/groups";
import GroupEditModal from "@/components/GroupEditModal.vue";

const groups = groupStore()
const { t } = useI18n()
const editGroupName = ref("")

onMounted(() => {
  groups.LoadGroups()
})

async function del(name) {
  if (!confirm(t('groups.confirm-delete', { name: name }))) return
  try {
    await groups.DeleteGroup(name)
  } catch (e) {
    notify({
      title: t('groups.modal.delete-failed'),
      text: String(e),
      type: 'error',
    })
  }
}
</script>

<template>
  <GroupEditModal :groupName="editGroupName" :visible="editGroupName!==''" @close="editGroupName=''"></GroupEditModal>

  <div class="mt-4 row">
    <div class="col-12 col-lg-6">
      <h1>{{ $t('groups.headline') }}</h1>
    </div>
    <div class="col-12 col-lg-4 text-lg-end">
      <div class="form-group d-inline">
        <div class="input-group mb-3">
          <input v-model="groups.filter" class="form-control" :placeholder="$t('general.search.placeholder')" type="text">
          <button class="btn btn-primary" :title="$t('general.search.button')"><i class="fa-solid fa-search"></i></button>
        </div>
      </div>
    </div>
    <div class="col-12 col-lg-2 text-lg-end">
      <a class="btn btn-primary ms-2" href="#" :title="$t('groups.button-add-group')" @click.prevent="editGroupName='#NEW#'">
        <i class="fa fa-plus me-1"></i><i class="fa fa-object-group"></i>
      </a>
    </div>
  </div>

  <div class="mt-2 table-responsive">
    <div v-if="groups.Count===0">
      <h4>{{ $t('groups.no-group.headline') }}</h4>
      <p>{{ $t('groups.no-group.abstract') }}</p>
    </div>
    <table v-if="groups.Count!==0" id="groupTable" class="table table-sm">
      <thead>
        <tr>
          <th scope="col">{{ $t('groups.table-heading.name') }}</th>
          <th scope="col">{{ $t('groups.table-heading.description') }}</th>
          <th class="text-center" scope="col">{{ $t('groups.table-heading.peers') }}</th>
          <th scope="col"></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="group in groups.Filtered" :key="group.Name">
          <td>{{ group.Name }}</td>
          <td>{{ group.Description }}</td>
          <td class="text-center">{{ group.PeerCount }}</td>
          <td class="text-center">
            <a href="#" :title="$t('groups.button-edit-group')" @click.prevent="editGroupName=group.Name"><i class="fas fa-cog me-2"></i></a>
            <a href="#" :title="$t('groups.button-delete-group')" @click.prevent="del(group.Name)"><i class="fas fa-trash-can"></i></a>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
