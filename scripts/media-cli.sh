#!/bin/bash
# Link Media Software - Advanced CLI Tool
# A powerful command-line interface for managing your media server

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
WHITE='\033[1;37m'
GRAY='\033[0;90m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# Configuration
API_URL="http://localhost:8080"
CONFIG_FILE="data/config.conf"
TOKEN_FILE="$HOME/.mediaserver_token"

# Logo
show_logo() {
    echo -e "${CYAN}╔═══════════════════════════════════════════════════════╗${NC}"
    echo -e "${CYAN}║${NC}  ${BOLD}${PURPLE}██╗     ██╗███╗   ██╗██╗  ██╗    ███╗   ███╗███████╗${NC}  ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}  ${BOLD}${PURPLE}██║     ██║████╗  ██║██║ ██╔╝    ████╗ ████║██╔════╝${NC}  ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}  ${BOLD}${PURPLE}██║     ██║██╔██╗ ██║█████╔╝     ██╔████╔██║███████╗${NC}  ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}  ${BOLD}${PURPLE}██║     ██║██║╚██╗██║██╔═██╗     ██║╚██╔╝██║╚════██║${NC}  ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}  ${BOLD}${PURPLE}███████╗██║██║ ╚████║██║  ██╗    ██║ ╚═╝ ██║███████║${NC}  ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}  ${BOLD}${PURPLE}╚══════╝╚═╝╚═╝  ╚═══╝╚═╝  ╚═╝    ╚═╝     ╚═╝╚══════╝${NC}  ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}                                                       ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}           ${BOLD}Link Media Software v2.0${NC}                   ${CYAN}║${NC}"
    echo -e "${CYAN}║${NC}           Advanced CLI Tool                          ${CYAN}║${NC}"
    echo -e "${CYAN}╚═══════════════════════════════════════════════════════╝${NC}"
    echo ""
}

# Help menu
show_help() {
    echo -e "${BOLD}${BLUE}📋 Available Commands:${NC}\n"

    echo -e "${GREEN}Server Management:${NC}"
    echo -e "  ${CYAN}status${NC}              Show server status and info"
    echo -e "  ${CYAN}start${NC}               Start the media server"
    echo -e "  ${CYAN}stop${NC}                Stop the media server"
    echo -e "  ${CYAN}restart${NC}             Restart the media server"
    echo -e "  ${CYAN}logs${NC}                Show server logs"
    echo ""

    echo -e "${GREEN}Media Operations:${NC}"
    echo -e "  ${CYAN}list <location>${NC}     List files (music|pictures|videos)"
    echo -e "  ${CYAN}search <query>${NC}      Search for files"
    echo -e "  ${CYAN}play <file>${NC}         Play a media file"
    echo -e "  ${CYAN}info <file>${NC}         Show file information"
    echo -e "  ${CYAN}upload <file>${NC}       Upload a file"
    echo ""

    echo -e "${GREEN}User Management:${NC}"
    echo -e "  ${CYAN}users${NC}               List all users"
    echo -e "  ${CYAN}adduser${NC}             Create a new user"
    echo -e "  ${CYAN}deluser <user>${NC}      Delete a user"
    echo -e "  ${CYAN}passwd <user>${NC}       Change user password"
    echo ""

    echo -e "${GREEN}Playlists:${NC}"
    echo -e "  ${CYAN}playlists${NC}           List all playlists"
    echo -e "  ${CYAN}playlist <name>${NC}     Show playlist contents"
    echo -e "  ${CYAN}newplaylist${NC}         Create new playlist"
    echo ""

    echo -e "${GREEN}Configuration:${NC}"
    echo -e "  ${CYAN}config${NC}              Show configuration"
    echo -e "  ${CYAN}set <key> <val>${NC}     Set configuration value"
    echo -e "  ${CYAN}backup${NC}              Backup all data"
    echo -e "  ${CYAN}restore <file>${NC}      Restore from backup"
    echo ""

    echo -e "${GREEN}Statistics:${NC}"
    echo -e "  ${CYAN}stats${NC}               Show media statistics"
    echo -e "  ${CYAN}activity${NC}            Show recent activity"
    echo -e "  ${CYAN}storage${NC}             Show storage usage"
    echo ""

    echo -e "${GREEN}Other:${NC}"
    echo -e "  ${CYAN}help${NC}                Show this help message"
    echo -e "  ${CYAN}version${NC}             Show version information"
    echo -e "  ${CYAN}shell${NC}               Enter interactive shell mode"
    echo -e "  ${CYAN}exit${NC}                Exit the CLI"
    echo ""
}

# Server status
server_status() {
    echo -e "${BLUE}🖥️  Server Status:${NC}"

    if pgrep -f "mediaserver" > /dev/null; then
        echo -e "  Status: ${GREEN}● Running${NC}"
        PID=$(pgrep -f "mediaserver")
        echo -e "  PID: ${CYAN}$PID${NC}"

        # Check if port is listening
        if ss -tlnp 2>/dev/null | grep -q ":8080"; then
            echo -e "  Port: ${GREEN}8080 (listening)${NC}"
        fi

        # Uptime
        if [ -f "/proc/$PID/stat" ]; then
            UPTIME=$(ps -p $PID -o etime= | tr -d ' ')
            echo -e "  Uptime: ${CYAN}$UPTIME${NC}"
        fi
    else
        echo -e "  Status: ${RED}● Stopped${NC}"
    fi

    echo ""

    # Configuration
    if [ -f "$CONFIG_FILE" ]; then
        echo -e "${BLUE}📁 Media Paths:${NC}"
        grep "_path=" "$CONFIG_FILE" 2>/dev/null | while read line; do
            KEY=$(echo "$line" | cut -d'=' -f1)
            VAL=$(echo "$line" | cut -d'=' -f2)
            echo -e "  $KEY: ${CYAN}$VAL${NC}"
        done
    fi

    echo ""
}

