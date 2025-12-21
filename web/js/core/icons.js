/**
 * Icon System
 * Helper functions for creating and managing Lucide icons
 */

/**
 * Create an icon element
 * @param {string} name - Lucide icon name
 * @param {object} attrs - Additional attributes
 * @returns {HTMLElement}
 */
export function icon(name, attrs = {}) {
    const i = document.createElement('i');
    i.setAttribute('data-lucide', name);

    // Set default size if not provided
    if (!attrs.size && !attrs.width && !attrs.height) {
        attrs.size = '20';
    }

    // Apply attributes
    Object.entries(attrs).forEach(([key, value]) => {
        if (key === 'class') {
            i.className = value;
        } else if (key === 'size') {
            i.setAttribute('width', value);
            i.setAttribute('height', value);
        } else {
            i.setAttribute(key, value);
        }
    });

    // Initialize icon immediately if lucide is loaded
    if (window.lucide) {
        window.lucide.createIcons({ icons: { [name]: window.lucide[name] } });
    }

    return i;
}

/**
 * Initialize all icons in a container
 */
export function initIcons(container = document.body) {
    if (window.lucide) {
        window.lucide.createIcons();
    } else {
        // Wait for lucide to load
        const checkLucide = setInterval(() => {
            if (window.lucide) {
                window.lucide.createIcons();
                clearInterval(checkLucide);
            }
        }, 100);
    }
}

/**
 * Get file type icon name
 */
export function getFileIcon(file) {
    if (file.isDir) return 'folder';

    const type = file.fileType || getFileTypeFromName(file.name);

    const iconMap = {
        audio: 'music',
        image: 'image',
        video: 'film',
        document: 'file-text',
        pdf: 'file-text',
        archive: 'archive',
        code: 'code',
        spreadsheet: 'file-spreadsheet',
        presentation: 'presentation'
    };

    return iconMap[type] || 'file';
}

/**
 * Get file type from filename
 */
function getFileTypeFromName(filename) {
    const ext = filename.split('.').pop().toLowerCase();

    const audioExts = ['mp3', 'wav', 'flac', 'm4a', 'ogg', 'aac', 'wma', 'opus'];
    const imageExts = ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp', 'svg', 'heic'];
    const videoExts = ['mp4', 'mkv', 'avi', 'mov', 'wmv', 'flv', 'webm'];
    const documentExts = ['doc', 'docx', 'odt', 'rtf', 'txt'];
    const archiveExts = ['zip', 'rar', '7z', 'tar', 'gz'];
    const codeExts = ['js', 'ts', 'py', 'java', 'cpp', 'c', 'go', 'rs', 'html', 'css'];

    if (ext === 'pdf') return 'pdf';
    if (audioExts.includes(ext)) return 'audio';
    if (imageExts.includes(ext)) return 'image';
    if (videoExts.includes(ext)) return 'video';
    if (documentExts.includes(ext)) return 'document';
    if (archiveExts.includes(ext)) return 'archive';
    if (codeExts.includes(ext)) return 'code';

    return 'file';
}

/**
 * Common icons used throughout the app
 */
export const icons = {
    // Navigation
    home: 'home',
    dashboard: 'layout-dashboard',
    music: 'music',
    photos: 'image',
    videos: 'film',
    files: 'folder',
    settings: 'settings',

    // Actions
    upload: 'upload',
    download: 'download',
    delete: 'trash-2',
    edit: 'edit-2',
    copy: 'copy',
    cut: 'scissors',
    paste: 'clipboard',
    search: 'search',
    refresh: 'refresh-cw',
    add: 'plus',
    close: 'x',
    check: 'check',

    // Player
    play: 'play',
    pause: 'pause',
    next: 'skip-forward',
    previous: 'skip-back',
    shuffle: 'shuffle',
    repeat: 'repeat',
    repeatOne: 'repeat-1',
    volume: 'volume-2',
    volumeMuted: 'volume-x',

    // File operations
    folder: 'folder',
    folderOpen: 'folder-open',
    file: 'file',
    fileText: 'file-text',
    fileMusic: 'music',
    fileImage: 'image',
    fileVideo: 'film',

    // UI
    menu: 'menu',
    moreVertical: 'more-vertical',
    moreHorizontal: 'more-horizontal',
    chevronRight: 'chevron-right',
    chevronLeft: 'chevron-left',
    chevronDown: 'chevron-down',
    chevronUp: 'chevron-up',
    arrowUp: 'arrow-up',
    arrowDown: 'arrow-down',
    arrowLeft: 'arrow-left',
    arrowRight: 'arrow-right',
    harddrive: 'hard-drive',

    // Status
    info: 'info',
    warning: 'alert-triangle',
    error: 'alert-circle',
    success: 'check-circle',
    loading: 'loader',

    // View modes
    grid: 'grid',
    list: 'list',

    // User
    user: 'user',
    logout: 'log-out',
    login: 'log-in'
};
