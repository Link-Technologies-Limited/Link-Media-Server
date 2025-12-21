/**
 * File Manager Module
 * Features: Bulk operations, Drag-drop, Context menu, File tree
 */

import { BaseComponent } from '../components/BaseComponent.js';
import { createElement } from '../core/utils.js';
import { state } from '../core/state.js';
import { api } from '../core/api.js';
import { Modal } from '../components/Modal.js';
import { formatFileSize, formatDate, getFileType } from '../core/utils.js';
import { notifySuccess, notifyError } from '../components/Notification.js';

export class FileManager extends BaseComponent {
    constructor(container) {
        super(container);

        this.currentLocation = 'music';
        this.currentPath = this.getBasePath('music');
        this.viewMode = 'grid'; // grid, list
        this.selectedFiles = new Set();
        this.clipboard = null;
        this.clipboardOperation = null; // 'copy' or 'cut'
        this.contextMenu = null;
    }

    render() {
        const files = this.getCurrentFiles();

        return createElement('div', { class: 'file-manager' }, [
            // Toolbar
            createElement('div', { class: 'file-manager-toolbar' }, [
                createElement('div', { class: 'toolbar-left' }, [
                    createElement('select', {
                        value: this.currentLocation,
                        onChange: (e) => this.changeLocation(e.target.value)
                    }, [
                        createElement('option', { value: 'music' }, ['Music']),
                        createElement('option', { value: 'pictures' }, ['Photos']),
                        createElement('option', { value: 'videos' }, ['Videos'])
                    ]),
                    !this.isAtRoot() && createElement('button', {
                        class: 'btn',
                        onClick: () => this.navigateUp()
                    }, ['⬆ Up']),
                    createElement('button', {
                        class: 'btn btn-primary',
                        onClick: () => this.uploadFiles()
                    }, ['⬆ Upload']),
                    createElement('button', {
                        class: 'btn',
                        onClick: () => this.createFolder()
                    }, ['📁 New Folder']),
                    this.selectedFiles.size > 0 && createElement('button', {
                        class: 'btn btn-danger',
                        onClick: () => this.deleteSelected()
                    }, [`🗑 Delete (${this.selectedFiles.size})`])
                ].filter(Boolean)),
                createElement('div', { class: 'toolbar-right' }, [
                    createElement('button', {
                        class: `btn-icon ${this.viewMode === 'grid' ? 'active' : ''}`,
                        onClick: () => this.setViewMode('grid')
                    }, ['⊞']),
                    createElement('button', {
                        class: `btn-icon ${this.viewMode === 'list' ? 'active' : ''}`,
                        onClick: () => this.setViewMode('list')
                    }, ['☰']),
                    this.selectedFiles.size > 0 && createElement('button', {
                        class: 'btn',
                        onClick: () => this.clearSelection()
                    }, ['Clear Selection'])
                ].filter(Boolean))
            ]),

            // Breadcrumb
            createElement('div', { class: 'file-breadcrumb' },
                this.renderBreadcrumb()
            ),

            // Bulk Selection Bar
            this.selectedFiles.size > 0 && createElement('div', { class: 'bulk-actions-bar' }, [
                createElement('span', {}, [`${this.selectedFiles.size} items selected`]),
                createElement('div', { class: 'bulk-actions' }, [
                    createElement('button', {
                        class: 'btn btn-sm',
                        onClick: () => this.copySelected()
                    }, ['Copy']),
                    createElement('button', {
                        class: 'btn btn-sm',
                        onClick: () => this.cutSelected()
                    }, ['Cut']),
                    this.clipboard && createElement('button', {
                        class: 'btn btn-sm',
                        onClick: () => this.paste()
                    }, [`Paste (${this.clipboardOperation})`]),
                    createElement('button', {
                        class: 'btn btn-sm',
                        onClick: () => this.downloadSelected()
                    }, ['Download']),
                    createElement('button', {
                        class: 'btn btn-sm btn-danger',
                        onClick: () => this.deleteSelected()
                    }, ['Delete'])
                ].filter(Boolean))
            ]),

            // File Grid/List
            createElement('div', {
                class: `file-view file-view-${this.viewMode}`,
                onDragOver: (e) => e.preventDefault(),
                onDrop: (e) => this.handleDrop(e)
            },
                this.viewMode === 'grid'
                    ? this.renderGrid(files)
                    : this.renderList(files)
            ),

            // Context Menu (rendered separately)
            this.contextMenu && this.renderContextMenu()
        ].filter(Boolean));
    }

