/**
 * Photo Gallery Module
 * Features: Lightbox, Slideshow, Filters, EXIF Viewer, Zoom
 */

import { BaseComponent } from '../components/BaseComponent.js';
import { createElement } from '../core/utils.js';
import { state } from '../core/state.js';
import { api } from '../core/api.js';
import { formatFileSize, formatDate } from '../core/utils.js';

export class PhotoGallery extends BaseComponent {
    constructor(container) {
        super(container);

        this.viewMode = 'grid'; // grid, masonry, list
        this.sortBy = 'date'; // date, name, size
        this.filterType = 'all'; // all, landscape, portrait, square
        this.lightboxOpen = false;
        this.currentPhotoIndex = 0;
        this.slideshowActive = false;
        this.slideshowInterval = null;
        this.zoomLevel = 1;

        this.currentPath = '';
        this.libraryItems = [];
        this.visiblePhotos = [];
        this.history = [''];
        this.loadingLibrary = false;
    }

    onMount() {
        this.loadDirectory('');
    }

    render() {
        const { directories, photos } = this.getFilteredPhotos();
        this.visiblePhotos = photos;

        const sections = [
            this.renderLibraryHeader('Photos'),
            this.renderToolbar()
        ];

        if (this.loadingLibrary) {
            sections.push(createElement('p', { class: 'text-muted' }, ['Loading...']));
        } else {
            if (directories.length) {
                sections.push(this.renderFolderShelf(directories));
            }

            if (photos.length) {
                sections.push(this.renderViewForPhotos(photos));
            } else {
                sections.push(createElement('p', { class: 'text-muted' }, ['No photos in this folder']));
            }
        }

        if (this.lightboxOpen) {
            sections.push(this.renderLightbox());
        }

        return createElement('div', { class: 'photo-gallery' }, sections.filter(Boolean));
    }

    renderToolbar() {
        return createElement('div', { class: 'gallery-toolbar' }, [
            createElement('div', { class: 'toolbar-group' }, [
                createElement('label', {}, ['View:']),
                createElement('button', {
                    class: `btn-icon ${this.viewMode === 'grid' ? 'active' : ''}`,
                    onClick: () => this.setViewMode('grid')
                }, ['⊞']),
                createElement('button', {
                    class: `btn-icon ${this.viewMode === 'masonry' ? 'active' : ''}`,
                    onClick: () => this.setViewMode('masonry')
                }, ['⊟']),
                createElement('button', {
                    class: `btn-icon ${this.viewMode === 'list' ? 'active' : ''}`,
                    onClick: () => this.setViewMode('list')
                }, ['☰'])
            ]),
            createElement('div', { class: 'toolbar-group' }, [
                createElement('label', {}, ['Sort:']),
                createElement('select', {
                    value: this.sortBy,
                    onChange: (e) => this.setSortBy(e.target.value)
                }, [
                    createElement('option', { value: 'date' }, ['Date']),
                    createElement('option', { value: 'name' }, ['Name']),
                    createElement('option', { value: 'size' }, ['Size'])
                ])
            ]),
            createElement('div', { class: 'toolbar-group' }, [
                createElement('label', {}, ['Filter:']),
                createElement('select', {
                    value: this.filterType,
                    onChange: (e) => this.setFilterType(e.target.value)
                }, [
                    createElement('option', { value: 'all' }, ['All']),
                    createElement('option', { value: 'landscape' }, ['Landscape']),
                    createElement('option', { value: 'portrait' }, ['Portrait']),
                    createElement('option', { value: 'square' }, ['Square'])
                ])
            ]),
            createElement('button', {
                class: 'btn btn-primary',
                onClick: () => this.startSlideshow()
            }, ['▶ Slideshow'])
        ]);
    }

    renderLibraryHeader(rootLabel) {
        return createElement('div', { class: 'library-header' }, [
            createElement('div', { class: 'library-breadcrumb' },
                this.buildBreadcrumbSegments(rootLabel)
            ),
            createElement('div', { class: 'library-controls' }, [
                this.currentPath && createElement('button', {
                    class: 'btn-icon',
                    onClick: () => this.navigateUp(),
                    title: 'Up one level'
                }, ['⬆']),
                this.history.length > 1 && createElement('button', {
                    class: 'btn-icon',
                    onClick: () => this.navigateBack(),
                    title: 'Back'
                }, ['↺']),
                createElement('button', {
                    class: 'btn-icon',
                    onClick: () => this.loadDirectory(''),
                    title: 'Root'
                }, ['⌂'])
            ].filter(Boolean))
        ]);
    }

