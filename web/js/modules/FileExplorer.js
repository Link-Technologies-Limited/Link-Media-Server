/**
 * Professional File Explorer Module
 * Modern file browser with icons, preview panel, and advanced features
 */

import { BaseComponent } from '../components/BaseComponent.js';
import { createElement } from '../core/utils.js';
import { state } from '../core/state.js';
import { api } from '../core/api.js';
import { Modal } from '../components/Modal.js';
import { formatFileSize, formatDate, getFileType } from '../core/utils.js';
import { notifySuccess, notifyError } from '../components/Notification.js';
import { icon, getFileIcon, icons } from '../core/icons.js';

export class FileExplorer extends BaseComponent {
    constructor(container) {
        super(container);

        this.currentLocation = 'music';
        this.currentPath = this.getBasePath('music');
        this.viewMode = localStorage.getItem('fileExplorerView') || 'grid';
        this.sortBy = 'name';
        this.sortOrder = 'asc';
        this.selectedFiles = new Set();
        this.clipboard = null;
        this.clipboardOperation = null;
        this.contextMenu = null;
        this.showPreview = true;
        this.previewFile = null;
        this.searchQuery = '';
        this.filterType = 'all';
        this.isLoading = false;
    }

    render() {
        const files = this.getCurrentFiles();

        return createElement('div', { class: 'file-explorer' }, [
            // Top Toolbar
            this.renderToolbar(),

            // Main Content Area
            createElement('div', { class: 'explorer-content' }, [
                // Left: File List
                createElement('div', { class: 'explorer-main' }, [
                    // Breadcrumb + Actions
                    this.renderBreadcrumbBar(),

                    // File Grid/List
                    createElement('div', {
                        class: `file-view file-view-${this.viewMode}`,
                        onDragOver: (e) => e.preventDefault(),
                        onDrop: (e) => this.handleDrop(e)
                    },
                        files.length > 0
                            ? this.renderFileItems(files)
                            : [this.renderEmptyState()]
                    )
                ]),

                // Right: Preview Panel (collapsible)
                this.showPreview && this.renderPreviewPanel()
            ].filter(Boolean)),

            // Context Menu
            this.contextMenu && this.renderContextMenu(),

            // Selection Bar (when files selected)
            this.selectedFiles.size > 0 && this.renderSelectionBar()
        ].filter(Boolean));
    }

    renderToolbar() {
        return createElement('div', { class: 'explorer-toolbar' }, [
            // Location Selector
            createElement('div', { class: 'toolbar-section' }, [
                createElement('label', {}, ['Location']),
                createElement('div', { class: 'location-tabs' }, [
                    this.renderLocationTab('music', 'Music', 'music'),
                    this.renderLocationTab('pictures', 'Photos', 'image'),
                    this.renderLocationTab('videos', 'Videos', 'film')
                ])
            ]),

            // Instant Search Box
            createElement('div', { class: 'toolbar-section search-box' }, [
                icon(icons.search, { size: 18, class: 'search-box-icon' }),
                createElement('input', {
                    type: 'text',
                    placeholder: 'Search files...',
                    value: this.searchQuery,
                    onInput: (e) => this.handleSearch(e.target.value),
                    class: 'search-input'
                })
            ]),

            // Type Filter
            createElement('div', { class: 'toolbar-section' }, [
                createElement('select', {
                    value: this.filterType,
                    onChange: (e) => this.handleFilterChange(e.target.value),
                    class: 'filter-select'
                }, [
                    createElement('option', { value: 'all' }, ['All Types']),
                    createElement('option', { value: 'folder' }, ['Folders']),
                    createElement('option', { value: 'audio' }, ['Audio']),
                    createElement('option', { value: 'image' }, ['Images']),
                    createElement('option', { value: 'video' }, ['Videos'])
                ])
            ]),

            createElement('div', { class: 'toolbar-spacer' }),

            // Actions
            createElement('div', { class: 'toolbar-section toolbar-actions' }, [
                createElement('button', {
                    class: 'btn btn-primary btn-gradient ripple',
                    onClick: () => this.uploadFiles()
                }, [
                    icon(icons.upload, { size: 18 }),
                    createElement('span', {}, ['Upload'])
                ]),
                createElement('button', {
                    class: 'btn',
                    onClick: () => this.createFolder()
                }, [
                    icon('folder-plus', { size: 18 }),
                    createElement('span', {}, ['New Folder'])
                ]),
                createElement('button', {
                    class: 'btn btn-icon',
                    onClick: () => this.refreshLibraries(),
                    title: 'Refresh'
                }, [
                    icon(icons.refresh, { size: 18 })
                ])
            ]),

            // View Options
            createElement('div', { class: 'toolbar-section' }, [
                createElement('div', { class: 'view-switcher' }, [
                    createElement('button', {
                        class: `btn-icon ${this.viewMode === 'grid' ? 'active' : ''}`,
                        onClick: () => this.setViewMode('grid'),
                        title: 'Grid View'
                    }, [icon(icons.grid, { size: 18 })]),
                    createElement('button', {
                        class: `btn-icon ${this.viewMode === 'list' ? 'active' : ''}`,
                        onClick: () => this.setViewMode('list'),
                        title: 'List View'
                    }, [icon(icons.list, { size: 18 })]),
                    createElement('button', {
                        class: `btn-icon ${this.viewMode === 'details' ? 'active' : ''}`,
                        onClick: () => this.setViewMode('details'),
                        title: 'Details View'
                    }, [icon('align-justify', { size: 18 })])
                ]),
                createElement('button', {
                    class: `btn-icon ${this.showPreview ? 'active' : ''}`,
                    onClick: () => this.togglePreview(),
                    title: 'Toggle Preview'
                }, [icon('sidebar', { size: 18 })])
            ])
        ]);
    }

