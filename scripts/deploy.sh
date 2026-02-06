#!/bin/bash

# 会员管理系统部署脚本

set -e

echo "Starting deployment..."

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 检查 Docker
check_docker() {
    if ! command -v docker &> /dev/null; then
        echo -e "${RED}Docker is not installed. Please install Docker first.${NC}"
        exit 1
    fi

    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
        echo -e "${RED}Docker Compose is not installed. Please install Docker Compose first.${NC}"
        exit 1
    fi
    echo -e "${GREEN}Docker check passed.${NC}"
}

# 构建前端
build_frontend() {
    echo -e "${YELLOW}Building frontend...${NC}"
    cd web
    npm install
    npm run build
    cd ..
    echo -e "${GREEN}Frontend build completed.${NC}"
}

# 构建后端
build_backend() {
    echo -e "${YELLOW}Building backend...${NC}"
    cd server
    go mod download
    CGO_ENABLED=0 GOOS=linux go build -o ../bin/server ./cmd/main.go
    cd ..
    echo -e "${GREEN}Backend build completed.${NC}"
}

# 启动服务
start_services() {
    echo -e "${YELLOW}Starting services with Docker Compose...${NC}"
    docker compose up -d
    echo -e "${GREEN}Services started.${NC}"
}

# 停止服务
stop_services() {
    echo -e "${YELLOW}Stopping services...${NC}"
    docker compose down
    echo -e "${GREEN}Services stopped.${NC}"
}

# 查看日志
view_logs() {
    docker compose logs -f
}

# 重启服务
restart_services() {
    stop_services
    start_services
}

# 初始化数据库
init_database() {
    echo -e "${YELLOW}Initializing database...${NC}"
    docker compose exec -T postgres psql -U postgres -d mini_app < scripts/init-db.sql
    echo -e "${GREEN}Database initialized.${NC}"
}

# 显示帮助
show_help() {
    echo "Usage: $0 [command]"
    echo ""
    echo "Commands:"
    echo "  build       Build frontend and backend"
    echo "  start       Start all services"
    echo "  stop        Stop all services"
    echo "  restart     Restart all services"
    echo "  logs        View service logs"
    echo "  init-db     Initialize database"
    echo "  help        Show this help message"
}

# 主函数
main() {
    case "$1" in
        build)
            check_docker
            build_frontend
            build_backend
            ;;
        start)
            check_docker
            start_services
            ;;
        stop)
            stop_services
            ;;
        restart)
            restart_services
            ;;
        logs)
            view_logs
            ;;
        init-db)
            init_database
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            check_docker
            build_frontend
            build_backend
            start_services
            ;;
    esac
}

main "$@"