    renderFolderShelf(directories) {
        return createElement('div', { class: 'folder-shelf' },
            directories.map(folder => this.renderFolderCard(folder))
        );
    }

    renderFolderCard(folder) {
        return createElement('button', {
            class: 'folder-card',
            onClick: () => this.loadDirectory(folder.relativePath || '')
        }, [
            createElement('span', { class: 'folder-icon' }, ['📁']),
            createElement('span', { class: 'folder-name' }, [folder.name])
        ]);
    }

    renderViewForPhotos(photos) {
        if (this.viewMode === 'grid') return this.renderGrid(photos);
        if (this.viewMode === 'masonry') return this.renderMasonry(photos);
        return this.renderList(photos);
    }

    renderGrid(photos) {
        return createElement('div', { class: 'gallery-grid' },
            photos.map((photo, idx) =>
                createElement('div', {
                    class: 'gallery-item',
                    onClick: () => this.openLightbox(idx)
                }, [
                    createElement('img', {
                        src: api.getThumbnailURL(photo.path),
                        alt: photo.name,
                        loading: 'lazy'
                    }),
                    createElement('div', { class: 'item-overlay' }, [
                        createElement('p', { class: 'item-name' }, [photo.name]),
                        createElement('p', { class: 'item-details' }, [
                            `${photo.metadata?.width || '?'}×${photo.metadata?.height || '?'}`
                        ])
                    ])
                ])
            )
        );
    }

    renderMasonry(photos) {
        return createElement('div', { class: 'gallery-masonry' },
            photos.map((photo, idx) =>
                createElement('div', {
                    class: 'masonry-item',
                    onClick: () => this.openLightbox(idx)
                }, [
                    createElement('img', {
                        src: api.getThumbnailURL(photo.path),
                        alt: photo.name,
                        loading: 'lazy'
                    })
                ])
            )
        );
    }

    renderList(photos) {
        return createElement('div', { class: 'gallery-list' },
            photos.map((photo, idx) =>
                createElement('div', {
                    class: 'list-item',
                    onClick: () => this.openLightbox(idx)
                }, [
                    createElement('img', {
                        class: 'list-thumbnail',
                        src: api.getThumbnailURL(photo.path),
                        alt: photo.name
                    }),
                    createElement('div', { class: 'list-info' }, [
                        createElement('h4', {}, [photo.name]),
                        createElement('p', {}, [
                            `${photo.metadata?.width || '?'}×${photo.metadata?.height || '?'} • `,
                            formatFileSize(photo.size)
                        ]),
                        createElement('p', { class: 'text-muted' }, [
                            formatDate(photo.modified)
                        ])
                    ]),
                    createElement('div', { class: 'list-actions' }, [
                        createElement('button', {
                            class: 'btn-icon',
                            onClick: (e) => {
                                e.stopPropagation();
                                this.downloadPhoto(photo);
                            }
                        }, ['⬇']),
                        createElement('button', {
                            class: 'btn-icon',
                            onClick: (e) => {
                                e.stopPropagation();
                                this.deletePhoto(photo);
                            }
                        }, ['🗑'])
                    ])
                ])
            )
        );
    }

