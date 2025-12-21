package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	colorReset   = "\033[0m"
	colorPrimary = "\033[38;5;51m"  // Bright cyan - sigma vibes
	colorAccent  = "\033[38;5;201m" // Hot pink - alpha energy
	colorInfo    = "\033[38;5;45m"  // Electric blue
	colorCommand = "\033[38;5;46m"  // Neon green
	colorWarn    = "\033[38;5;226m" // Golden yellow
	colorError   = "\033[38;5;196m"
	colorSuccess = "\033[38;5;82m"  // Lime green
	colorBold    = "\033[1m"
	colorDim     = "\033[2m"
)

var logBuffer = NewLogBuffer(300)

// Fast stats cache to avoid slow rescans
var statsCache struct {
	sync.RWMutex
	musicCount    int
	picturesCount int
	videoCount    int
	totalSize     int64
	lastUpdate    time.Time
	updating      bool
	lastError     string
	lastErrorAt   time.Time
}

type cliCommand struct {
	Name    string
	Aliases []string
	Usage   string
	Summary string
	Details []string
}

var cliCommands = []cliCommand{
	{
		Name:    "status",
		Usage:   "status",
		Summary: "Show server status and media roots",
	},
	{
		Name:    "paths",
		Usage:   "paths",
		Summary: "Show configured media paths",
	},
	{
		Name:    "stats",
		Usage:   "stats",
		Summary: "Show cached library counts and storage size",
	},
	{
		Name:    "list",
		Aliases: []string{"ls"},
		Usage:   "list <music|pictures|videos|documents> [path]",
		Summary: "List files in a location",
		Details: []string{
			"Locations: music, pictures, videos, documents",
			"Example: list music \"Artist/Album\"",
		},
	},
	{
		Name:    "tree",
		Usage:   "tree <music|pictures|videos|documents> [path]",
		Summary: "Show directory tree for a location",
		Details: []string{
			"Locations: music, pictures, videos, documents",
			"Example: tree videos Movies",
		},
	},
	{
		Name:    "logs",
		Usage:   "logs [n]",
		Summary: "Show runtime log lines",
	},
	{
		Name:    "accesslogs",
		Usage:   "accesslogs [n]",
		Summary: "Show access log entries",
	},
	{
		Name:    "users",
		Usage:   "users",
		Summary: "Show active sessions",
	},
	{
		Name:    "config",
		Usage:   "config [get <key>]",
		Summary: "Show configuration or a single key",
		Details: []string{
			"Example: config get server_port",
		},
	},
	{
		Name:    "extensions",
		Usage:   "extensions",
		Summary: "List installed extensions",
	},
	{
		Name:    "refresh",
		Usage:   "refresh",
		Summary: "Refresh caches and stats",
	},
	{
		Name:    "clear",
		Aliases: []string{"cls"},
		Usage:   "clear",
		Summary: "Clear the screen",
	},
	{
		Name:    "help",
		Usage:   "help [command]",
		Summary: "Show help for commands",
	},
	{
		Name:    "exit",
		Aliases: []string{"quit"},
		Usage:   "exit",
		Summary: "Quit the CLI",
	},
}

func init() {
	log.SetOutput(io.MultiWriter(os.Stderr, logBuffer))

	// Start background stats updater
	go func() {
		time.Sleep(2 * time.Second) // Wait for server to start
		updateStatsCache()
		ticker := time.NewTicker(30 * time.Second)
		for range ticker.C {
			updateStatsCache()
		}
	}()
}