    renderLocationTab(location, label, iconName) {
        const isActive = this.currentLocation === location;
        return createElement('button', {
            class: `location-tab ${isActive ? 'active' : ''}`,
            onClick: () => this.changeLocation(location)
        }, [
            icon(iconName, { size: 18 }),
            createElement('span', {}, [label])
        ]);
    }

    renderBreadcrumbBar() {
        return createElement('div', { class: 'breadcrumb-bar' }, [
            createElement('div', { class: 'breadcrumb' }, this.renderBreadcrumb()),
            createElement('div', { class: 'breadcrumb-actions' }, [
                !this.isAtRoot() && createElement('button', {
                    class: 'btn-icon',
                    onClick: () => this.navigateUp(),
                    title: 'Go Up'
                }, [icon(icons.arrowUp, { size: 18 })]),
                createElement('div', { class: 'sort-dropdown' }, [
                    createElement('select', {
                        value: this.sortBy,
                        onChange: (e) => this.setSortBy(e.target.value),
                        class: 'sort-select'
                    }, [
                        createElement('option', { value: 'name' }, ['Name']),
                        createElement('option', { value: 'date' }, ['Date Modified']),
                        createElement('option', { value: 'size' }, ['Size']),
                        createElement('option', { value: 'type' }, ['Type'])
                    ]),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.toggleSortOrder(),
                        title: `Sort ${this.sortOrder === 'asc' ? 'Descending' : 'Ascending'}`
                    }, [icon(this.sortOrder === 'asc' ? 'arrow-up' : 'arrow-down', { size: 16 })])
                ])
            ].filter(Boolean))
        ]);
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
            icon('home', { size: 16, class: 'breadcrumb-icon' }),
            createElement('button', {
                class: 'breadcrumb-item',
                onClick: () => this.navigateTo(basePath)
            }, [locationLabels[this.currentLocation] || 'Library'])
        ];

        if (relative) {
            let accumulated = '';
            relative.split('/').filter(Boolean).forEach((part) => {
                accumulated = accumulated ? `${accumulated}/${part}` : part;
                const target = `${basePath}/${accumulated}`;
                breadcrumbs.push(
                    icon(icons.chevronRight, { size: 14, class: 'breadcrumb-separator' }),
                    createElement('button', {
                        class: 'breadcrumb-item',
                        onClick: () => this.navigateTo(target)
                    }, [part])
                );
            });
        }

        return breadcrumbs;
    }

    renderFileItems(files) {
        const sorted = this.sortFiles(files);

        if (this.viewMode === 'grid') {
            return sorted.map(file => this.renderFileCardGrid(file));
        } else if (this.viewMode === 'list') {
            return sorted.map(file => this.renderFileCardList(file));
        } else {
            return [this.renderFileTable(sorted)];
        }
    }

    renderFileCardGrid(file) {
        const isSelected = this.selectedFiles.has(file.path);
        const fileIcon = getFileIcon(file);

        return createElement('div', {
            class: `file-card hover-lift stagger-item ${isSelected ? 'selected' : ''}`,
            onClick: (e) => this.handleFileClick(file, e),
            onContextMenu: (e) => this.showContextMenu(file, e),
            onDblClick: () => this.openFile(file),
            onMouseEnter: (e) => this.showFileTooltip(file, e),
            onMouseLeave: () => this.hideFileTooltip()
        }, [
            createElement('div', { class: 'file-card-icon' }, [
                file.fileType === 'image' && file.thumbnail
                    ? createElement('img', {
                        src: api.getThumbnailURL(file.path),
                        alt: file.name,
                        class: 'file-thumbnail',
                        loading: 'lazy'
                    })
                    : icon(fileIcon, { size: 48, class: 'file-type-icon' })
            ]),
            createElement('div', { class: 'file-card-info' }, [
                createElement('div', { class: 'file-name', title: file.name }, [file.name]),
                createElement('div', { class: 'file-meta' }, [
                    file.isDir
                        ? `${file.itemCount || 0} items`
                        : formatFileSize(file.size)
                ])
            ]),
            isSelected && createElement('div', { class: 'file-selected-badge' }, [
                icon(icons.check, { size: 14 })
            ])
        ].filter(Boolean));
    }

    showFileTooltip(file, e) {
        // Set preview file for the preview panel
        if (this.showPreview && !file.isDir) {
            this.previewFile = file;
            this.rerender();
        }
    }

    hideFileTooltip() {
        // Only hide if no file is selected
        if (this.selectedFiles.size === 0 && this.showPreview) {
            this.previewFile = null;
            this.rerender();
        }
    }

    renderFileCardList(file) {
        const isSelected = this.selectedFiles.has(file.path);
        const fileIcon = getFileIcon(file);

        return createElement('div', {
            class: `file-list-item ${isSelected ? 'selected' : ''}`,
            onClick: (e) => this.handleFileClick(file, e),
            onContextMenu: (e) => this.showContextMenu(file, e),
            onDblClick: () => this.openFile(file)
        }, [
            createElement('div', { class: 'file-list-icon' }, [
                icon(fileIcon, { size: 20 })
            ]),
            createElement('div', { class: 'file-list-name' }, [file.name]),
            createElement('div', { class: 'file-list-size' }, [
                file.isDir ? '—' : formatFileSize(file.size)
            ]),
            createElement('div', { class: 'file-list-modified' }, [
                formatDate(file.modified)
            ]),
            createElement('div', { class: 'file-list-actions' }, [
                createElement('button', {
                    class: 'btn-icon-small',
                    onClick: (e) => {
                        e.stopPropagation();
                        this.previewFile = file;
                        this.rerender();
                    }
                }, [icon('eye', { size: 16 })])
            ])
        ]);
    }

    renderFileTable(files) {
        return createElement('table', { class: 'file-table' }, [
            createElement('thead', {}, [
                createElement('tr', {}, [
                    createElement('th', { style: { width: '30px' } }),
                    createElement('th', { onClick: () => this.setSortBy('name') }, [
                        'Name',
                        this.sortBy === 'name' && icon(
                            this.sortOrder === 'asc' ? 'chevron-up' : 'chevron-down',
                            { size: 14 }
                        )
                    ].filter(Boolean)),
                    createElement('th', { onClick: () => this.setSortBy('size') }, [
                        'Size',
                        this.sortBy === 'size' && icon(
                            this.sortOrder === 'asc' ? 'chevron-up' : 'chevron-down',
                            { size: 14 }
                        )
                    ].filter(Boolean)),
                    createElement('th', { onClick: () => this.setSortBy('type') }, ['Type']),
                    createElement('th', { onClick: () => this.setSortBy('date') }, [
                        'Modified',
                        this.sortBy === 'date' && icon(
                            this.sortOrder === 'asc' ? 'chevron-up' : 'chevron-down',
                            { size: 14 }
                        )
                    ].filter(Boolean)),
                    createElement('th', { style: { width: '100px' } }, ['Actions'])
                ])
            ]),
            createElement('tbody', {},
                files.map(file => this.renderFileTableRow(file))
            )
        ]);
    }

    renderFileTableRow(file) {
        const isSelected = this.selectedFiles.has(file.path);
        const fileIcon = getFileIcon(file);

        return createElement('tr', {
            class: isSelected ? 'selected' : '',
            onClick: (e) => this.handleFileClick(file, e),
            onContextMenu: (e) => this.showContextMenu(file, e),
            onDblClick: () => this.openFile(file)
        }, [
            createElement('td', {}, [
                createElement('input', {
                    type: 'checkbox',
                    checked: isSelected,
                    onChange: () => this.toggleFileSelection(file),
                    onClick: (e) => e.stopPropagation()
                })
            ]),
            createElement('td', { class: 'file-name-cell' }, [
                icon(fileIcon, { size: 18, class: 'file-icon' }),
                createElement('span', {}, [file.name])
            ]),
            createElement('td', {}, [file.isDir ? '—' : formatFileSize(file.size)]),
            createElement('td', {}, [file.isDir ? 'Folder' : (file.fileType || 'File')]),
            createElement('td', {}, [formatDate(file.modified)]),
            createElement('td', { class: 'file-actions-cell' }, [
                createElement('button', {
                    class: 'btn-icon-small',
                    onClick: (e) => {
                        e.stopPropagation();
                        this.downloadFile(file);
                    },
                    title: 'Download'
                }, [icon(icons.download, { size: 16 })]),
                createElement('button', {
                    class: 'btn-icon-small',
                    onClick: (e) => {
                        e.stopPropagation();
                        this.showContextMenu(file, e);
                    },
                    title: 'More'
                }, [icon(icons.moreVertical, { size: 16 })])
            ])
        ]);
    }

    renderEmptyState() {
        return createElement('div', { class: 'empty-state' }, [
            icon('folder-open', { size: 64, class: 'empty-icon' }),
            createElement('h3', {}, ['This folder is empty']),
            createElement('p', {}, ['Drag and drop files here or click Upload to add files']),
            createElement('button', {
                class: 'btn btn-primary',
                onClick: () => this.uploadFiles()
            }, [
                icon(icons.upload, { size: 18 }),
                createElement('span', {}, ['Upload Files'])
            ])
        ]);
    }

    renderPreviewPanel() {
        const file = this.previewFile || (this.selectedFiles.size === 1
            ? this.findFile(Array.from(this.selectedFiles)[0])
            : null);

        return createElement('div', { class: 'explorer-preview' }, [
            createElement('div', { class: 'preview-header' }, [
                createElement('h4', {}, ['Preview']),
                createElement('button', {
                    class: 'btn-icon',
                    onClick: () => this.togglePreview()
                }, [icon(icons.close, { size: 18 })])
            ]),
            file
                ? this.renderFilePreview(file)
                : createElement('div', { class: 'preview-empty' }, [
                    icon('eye-off', { size: 48 }),
                    createElement('p', {}, ['Select a file to preview'])
                ])
        ]);
    }

    renderFilePreview(file) {
        const fileIcon = getFileIcon(file);

        return createElement('div', { class: 'preview-content' }, [
            // Preview Image/Icon
            createElement('div', { class: 'preview-media' }, [
                file.fileType === 'image'
                    ? createElement('img', {
                        src: api.getThumbnailURL(file.path),
                        alt: file.name,
                        class: 'preview-image'
                    })
                    : file.fileType === 'video'
                        ? createElement('video', {
                            src: api.getVideoURL(file.path),
                            controls: true,
                            class: 'preview-video'
                        })
                        : createElement('div', { class: 'preview-icon-large' }, [
                            icon(fileIcon, { size: 80 })
                        ])
            ]),

            // File Info
            createElement('div', { class: 'preview-info' }, [
                createElement('h3', { class: 'preview-filename' }, [file.name]),
                createElement('div', { class: 'preview-metadata' }, [
                    createElement('div', { class: 'meta-item' }, [
                        icon('info', { size: 16 }),
                        createElement('span', {}, [file.isDir ? 'Folder' : file.fileType || 'File'])
                    ]),
                    !file.isDir && createElement('div', { class: 'meta-item' }, [
                        icon('hard-drive', { size: 16 }),
                        createElement('span', {}, [formatFileSize(file.size)])
                    ]),
                    createElement('div', { class: 'meta-item' }, [
                        icon('calendar', { size: 16 }),
                        createElement('span', {}, [formatDate(file.modified)])
                    ])
                ].filter(Boolean)),

                // Metadata
                file.metadata && Object.keys(file.metadata).length > 0 && createElement('div', { class: 'preview-details' }, [
                    createElement('h4', {}, ['Details']),
                    ...Object.entries(file.metadata).slice(0, 6).map(([key, value]) =>
                        createElement('div', { class: 'detail-row' }, [
                            createElement('span', { class: 'detail-label' }, [this.formatLabel(key)]),
                            createElement('span', { class: 'detail-value' }, [String(value)])
                        ])
                    )
                ].filter(Boolean)),

                // Actions
                createElement('div', { class: 'preview-actions' }, [
                    !file.isDir && createElement('button', {
                        class: 'btn btn-primary btn-block',
                        onClick: () => this.openFile(file)
                    }, [
                        icon('play', { size: 18 }),
                        createElement('span', {}, ['Open'])
                    ]),
                    createElement('button', {
                        class: 'btn btn-block',
                        onClick: () => this.downloadFile(file)
                    }, [
                        icon(icons.download, { size: 18 }),
                        createElement('span', {}, ['Download'])
                    ])
                ].filter(Boolean))
            ])
        ]);
    }

    renderContextMenu() {
        const { file, x, y } = this.contextMenu;

        return createElement('div', {
            class: 'context-menu',
            style: {
                position: 'fixed',
                left: `${x}px`,
                top: `${y}px`
            }
        }, [
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => { this.openFile(file); this.closeContextMenu(); }
            }, [
                icon('folder-open', { size: 16 }),
                createElement('span', {}, ['Open'])
            ]),
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => { this.renameFile(file); this.closeContextMenu(); }
            }, [
                icon(icons.edit, { size: 16 }),
                createElement('span', {}, ['Rename'])
            ]),
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => { this.copyFile(file); this.closeContextMenu(); }
            }, [
                icon(icons.copy, { size: 16 }),
                createElement('span', {}, ['Copy'])
            ]),
            createElement('div', {
                class: 'context-menu-item',
                onClick: () => { this.cutFile(file); this.closeContextMenu(); }
            }, [
                icon(icons.cut, { size: 16 }),
                createElement('span', {}, ['Cut'])
            ]),
            !file.isDir && createElement('div', {
                class: 'context-menu-item',
                onClick: () => { this.downloadFile(file); this.closeContextMenu(); }
            }, [
                icon(icons.download, { size: 16 }),
                createElement('span', {}, ['Download'])
            ]),
            createElement('hr', {}),
            createElement('div', {
                class: 'context-menu-item danger',
                onClick: () => { this.deleteFile(file); this.closeContextMenu(); }
            }, [
                icon(icons.delete, { size: 16 }),
                createElement('span', {}, ['Delete'])
            ])
        ].filter(Boolean));
    }

    renderSelectionBar() {
        return createElement('div', { class: 'selection-bar' }, [
            createElement('div', { class: 'selection-info' }, [
                icon(icons.check, { size: 18 }),
                createElement('span', {}, [`${this.selectedFiles.size} items selected`])
            ]),
            createElement('div', { class: 'selection-actions' }, [
                createElement('button', {
                    class: 'btn btn-sm',
                    onClick: () => this.copySelected()
                }, [
                    icon(icons.copy, { size: 16 }),
                    createElement('span', {}, ['Copy'])
                ]),
                createElement('button', {
                    class: 'btn btn-sm',
                    onClick: () => this.cutSelected()
                }, [
                    icon(icons.cut, { size: 16 }),
                    createElement('span', {}, ['Cut'])
                ]),
                this.clipboard && createElement('button', {
                    class: 'btn btn-sm',
                    onClick: () => this.paste()
                }, [
                    icon(icons.paste, { size: 16 }),
                    createElement('span', {}, ['Paste'])
                ]),
                createElement('button', {
                    class: 'btn btn-sm',
                    onClick: () => this.downloadSelected()
                }, [
                    icon(icons.download, { size: 16 }),
                    createElement('span', {}, ['Download'])
                ]),
                createElement('button', {
                    class: 'btn btn-sm btn-danger',
                    onClick: () => this.deleteSelected()
                }, [
                    icon(icons.delete, { size: 16 }),
                    createElement('span', {}, ['Delete'])
                ]),
                createElement('button', {
                    class: 'btn btn-sm',
                    onClick: () => this.clearSelection()
                }, [
                    icon(icons.close, { size: 16 }),
                    createElement('span', {}, ['Clear'])
                ])
            ].filter(Boolean))
        ]);
    }

    // Helper methods from previous FileManager

    sortFiles(files) {
        return files.sort((a, b) => {
            // Directories first
            if (a.isDir && !b.isDir) return -1;
            if (!a.isDir && b.isDir) return 1;

            let comparison = 0;

            switch (this.sortBy) {
                case 'name':
                    comparison = a.name.localeCompare(b.name);
                    break;
                case 'size':
                    comparison = (a.size || 0) - (b.size || 0);
                    break;
                case 'date':
                    comparison = new Date(a.modified) - new Date(b.modified);
                    break;
                case 'type':
                    comparison = (a.fileType || '').localeCompare(b.fileType || '');
                    break;
            }

            return this.sortOrder === 'asc' ? comparison : -comparison;
        });
    }

    setSortBy(sort) {
        if (this.sortBy === sort) {
            this.toggleSortOrder();
        } else {
            this.sortBy = sort;
            this.sortOrder = 'asc';
        }
        this.rerender();
    }

    toggleSortOrder() {
        this.sortOrder = this.sortOrder === 'asc' ? 'desc' : 'asc';
        this.rerender();
    }

    setViewMode(mode) {
        this.viewMode = mode;
        localStorage.setItem('fileExplorerView', mode);
        this.rerender();
    }

    togglePreview() {
        this.showPreview = !this.showPreview;
        this.rerender();
    }

    formatLabel(key) {
        return key.replace(/([A-Z])/g, ' $1').replace(/^./, str => str.toUpperCase());
    }

    // Navigation, file operations, etc. from original FileManager
    getCurrentFiles() {
        let files = this.getLibraryItems();
        const targetParent = this.isAtRoot() ? this.getBasePath() : this.currentPath;
        files = files.filter(file => this.getParentPath(file.path) === targetParent);

        // Apply search filter
        if (this.searchQuery) {
            const query = this.searchQuery.toLowerCase();
            files = files.filter(file =>
                file.name.toLowerCase().includes(query) ||
                (file.metadata?.title && file.metadata.title.toLowerCase().includes(query)) ||
                (file.metadata?.artist && file.metadata.artist.toLowerCase().includes(query)) ||
                (file.metadata?.album && file.metadata.album.toLowerCase().includes(query))
            );
        }

        // Apply type filter
        if (this.filterType !== 'all') {
            if (this.filterType === 'folder') {
                files = files.filter(file => file.isDir);
            } else {
                files = files.filter(file => !file.isDir && file.fileType === this.filterType);
            }
        }

        return files;
    }

    handleSearch(query) {
        this.searchQuery = query;
        this.rerender();
    }

    handleFilterChange(filterType) {
        this.filterType = filterType;
        this.rerender();
    }

    getLibraryItems() {
        if (this.currentLocation === 'pictures') return state.get('photoLibrary') || [];
        if (this.currentLocation === 'videos') return state.get('videoLibrary') || [];
        return state.get('musicLibrary') || [];
    }

    getBasePath(location = this.currentLocation) {
        return `/files/${location}`;
    }

    isAtRoot() {
        return this.currentPath === this.getBasePath();
    }

    getParentPath(path = '') {
        if (!path) return '';
        const normalized = path.endsWith('/') && path.length > 1 ? path.slice(0, -1) : path;
        const idx = normalized.lastIndexOf('/');
        return idx <= 0 ? normalized : normalized.slice(0, idx);
    }

    getRelativePath(path) {
        const base = this.getBasePath();
        if (!path || !path.startsWith(base)) return '';
        return path.slice(base.length).replace(/^\/+/, '');
    }

    navigateTo(path) {
        this.currentPath = path;
        this.clearSelection();
        this.previewFile = null;
        this.rerender();
    }

    navigateUp() {
        if (this.isAtRoot()) return;
        const parent = this.getParentPath(this.currentPath);
        const base = this.getBasePath();
        this.currentPath = parent.startsWith(base) ? parent : base;
        this.clearSelection();
        this.rerender();
    }

    changeLocation(location) {
        if (location === this.currentLocation) return;
        this.currentLocation = location;
        this.currentPath = this.getBasePath(location);
        this.clearSelection();
        this.previewFile = null;
        this.rerender();
    }

    handleFileClick(file, e) {
        if (e.ctrlKey || e.metaKey) {
            this.toggleFileSelection(file);
        } else {
            this.clearSelection();
            this.toggleFileSelection(file);
        }
    }

    toggleFileSelection(file) {
        if (this.selectedFiles.has(file.path)) {
            this.selectedFiles.delete(file.path);
            if (this.previewFile?.path === file.path) {
                this.previewFile = null;
            }
        } else {
            this.selectedFiles.add(file.path);
            this.previewFile = file;
        }
        this.rerender();
    }

    clearSelection() {
        this.selectedFiles.clear();
        this.previewFile = null;
        this.rerender();
    }

    showContextMenu(file, e) {
        e.preventDefault();
        this.contextMenu = { file, x: e.clientX, y: e.clientY };
        this.rerender();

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
            state.set('currentTrack', file);
            state.set('currentView', 'music');
        } else if (file.location === 'pictures') {
            state.set('currentView', 'photos');
        } else if (file.location === 'videos') {
            state.set('currentView', 'videos');
        }
    }

    async uploadFiles() {
        const acceptMap = {
            music: 'audio/*',
            pictures: 'image/*',
            videos: 'video/*'
        };

        const input = createElement('input', {
            type: 'file',
            multiple: true,
            accept: acceptMap[this.currentLocation] || '*/*',
            onChange: async (e) => {
                const files = Array.from(e.target.files);
                for (const file of files) {
                    try {
                        if (this.currentLocation === 'music') {
                            await api.uploadMusic(file, this.currentPath);
                        } else if (this.currentLocation === 'pictures') {
                            await api.uploadPhoto(file, this.currentPath);
                        } else if (this.currentLocation === 'videos') {
                            await api.uploadVideo(file, this.currentPath);
                        }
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
        notifySuccess(`Created folder ${name}`);
        // TODO: Implement API call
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
        // TODO: Implement paste logic
        notifySuccess('Pasted items');
        this.clipboard = null;
        this.clipboardOperation = null;
        this.refreshLibraries();
    }

    downloadFile(file) {
        let url;
        if (file.location === 'pictures') url = api.getPhotoURL(file.path);
        else if (file.location === 'videos') url = api.getVideoURL(file.path);
        else url = api.getMusicURL(file.path);

        if (url) {
            const link = createElement('a', { href: url, download: file.name });
            link.click();
        }
    }

    async downloadSelected() {
        for (const path of this.selectedFiles) {
            const file = this.findFile(path);
            if (file) this.downloadFile(file);
        }
    }

    async deleteFile(file) {
        Modal.danger('Delete File', `Delete ${file.name}?`, async () => {
            try {
                if (file.location === 'pictures') await api.deletePhoto(file.path);
                else if (file.location === 'videos') await api.deleteVideo(file.path);
                else await api.deleteMusic(file.path);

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
                        if (file.location === 'pictures') await api.deletePhoto(file.path);
                        else if (file.location === 'videos') await api.deleteVideo(file.path);
                        else await api.deleteMusic(file.path);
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

    handleDrop(e) {
        e.preventDefault();
        const files = e.dataTransfer.files;

        if (files.length > 0) {
            Array.from(files).forEach(async (file) => {
                try {
                    if (this.currentLocation === 'music') await api.uploadMusic(file, this.currentPath);
                    else if (this.currentLocation === 'pictures') await api.uploadPhoto(file, this.currentPath);
                    else if (this.currentLocation === 'videos') await api.uploadVideo(file, this.currentPath);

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
            this.rerender();
        } catch (error) {
            notifyError('Failed to refresh: ' + error.message);
        }
    }

    findFile(path) {
        const all = [
            ...(state.get('musicLibrary') || []),
            ...(state.get('photoLibrary') || []),
            ...(state.get('videoLibrary') || [])
        ];
        return all.find(f => f.path === path);
    }

    onMount() {
        this.refreshLibraries();

        this.keyHandler = (e) => {
            if (e.target.tagName === 'INPUT') return;

            if (e.ctrlKey || e.metaKey) {
                if (e.key === 'a') {
                    e.preventDefault();
                    const files = this.getCurrentFiles();
                    files.forEach(f => this.selectedFiles.add(f.path));
                    this.rerender();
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
}
