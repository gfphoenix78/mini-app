export interface Admin {
  id: number
  username: string
  name: string
  role: string
  created_at: string
  updated_at: string
}

export interface Member {
  id: number
  member_no: string
  name: string
  phone: string
  email: string
  avatar: string
  gender: string
  birthday: string | null
  bio: string
  address: string
  status: string
  last_active_at: string | null
  remark: string
  created_at: string
  updated_at: string
}

export interface MemberStats {
  total: number
  active: number
  inactive: number
  cancelled: number
  male_count: number
  female_count: number
  new_today: number
  new_this_week: number
}

export interface Announcement {
  id: number
  title: string
  content: string
  type: string
  status: string
  publish_time: string | null
  expire_time: string | null
  created_by: number
  creator?: Admin
  created_at: string
  updated_at: string
}

export interface FriendRequest {
  id: number
  from_member_id: number
  to_member_id: number
  type: string
  message: string
  status: string
  from_member?: Member
  to_member?: Member
  created_at: string
  updated_at: string
}

export interface Friendship {
  id: number
  member_id: number
  friend_id: number
  type: string
  member?: Member
  friend?: Member
  created_at: string
}

export interface Message {
  id: number
  from_member_id: number
  to_member_id: number
  content: string
  type: string
  is_read: boolean
  from_member?: Member
  to_member?: Member
  created_at: string
}

export interface MessageStats {
  total_messages: number
  today_messages: number
  unread_messages: number
}

export interface PaginatedResponse<T> {
  total: number
  page: number
  page_size: number
  [key: string]: T[] | number
}

export interface MemberListResponse extends PaginatedResponse<Member> {
  members: Member[]
}

export interface AnnouncementListResponse extends PaginatedResponse<Announcement> {
  announcements: Announcement[]
}

export interface FriendRequestListResponse extends PaginatedResponse<FriendRequest> {
  requests: FriendRequest[]
}

export interface FriendshipListResponse extends PaginatedResponse<Friendship> {
  friendships: Friendship[]
}

export interface MessageListResponse extends PaginatedResponse<Message> {
  messages: Message[]
}

export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

export interface LoginResponse {
  token: string
  admin: Admin
}