    renderLightbox() {
        const photo = this.visiblePhotos[this.currentPhotoIndex];
        if (!photo) return null;
        const total = this.visiblePhotos.length;

        return createElement('div', {
            class: 'lightbox-overlay',
            onClick: (e) => {
                if (e.target.classList.contains('lightbox-overlay')) {
                    this.closeLightbox();
                }
            }
        }, [
            createElement('div', { class: 'lightbox-container' }, [
                // Close button
                createElement('button', {
                    class: 'lightbox-close',
                    onClick: () => this.closeLightbox()
                }, ['×']),

                // Navigation
                createElement('button', {
                    class: 'lightbox-nav lightbox-prev',
                    onClick: () => this.previousPhoto()
                }, ['‹']),
                createElement('button', {
                    class: 'lightbox-nav lightbox-next',
                    onClick: () => this.nextPhoto()
                }, ['›']),

                // Image
                createElement('div', { class: 'lightbox-image-container' }, [
                    createElement('img', {
                        src: api.getPhotoURL(photo.path),
                        alt: photo.name,
                        style: {
                            transform: `scale(${this.zoomLevel})`
                        }
                    })
                ]),

                // Controls
                createElement('div', { class: 'lightbox-controls' }, [
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.zoomOut()
                    }, ['−']),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.zoomIn()
                    }, ['+']),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.resetZoom()
                    }, ['⊡']),
                    createElement('button', {
                        class: `btn-icon ${this.slideshowActive ? 'active' : ''}`,
                        onClick: () => this.toggleSlideshow()
                    }, [this.slideshowActive ? '⏸' : '▶']),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.downloadPhoto(photo)
                    }, ['⬇']),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.showEXIF(photo)
                    }, ['ℹ'])
                ]),

                // Info
                createElement('div', { class: 'lightbox-info' }, [
                    createElement('h3', {}, [photo.name]),
                    createElement('p', {}, [
                        `${this.currentPhotoIndex + 1} / ${total} • `,
                        `${photo.metadata?.width || '?'}×${photo.metadata?.height || '?'} • `,
                        formatFileSize(photo.size)
                    ])
                ]),

                // EXIF Panel (hidden by default)
                createElement('div', {
                    id: 'exif-panel',
                    class: 'lightbox-exif',
                    style: { display: 'none' }
                }, [
                    this.renderEXIF(photo)
                ])
            ])
        ]);
    }

    renderEXIF(photo) {
        const exif = photo.metadata?.exif || {};

        return createElement('div', { class: 'exif-data' }, [
            createElement('h4', {}, ['EXIF Data']),
            createElement('dl', {}, [
                exif.camera && [
                    createElement('dt', {}, ['Camera']),
                    createElement('dd', {}, [exif.camera])
                ],
                exif.lens && [
                    createElement('dt', {}, ['Lens']),
                    createElement('dd', {}, [exif.lens])
                ],
                exif.focalLength && [
                    createElement('dt', {}, ['Focal Length']),
                    createElement('dd', {}, [exif.focalLength])
                ],
                exif.aperture && [
                    createElement('dt', {}, ['Aperture']),
                    createElement('dd', {}, [`f/${exif.aperture}`])
                ],
                exif.shutterSpeed && [
                    createElement('dt', {}, ['Shutter Speed']),
                    createElement('dd', {}, [exif.shutterSpeed])
                ],
                exif.iso && [
                    createElement('dt', {}, ['ISO']),
                    createElement('dd', {}, [exif.iso])
                ],
                exif.dateTaken && [
                    createElement('dt', {}, ['Date Taken']),
                    createElement('dd', {}, [formatDate(exif.dateTaken)])
                ]
            ].flat().filter(Boolean))
        ]);
    }

    getFilteredPhotos() {
        const directories = (this.libraryItems || []).filter(item => item.isDir);
        let photos = (this.libraryItems || []).filter(item => !item.isDir);

        if (this.filterType !== 'all') {
            photos = photos.filter(photo => {
                const { width = 1, height = 1 } = photo.metadata || {};
                const ratio = width / height;

                if (this.filterType === 'landscape') return ratio > 1.1;
                if (this.filterType === 'portrait') return ratio < 0.9;
                if (this.filterType === 'square') return ratio >= 0.9 && ratio <= 1.1;
                return true;
            });
        }

        photos.sort((a, b) => {
            if (this.sortBy === 'date') {
                return new Date(b.modified || 0) - new Date(a.modified || 0);
            } else if (this.sortBy === 'name') {
                return a.name.localeCompare(b.name);
            } else if (this.sortBy === 'size') {
                return (b.size || 0) - (a.size || 0);
            }
            return 0;
        });

        return { directories, photos };
    }

    async loadDirectory(path = '', pushHistory = true) {
        this.currentPath = path;
        if (pushHistory) {
            const last = this.history[this.history.length - 1];
            if (last !== path) {
                this.history.push(path);
                if (this.history.length > 50) this.history.shift();
            }
        }

        this.loadingLibrary = true;
        this.rerender();

        try {
            this.libraryItems = await api.listPhotoDirectory(path);
        } catch (error) {
            console.error('Photo library error', error);
            state.addNotification('error', 'Failed to load photos');
        } finally {
            this.loadingLibrary = false;
            this.rerender();
        }
    }

    navigateUp() {
        if (!this.currentPath) return;
        const parts = this.currentPath.split('/').filter(Boolean);
        parts.pop();
        this.loadDirectory(parts.join('/'), true);
    }

    navigateBack() {
        if (this.history.length <= 1) return;
        this.history.pop();
        const previous = this.history[this.history.length - 1] || '';
        this.loadDirectory(previous, false);
    }

    buildBreadcrumbSegments(rootLabel) {
        const segments = this.currentPath ? this.currentPath.split('/').filter(Boolean) : [];
        const nodes = [
            createElement('span', {
                class: 'breadcrumb-item',
                onClick: () => this.loadDirectory('', true)
            }, [rootLabel])
        ];

        let accumulated = '';
        segments.forEach(segment => {
            accumulated = accumulated ? `${accumulated}/${segment}` : segment;
            nodes.push(
                createElement('span', { class: 'breadcrumb-separator' }, ['/']),
                createElement('span', {
                    class: 'breadcrumb-item',
                    onClick: () => this.loadDirectory(accumulated, true)
                }, [segment])
            );
        });

        return nodes;
    }

    setViewMode(mode) {
        this.viewMode = mode;
        this.rerender();
    }

    setSortBy(sort) {
        this.sortBy = sort;
        this.rerender();
    }

    setFilterType(filter) {
        this.filterType = filter;
        this.rerender();
    }

    openLightbox(index) {
        if (!this.visiblePhotos.length) return;
        this.currentPhotoIndex = index;
        this.lightboxOpen = true;
        this.zoomLevel = 1;
        document.body.style.overflow = 'hidden';
        this.rerender();
    }

    closeLightbox() {
        this.lightboxOpen = false;
        this.stopSlideshow();
        document.body.style.overflow = '';
        this.rerender();
    }

    nextPhoto() {
        if (!this.visiblePhotos.length) return;
        this.currentPhotoIndex = (this.currentPhotoIndex + 1) % this.visiblePhotos.length;
        this.zoomLevel = 1;
        this.rerender();
    }

    previousPhoto() {
        if (!this.visiblePhotos.length) return;
        this.currentPhotoIndex = (this.currentPhotoIndex - 1 + this.visiblePhotos.length) % this.visiblePhotos.length;
        this.zoomLevel = 1;
        this.rerender();
    }

    zoomIn() {
        this.zoomLevel = Math.min(this.zoomLevel + 0.25, 3);
        this.rerender();
    }

    zoomOut() {
        this.zoomLevel = Math.max(this.zoomLevel - 0.25, 0.5);
        this.rerender();
    }

    resetZoom() {
        this.zoomLevel = 1;
        this.rerender();
    }

    startSlideshow() {
        if (!this.visiblePhotos.length) return;
        if (!this.lightboxOpen) {
            this.openLightbox(0);
        }
        this.toggleSlideshow();
    }

    toggleSlideshow() {
        if (this.slideshowActive) {
            this.stopSlideshow();
        } else {
            this.slideshowActive = true;
            this.slideshowInterval = setInterval(() => {
                this.nextPhoto();
            }, 3000);
            this.rerender();
        }
    }

    stopSlideshow() {
        this.slideshowActive = false;
        if (this.slideshowInterval) {
            clearInterval(this.slideshowInterval);
            this.slideshowInterval = null;
        }
        this.rerender();
    }

    showEXIF(photo) {
        const exifPanel = document.getElementById('exif-panel');
        if (exifPanel) {
            exifPanel.style.display = exifPanel.style.display === 'none' ? 'block' : 'none';
        }
    }

    async downloadPhoto(photo) {
        const link = createElement('a', {
            href: api.getPhotoURL(photo.path),
            download: photo.name
        });
        link.click();
    }

    async deletePhoto(photo) {
        const confirmed = confirm(`Delete ${photo.name}?`);
        if (confirmed) {
            try {
                await api.deletePhoto(photo.path);
                state.update('photoLibrary', photos =>
                    photos.filter(p => p.path !== photo.path)
                );
                this.rerender();
            } catch (error) {
                alert('Failed to delete photo: ' + error.message);
            }
        }
    }

    onMount() {
        // Keyboard navigation
        this.keyHandler = (e) => {
            if (!this.lightboxOpen) return;

            if (e.key === 'ArrowRight') this.nextPhoto();
            if (e.key === 'ArrowLeft') this.previousPhoto();
            if (e.key === 'Escape') this.closeLightbox();
            if (e.key === '+' || e.key === '=') this.zoomIn();
            if (e.key === '-' || e.key === '_') this.zoomOut();
            if (e.key === '0') this.resetZoom();
            if (e.key === ' ') {
                e.preventDefault();
                this.toggleSlideshow();
            }
        };

        document.addEventListener('keydown', this.keyHandler);
    }

    onUnmount() {
        this.stopSlideshow();
        if (this.keyHandler) {
            document.removeEventListener('keydown', this.keyHandler);
        }
    }
}
