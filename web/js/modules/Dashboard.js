/**
 * Dashboard Module
 * Features: Stats, Charts, Recent Activity, Quick Actions
 */

import { BaseComponent } from '../components/BaseComponent.js';
import { Card, CardGrid } from '../components/Card.js';
import { createElement } from '../core/utils.js';
import { state } from '../core/state.js';
import { api } from '../core/api.js';
import { formatFileSize, formatRelativeTime, groupBy } from '../core/utils.js';
import { icon, icons } from '../core/icons.js';

export class Dashboard extends BaseComponent {
    constructor(container) {
        super(container);
        this.activityLogs = [];
        this.stats = {
            totalMusic: 0,
            totalPhotos: 0,
            totalVideos: 0,
            totalStorage: 0
        };
    }

    render() {
        return createElement('div', { class: 'dashboard' }, [
            // Welcome Header
            createElement('div', { class: 'dashboard-header' }, [
                createElement('h1', {}, ['Dashboard']),
                createElement('p', { class: 'text-muted' }, [
                    `Welcome back, ${state.get('user')?.username || 'User'}`
                ])
            ]),

            // Stats Cards
            createElement('div', { class: 'stats-grid' }, [
                this.renderStatCard(icons.music, 'Music Files', this.stats.totalMusic, 'primary'),
                this.renderStatCard(icons.photos, 'Photos', this.stats.totalPhotos, 'success'),
                this.renderStatCard(icons.videos, 'Videos', this.stats.totalVideos, 'info'),
                this.renderStatCard(icons.dashboard, 'Storage Used', formatFileSize(this.stats.totalStorage), 'warning')
            ]),

            // Quick Actions
            createElement('div', { class: 'quick-actions' }, [
                createElement('h2', {}, ['Quick Actions']),
                createElement('div', { class: 'action-buttons' }, [
                    createElement('button', {
                        class: 'action-btn',
                        onClick: () => state.set('currentView', 'music')
                    }, [
                        createElement('span', { class: 'action-icon' }, [icon(icons.music, { size: 24 })]),
                        createElement('span', {}, ['Browse Music'])
                    ]),
                    createElement('button', {
                        class: 'action-btn',
                        onClick: () => state.set('currentView', 'photos')
                    }, [
                        createElement('span', { class: 'action-icon' }, [icon(icons.photos, { size: 24 })]),
                        createElement('span', {}, ['View Photos'])
                    ]),
                    createElement('button', {
                        class: 'action-btn',
                        onClick: () => state.set('currentView', 'videos')
                    }, [
                        createElement('span', { class: 'action-icon' }, [icon(icons.videos, { size: 24 })]),
                        createElement('span', {}, ['Watch Videos'])
                    ]),
                    createElement('button', {
                        class: 'action-btn',
                        onClick: () => state.set('currentView', 'files')
                    }, [
                        createElement('span', { class: 'action-icon' }, [icon(icons.files, { size: 24 })]),
                        createElement('span', {}, ['File Manager'])
                    ])
                ])
            ]),

            // Recent Activity
            createElement('div', { class: 'recent-activity' }, [
                createElement('div', { class: 'section-header' }, [
                    createElement('h2', {}, ['Recent Activity']),
                    createElement('button', {
                        class: 'btn btn-sm',
                        onClick: () => this.refreshActivity()
                    }, [icon(icons.refresh, { size: 16 }), ' Refresh'])
                ]),
                createElement('div', { class: 'activity-timeline' },
                    this.activityLogs.slice(0, 10).map(log =>
                        this.renderActivityItem(log)
                    )
                )
            ]),

            // Library Breakdown
            createElement('div', { class: 'library-breakdown' }, [
                createElement('h2', {}, ['Library Breakdown']),
                createElement('div', { class: 'breakdown-charts' }, [
                    this.renderMusicBreakdown(),
                    this.renderPhotoBreakdown()
                ])
            ])
        ]);
    }

    renderStatCard(iconName, label, value, variant = 'default') {
        return createElement('div', {
            class: `stat-card stat-card-${variant} hover-lift stagger-item`
        }, [
            createElement('div', { class: 'stat-header' }, [
                createElement('div', { class: 'stat-icon' }, [icon(iconName, { size: 32 })]),
                createElement('div', { class: 'stat-badge badge badge-' + variant }, ['+12%'])
            ]),
            createElement('div', { class: 'stat-content' }, [
                createElement('div', { class: 'stat-value' }, [String(value)]),
                createElement('div', { class: 'stat-label' }, [label])
            ]),
            // Mini sparkline/progress indicator
            createElement('div', { class: 'stat-progress' }, [
                createElement('div', {
                    class: 'stat-progress-fill',
                    style: { width: '65%' }
                })
            ])
        ]);
    }

