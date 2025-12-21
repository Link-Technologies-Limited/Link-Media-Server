/**
 * Advanced Music Player Module
 * Features: Visualizer, Queue, Shuffle, Repeat, Crossfade
 */

import { BaseComponent } from '../components/BaseComponent.js';
import { createElement, formatDuration, formatFileSize } from '../core/utils.js';
import { state } from '../core/state.js';
import { api } from '../core/api.js';
import { icon, icons } from '../core/icons.js';

export class MusicPlayer extends BaseComponent {
    constructor(container) {
        super(container);

        this.audio = new Audio();
        this.audioContext = null;
        this.analyser = null;
        this.dataArray = null;
        this.animationFrame = null;

        this.repeatMode = 'off'; // off, one, all
        this.shuffleMode = false;
        this.crossfadeEnabled = false;
        this.visualizerType = 'bars'; // bars, wave, circular

        this.browserPath = '';
        this.browserItems = [];
        this.browserHistory = [''];
        this.browserLoading = false;
        this.libraryViewMode = localStorage.getItem('libraryViewMode') || 'grid'; // grid, grid-large, list

        this.themeColors = {
            primary: '#0f766e',
            secondary: '#f97316'
        };

        this.setupAudio();
        this.updateThemeColors();
        this.subscribe('theme', () => {
            this.updateThemeColors();
        });
    }

    setupAudio() {
        // Audio event listeners
        this.audio.addEventListener('timeupdate', () => {
            state.set('currentTrackTime', this.audio.currentTime);
        });

        this.audio.addEventListener('ended', () => {
            this.handleTrackEnd();
        });

        this.audio.addEventListener('loadedmetadata', () => {
            state.set('currentTrackDuration', this.audio.duration);
        });

        this.audio.volume = state.get('volume');

        // Subscribe to state changes
        this.subscribe('currentTrack', (track) => {
            if (track) this.playTrack(track);
        });

        this.subscribe('volume', (volume) => {
            this.audio.volume = volume;
        });
    }

    setupVisualizer() {
        if (!this.audioContext) {
            this.audioContext = new (window.AudioContext || window.webkitAudioContext)();
            this.analyser = this.audioContext.createAnalyser();
            this.analyser.fftSize = 256;

            const source = this.audioContext.createMediaElementSource(this.audio);
            source.connect(this.analyser);
            this.analyser.connect(this.audioContext.destination);

            this.dataArray = new Uint8Array(this.analyser.frequencyBinCount);
        }
    }

    render() {
        const currentTrack = state.get('currentTrack');
        const queue = state.get('queue');
        const isPlaying = !this.audio.paused;

        return createElement('div', { class: 'music-module' }, [
            this.renderHero(currentTrack),
            createElement('div', { class: 'music-body' }, [
                this.renderLibraryBrowser(),
                createElement('aside', { class: 'music-sidebar' }, [
                    createElement('div', { class: 'music-player-panel' }, [
                        createElement('div', { class: 'music-player' }, [
                            this.renderNowPlaying(currentTrack),
                            this.renderProgress(),
                            this.renderControls(isPlaying),
                            this.renderVisualizer(),
                            this.renderVisualizerControls(),
                            this.renderQueue(queue, currentTrack)
                        ])
                    ])
                ])
            ])
        ]);
    }

    renderVisualizer() {
        return createElement('div', { class: 'player-visualizer' }, [
            createElement('canvas', {
                id: 'visualizer-canvas',
                width: '800',
                height: '200'
            })
        ]);
    }

    renderNowPlaying(currentTrack) {
        return createElement('div', { class: 'player-info' }, [
            createElement('div', { class: 'player-artwork' }, [
                currentTrack
                    ? createElement('img', {
                        src: api.getAlbumArtURL(currentTrack.path),
                        alt: currentTrack.title
                    })
                    : createElement('div', { class: 'artwork-placeholder' }, ['♫'])
            ]),
            createElement('div', { class: 'player-meta' }, [
                createElement('h3', { class: 'player-title' }, [
                    currentTrack?.title || 'No track playing'
                ]),
                createElement('p', { class: 'player-artist' }, [
                    currentTrack?.artist || 'Unknown Artist'
                ]),
                createElement('p', { class: 'player-album' }, [
                    currentTrack?.album || ''
                ])
            ])
        ]);
    }