func runCLI(args []string) {
	serverDone := make(chan error, 1)
	serverFinished := make(chan struct{})
	var serverErr error

	go func() {
		serverDone <- startServer()
	}()
	go func() {
		serverErr = <-serverDone
		close(serverFinished)
	}()

	select {
	case <-serverFinished:
		if serverErr != nil {
			fmt.Printf("%sServer failed to start:%s %v\n", colorWarn, colorReset, serverErr)
		}
	default:
	}

	defer func() {
		shutdownServer()
		<-serverFinished
	}()

	go func() {
		<-serverFinished
		if serverErr != nil {
			fmt.Printf("\n%sServer error:%s %v\n", colorWarn, colorReset, serverErr)
		}
	}()

	splitMode := false
	filtered := make([]string, 0, len(args))

	for _, arg := range args {
		if arg == "--split" || arg == "-split" {
			splitMode = true
			continue
		}
		filtered = append(filtered, arg)
	}

	if splitMode {
		runSplitScreenCLI()
		return
	}

	if len(filtered) > 0 {
		exit, output := processCLICommand(filtered)
		for _, line := range output {
			fmt.Println(line)
		}
		if exit {
			return
		}
	}

	fmt.Println(colorPrimary + "MediaServer CLI" + colorReset)
	fmt.Println("Type 'help' to see commands, 'exit' to quit. Use '--split' for the dashboard mode.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(colorAccent + "> " + colorReset)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Printf("\n%sInput error:%s %v\n", colorError, colorReset, err)
			} else {
				fmt.Println()
			}
			return
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		exit, output := processCLICommand(strings.Fields(line))
		for _, item := range output {
			fmt.Println(item)
		}

		if exit {
			return
		}
	}
}

func processCLICommand(tokens []string) (bool, []string) {
	if len(tokens) == 0 {
		return false, nil
	}

	cmdToken := strings.ToLower(tokens[0])
	cmd := resolveCommand(cmdToken)
	switch cmd {
	case "exit", "quit":
		return true, []string{colorWarn + "Exiting CLI" + colorReset}
	case "help":
		if len(tokens) > 1 {
			return false, commandHelpLines(strings.ToLower(tokens[1]))
		}
		return false, helpLines()
	case "status":
		return false, serverStatusLines()
	case "paths":
		return false, serverPathsLines()
	case "stats":
		return false, statsLines()
	case "list":
		if len(tokens) < 2 {
			return false, []string{colorWarn + "Usage: list <music|pictures|videos|documents> [path]" + colorReset}
		}
		location := tokens[1]
		rel := strings.Join(tokens[2:], " ")
		lines, err := directoryListingLines(location, rel)
		if err != nil {
			return false, []string{colorError + err.Error() + colorReset, colorDim + "Tip: use 'help list' for examples." + colorReset}
		}
		return false, lines
	case "tree":
		if len(tokens) < 2 {
			return false, []string{colorWarn + "Usage: tree <music|pictures|videos|documents> [path]" + colorReset}
		}
		location := tokens[1]
		rel := strings.Join(tokens[2:], " ")
		lines, err := directoryTreeLines(location, rel)
		if err != nil {
			return false, []string{colorError + err.Error() + colorReset, colorDim + "Tip: use 'help tree' for examples." + colorReset}
		}
		return false, lines
	case "logs":
		limit := parseOptionalInt(tokens, 1, 40)
		return false, runtimeLogLines(limit)
	case "accesslogs":
		limit := parseOptionalInt(tokens, 1, 40)
		return false, accessLogLines(limit)
	case "users":
		return false, activeUserLines()
	case "config":
		return false, configLines(tokens[1:])
	case "extensions":
		return false, extensionSummaryLines()
	case "refresh":
		updateStatsCache()
		invalidateCaches()
		return false, []string{colorSuccess + "Caches refreshed." + colorReset}
	case "clear":
		clearScreen()
		return false, nil
	default:
		return false, unknownCommandLines(cmdToken)
	}
}

func helpLines() []string {
	lines := []string{colorPrimary + "Available commands:" + colorReset}
	for _, cmd := range cliCommands {
		lines = append(lines, fmt.Sprintf("  %s%-12s%s %s", colorAccent, cmd.Name, colorReset, cmd.Summary))
	}
	lines = append(lines, "")
	lines = append(lines, "Tip: run with '--split' for a dashboard view.")
	return lines
}

