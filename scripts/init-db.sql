-- 会员管理系统数据库初始化脚本

-- 创建数据库（如果不存在）
-- CREATE DATABASE mini_app;

-- 管理员表
CREATE TABLE IF NOT EXISTS admins (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100),
    role VARCHAR(20) DEFAULT 'admin',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 会员表
CREATE TABLE IF NOT EXISTS members (
    id SERIAL PRIMARY KEY,
    member_no VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20) UNIQUE NOT NULL,
    email VARCHAR(100),
    avatar VARCHAR(500),
    gender VARCHAR(10),
    birthday DATE,
    bio TEXT,
    address TEXT,
    status VARCHAR(20) DEFAULT 'active',
    last_active_at TIMESTAMP,
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_members_status ON members(status);
CREATE INDEX IF NOT EXISTS idx_members_gender ON members(gender);

-- 活动公告表
CREATE TABLE IF NOT EXISTS announcements (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    type VARCHAR(20) DEFAULT 'notice',
    status VARCHAR(20) DEFAULT 'draft',
    publish_time TIMESTAMP,
    expire_time TIMESTAMP,
    created_by INTEGER REFERENCES admins(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 好友请求表
CREATE TABLE IF NOT EXISTS friend_requests (
    id SERIAL PRIMARY KEY,
    from_member_id INTEGER NOT NULL REFERENCES members(id),
    to_member_id INTEGER NOT NULL REFERENCES members(id),
    type VARCHAR(20) NOT NULL,
    message TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(from_member_id, to_member_id, type)
);

CREATE INDEX IF NOT EXISTS idx_friend_requests_to ON friend_requests(to_member_id, status);
CREATE INDEX IF NOT EXISTS idx_friend_requests_from ON friend_requests(from_member_id, status);

-- 好友关系表
CREATE TABLE IF NOT EXISTS friendships (
    id SERIAL PRIMARY KEY,
    member_id INTEGER NOT NULL REFERENCES members(id),
    friend_id INTEGER NOT NULL REFERENCES members(id),
    type VARCHAR(20) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(member_id, friend_id)
);

CREATE INDEX IF NOT EXISTS idx_friendships_member ON friendships(member_id);

-- 聊天消息表
CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,
    from_member_id INTEGER NOT NULL REFERENCES members(id),
    to_member_id INTEGER NOT NULL REFERENCES members(id),
    content TEXT NOT NULL,
    type VARCHAR(20) DEFAULT 'text',
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(from_member_id, to_member_id, created_at);
CREATE INDEX IF NOT EXISTS idx_messages_unread ON messages(to_member_id, is_read) WHERE is_read = FALSE;

-- 插入默认管理员 (密码: admin123)
INSERT INTO admins (username, password_hash, name, role)
VALUES ('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Administrator', 'admin')
ON CONFLICT (username) DO NOTHING;

-- 插入一些测试数据
INSERT INTO members (member_no, name, phone, gender, status) VALUES
    ('M202401010001', '张三', '13800138001', 'male', 'active'),
    ('M202401010002', '李四', '13800138002', 'female', 'active'),
    ('M202401010003', '王五', '13800138003', 'male', 'active')
ON CONFLICT (phone) DO NOTHING;
