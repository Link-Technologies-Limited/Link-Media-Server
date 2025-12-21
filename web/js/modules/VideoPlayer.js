/**
 * Video Player Module
 * Features: Custom controls, Playlist, Quality selection, Subtitles
 */

import { BaseComponent } from '../components/BaseComponent.js';
import { createElement } from '../core/utils.js';
import { state } from '../core/state.js';
import { api } from '../core/api.js';
import { formatDuration } from '../core/utils.js';

export class VideoPlayer extends BaseComponent {
    constructor(container) {
        super(container);

        this.currentVideo = null;
        this.playlist = [];
        this.isFullscreen = false;
        this.controlsVisible = true;
        this.controlsTimeout = null;
        this.playbackRate = 1.0;

        this.currentPath = '';
        this.libraryItems = [];
        this.history = [''];
        this.loadingLibrary = false;
    }

    render() {
        const videos = this.playlist || [];

        return createElement('div', { class: 'video-module' }, [
            createElement('div', { class: 'video-layout' }, [
                this.renderLibraryBrowser(),
                createElement('div', { class: 'video-player-panel' }, [
                    this.renderPlayerContainer(),
                    this.renderPlaylist(videos)
                ])
            ])
        ]);
    }

    renderPlayerContainer() {
        return createElement('div', {
            class: 'video-player-container',
            onMouseMove: () => this.showControls(),
            onMouseLeave: () => this.hideControls()
        }, [
            createElement('video', {
                id: 'video-element',
                onClick: () => this.togglePlay()
            }),
            this.renderControls(),
            createElement('div', { class: 'video-loading', style: { display: 'none' } }, [
                createElement('div', { class: 'spinner' })
            ])
        ]);
    }

    renderPlaylist(videos) {
        return createElement('div', { class: 'video-playlist' }, [
            createElement('div', { class: 'playlist-header' }, [
                createElement('h3', {}, ['Videos']),
                createElement('button', {
                    class: 'btn btn-sm',
                    onClick: () => this.shufflePlaylist()
                }, ['Shuffle'])
            ]),
            videos.length
                ? createElement('div', { class: 'playlist-items' },
                    videos.map(video =>
                        createElement('div', {
                            class: `playlist-item ${this.currentVideo?.path === video.path ? 'active' : ''}`,
                            onClick: () => this.playVideo(video)
                        }, [
                            createElement('div', { class: 'playlist-thumbnail' }, [
                                createElement('img', {
                                    src: api.getThumbnailURL(video.path),
                                    alt: video.name
                                }),
                                createElement('span', { class: 'duration-badge' }, [
                                    formatDuration(video.metadata?.duration || 0)
                                ])
                            ]),
                            createElement('div', { class: 'playlist-info' }, [
                                createElement('h4', {}, [video.name]),
                                createElement('p', {}, [
                                    video.metadata?.resolution || 'Unknown',
                                    ' • ',
                                    video.metadata?.codec || 'Unknown codec'
                                ])
                            ])
                        ])
                    )
                )
                : createElement('p', { class: 'text-muted' }, ['No videos in this folder'])
        ]);
    }