func commandHelpLines(name string) []string {
	cmd, ok := findCommand(name)
	if !ok {
		return unknownCommandLines(name)
	}
	lines := []string{
		colorPrimary + "Command: " + cmd.Name + colorReset,
		"Usage: " + cmd.Usage,
	}
	if len(cmd.Aliases) > 0 {
		lines = append(lines, "Aliases: "+strings.Join(cmd.Aliases, ", "))
	}
	if len(cmd.Details) > 0 {
		lines = append(lines, "")
		lines = append(lines, cmd.Details...)
	}
	return lines
}

func findCommand(name string) (cliCommand, bool) {
	name = strings.ToLower(name)
	for _, cmd := range cliCommands {
		if cmd.Name == name {
			return cmd, true
		}
		for _, alias := range cmd.Aliases {
			if alias == name {
				return cmd, true
			}
		}
	}
	return cliCommand{}, false
}

func resolveCommand(name string) string {
	if cmd, ok := findCommand(name); ok {
		return cmd.Name
	}
	return name
}

func unknownCommandLines(cmd string) []string {
	lines := []string{fmt.Sprintf("%sUnknown command:%s %s", colorWarn, colorReset, cmd)}
	if suggestions := suggestCommands(cmd); len(suggestions) > 0 {
		lines = append(lines, colorInfo+"Did you mean:"+colorReset+" "+strings.Join(suggestions, ", "))
	}
	lines = append(lines, "Type 'help' to see available commands.")
	return lines
}

func suggestCommands(input string) []string {
	input = strings.ToLower(input)
	if len(input) < 2 {
		return nil
	}
	var matches []string
	for _, cmd := range cliCommands {
		if strings.HasPrefix(cmd.Name, input) || strings.Contains(cmd.Name, input) {
			matches = append(matches, cmd.Name)
		}
	}
	return matches
}

func serverStatusLines() []string {
	config := GetConfig()
	lines := []string{
		colorInfo + "Server status:" + colorReset,
		fmt.Sprintf("  Port:          %d", config.ServerPort),
		fmt.Sprintf("  Auth required: %t", config.AuthRequired),
		fmt.Sprintf("  FTP:           %s", formatProtocolStatus(config.EnableFTP, config.FTPPort)),
		fmt.Sprintf("  SFTP:          %s", formatProtocolStatus(config.EnableSFTP, config.SFTPPort)),
		fmt.Sprintf("  SMB:           %s", formatToggleStatus(config.EnableSMB)),
		fmt.Sprintf("  NFS:           %s", formatToggleStatus(config.EnableNFS)),
		"",
		colorInfo + "Media locations:" + colorReset,
		fmt.Sprintf("  Music:     %s", MUSIC_PATH),
		fmt.Sprintf("  Pictures:  %s", PICTURES_PATH),
		fmt.Sprintf("  Videos:    %s", VIDEOS_PATH),
		fmt.Sprintf("  Documents: %s", config.DocumentsPath),
	}
	return lines
}

func serverPathsLines() []string {
	config := GetConfig()
	return []string{
		colorInfo + "Configured paths:" + colorReset,
		fmt.Sprintf("  Music:     %s", MUSIC_PATH),
		fmt.Sprintf("  Pictures:  %s", PICTURES_PATH),
		fmt.Sprintf("  Videos:    %s", VIDEOS_PATH),
		fmt.Sprintf("  Documents: %s", config.DocumentsPath),
	}
}

func statsLines() []string {
	lines := []string{colorInfo + "Cached library stats:" + colorReset}
	lines = append(lines, getSystemStatsFast()...)
	if errLine := getStatsErrorLine(); errLine != "" {
		lines = append(lines, errLine)
	}
	lines = append(lines, colorDim+"Updated "+getTimeSinceUpdate()+colorReset)
	return lines
}

func activeUserLines() []string {
	lines := []string{colorInfo + "Active sessions:" + colorReset}
	lines = append(lines, getActiveUsers()...)
	return lines
}