# List files
list_files() {
    local location=${1:-music}
    echo -e "${BLUE}📂 Listing $location:${NC}\n"

    # Use Go CLI if available
    if [ -f "./mediaserver" ]; then
        ./mediaserver --mode cli <<< "list $location" 2>/dev/null | grep -v "MediaServer CLI" | grep -v "Type 'help'" | grep -v "^>"
    else
        echo -e "${YELLOW}Server not built. Run: go build -o mediaserver${NC}"
    fi
}

# Show statistics
show_stats() {
    echo -e "${BLUE}📊 Media Statistics:${NC}\n"

    # Count files
    for dir in "Music" "Pictures" "Videos"; do
        path=$(grep "${dir,,}_path=" "$CONFIG_FILE" 2>/dev/null | cut -d'=' -f2)
        if [ -d "$path" ]; then
            count=$(find "$path" -type f 2>/dev/null | wc -l)
            size=$(du -sh "$path" 2>/dev/null | cut -f1)
            echo -e "  ${dir}: ${CYAN}$count files${NC} (${GRAY}$size${NC})"
        fi
    done

    echo ""
}

# Activity logs
show_activity() {
    echo -e "${BLUE}📋 Recent Activity:${NC}\n"

    if [ -f "data/access.log" ]; then
        tail -20 "data/access.log" | while read line; do
            # Parse JSON and display nicely
            action=$(echo "$line" | grep -o '"action":"[^"]*"' | cut -d'"' -f4)
            user=$(echo "$line" | grep -o '"username":"[^"]*"' | cut -d'"' -f4)
            time=$(echo "$line" | grep -o '"timestamp":"[^"]*"' | cut -d'"' -f4 | cut -d'T' -f2 | cut -d'.' -f1)

            echo -e "  ${GRAY}$time${NC} ${CYAN}$user${NC} → ${GREEN}$action${NC}"
        done
    else
        echo -e "  ${YELLOW}No activity logs found${NC}"
    fi

    echo ""
}

# List users
list_users() {
    echo -e "${BLUE}👥 Users:${NC}\n"

    if [ -f "users.json" ]; then
        if command -v jq >/dev/null 2>&1; then
            jq -r '.[] | "  \(.username) (\(.email))"' users.json
        else
            echo -e "${YELLOW}jq not found. Showing raw users.json.${NC}"
            cat users.json
        fi
    else
        echo -e "${YELLOW}No users.json found.${NC}"
    fi

    echo ""
}

# Start server
start_server() {
    if pgrep -f "mediaserver" > /dev/null; then
        echo -e "${YELLOW}⚠️  Server is already running${NC}"
        return
    fi

    echo -e "${GREEN}🚀 Starting server...${NC}"

    if [ -f "./mediaserver" ]; then
        nohup ./mediaserver -mode server > data/server.log 2>&1 &
        sleep 2

        if pgrep -f "mediaserver" > /dev/null; then
            echo -e "${GREEN}✓ Server started successfully${NC}"
            echo -e "  Access at: ${CYAN}http://localhost:8080${NC}"
        else
            echo -e "${RED}✗ Server failed to start${NC}"
            echo -e "  Check logs: tail -f data/server.log"
        fi
    else
        echo -e "${RED}✗ Server binary not found${NC}"
        echo -e "  Run: ${CYAN}go build -o mediaserver${NC}"
    fi
}

# Stop server
stop_server() {
    if ! pgrep -f "mediaserver" > /dev/null; then
        echo -e "${YELLOW}⚠️  Server is not running${NC}"
        return
    fi

    echo -e "${YELLOW}🛑 Stopping server...${NC}"
    killall -TERM mediaserver 2>/dev/null
    sleep 1

    if ! pgrep -f "mediaserver" > /dev/null; then
        echo -e "${GREEN}✓ Server stopped${NC}"
    else
        echo -e "${RED}✗ Force killing...${NC}"
        killall -9 mediaserver 2>/dev/null
    fi
}

# Interactive shell
interactive_shell() {
    show_logo
    echo -e "${GRAY}Type 'help' for commands, 'exit' to quit${NC}\n"

    while true; do
        echo -ne "${PURPLE}media>${NC} "
        read -r cmd args

        case "$cmd" in
            exit|quit) break ;;
            help) show_help ;;
            status) server_status ;;
            start) start_server ;;
            stop) stop_server ;;
            restart) stop_server; sleep 1; start_server ;;
            list) list_files "$args" ;;
            users) list_users ;;
            stats) show_stats ;;
            activity) show_activity ;;
            logs) tail -f data/server.log ;;
            clear) clear; show_logo ;;
            "") continue ;;
            *) echo -e "${RED}Unknown command: $cmd${NC}" ;;
        esac

        echo ""
    done

    echo -e "${CYAN}Goodbye!${NC}"
}

# Main command handler
main() {
    case "$1" in
        ""| shell) interactive_shell ;;
        help|-h|--help) show_help ;;
        status) server_status ;;
        start) start_server ;;
        stop) stop_server ;;
        restart) stop_server; sleep 1; start_server ;;
        list) list_files "$2" ;;
        stats) show_stats ;;
        activity) show_activity ;;
        logs) tail -f data/server.log ;;
        version) echo "Link Media Software v2.0" ;;
        *) echo -e "${RED}Unknown command: $1${NC}"; show_help ;;
    esac
}

# Run
main "$@"
