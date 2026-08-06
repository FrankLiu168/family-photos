import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../api'
import { useAuthStore } from './auth'

export interface Album {
  id: string
  family_id: string
  name: string
  description: string | null
  cover_photo_id: string | null
  created_by: string
  created_at: string
  updated_at: string
}

export interface Photo {
  id: string
  album_id: string
  uploader_id: string
  original_name: string
  file_name: string
  mime_type: string
  file_size: number
  width: number
  height: number
  thumb_200_path: string
  thumb_800_path: string
  created_at: string
}

export interface Family {
  id: string
  name: string
  invite_code: string
  created_at: string
  created_by: string
}

export interface FamilyMember {
  id: string
  family_id: string
  name: string
  email: string
  created_at: string
}

export const useAlbumStore = defineStore('album', () => {
  const albums = ref<Album[]>([])
  const currentAlbum = ref<Album | null>(null)
  const photos = ref<Photo[]>([])
  const family = ref<Family | null>(null)
  const members = ref<FamilyMember[]>([])

  async function fetchAlbums() {
    albums.value = await api.get<Album[]>('/albums')
  }

  async function fetchAlbum(id: string) {
    currentAlbum.value = await api.get<Album>(`/albums/${id}`)
  }

  async function createAlbum(name: string, description?: string) {
    const album = await api.post<Album>('/albums', { name, description })
    albums.value.unshift(album)
    return album
  }

  async function updateAlbum(id: string, name: string, description?: string) {
    const album = await api.put<Album>(`/albums/${id}`, { name, description })
    const idx = albums.value.findIndex((a) => a.id === id)
    if (idx !== -1) albums.value[idx] = album
    return album
  }

  async function deleteAlbum(id: string) {
    await api.delete(`/albums/${id}`)
    albums.value = albums.value.filter((a) => a.id !== id)
  }

  async function fetchPhotos(albumId: string) {
    photos.value = await api.get<Photo[]>(`/albums/${albumId}/photos`)
  }

  async function uploadPhotos(albumId: string, files: File[]) {
    const formData = new FormData()
    files.forEach((f) => formData.append('photos', f))
    const result = await api.upload<{ uploaded: any[]; errors: string[] }>(`/albums/${albumId}/photos`, formData)
    await fetchPhotos(albumId)
    return result
  }

  async function deletePhoto(photoId: string) {
    await api.delete(`/photos/${photoId}`)
    photos.value = photos.value.filter((p) => p.id !== photoId)
  }

  async function setCover(photoId: string) {
    await api.put(`/photos/${photoId}/cover`, { photo_id: photoId })
  }

  async function fetchFamily() {
    family.value = await api.get<Family>('/family')
  }

  async function fetchMembers() {
    members.value = await api.get<FamilyMember[]>('/family/members')
  }

  async function regenerateInviteCode() {
    const data: any = await api.post('/family/invite-code')
    if (family.value) family.value.invite_code = data.invite_code
  }

  async function removeMember(userId: string) {
    await api.delete(`/family/members/${userId}`)
    members.value = members.value.filter((m) => m.id !== userId)
  }

  async function leaveFamily() {
    const data: any = await api.post('/family/leave')
    family.value = null
    members.value = []
    albums.value = []
    const auth = useAuthStore()
    auth.token = data.token
    if (auth.user) auth.user.family_id = null
    localStorage.setItem('token', data.token)
    return data
  }

  async function deleteFamily() {
    const data: any = await api.post('/family/delete')
    family.value = null
    members.value = []
    albums.value = []
    const auth = useAuthStore()
    auth.token = data.token
    if (auth.user) auth.user.family_id = null
    localStorage.setItem('token', data.token)
    return data
  }

  return {
    albums, currentAlbum, photos, family, members,
    fetchAlbums, fetchAlbum, createAlbum, updateAlbum, deleteAlbum,
    fetchPhotos, uploadPhotos, deletePhoto, setCover,
    fetchFamily, fetchMembers, regenerateInviteCode, removeMember, leaveFamily, deleteFamily,
  }
})