func configLines(args []string) []string {
	if len(args) >= 2 && strings.EqualFold(args[0], "get") {
		key := strings.ToLower(args[1])
		value, ok := configValue(key)
		if !ok {
			return []string{colorWarn + "Unknown config key: " + key + colorReset}
		}
		return []string{fmt.Sprintf("%s%s%s = %s", colorAccent, key, colorReset, value)}
	}
	return configSummaryLines()
}

func configSummaryLines() []string {
	config := GetConfig()
	return []string{
		colorInfo + "Configuration summary:" + colorReset,
		fmt.Sprintf("  Server port:      %d", config.ServerPort),
		fmt.Sprintf("  Auth required:    %t", config.AuthRequired),
		fmt.Sprintf("  Max upload size:  %s", humanReadableSize(config.MaxUploadSize)),
		fmt.Sprintf("  Cache enabled:    %t", config.CacheEnabled),
		fmt.Sprintf("  List cache:       %t (TTL %ds)", config.ListCacheEnabled, config.ListCacheTTLSeconds),
		fmt.Sprintf("  Metadata cache:   %t (max %d)", config.MetadataCacheEnabled, config.MetadataCacheMaxEntries),
		fmt.Sprintf("  Search max:       %d", config.SearchMaxResults),
		fmt.Sprintf("  Protocols:        FTP %s, SFTP %s, SMB %s, NFS %s",
			onOff(config.EnableFTP), onOff(config.EnableSFTP), onOff(config.EnableSMB), onOff(config.EnableNFS)),
	}
}

func configValue(key string) (string, bool) {
	config := GetConfig()
	switch key {
	case "server_port":
		return fmt.Sprintf("%d", config.ServerPort), true
	case "music_path":
		return config.MusicPath, true
	case "pictures_path":
		return config.PicturesPath, true
	case "video_path":
		return config.VideoPath, true
	case "documents_path":
		return config.DocumentsPath, true
	case "max_upload_size":
		return fmt.Sprintf("%d", config.MaxUploadSize), true
	case "enable_transcode":
		return fmt.Sprintf("%t", config.EnableTranscode), true
	case "transcode_quality":
		return config.TranscodeQuality, true
	case "thumbnail_size":
		return fmt.Sprintf("%d", config.ThumbnailSize), true
	case "cache_enabled":
		return fmt.Sprintf("%t", config.CacheEnabled), true
	case "cache_path":
		return config.CachePath, true
	case "log_level":
		return config.LogLevel, true
	case "allowed_origins":
		return strings.Join(config.AllowedOrigins, ","), true
	case "session_timeout":
		return fmt.Sprintf("%d", config.SessionTimeout), true
	case "max_sessions":
		return fmt.Sprintf("%d", config.MaxSessions), true
	case "enable_metrics":
		return fmt.Sprintf("%t", config.EnableMetrics), true
	case "theme_default":
		return config.ThemeDefault, true
	case "layout_default":
		return config.LayoutDefault, true
	case "enable_ftp":
		return fmt.Sprintf("%t", config.EnableFTP), true
	case "ftp_port":
		return fmt.Sprintf("%d", config.FTPPort), true
	case "enable_sftp":
		return fmt.Sprintf("%t", config.EnableSFTP), true
	case "sftp_port":
		return fmt.Sprintf("%d", config.SFTPPort), true
	case "enable_smb":
		return fmt.Sprintf("%t", config.EnableSMB), true
	case "enable_nfs":
		return fmt.Sprintf("%t", config.EnableNFS), true
	case "auth_required":
		return fmt.Sprintf("%t", config.AuthRequired), true
	case "master_config_path":
		return config.MasterConfigPath, true
	case "list_cache_enabled":
		return fmt.Sprintf("%t", config.ListCacheEnabled), true
	case "list_cache_ttl_seconds":
		return fmt.Sprintf("%d", config.ListCacheTTLSeconds), true
	case "metadata_cache_enabled":
		return fmt.Sprintf("%t", config.MetadataCacheEnabled), true
	case "metadata_cache_max_entries":
		return fmt.Sprintf("%d", config.MetadataCacheMaxEntries), true
	case "metadata_lazy":
		return fmt.Sprintf("%t", config.MetadataLazy), true
	case "fast_list_threshold":
		return fmt.Sprintf("%d", config.FastListThreshold), true
	case "search_max_results":
		return fmt.Sprintf("%d", config.SearchMaxResults), true
	}
	return "", false
}