    renderBreadcrumb() {
        const locationLabels = {
            music: 'Music',
            pictures: 'Photos',
            videos: 'Videos'
        };
        const basePath = this.getBasePath();
        const relative = this.getRelativePath(this.currentPath);
        const breadcrumbs = [
            createElement('span', {
                class: 'breadcrumb-item',
                onClick: () => this.navigateTo(basePath)
            }, [locationLabels[this.currentLocation] || 'Library'])
        ];

        if (!relative) {
            return breadcrumbs;
        }

        let accumulated = '';
        relative.split('/').filter(Boolean).forEach((part) => {
            accumulated = accumulated ? `${accumulated}/${part}` : part;
            const target = `${basePath}/${accumulated}`;
            breadcrumbs.push(
                createElement('span', { class: 'breadcrumb-separator' }, ['/']),
                createElement('span', {
                    class: 'breadcrumb-item',
                    onClick: () => this.navigateTo(target)
                }, [part])
            );
        });

        return breadcrumbs;
    }

    renderGrid(files) {
        return files.map(file =>
            createElement('div', {
                class: `file-item ${this.selectedFiles.has(file.path) ? 'selected' : ''}`,
                onClick: (e) => this.handleFileClick(file, e),
                onContextMenu: (e) => this.showContextMenu(file, e),
                onDblClick: () => this.openFile(file),
                draggable: true,
                onDragStart: (e) => this.handleDragStart(file, e)
            }, [
                createElement('div', { class: 'file-icon' }, [
                    this.getFileIcon(file)
                ]),
                createElement('div', { class: 'file-name' }, [file.name]),
                createElement('div', { class: 'file-meta' }, [
                    formatFileSize(file.size)
                ]),
                this.selectedFiles.has(file.path) && createElement('div', {
                    class: 'file-checkbox'
                }, ['✓'])
            ].filter(Boolean))
        );
    }

    renderList(files) {
        return createElement('table', { class: 'file-table' }, [
            createElement('thead', {}, [
                createElement('tr', {}, [
                    createElement('th', { style: { width: '30px' } }),
                    createElement('th', {}, ['Name']),
                    createElement('th', {}, ['Size']),
                    createElement('th', {}, ['Type']),
                    createElement('th', {}, ['Modified']),
                    createElement('th', {}, ['Actions'])
                ])
            ]),
            createElement('tbody', {},
                files.map(file =>
                    createElement('tr', {
                        class: this.selectedFiles.has(file.path) ? 'selected' : '',
                        onClick: (e) => this.handleFileClick(file, e),
                        onContextMenu: (e) => this.showContextMenu(file, e),
                        onDblClick: () => this.openFile(file)
                    }, [
                        createElement('td', {}, [
                            createElement('input', {
                                type: 'checkbox',
                                checked: this.selectedFiles.has(file.path),
                                onClick: (e) => e.stopPropagation(),
                                onChange: () => this.toggleFileSelection(file)
                            })
                        ]),
                        createElement('td', {}, [
                            createElement('span', { class: 'file-icon-small' }, [
                                this.getFileIcon(file)
                            ]),
                            file.name
                        ]),
                        createElement('td', {}, [formatFileSize(file.size)]),
                        createElement('td', {}, [getFileType(file.name)]),
                        createElement('td', {}, [formatDate(file.modified)]),
                        createElement('td', {}, [
                            createElement('button', {
                                class: 'btn-icon',
                                onClick: (e) => {
                                    e.stopPropagation();
                                    this.renameFile(file);
                                }
                            }, ['✎']),
                            createElement('button', {
                                class: 'btn-icon',
                                onClick: (e) => {
                                    e.stopPropagation();
                                    this.downloadFile(file);
                                }
                            }, ['⬇']),
                            createElement('button', {
                                class: 'btn-icon',
                                onClick: (e) => {
                                    e.stopPropagation();
                                    this.deleteFile(file);
                                }
                            }, ['🗑'])
                        ])
                    ])
                )
            )
        ]);
    }