    renderActivityItem(log) {
        const activityIcons = {
            upload: 'upload',
            download: 'download',
            delete: 'trash-2',
            login: 'log-in',
            logout: 'log-out',
            read: 'eye',
            write: 'edit-2'
        };

        const iconName = activityIcons[log.action] || 'circle';
        const timestamp = formatRelativeTime(new Date(log.timestamp).getTime());
        const actionColors = {
            upload: 'success',
            download: 'info',
            delete: 'danger',
            login: 'primary',
            logout: 'warning'
        };

        const colorVariant = actionColors[log.action] || 'primary';

        return createElement('div', { class: 'activity-item hover-scale stagger-item' }, [
            createElement('div', {
                class: `activity-icon activity-icon-${colorVariant}`
            }, [icon(iconName, { size: 18 })]),
            createElement('div', { class: 'activity-content' }, [
                createElement('p', { class: 'activity-message' }, [
                    createElement('strong', {}, [log.username || 'User']),
                    ` ${log.action}`,
                    log.path && createElement('span', { class: 'activity-path' }, [` ${log.path}`])
                ].filter(Boolean)),
                createElement('p', { class: 'activity-time' }, [timestamp])
            ]),
            createElement('div', {
                class: `activity-status badge badge-${log.success ? 'success' : 'danger'}`
            }, [icon(log.success ? 'check' : 'x', { size: 12 })])
        ]);
    }

    renderMusicBreakdown() {
        const music = state.get('musicLibrary') || [];
        const byGenre = groupBy(music, 'metadata.genre');
        const genres = Object.entries(byGenre)
            .map(([genre, tracks]) => ({
                name: genre || 'Unknown',
                count: tracks.length
            }))
            .sort((a, b) => b.count - a.count)
            .slice(0, 5);

        return createElement('div', { class: 'breakdown-card' }, [
            createElement('h3', {}, ['Music by Genre']),
            createElement('div', { class: 'breakdown-list' },
                genres.map(genre =>
                    createElement('div', { class: 'breakdown-item' }, [
                        createElement('span', { class: 'breakdown-label' }, [genre.name]),
                        createElement('div', { class: 'breakdown-bar' }, [
                            createElement('div', {
                                class: 'breakdown-fill',
                                style: {
                                    width: `${(genre.count / music.length) * 100}%`
                                }
                            })
                        ]),
                        createElement('span', { class: 'breakdown-value' }, [String(genre.count)])
                    ])
                )
            )
        ]);
    }

    renderPhotoBreakdown() {
        const photos = state.get('photoLibrary') || [];
        const byOrientation = {
            landscape: photos.filter(p => (p.metadata?.width || 0) > (p.metadata?.height || 0)).length,
            portrait: photos.filter(p => (p.metadata?.width || 0) < (p.metadata?.height || 0)).length,
            square: photos.filter(p => (p.metadata?.width || 0) === (p.metadata?.height || 0)).length
        };

        return createElement('div', { class: 'breakdown-card' }, [
            createElement('h3', {}, ['Photos by Orientation']),
            createElement('div', { class: 'breakdown-list' },
                Object.entries(byOrientation).map(([orientation, count]) =>
                    createElement('div', { class: 'breakdown-item' }, [
                        createElement('span', { class: 'breakdown-label' }, [
                            orientation.charAt(0).toUpperCase() + orientation.slice(1)
                        ]),
                        createElement('div', { class: 'breakdown-bar' }, [
                            createElement('div', {
                                class: 'breakdown-fill',
                                style: {
                                    width: `${(count / photos.length) * 100}%`
                                }
                            })
                        ]),
                        createElement('span', { class: 'breakdown-value' }, [String(count)])
                    ])
                )
            )
        ]);
    }

    async refreshActivity() {
        try {
            this.activityLogs = await api.getActivityLogs(20);
            this.rerender();
        } catch (error) {
            console.error('Failed to load activity:', error);
        }
    }

    async loadStats() {
        const music = state.get('musicLibrary') || [];
        const photos = state.get('photoLibrary') || [];
        const videos = state.get('videoLibrary') || [];

        this.stats = {
            totalMusic: music.length,
            totalPhotos: photos.length,
            totalVideos: videos.length,
            totalStorage: [
                ...music.map(m => m.size || 0),
                ...photos.map(p => p.size || 0),
                ...videos.map(v => v.size || 0)
            ].reduce((a, b) => a + b, 0)
        };

        this.rerender();
    }

    onMount() {
        this.loadStats();
        this.refreshActivity();

        // Subscribe to library changes
        this.subscribe('musicLibrary', () => this.loadStats());
        this.subscribe('photoLibrary', () => this.loadStats());
        this.subscribe('videoLibrary', () => this.loadStats());
    }
}