    renderControls() {
        const videoEl = document.getElementById('video-element');
        const currentTime = videoEl?.currentTime || 0;
        const duration = videoEl?.duration || 0;
        const paused = videoEl?.paused !== false;

        return createElement('div', {
            class: `video-controls ${this.controlsVisible ? 'visible' : ''}`,
            onClick: (e) => e.stopPropagation()
        }, [
            // Progress Bar
            createElement('div', {
                class: 'video-progress',
                onClick: (e) => this.seek(e)
            }, [
                createElement('div', {
                    class: 'progress-fill',
                    style: {
                        width: `${(currentTime / duration) * 100}%`
                    }
                }),
                createElement('div', { class: 'progress-buffered' })
            ]),

            // Control Buttons
            createElement('div', { class: 'video-controls-row' }, [
                // Left controls
                createElement('div', { class: 'controls-left' }, [
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.togglePlay()
                    }, [paused ? '▶' : '⏸']),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.skipBackward()
                    }, ['⏪']),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.skipForward()
                    }, ['⏩']),
                    createElement('div', { class: 'volume-control' }, [
                        createElement('button', {
                            class: 'btn-icon',
                            onClick: () => this.toggleMute()
                        }, [videoEl?.volume > 0 ? '🔊' : '🔇']),
                        createElement('input', {
                            type: 'range',
                            min: '0',
                            max: '1',
                            step: '0.1',
                            value: videoEl?.volume || 1,
                            onInput: (e) => this.setVolume(e.target.value)
                        })
                    ]),
                    createElement('span', { class: 'time-display' }, [
                        `${formatDuration(currentTime)} / ${formatDuration(duration)}`
                    ])
                ]),

                // Right controls
                createElement('div', { class: 'controls-right' }, [
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.cyclePlaybackRate(),
                        title: 'Playback Speed'
                    }, [`${this.playbackRate}x`]),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.togglePictureInPicture(),
                        title: 'Picture in Picture'
                    }, ['⧉']),
                    createElement('button', {
                        class: 'btn-icon',
                        onClick: () => this.toggleFullscreen()
                    }, [this.isFullscreen ? '⊡' : '⛶'])
                ])
            ])
        ]);
    }

    playVideo(video) {
        this.currentVideo = video;
        const videoEl = this.$('#video-element');

        if (videoEl) {
            videoEl.src = api.getVideoURL(video.path);
            videoEl.load();
            videoEl.play().catch(e => console.error('Playback error:', e));
        }

        this.rerender();
    }

    togglePlay() {
        const videoEl = this.$('#video-element');
        if (!videoEl) return;

        if (videoEl.paused) {
            videoEl.play();
        } else {
            videoEl.pause();
        }
        this.rerender();
    }

    seek(e) {
        const videoEl = this.$('#video-element');
        if (!videoEl) return;

        const progressBar = e.currentTarget;
        const rect = progressBar.getBoundingClientRect();
        const percent = (e.clientX - rect.left) / rect.width;
        videoEl.currentTime = percent * videoEl.duration;
    }

    skipForward() {
        const videoEl = this.$('#video-element');
        if (videoEl) {
            videoEl.currentTime = Math.min(videoEl.currentTime + 10, videoEl.duration);
        }
    }

    skipBackward() {
        const videoEl = this.$('#video-element');
        if (videoEl) {
            videoEl.currentTime = Math.max(videoEl.currentTime - 10, 0);
        }
    }

    toggleMute() {
        const videoEl = this.$('#video-element');
        if (videoEl) {
            videoEl.muted = !videoEl.muted;
            this.rerender();
        }
    }

    setVolume(volume) {
        const videoEl = this.$('#video-element');
        if (videoEl) {
            videoEl.volume = parseFloat(volume);
            this.rerender();
        }
    }

    cyclePlaybackRate() {
        const rates = [0.5, 0.75, 1.0, 1.25, 1.5, 2.0];
        const currentIdx = rates.indexOf(this.playbackRate);
        this.playbackRate = rates[(currentIdx + 1) % rates.length];

        const videoEl = this.$('#video-element');
        if (videoEl) {
            videoEl.playbackRate = this.playbackRate;
        }
        this.rerender();
    }

    async togglePictureInPicture() {
        const videoEl = this.$('#video-element');
        if (!videoEl || !document.pictureInPictureEnabled) return;

        try {
            if (document.pictureInPictureElement) {
                await document.exitPictureInPicture();
            } else {
                await videoEl.requestPictureInPicture();
            }
        } catch (error) {
            console.error('PiP error:', error);
        }
    }

    toggleFullscreen() {
        const container = this.$('.video-player-container');
        if (!container) return;

        if (!document.fullscreenElement) {
            container.requestFullscreen().catch(err => {
                console.error('Fullscreen error:', err);
            });
        } else {
            document.exitFullscreen();
        }
    }

    shufflePlaylist() {
        const videos = state.get('videoLibrary');
        const shuffled = [...videos].sort(() => Math.random() - 0.5);
        state.set('videoLibrary', shuffled);
        this.rerender();
    }

    showControls() {
        this.controlsVisible = true;
        this.rerender();

        if (this.controlsTimeout) {
            clearTimeout(this.controlsTimeout);
        }

        this.controlsTimeout = setTimeout(() => {
            const videoEl = this.$('#video-element');
            if (videoEl && !videoEl.paused) {
                this.controlsVisible = false;
                this.rerender();
            }
        }, 3000);
    }

    hideControls() {
        if (this.controlsTimeout) {
            clearTimeout(this.controlsTimeout);
        }

        const videoEl = this.$('#video-element');
        if (videoEl && !videoEl.paused) {
            this.controlsVisible = false;
            this.rerender();
        }
    }

    onMount() {
        const videoEl = this.$('#video-element');
        if (!videoEl) return;

        // Event listeners
        videoEl.addEventListener('timeupdate', () => this.rerender());
        videoEl.addEventListener('loadstart', () => {
            const loader = this.$('.video-loading');
            if (loader) loader.style.display = 'flex';
        });
        videoEl.addEventListener('canplay', () => {
            const loader = this.$('.video-loading');
            if (loader) loader.style.display = 'none';
        });
        videoEl.addEventListener('ended', () => {
            // Play next video in playlist
            const videos = state.get('videoLibrary');
            const currentIdx = videos.findIndex(v => v.path === this.currentVideo?.path);
            if (currentIdx >= 0 && currentIdx < videos.length - 1) {
                this.playVideo(videos[currentIdx + 1]);
            }
        });

        // Fullscreen change
        document.addEventListener('fullscreenchange', () => {
            this.isFullscreen = !!document.fullscreenElement;
            this.rerender();
        });

        // Keyboard shortcuts
        this.keyHandler = (e) => {
            if (e.target.tagName === 'INPUT') return;

            if (e.key === ' ') {
                e.preventDefault();
                this.togglePlay();
            } else if (e.key === 'ArrowRight') {
                e.preventDefault();
                this.skipForward();
            } else if (e.key === 'ArrowLeft') {
                e.preventDefault();
                this.skipBackward();
            } else if (e.key === 'f') {
                this.toggleFullscreen();
            } else if (e.key === 'm') {
                this.toggleMute();
            }
        };

        document.addEventListener('keydown', this.keyHandler);

        // Load first video
        const videos = state.get('videoLibrary');
        if (videos.length > 0 && !this.currentVideo) {
            this.currentVideo = videos[0];
            videoEl.src = api.getVideoURL(videos[0].path);
        }
    }

    onUnmount() {
        if (this.keyHandler) {
            document.removeEventListener('keydown', this.keyHandler);
        }
        if (this.controlsTimeout) {
            clearTimeout(this.controlsTimeout);
        }
    }
}