    renderHero(currentTrack) {
        const stats = this.getBrowserStats();
        const artwork = currentTrack ? api.getAlbumArtURL(currentTrack.path) : null;

        return createElement('section', { class: 'music-hero' }, [
            createElement('div', { class: 'music-hero-art' }, [
                artwork
                    ? createElement('img', { src: artwork, alt: currentTrack.title || 'Album art' })
                    : createElement('div', { class: 'music-hero-placeholder' }, ['♫'])
            ]),
            createElement('div', { class: 'music-hero-content' }, [
                createElement('span', { class: 'music-hero-eyebrow' }, ['Library']),
                createElement('h1', { class: 'music-hero-title' }, ['Music']),
                createElement('p', { class: 'music-hero-subtitle' }, [
                    stats.totalTracks
                        ? `${stats.totalTracks} tracks • ${stats.totalAlbums} albums`
                        : 'Browse your library'
                ]),
                createElement('div', { class: 'music-hero-actions' }, [
                    createElement('button', {
                        class: 'btn btn-primary',
                        onClick: () => this.playAllFromBrowser()
                    }, [icon(icons.play, { size: 16 }), 'Play']),
                    createElement('button', {
                        class: 'btn btn-secondary',
                        onClick: () => this.shuffleAllFromBrowser()
                    }, [icon(icons.shuffle, { size: 16 }), 'Shuffle'])
                ])
            ]),
            createElement('div', { class: 'music-hero-meta' }, [
                stats.totalFolders > 0 && createElement('div', { class: 'music-hero-chip' }, [
                    icon(icons.folder, { size: 14 }),
                    `${stats.totalFolders} folders`
                ]),
                stats.totalTracks > 0 && createElement('div', { class: 'music-hero-chip' }, [
                    icon(icons.music, { size: 14 }),
                    `${stats.totalTracks} tracks`
                ]),
                stats.totalSize > 0 && createElement('div', { class: 'music-hero-chip' }, [
                    icon(icons.harddrive, { size: 14 }),
                    formatFileSize(stats.totalSize)
                ])
            ].filter(Boolean))
        ]);
    }

    renderProgress() {
        const progress = this.audio.duration
            ? Math.min((this.audio.currentTime / this.audio.duration) * 100, 100)
            : 0;
        return createElement('div', { class: 'player-progress' }, [
            createElement('span', { class: 'progress-time' }, [
                formatDuration(this.audio.currentTime || 0)
            ]),
            createElement('div', {
                class: 'progress-bar-modern',
                onClick: (e) => this.seek(e),
                onMouseMove: (e) => this.showProgressPreview(e),
                onMouseLeave: () => this.hideProgressPreview()
            }, [
                createElement('div', {
                    class: 'progress-fill',
                    style: { width: `${progress}%` }
                }),
                // Preview tooltip on hover
                this.progressPreview && createElement('div', {
                    class: 'progress-preview-tooltip',
                    style: {
                        left: `${this.progressPreview.x}px`,
                        transform: 'translateX(-50%)'
                    }
                }, [this.progressPreview.time])
            ].filter(Boolean)),
            createElement('span', { class: 'progress-time' }, [
                formatDuration(this.audio.duration || 0)
            ])
        ]);
    }

    showProgressPreview(e) {
        const progressBar = e.currentTarget;
        const rect = progressBar.getBoundingClientRect();
        const percent = (e.clientX - rect.left) / rect.width;
        const time = percent * this.audio.duration;

        this.progressPreview = {
            x: e.clientX - rect.left,
            time: formatDuration(time)
        };
        this.rerender();
    }

    hideProgressPreview() {
        this.progressPreview = null;
        this.rerender();
    }

