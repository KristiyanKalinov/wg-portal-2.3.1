import { defineStore } from 'pinia'
import {apiWrapper} from "@/helpers/fetch-wrapper";
import {notify} from "@kyvg/vue3-notification";
import { base64_url_encode } from '@/helpers/encoding';
import {peerStore} from "./peers";

const baseUrl = `/group`

export const groupStore = defineStore('groups', {
  state: () => ({
    groups: [],
    filter: "",
    fetching: false,
  }),
  getters: {
    Find: (state) => {
      return (name) => state.groups.find((g) => g.Name === name)
    },
    Count: (state) => state.groups.length,
    All: (state) => state.groups,
    Names: (state) => state.groups.map((g) => g.Name),
    Filtered: (state) => {
      const needle = (state.filter || "").toLowerCase()
      if (!needle) {
        return state.groups
      }
      return state.groups.filter((g) => {
        return (g.Name || "").toLowerCase().includes(needle) ||
          (g.Description || "").toLowerCase().includes(needle)
      })
    },
    isFetching: (state) => state.fetching,
  },
  actions: {
    setGroups(groups) {
      this.groups = groups
      this.fetching = false
    },
    async LoadGroups() {
      this.fetching = true
      return apiWrapper.get(`${baseUrl}/all`)
        .then(this.setGroups)
        .catch(error => {
          this.setGroups([])
          console.log("Failed to load groups: ", error)
          notify({
            title: "Backend Connection Failure",
            text: "Failed to load groups!",
          })
        })
    },
    async CreateGroup(formData) {
      this.fetching = true
      return apiWrapper.post(`${baseUrl}/new`, formData)
        .then(group => {
          this.groups.push(group)
          this.groups.sort((a, b) => a.Name.localeCompare(b.Name))
          this.fetching = false
        })
        .catch(error => {
          this.fetching = false
          throw new Error(error)
        })
    },
    async UpdateGroup(name, formData) {
      this.fetching = true
      return apiWrapper.put(`${baseUrl}/${base64_url_encode(name)}`, formData)
        .then(group => {
          const idx = this.groups.findIndex((g) => g.Name === name)
          if (idx >= 0) {
            this.groups[idx] = group
          }
          this.groups.sort((a, b) => a.Name.localeCompare(b.Name))
          if (name !== group.Name) {
            const peers = peerStore()
            peers.peers.forEach(p => {
              if (p.Group === name) {
                p.Group = group.Name
              }
            })
            if (peers.groupFilter === name) {
              peers.groupFilter = group.Name
            }
          }
          this.fetching = false
        })
        .catch(error => {
          this.fetching = false
          throw new Error(error)
        })
    },
    async DeleteGroup(name) {
      this.fetching = true
      return apiWrapper.delete(`${baseUrl}/${base64_url_encode(name)}`)
        .then(() => {
          this.groups = this.groups.filter(g => g.Name !== name)
          const peers = peerStore()
          peers.peers.forEach(p => {
            if (p.Group === name) {
              p.Group = ""
            }
          })
          if (peers.groupFilter === name) {
            peers.groupFilter = ""
          }
          this.fetching = false
        })
        .catch(error => {
          this.fetching = false
          throw new Error(error)
        })
    },
  }
})