func formatProtocolStatus(enabled bool, port int) string {
	if !enabled {
		return "disabled"
	}
	return fmt.Sprintf("enabled (port %d)", port)
}

func formatToggleStatus(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}

func onOff(enabled bool) string {
	if enabled {
		return "on"
	}
	return "off"
}

func serverSummaryLines() []string {
	config := GetConfig()
	authMode := "optional"
	if config.AuthRequired {
		authMode = "required"
	}
	return []string{
		fmt.Sprintf("Port: %d", config.ServerPort),
		fmt.Sprintf("Auth: %s", authMode),
		fmt.Sprintf("FTP: %s", formatProtocolStatus(config.EnableFTP, config.FTPPort)),
		fmt.Sprintf("SFTP: %s", formatProtocolStatus(config.EnableSFTP, config.SFTPPort)),
		fmt.Sprintf("SMB: %s", formatToggleStatus(config.EnableSMB)),
		fmt.Sprintf("NFS: %s", formatToggleStatus(config.EnableNFS)),
	}
}

func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func directoryListingLines(location, rel string) ([]string, error) {
	base, err := determineBasePath(location)
	if err != nil {
		return nil, err
	}

	full, err := resolvePath(base, rel)
	if err != nil {
		return nil, err
	}

	files, err := listDirectory(full, fmt.Sprintf("/files/%s", location), normalizeRelativePath(rel), location)
	if err != nil {
		return nil, err
	}

	if len(files) == 0 {
		return []string{"(empty)"}, nil
	}

	lines := []string{fmt.Sprintf("Listing %s/%s", location, normalizeRelativePath(rel))}
	for _, file := range files {
		typeLabel := "DIR"
		size := "-"
		if !file.IsDir {
			typeLabel = strings.ToUpper(file.FileType)
			size = humanReadableSize(file.Size)
		}
		lines = append(lines, fmt.Sprintf("%-4s %-8s %s", typeLabel, size, file.RelativePath))
	}

	return lines, nil
}

func directoryTreeLines(location, rel string) ([]string, error) {
	base, err := determineBasePath(location)
	if err != nil {
		return nil, err
	}

	full, err := resolvePath(base, rel)
	if err != nil {
		return nil, err
	}

	node, err := buildDirectoryTree(full, normalizeRelativePath(rel), 0)
	if err != nil {
		return nil, err
	}

	var lines []string
	appendTreeLines(&lines, node, 0)
	return lines, nil
}

func appendTreeLines(lines *[]string, node *DirectoryNode, depth int) {
	if node == nil {
		return
	}
	indent := strings.Repeat("  ", depth)
	*lines = append(*lines, fmt.Sprintf("%s- %s", indent, node.Name))
	for _, child := range node.Children {
		appendTreeLines(lines, child, depth+1)
	}
}

func runtimeLogLines(limit int) []string {
	entries := logBuffer.Latest(limit)
	if len(entries) == 0 {
		return []string{"No runtime logs yet."}
	}

	result := []string{colorInfo + "Recent runtime logs:" + colorReset}
	for _, entry := range entries {
		result = append(result, colorizeLogLine(entry))
	}
	return result
}

func accessLogLines(limit int) []string {
	file, err := os.Open(accessLogFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{"No access logs recorded yet."}
		}
		return []string{colorError + fmt.Sprintf("Failed to read access log: %v", err) + colorReset}
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return []string{colorError + fmt.Sprintf("Failed to scan access log: %v", err) + colorReset}
	}

	if len(lines) == 0 {
		return []string{"No access logs recorded yet."}
	}

	start := 0
	if limit > 0 && len(lines) > limit {
		start = len(lines) - limit
	}

	result := []string{colorInfo + "Recent access logs:" + colorReset}
	for _, line := range lines[start:] {
		var entry AccessLog
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			result = append(result, line)
			continue
		}
		result = append(result, fmt.Sprintf("%s %s %-8s %s",
			entry.Timestamp.Format("15:04:05"), entry.IP, entry.Action, entry.Resource))
	}

	return result
}