    renderControls(isPlaying) {
        return createElement('div', { class: 'player-controls' }, [
            createElement('button', {
                class: `btn-icon ${this.shuffleMode ? 'active' : ''}`,
                onClick: () => this.toggleShuffle(),
                title: 'Shuffle'
            }, [icon(icons.shuffle, { size: 20 })]),
            createElement('button', {
                class: 'btn-icon',
                onClick: () => this.previous(),
                title: 'Previous'
            }, [icon(icons.previous, { size: 20 })]),
            createElement('button', {
                class: 'btn-icon btn-play',
                onClick: () => this.togglePlay()
            }, [icon(isPlaying ? icons.pause : icons.play, { size: 24 })]),
            createElement('button', {
                class: 'btn-icon',
                onClick: () => this.next(),
                title: 'Next'
            }, [icon(icons.next, { size: 20 })]),
            createElement('button', {
                class: `btn-icon ${this.repeatMode !== 'off' ? 'active' : ''}`,
                onClick: () => this.cycleRepeat(),
                title: 'Repeat'
            }, [icon(this.repeatMode === 'one' ? icons.repeatOne : icons.repeat, { size: 20 })]),
            createElement('div', { class: 'volume-control' }, [
                createElement('button', {
                    class: 'btn-icon',
                    onClick: () => this.toggleMute()
                }, [icon(this.audio.volume > 0 ? icons.volume : icons.volumeMuted, { size: 20 })]),
                createElement('input', {
                    type: 'range',
                    min: '0',
                    max: '1',
                    step: '0.01',
                    value: state.get('volume'),
                    onInput: (e) => state.set('volume', parseFloat(e.target.value))
                })
            ])
        ]);
    }

    renderQueue(queue, currentTrack) {
        return createElement('div', { class: 'player-queue' }, [
            createElement('div', { class: 'queue-header' }, [
                createElement('h4', {}, ['Queue']),
                createElement('button', {
                    class: 'btn-icon',
                    onClick: () => this.clearQueue()
                }, ['Clear'])
            ]),
            createElement('div', { class: 'queue-list' },
                queue.map((track, idx) =>
                    createElement('div', {
                        class: `queue-item ${currentTrack?.path === track.path ? 'active' : ''}`,
                        onClick: () => this.playFromQueue(idx)
                    }, [
                        createElement('span', { class: 'queue-number' }, [String(idx + 1)]),
                        createElement('div', { class: 'queue-info' }, [
                            createElement('p', { class: 'queue-title' }, [track.title]),
                            createElement('p', { class: 'queue-artist' }, [track.artist])
                        ]),
                        createElement('button', {
                            class: 'btn-icon',
                            onClick: (e) => {
                                e.stopPropagation();
                                this.removeFromQueue(idx);
                            }
                        }, ['×'])
                    ])
                )
            )
        ]);
    }

    renderVisualizerControls() {
        return createElement('div', { class: 'visualizer-controls' }, [
            createElement('button', {
                class: `btn-icon ${this.visualizerType === 'bars' ? 'active' : ''}`,
                onClick: () => this.setVisualizerType('bars')
            }, ['Bars']),
            createElement('button', {
                class: `btn-icon ${this.visualizerType === 'wave' ? 'active' : ''}`,
                onClick: () => this.setVisualizerType('wave')
            }, ['Wave']),
            createElement('button', {
                class: `btn-icon ${this.visualizerType === 'circular' ? 'active' : ''}`,
                onClick: () => this.setVisualizerType('circular')
            }, ['Circle'])
        ]);
    }

