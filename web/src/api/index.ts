import request from './request'
import type {
  Admin,
  Member,
  MemberStats,
  MemberListResponse,
  Announcement,
  AnnouncementListResponse,
  FriendRequestListResponse,
  FriendshipListResponse,
  MessageListResponse,
  MessageStats,
  LoginResponse,
} from './types'

export const adminApi = {
  login(username: string, password: string): Promise<LoginResponse> {
    return request.post('/admin/auth/login', { username, password })
  },

  logout(): Promise<void> {
    return request.post('/admin/auth/logout')
  },

  getProfile(): Promise<Admin> {
    return request.get('/admin/auth/profile')
  },
}

export const memberApi = {
  list(params: {
    page?: number
    page_size?: number
    search?: string
    status?: string
    gender?: string
  }): Promise<MemberListResponse> {
    return request.get('/admin/members', { params })
  },

  get(id: number): Promise<Member> {
    return request.get(`/admin/members/${id}`)
  },

  create(data: Partial<Member>): Promise<Member> {
    return request.post('/admin/members', data)
  },

  update(id: number, data: Partial<Member>): Promise<Member> {
    return request.put(`/admin/members/${id}`, data)
  },

  delete(id: number): Promise<void> {
    return request.delete(`/admin/members/${id}`)
  },

  getStats(): Promise<MemberStats> {
    return request.get('/admin/members/stats')
  },

  getFriends(id: number): Promise<{ total: number; friends: Member[] }> {
    return request.get(`/admin/members/${id}/friends`)
  },
}

export const announcementApi = {
  list(params: {
    page?: number
    page_size?: number
    type?: string
    status?: string
  }): Promise<AnnouncementListResponse> {
    return request.get('/admin/announcements', { params })
  },

  get(id: number): Promise<Announcement> {
    return request.get(`/admin/announcements/${id}`)
  },

  create(data: Partial<Announcement>): Promise<Announcement> {
    return request.post('/admin/announcements', data)
  },

  update(id: number, data: Partial<Announcement>): Promise<Announcement> {
    return request.put(`/admin/announcements/${id}`, data)
  },

  delete(id: number): Promise<void> {
    return request.delete(`/admin/announcements/${id}`)
  },

  publish(id: number): Promise<Announcement> {
    return request.put(`/admin/announcements/${id}/publish`)
  },
}

export const friendApi = {
  listRequests(params: {
    page?: number
    page_size?: number
    type?: string
    status?: string
  }): Promise<FriendRequestListResponse> {
    return request.get('/admin/friend-requests', { params })
  },

  listFriendships(params: {
    page?: number
    page_size?: number
    type?: string
    member_id?: number
  }): Promise<FriendshipListResponse> {
    return request.get('/admin/friendships', { params })
  },
}

export const messageApi = {
  list(params: {
    page?: number
    page_size?: number
    member_id?: number
    from_member_id?: number
    to_member_id?: number
  }): Promise<MessageListResponse> {
    return request.get('/admin/messages', { params })
  },

  getStats(): Promise<MessageStats> {
    return request.get('/admin/messages/stats')
  },
}

export * from './types'