func parseOptionalInt(tokens []string, idx int, def int) int {
	if len(tokens) <= idx {
		return def
	}
	if v, err := strconv.Atoi(tokens[idx]); err == nil {
		return v
	}
	return def
}

type LogBuffer struct {
	mu      sync.RWMutex
	entries []string
	max     int
}

func NewLogBuffer(max int) *LogBuffer {
	return &LogBuffer{max: max}
}

func (lb *LogBuffer) Write(p []byte) (int, error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	for _, line := range strings.Split(string(p), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		lb.entries = append(lb.entries, trimmed)
		if len(lb.entries) > lb.max {
			lb.entries = lb.entries[len(lb.entries)-lb.max:]
		}
	}
	return len(p), nil
}

func (lb *LogBuffer) Latest(n int) []string {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	if n <= 0 || n > len(lb.entries) {
		n = len(lb.entries)
	}
	start := len(lb.entries) - n
	if start < 0 {
		start = 0
	}
	result := make([]string, len(lb.entries[start:]))
	copy(result, lb.entries[start:])
	return result
}

func colorizeLogLine(line string) string {
	switch {
	case strings.Contains(strings.ToUpper(line), "ERROR"):
		return colorError + line + colorReset
	case strings.Contains(strings.ToUpper(line), "WARN"):
		return colorWarn + line + colorReset
	default:
		return line
	}
}

type historyEntry struct {
	Command string
	Output  []string
}

func runSplitScreenCLI() {
	reader := bufio.NewReader(os.Stdin)
	history := make([]historyEntry, 0, 32)

	for {
		renderSplitScreen(history)
		fmt.Print(colorAccent + "\n> " + colorReset)
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println()
			return
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		tokens := strings.Fields(line)
		exit, output := processCLICommand(tokens)
		history = append(history, historyEntry{Command: line, Output: output})
		if len(history) > 24 {
			history = history[len(history)-24:]
		}

		if exit {
			renderSplitScreen(history)
			fmt.Println(colorWarn + "Bye!" + colorReset)
			return
		}
	}
}