    renderLibraryBrowser() {
        return createElement('section', { class: 'library-browser' }, [
            createElement('div', { class: 'library-header' }, [
                createElement('div', { class: 'library-header-title' }, [
                    createElement('h2', {}, ['Library']),
                    createElement('div', { class: 'library-breadcrumb' },
                        this.renderBreadcrumbSegments('All Music')
                    )
                ]),
                createElement('div', { class: 'library-controls' }, [
                    // View Mode Toggle
                    createElement('div', { class: 'library-view-toggle' }, [
                        createElement('button', {
                            class: `view-btn ${this.libraryViewMode === 'grid-large' ? 'active' : ''}`,
                            onClick: () => this.setViewMode('grid-large'),
                            title: 'Large Grid'
                        }, [icon(icons.grid, { size: 16 })]),
                        createElement('button', {
                            class: `view-btn ${this.libraryViewMode === 'grid' ? 'active' : ''}`,
                            onClick: () => this.setViewMode('grid'),
                            title: 'Grid'
                        }, [icon(icons.grid, { size: 14 })]),
                        createElement('button', {
                            class: `view-btn ${this.libraryViewMode === 'list' ? 'active' : ''}`,
                            onClick: () => this.setViewMode('list'),
                            title: 'List'
                        }, [icon(icons.list, { size: 16 })])
                    ]),
                    this.browserPath && createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.navigateUp(),
                        title: 'Up one level'
                    }, [icon(icons.arrowUp, { size: 18 })]),
                    this.browserHistory.length > 1 && createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.navigateBack(),
                        title: 'Back'
                    }, [icon(icons.arrowLeft, { size: 18 })]),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.loadLibrary(''),
                        title: 'Root'
                    }, [icon(icons.home, { size: 18 })])
                ].filter(Boolean))
            ]),
            this.browserLoading
                ? this.renderLoadingGrid()
                : (this.browserItems.length
                    ? createElement('div', {
                        class: `library-items view-${this.libraryViewMode}`
                    }, this.browserItems.map((item, idx) => this.renderLibraryItem(item, idx)))
                    : createElement('div', { class: 'empty-state', style: { padding: '4rem 2rem', textAlign: 'center' } }, [
                        createElement('div', { style: { fontSize: '3rem', marginBottom: '1rem' } }, ['🎵']),
                        createElement('p', { class: 'text-muted' }, ['This folder is empty'])
                    ])
                ),
            // Stats bar at bottom
            this.browserItems.length > 0 && this.renderLibraryStats()
        ].filter(Boolean));
    }

    setViewMode(mode) {
        this.libraryViewMode = mode;
        localStorage.setItem('libraryViewMode', mode);
        this.rerender();
    }

    renderBreadcrumbSegments(rootLabel) {
        const segments = this.browserPath ? this.browserPath.split('/').filter(Boolean) : [];
        const nodes = [
            createElement('span', {
                class: 'breadcrumb-item',
                onClick: () => this.loadLibrary('', true)
            }, [rootLabel])
        ];

        let accumulated = '';
        segments.forEach((segment) => {
            accumulated = accumulated ? `${accumulated}/${segment}` : segment;
            nodes.push(
                createElement('span', { class: 'breadcrumb-separator' }, ['/']),
                createElement('span', {
                    class: 'breadcrumb-item',
                    onClick: () => this.loadLibrary(accumulated, true)
                }, [segment])
            );
        });

        return nodes;
    }

    renderLibraryItem(item, idx = 0) {
        const isDir = item.isDir;
        const subtitle = isDir ? 'Folder' : this.describeTrack(item);

        // Grid view (card layout)
        if (this.libraryViewMode !== 'list') {
            return createElement('div', {
                class: `library-item-card ${isDir ? 'is-folder' : 'is-track'}`,
                onClick: () => this.handleLibraryItem(item),
                style: { animationDelay: `${idx * 0.05}s` }
            }, [
                // Artwork/Cover
                createElement('div', { class: 'item-artwork' }, [
                    isDir
                        ? createElement('div', { class: 'item-artwork-placeholder' }, ['📁'])
                        : (item.metadata?.album
                            ? createElement('img', {
                                src: api.getAlbumArtURL(item.path),
                                alt: item.metadata.album,
                                loading: 'lazy'
                            })
                            : createElement('div', { class: 'item-artwork-placeholder' }, ['♫'])),
                    // Play button overlay for tracks
                    !isDir && createElement('div', { class: 'item-play-overlay' }, [
                        icon(icons.play, { size: 20 })
                    ])
                ].filter(Boolean)),

                // Info
                createElement('div', { class: 'item-info' }, [
                    createElement('div', { class: 'item-title', title: item.name }, [item.name]),
                    createElement('div', { class: 'item-subtitle' }, [subtitle]),
                    item.metadata && createElement('div', { class: 'item-meta' }, [
                        item.metadata.duration && createElement('span', { class: 'item-badge' }, [
                            formatDuration(item.metadata.duration)
                        ])
                    ].filter(Boolean))
                ].filter(Boolean))
            ]);
        }

        // List view
        return createElement('div', {
            class: `library-item-list ${isDir ? 'is-folder' : 'is-track'}`,
            onClick: () => this.handleLibraryItem(item)
        }, [
            // Small artwork
            createElement('div', { class: 'item-artwork-small' }, [
                isDir
                    ? '📁'
                    : (item.metadata?.album
                        ? createElement('img', {
                            src: api.getAlbumArtURL(item.path),
                            alt: item.metadata.album,
                            loading: 'lazy'
                        })
                        : '♫')
            ]),

            // Info
            createElement('div', { class: 'item-info' }, [
                createElement('div', { class: 'item-title' }, [item.name]),
                createElement('div', { class: 'item-subtitle' }, [subtitle])
            ]),

            // Actions
            createElement('div', { class: 'item-actions' }, [
                !isDir && createElement('button', {
                    class: 'btn-icon',
                    onClick: (e) => {
                        e.stopPropagation();
                        this.handleLibraryItem(item);
                    },
                    title: 'Play'
                }, [icon(icons.play, { size: 16 })])
            ].filter(Boolean))
        ]);
    }

    renderLoadingGrid() {
        return createElement('div', { class: `library-items view-${this.libraryViewMode}` },
            Array(12).fill(0).map(() =>
                createElement('div', { class: 'library-item-card library-item-skeleton' }, [
                    createElement('div', { class: 'item-artwork' }),
                    createElement('div', { class: 'item-info' }, [
                        createElement('div', { class: 'item-title' }, ['\u00A0']),
                        createElement('div', { class: 'item-subtitle' }, ['\u00A0'])
                    ])
                ])
            )
        );
    }

    renderLibraryStats() {
        const folders = this.browserItems.filter(i => i.isDir).length;
        const tracks = this.browserItems.filter(i => !i.isDir).length;
        const totalSize = this.browserItems.reduce((sum, i) => sum + (i.size || 0), 0);

        return createElement('div', { class: 'library-stats' }, [
            folders > 0 && createElement('div', { class: 'library-stats-item' }, [
                icon(icons.folder, { size: 16 }),
                createElement('span', {}, [`${folders} folder${folders !== 1 ? 's' : ''}`])
            ]),
            tracks > 0 && createElement('div', { class: 'library-stats-item' }, [
                icon(icons.music, { size: 16 }),
                createElement('span', {}, [`${tracks} track${tracks !== 1 ? 's' : ''}`])
            ]),
            totalSize > 0 && createElement('div', { class: 'library-stats-item' }, [
                icon(icons.harddrive, { size: 16 }),
                createElement('span', {}, [formatFileSize(totalSize)])
            ])
        ].filter(Boolean));
    }

    getBrowserStats() {
        const totalFolders = this.browserItems.filter(i => i.isDir).length;
        const totalTracks = this.browserItems.filter(i => !i.isDir).length;
        const totalSize = this.browserItems.reduce((sum, i) => sum + (i.size || 0), 0);
        const totalAlbums = this.browserItems.filter(i => i.isDir).length;

        return {
            totalFolders,
            totalTracks,
            totalAlbums,
            totalSize
        };
    }

    playAllFromBrowser() {
        const tracks = this.browserItems.filter(item => !item.isDir);
        if (!tracks.length) return;
        state.set('queue', tracks);
        state.set('currentTrack', tracks[0]);
    }

    shuffleAllFromBrowser() {
        const tracks = this.browserItems.filter(item => !item.isDir);
        if (!tracks.length) return;
        const shuffled = [...tracks].sort(() => Math.random() - 0.5);
        state.set('queue', shuffled);
        state.set('currentTrack', shuffled[0]);
        this.shuffleMode = true;
        this.rerender();
    }

    updateThemeColors() {
        const styles = getComputedStyle(document.documentElement);
        this.themeColors = {
            primary: styles.getPropertyValue('--primary').trim() || '#0f766e',
            secondary: styles.getPropertyValue('--secondary').trim() || '#f97316'
        };
    }

    describeTrack(track) {
        const segments = [];
        if (track.metadata?.artist) segments.push(track.metadata.artist);
        if (track.metadata?.album) segments.push(track.metadata.album);
        if (track.metadata?.duration) segments.push(formatDuration(track.metadata.duration));
        if (!segments.length && track.size) {
            segments.push(formatFileSize(track.size));
        }
        return segments.length ? segments.join(' • ') : 'Track';
    }

    async loadLibrary(path = '', pushHistory = true) {
        this.browserPath = path;
        if (pushHistory) {
            const last = this.browserHistory[this.browserHistory.length - 1];
            if (last !== path) {
                this.browserHistory.push(path);
                if (this.browserHistory.length > 50) this.browserHistory.shift();
            }
        }
        this.browserLoading = true;
        this.rerender();

        try {
            this.browserItems = await api.listMusicDirectory(path);
        } catch (error) {
            console.error('Music browser failed', error);
            state.addNotification('error', 'Failed to load music folder');
        } finally {
            this.browserLoading = false;
            this.rerender();
        }
    }

    navigateUp() {
        if (!this.browserPath) return;
        const parts = this.browserPath.split('/').filter(Boolean);
        parts.pop();
        this.loadLibrary(parts.join('/'), true);
    }

    navigateBack() {
        if (this.browserHistory.length <= 1) return;
        this.browserHistory.pop();
        const previous = this.browserHistory[this.browserHistory.length - 1] || '';
        this.loadLibrary(previous, false);
    }

    handleLibraryItem(item) {
        if (item.isDir) {
            this.loadLibrary(item.relativePath || item.path.replace('/files/music/', ''), true);
            return;
        }

        this.ensureTrackQueued(item);
        state.set('currentTrack', item);
    }

    ensureTrackQueued(track) {
        const queue = state.get('queue') || [];
        if (!queue.find(t => t.path === track.path)) {
            state.set('queue', [...queue, track]);
        }
    }


    playTrack(track) {
        this.audio.src = api.getMusicURL(track.path);
        this.audio.play().catch(e => console.error('Playback error:', e));

        if (!this.audioContext) {
            this.setupVisualizer();
        }

        this.startVisualizer();
        this.rerender();
    }

    togglePlay() {
        if (this.audio.paused) {
            this.audio.play();
            this.startVisualizer();
        } else {
            this.audio.pause();
            this.stopVisualizer();
        }
        this.rerender();
    }

    next() {
        const queue = state.get('queue');
        const currentTrack = state.get('currentTrack');

        if (queue.length === 0) return;

        const currentIdx = queue.findIndex(t => t.path === currentTrack?.path);
        let nextIdx = currentIdx + 1;

        if (this.shuffleMode) {
            nextIdx = Math.floor(Math.random() * queue.length);
        } else if (nextIdx >= queue.length) {
            nextIdx = this.repeatMode === 'all' ? 0 : currentIdx;
        }

        state.set('currentTrack', queue[nextIdx]);
    }

    previous() {
        const queue = state.get('queue');
        const currentTrack = state.get('currentTrack');

        if (queue.length === 0) return;

        const currentIdx = queue.findIndex(t => t.path === currentTrack?.path);
        let prevIdx = currentIdx - 1;

        if (prevIdx < 0) {
            prevIdx = queue.length - 1;
        }

        state.set('currentTrack', queue[prevIdx]);
    }

    seek(e) {
        const progressBar = e.currentTarget;
        const rect = progressBar.getBoundingClientRect();
        const percent = (e.clientX - rect.left) / rect.width;
        this.audio.currentTime = percent * this.audio.duration;
    }

    toggleShuffle() {
        this.shuffleMode = !this.shuffleMode;
        this.rerender();
    }

    cycleRepeat() {
        const modes = ['off', 'all', 'one'];
        const currentIdx = modes.indexOf(this.repeatMode);
        this.repeatMode = modes[(currentIdx + 1) % modes.length];
        this.rerender();
    }

    toggleMute() {
        if (this.audio.volume > 0) {
            this.lastVolume = this.audio.volume;
            state.set('volume', 0);
        } else {
            state.set('volume', this.lastVolume || 0.7);
        }
        this.rerender();
    }

    handleTrackEnd() {
        if (this.repeatMode === 'one') {
            this.audio.currentTime = 0;
            this.audio.play();
        } else {
            this.next();
        }
    }

    playFromQueue(index) {
        const queue = state.get('queue');
        state.set('currentTrack', queue[index]);
    }

    removeFromQueue(index) {
        state.update('queue', queue => queue.filter((_, idx) => idx !== index));
    }

    clearQueue() {
        state.set('queue', []);
        state.set('currentTrack', null);
        this.audio.pause();
        this.rerender();
    }

    setVisualizerType(type) {
        this.visualizerType = type;
        this.rerender();
    }

    startVisualizer() {
        if (!this.analyser) return;

        const canvas = this.$('#visualizer-canvas');
        if (!canvas) return;

        const ctx = canvas.getContext('2d');
        const WIDTH = canvas.width;
        const HEIGHT = canvas.height;

        const draw = () => {
            this.animationFrame = requestAnimationFrame(draw);
            this.analyser.getByteFrequencyData(this.dataArray);

            ctx.clearRect(0, 0, WIDTH, HEIGHT);

            if (this.visualizerType === 'bars') {
                this.drawBars(ctx, WIDTH, HEIGHT);
            } else if (this.visualizerType === 'wave') {
                this.drawWave(ctx, WIDTH, HEIGHT);
            } else if (this.visualizerType === 'circular') {
                this.drawCircular(ctx, WIDTH, HEIGHT);
            }
        };

        draw();
    }

    stopVisualizer() {
        if (this.animationFrame) {
            cancelAnimationFrame(this.animationFrame);
            this.animationFrame = null;
        }
    }

    drawBars(ctx, WIDTH, HEIGHT) {
        const { primary, secondary } = this.themeColors;
        const barWidth = (WIDTH / this.dataArray.length) * 2.5;
        let x = 0;

        for (let i = 0; i < this.dataArray.length; i++) {
            const barHeight = (this.dataArray[i] / 255) * HEIGHT;

            const gradient = ctx.createLinearGradient(0, HEIGHT - barHeight, 0, HEIGHT);
            gradient.addColorStop(0, primary);
            gradient.addColorStop(1, secondary);

            ctx.fillStyle = gradient;
            ctx.fillRect(x, HEIGHT - barHeight, barWidth, barHeight);

            x += barWidth + 1;
        }
    }

    drawWave(ctx, WIDTH, HEIGHT) {
        const { primary } = this.themeColors;
        ctx.lineWidth = 2;
        ctx.strokeStyle = primary;
        ctx.beginPath();

        const sliceWidth = WIDTH / this.dataArray.length;
        let x = 0;

        for (let i = 0; i < this.dataArray.length; i++) {
            const v = this.dataArray[i] / 255;
            const y = v * HEIGHT;

            if (i === 0) {
                ctx.moveTo(x, y);
            } else {
                ctx.lineTo(x, y);
            }

            x += sliceWidth;
        }

        ctx.stroke();
    }

    drawCircular(ctx, WIDTH, HEIGHT) {
        const { primary, secondary } = this.themeColors;
        const centerX = WIDTH / 2;
        const centerY = HEIGHT / 2;
        const radius = Math.min(WIDTH, HEIGHT) / 3;

        for (let i = 0; i < this.dataArray.length; i++) {
            const angle = (i / this.dataArray.length) * Math.PI * 2;
            const barHeight = (this.dataArray[i] / 255) * radius;

            const x1 = centerX + Math.cos(angle) * radius;
            const y1 = centerY + Math.sin(angle) * radius;
            const x2 = centerX + Math.cos(angle) * (radius + barHeight);
            const y2 = centerY + Math.sin(angle) * (radius + barHeight);

            const gradient = ctx.createLinearGradient(x1, y1, x2, y2);
            gradient.addColorStop(0, primary);
            gradient.addColorStop(1, secondary);

            ctx.strokeStyle = gradient;
            ctx.lineWidth = 2;
            ctx.beginPath();
            ctx.moveTo(x1, y1);
            ctx.lineTo(x2, y2);
            ctx.stroke();
        }
    }

    onMount() {
        this.loadLibrary('');
        // Update progress every second
        this.progressInterval = setInterval(() => {
            if (!this.audio.paused) {
                this.rerender();
            }
        }, 1000);
    }

    onUnmount() {
        this.stopVisualizer();
        if (this.progressInterval) {
            clearInterval(this.progressInterval);
        }
        this.audio.pause();
    }
}