    renderContextMenu() {
        const { file, x, y } = this.contextMenu;

        return createElement('div', {
            class: 'context-menu',
            style: {
                position: 'fixed',
                left: `${x}px`,
                top: `${y}px`,
                zIndex: 1000
            },
            onClick: () => this.closeContextMenu()
        }, [
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => this.openFile(file)
            }, ['Open']),
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => this.renameFile(file)
            }, ['Rename']),
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => this.copyFile(file)
            }, ['Copy']),
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => this.cutFile(file)
            }, ['Cut']),
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => this.downloadFile(file)
            }, ['Download']),
            createElement('hr', {}),
            createElement('div', {
                class: 'context-menu-item danger',
                onClick: () => this.deleteFile(file)
            }, ['Delete'])
        ]);
    }

    getCurrentFiles() {
        const files = this.getLibraryItems();
        const targetParent = this.isAtRoot() ? this.getBasePath() : this.currentPath;

        return files.filter(file => this.getParentPath(file.path) === targetParent);
    }

    getFileIcon(file) {
        if (file.isDir) return '📁';
        const type = file.fileType || getFileType(file.name);
        const icons = {
            audio: '🎵',
            image: '🖼️',
            video: '🎬',
            document: '📄',
            archive: '📦',
            folder: '📁'
        };
        return icons[type] || '📄';
    }

    setViewMode(mode) {
        this.viewMode = mode;
        this.rerender();
    }

    handleFileClick(file, e) {
        if (e.ctrlKey || e.metaKey) {
            this.toggleFileSelection(file);
        } else if (e.shiftKey) {
            // TODO: Range selection
            this.toggleFileSelection(file);
        } else {
            this.clearSelection();
            this.toggleFileSelection(file);
        }
    }

    toggleFileSelection(file) {
        if (this.selectedFiles.has(file.path)) {
            this.selectedFiles.delete(file.path);
        } else {
            this.selectedFiles.add(file.path);
        }
        this.rerender();
    }

    clearSelection() {
        this.selectedFiles.clear();
        this.rerender();
    }

    showContextMenu(file, e) {
        e.preventDefault();
        this.contextMenu = {
            file,
            x: e.clientX,
            y: e.clientY
        };
        this.rerender();

        // Close on click outside
        setTimeout(() => {
            document.addEventListener('click', () => this.closeContextMenu(), { once: true });
        }, 0);
    }

    closeContextMenu() {
        this.contextMenu = null;
        this.rerender();
    }

    openFile(file) {
        if (file.isDir) {
            this.navigateTo(file.path);
            return;
        }

        if (file.location === 'music') {
            const siblings = this.getLibraryItems().filter(item =>
                !item.isDir && item.location === 'music' && this.getParentPath(item.path) === this.getParentPath(file.path)
            );
            if (siblings.length) {
                state.set('queue', siblings);
            }
            state.set('currentTrack', file);
            state.set('currentView', 'music');
        } else if (file.location === 'pictures') {
            state.set('currentView', 'photos');
        } else if (file.location === 'videos') {
            state.set('currentView', 'videos');
        }
    }

    navigateTo(path) {
        this.currentPath = this.normalizePath(path);
        this.clearSelection();
        this.rerender();
    }

    async uploadFiles() {
        const acceptMap = {
            music: 'audio/*',
            pictures: 'image/*',
            videos: 'video/*'
        };
        const uploaderMap = {
            music: (file) => api.uploadMusic(file, this.currentPath),
            pictures: (file) => api.uploadPhoto(file, this.currentPath),
            videos: (file) => api.uploadVideo(file, this.currentPath)
        };
        const uploader = uploaderMap[this.currentLocation];
        if (!uploader) return;

        const input = createElement('input', {
            type: 'file',
            multiple: true,
            accept: acceptMap[this.currentLocation] || '*/*',
            onChange: async (e) => {
                const files = Array.from(e.target.files);
                for (const file of files) {
                    try {
                        await uploader(file);
                        notifySuccess(`Uploaded ${file.name}`);
                    } catch (error) {
                        notifyError(`Failed to upload ${file.name}`);
                    }
                }
                this.refreshLibraries();
            }
        });
        input.click();
    }

    async createFolder() {
        const name = prompt('Folder name:');
        if (!name) return;

        try {
            await api.createFolder(this.currentLocation, this.currentPath, name);
            notifySuccess(`Created folder ${name}`);
            this.refreshLibraries();
        } catch (error) {
            notifyError('Failed to create folder: ' + error.message);
        }
    }

    async renameFile(file) {
        const newName = prompt('New name:', file.name);
        if (!newName || newName === file.name) return;

        try {
            if (file.location === 'pictures') {
                await api.renamePhoto(file.path, newName);
            } else if (file.location === 'videos') {
                await api.renameVideo(file.path, newName);
            } else {
                await api.renameMusic(file.path, newName);
            }
            notifySuccess(`Renamed to ${newName}`);
            this.refreshLibraries();
        } catch (error) {
            notifyError('Failed to rename: ' + error.message);
        }
    }

    copyFile(file) {
        this.clipboard = [file.path];
        this.clipboardOperation = 'copy';
        this.rerender();
    }

    cutFile(file) {
        this.clipboard = [file.path];
        this.clipboardOperation = 'cut';
        this.rerender();
    }

    copySelected() {
        this.clipboard = Array.from(this.selectedFiles);
        this.clipboardOperation = 'copy';
        this.rerender();
    }

    cutSelected() {
        this.clipboard = Array.from(this.selectedFiles);
        this.clipboardOperation = 'cut';
        this.rerender();
    }

    async paste() {
        if (!this.clipboard) return;

        for (const path of this.clipboard) {
            try {
                await this.transferClipboardItem(path, this.clipboardOperation === 'copy');
            } catch (error) {
                notifyError('Failed to paste: ' + error.message);
            }
        }

        this.clipboard = null;
        this.clipboardOperation = null;
        this.refreshLibraries();
    }

    downloadFile(file) {
        let url = file.path;
        if (file.location === 'pictures') {
            url = api.getPhotoURL(file);
        } else if (file.location === 'videos') {
            url = api.getVideoURL(file);
        } else {
            url = api.getMusicURL(file);
        }

        if (!url) return;
        const link = createElement('a', { href: url, download: file.name });
        link.click();
    }

    async downloadSelected() {
        for (const path of this.selectedFiles) {
            const file = this.findFile(path);
            if (file) this.downloadFile(file);
        }
    }

    async deleteFile(file) {
        Modal.danger('Delete File', `Are you sure you want to delete ${file.name}?`, async () => {
            try {
                await this.deleteByLocation(file);

                notifySuccess(`Deleted ${file.name}`);
                this.refreshLibraries();
            } catch (error) {
                notifyError('Failed to delete: ' + error.message);
            }
        });
    }

    async deleteSelected() {
        Modal.danger('Delete Files', `Delete ${this.selectedFiles.size} items?`, async () => {
            for (const path of this.selectedFiles) {
                const file = this.findFile(path);
                if (file) {
                    try {
                        await this.deleteByLocation(file);
                    } catch (error) {
                        console.error('Delete error:', error);
                    }
                }
            }
            notifySuccess(`Deleted ${this.selectedFiles.size} items`);
            this.clearSelection();
            this.refreshLibraries();
        });
    }

    handleDragStart(file, e) {
        e.dataTransfer.effectAllowed = 'move';
        e.dataTransfer.setData('text/plain', file.path);
    }

    handleDrop(e) {
        e.preventDefault();
        const files = e.dataTransfer.files;

        if (files.length > 0) {
            // Handle file upload
            Array.from(files).forEach(async (file) => {
                try {
                    const uploaderMap = {
                        music: () => api.uploadMusic(file, this.currentPath),
                        pictures: () => api.uploadPhoto(file, this.currentPath),
                        videos: () => api.uploadVideo(file, this.currentPath)
                    };
                    const uploader = uploaderMap[this.currentLocation];
                    if (uploader) {
                        await uploader();
                    } else {
                        throw new Error('Unsupported location');
                    }

                    notifySuccess(`Uploaded ${file.name}`);
                } catch (error) {
                    notifyError(`Failed to upload ${file.name}`);
                }
            });
            this.refreshLibraries();
        }
    }

    async refreshLibraries() {
        try {
            const [music, photos, videos] = await Promise.all([
                api.listMusic('', { recursive: true }),
                api.listPhotos('', { recursive: true }),
                api.listVideos('', { recursive: true })
            ]);

            state.set('musicLibrary', music);
            state.set('photoLibrary', photos);
            state.set('videoLibrary', videos);
            const playable = music.filter(item => !item.isDir && item.fileType === 'audio');
            if (playable.length) {
                state.set('queue', playable);
            }
            this.rerender();
        } catch (error) {
            notifyError('Failed to refresh: ' + error.message);
        }
    }

    onMount() {
        this.refreshLibraries();

        // Keyboard shortcuts
        this.keyHandler = (e) => {
            if (e.ctrlKey || e.metaKey) {
                if (e.key === 'a') {
                    e.preventDefault();
                    const files = this.getCurrentFiles();
                    files.forEach(f => this.selectedFiles.add(f.path));
                    this.rerender();
                } else if (e.key === 'c') {
                    if (this.selectedFiles.size > 0) {
                        e.preventDefault();
                        this.copySelected();
                    }
                } else if (e.key === 'x') {
                    if (this.selectedFiles.size > 0) {
                        e.preventDefault();
                        this.cutSelected();
                    }
                } else if (e.key === 'v') {
                    if (this.clipboard) {
                        e.preventDefault();
                        this.paste();
                    }
                }
            } else if (e.key === 'Delete') {
                if (this.selectedFiles.size > 0) {
                    this.deleteSelected();
                }
            }
        };

        document.addEventListener('keydown', this.keyHandler);
    }

    onUnmount() {
        if (this.keyHandler) {
            document.removeEventListener('keydown', this.keyHandler);
        }
    }

    changeLocation(location) {
        if (location === this.currentLocation) return;
        this.currentLocation = location;
        this.currentPath = this.getBasePath(location);
        this.clearSelection();
        this.rerender();
    }

    isAtRoot() {
        return this.currentPath === this.getBasePath();
    }

    navigateUp() {
        if (this.isAtRoot()) return;
        const parent = this.getParentPath(this.currentPath);
        const base = this.getBasePath();
        this.currentPath = parent.startsWith(base) ? parent : base;
        this.clearSelection();
        this.rerender();
    }

    getBasePath(location = this.currentLocation) {
        return `/files/${location}`;
    }

    normalizePath(path) {
        if (!path) return this.getBasePath();
        if (typeof path === 'string' && path.startsWith('/files/')) {
            return path;
        }
        const relative = path.replace(/^\/+/, '');
        return relative ? `${this.getBasePath()}/${relative}` : this.getBasePath();
    }

    getRelativePath(path) {
        const base = this.getBasePath();
        if (!path || !path.startsWith(base)) return '';
        return path.slice(base.length).replace(/^\/+/, '');
    }

    getLibraryItems() {
        if (this.currentLocation === 'pictures') {
            return state.get('photoLibrary') || [];
        }
        if (this.currentLocation === 'videos') {
            return state.get('videoLibrary') || [];
        }
        return state.get('musicLibrary') || [];
    }

    getParentPath(path = '') {
        if (!path) return '';
        const normalized = path.endsWith('/') && path.length > 1 ? path.slice(0, -1) : path;
        const idx = normalized.lastIndexOf('/');
        return idx <= 0 ? normalized : normalized.slice(0, idx);
    }

    getLocationFromPath(path = '') {
        if (!path.startsWith('/files/')) {
            return this.currentLocation;
        }
        const parts = path.split('/');
        return parts[2] || this.currentLocation;
    }

    async transferClipboardItem(path, copy) {
        const location = this.getLocationFromPath(path);
        if (location !== this.currentLocation) {
            throw new Error('Cannot move items between different libraries');
        }

        if (location === 'pictures') {
            return copy ? api.copyPhoto(path, this.currentPath) : api.movePhoto(path, this.currentPath);
        }
        if (location === 'videos') {
            return copy ? api.copyVideo(path, this.currentPath) : api.moveVideo(path, this.currentPath);
        }
        return copy ? api.copyMusic(path, this.currentPath) : api.moveMusic(path, this.currentPath);
    }

    deleteByLocation(file) {
        if (file.location === 'pictures') {
            return api.deletePhoto(file.path);
        }
        if (file.location === 'videos') {
            return api.deleteVideo(file.path);
        }
        return api.deleteMusic(file.path);
    }

    findFile(path) {
        const all = [
            ...(state.get('musicLibrary') || []),
            ...(state.get('photoLibrary') || []),
            ...(state.get('videoLibrary') || [])
        ];
        return all.find(f => f.path === path);
    }
}