func renderSplitScreen(history []historyEntry) {
	fmt.Print("\033[2J\033[H")

	// SIGMA Header
	fmt.Println(colorBold + colorPrimary + "╔═══════════════════════════════════════════════════════════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorBold + colorPrimary + "║" + colorReset + "                    " + colorBold + colorAccent + "⚡ LINK MEDIA SERVER v3.0 ⚡" + colorReset + " - " + colorSuccess + "SIGMA DASHBOARD" + colorReset + "                                  " + colorBold + colorPrimary + "║" + colorReset)
	fmt.Println(colorBold + colorPrimary + "╚═══════════════════════════════════════════════════════════════════════════════════════════════════════════════╝" + colorReset)

	// Server Status
	fmt.Println(colorBold + colorInfo + "\nSERVER STATUS" + colorReset)
	for _, line := range serverSummaryLines() {
		fmt.Println("  " + line)
	}

	// System Stats (FAST - using cache)
	fmt.Println(colorBold + colorInfo + "\n⚡ SYSTEM STATS" + colorReset + colorDim + " (updated " + getTimeSinceUpdate() + ")" + colorReset)
	statsLines := getSystemStatsFast()
	for _, line := range statsLines {
		fmt.Println("  " + line)
	}
	if errLine := getStatsErrorLine(); errLine != "" {
		fmt.Println("  " + errLine)
	}

	// Active Users
	fmt.Println(colorBold + colorInfo + "\n👑 SIGMA USERS ONLINE" + colorReset)
	userLines := getActiveUsers()
	for _, line := range userLines {
		fmt.Println("  " + line)
	}

	fmt.Println("\n" + colorPrimary + "╔═══════════════════════════════════════════════════════════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorPrimary + "║  " + colorCommand + "COMMAND HISTORY" + colorReset + "                                    │  " + colorWarn + "LIVE LOGS" + colorReset + "                                             " + colorPrimary + "║" + colorReset)
	fmt.Println(colorPrimary + "╠═══════════════════════════════════════════════════════════════════════════════════════════════════════════════╣" + colorReset)

	leftLines := flattenHistory(history)
	rightLines := runtimeLogLines(12)

	maxLines := len(leftLines)
	if len(rightLines) > maxLines {
		maxLines = len(rightLines)
	}
	if maxLines < 12 {
		maxLines = 12
	}

	leftWidth := 58
	for i := 0; i < maxLines; i++ {
		left := ""
		right := ""
		if i < len(leftLines) {
			left = leftLines[i]
		}
		if i < len(rightLines) {
			right = rightLines[i]
		}
		fmt.Print(colorPrimary + "║  " + colorReset)
		fmt.Printf("%-*s", leftWidth, truncateForDisplay(left, leftWidth))
		fmt.Print(colorPrimary + " │  " + colorReset)
		fmt.Print(truncateForDisplay(right, 52))
		fmt.Println(colorPrimary + "  ║" + colorReset)
	}

	fmt.Println(colorPrimary + "╚═══════════════════════════════════════════════════════════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println(colorInfo + "Commands: " + colorAccent + "status" + colorInfo + " | " + colorAccent + "paths" + colorInfo + " | " + colorAccent + "list" + colorInfo + " | " + colorAccent + "tree" + colorInfo + " | " + colorAccent + "stats" + colorInfo + " | " + colorAccent + "users" + colorInfo + " | " + colorAccent + "logs" + colorInfo + " | " + colorAccent + "accesslogs" + colorInfo + " | " + colorAccent + "config" + colorInfo + " | " + colorAccent + "refresh" + colorInfo + " | " + colorAccent + "clear" + colorInfo + " | " + colorAccent + "help" + colorInfo + " | " + colorAccent + "exit" + colorReset)
}

func flattenHistory(history []historyEntry) []string {
	var lines []string
	for _, entry := range history {
		lines = append(lines, colorCommand+"> "+entry.Command+colorReset)
		for _, out := range entry.Output {
			lines = append(lines, "  "+out)
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "Run a command to get started!")
	}
	return lines
}

func humanReadableSize(size int64) string {
	if size <= 0 {
		return "0B"
	}
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%dB", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func updateStatsCache() {
	statsCache.Lock()
	if statsCache.updating {
		statsCache.Unlock()
		return
	}
	statsCache.updating = true
	statsCache.Unlock()

	defer func() {
		statsCache.Lock()
		statsCache.updating = false
		statsCache.lastUpdate = time.Now()
		statsCache.Unlock()
	}()

	musicCount := 0
	picturesCount := 0
	videoCount := 0
	totalSize := int64(0)
	var errors []string

	// Count music files
	if files, err := listDirectory(MUSIC_PATH, "/files/music", "", "music"); err == nil {
		for _, f := range files {
			if !f.IsDir {
				if f.FileType == "audio" {
					musicCount++
				} else if f.FileType == "video" {
					videoCount++
				}
				totalSize += f.Size
			}
		}
	} else {
		errors = append(errors, fmt.Sprintf("music: %v", err))
	}

	// Count picture files
	if files, err := listDirectory(PICTURES_PATH, "/files/pictures", "", "pictures"); err == nil {
		for _, f := range files {
			if !f.IsDir {
				if f.FileType == "image" {
					picturesCount++
				} else if f.FileType == "video" {
					videoCount++
				}
				totalSize += f.Size
			}
		}
	} else {
		errors = append(errors, fmt.Sprintf("pictures: %v", err))
	}

	// Count video files from Videos directory
	if files, err := listDirectory(VIDEOS_PATH, "/files/videos", "", "videos"); err == nil {
		for _, f := range files {
			if !f.IsDir {
				videoCount++
				totalSize += f.Size
			}
		}
	} else {
		errors = append(errors, fmt.Sprintf("videos: %v", err))
	}

	statsCache.Lock()
	statsCache.musicCount = musicCount
	statsCache.picturesCount = picturesCount
	statsCache.videoCount = videoCount
	statsCache.totalSize = totalSize
	statsCache.lastError = strings.Join(errors, "; ")
	if len(errors) > 0 {
		statsCache.lastErrorAt = time.Now()
	} else {
		statsCache.lastErrorAt = time.Time{}
	}
	statsCache.Unlock()
}

func getSystemStatsFast() []string {
	statsCache.RLock()
	musicCount := statsCache.musicCount
	picturesCount := statsCache.picturesCount
	videoCount := statsCache.videoCount
	totalSize := statsCache.totalSize
	statsCache.RUnlock()

	var stats []string
	stats = append(stats, fmt.Sprintf("🎵 Music Tracks:  %s%s%-6d%s", colorBold, colorAccent, musicCount, colorReset))
	stats = append(stats, fmt.Sprintf("🖼️  Pictures:      %s%s%-6d%s", colorBold, colorSuccess, picturesCount, colorReset))
	stats = append(stats, fmt.Sprintf("🎬 Videos:        %s%s%-6d%s", colorBold, colorPrimary, videoCount, colorReset))
	stats = append(stats, fmt.Sprintf("💾 Total Storage: %s%s%s%s", colorBold, colorInfo, humanReadableSize(totalSize), colorReset))

	return stats
}

func getStatsErrorLine() string {
	statsCache.RLock()
	lastError := statsCache.lastError
	lastErrorAt := statsCache.lastErrorAt
	statsCache.RUnlock()

	if lastError == "" {
		return ""
	}
	when := "unknown"
	if !lastErrorAt.IsZero() {
		when = lastErrorAt.Format("15:04:05")
	}
	return fmt.Sprintf("%sStats warning:%s %s (at %s)", colorWarn, colorReset, lastError, when)
}

func getTimeSinceUpdate() string {
	statsCache.RLock()
	lastUpdate := statsCache.lastUpdate
	statsCache.RUnlock()

	if lastUpdate.IsZero() {
		return "loading..."
	}

	elapsed := time.Since(lastUpdate)
	if elapsed < time.Minute {
		return fmt.Sprintf("%ds ago", int(elapsed.Seconds()))
	} else if elapsed < time.Hour {
		return fmt.Sprintf("%dm ago", int(elapsed.Minutes()))
	}
	return fmt.Sprintf("%dh ago", int(elapsed.Hours()))
}

func getActiveUsers() []string {
	var users []string

	// Get active sessions from user store
	activeSessions := userStore.GetActiveSessions()

	if len(activeSessions) == 0 {
		users = append(users, colorWarn+"No active sessions"+colorReset)
	} else {
		for username, lastSeen := range activeSessions {
			users = append(users, fmt.Sprintf("%s%s%s - last seen: %s",
				colorAccent, username, colorReset, lastSeen))
		}
	}

	return users
}

func truncateForDisplay(s string, maxLen int) string {
	// Remove ANSI color codes for length calculation
	stripped := stripAnsiCodes(s)
	if len(stripped) <= maxLen {
		return s
	}

	// Find how much of the original string to keep
	count := 0
	result := ""
	inEscape := false

	for _, r := range s {
		if r == '\033' {
			inEscape = true
		}

		if inEscape {
			result += string(r)
			if r == 'm' {
				inEscape = false
			}
			continue
		}

		if count >= maxLen-3 {
			result += "..."
			break
		}

		result += string(r)
		count++
	}

	return result
}

func stripAnsiCodes(s string) string {
	result := ""
	inEscape := false

	for _, r := range s {
		if r == '\033' {
			inEscape = true
			continue
		}

		if inEscape {
			if r == 'm' {
				inEscape = false
			}
			continue
		}

		result += string(r)
	}

	return result
}
