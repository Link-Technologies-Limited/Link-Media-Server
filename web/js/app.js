/**
 * Main Application
 * Orchestrates all modules and manages routing
 */

import { state } from './core/state.js';
import { api } from './core/api.js';
import { createElement } from './core/utils.js';
import { icon, icons } from './core/icons.js';

// Components
import { NotificationContainer } from './components/Notification.js';

// Modules
import { Dashboard } from './modules/Dashboard.js';
import { MusicPlayer } from './modules/MusicPlayer.js';
import { PhotoGallery } from './modules/PhotoGallery.js';
import { VideoPlayer } from './modules/VideoPlayer.js';
import { FileManager } from './modules/FileManager.js';
import { FileExplorer } from './modules/FileExplorer.js';
import { Settings } from './modules/Settings.js';

class App {
    constructor() {
        this.container = document.getElementById('app');
        this.currentModule = null;
        this.notificationContainer = new NotificationContainer();

        // Initialize
        this.init();
    }

    async init() {
        // Mount notification system
        this.notificationContainer.mount();

        // Apply theme
        const theme = state.get('theme');
        this.applyTheme(theme);

        const token = state.get('authToken');
        if (token) {
            try {
                const user = await api.getCurrentUser();
                state.set('user', user);
                await this.loadLibraries();
                this.render();
            } catch (error) {
                console.warn('Session invalid, showing login');
                state.set('authToken', '');
                this.renderLogin();
            }
        } else {
            this.renderLogin();
        }

        // Subscribe to view changes
        state.subscribe('currentView', (view) => {
            this.loadView(view);
        });

        // Subscribe to theme changes
        state.subscribe('theme', (theme) => {
            this.applyTheme(theme);
        });
    }

    applyTheme(theme) {
        if (theme === 'auto') {
            if (!this.autoThemeMediaQuery) {
                this.autoThemeMediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
                this.autoThemeListener = () => this.applyTheme('auto');
                this.autoThemeMediaQuery.addEventListener('change', this.autoThemeListener);
            }
            const prefersDark = this.autoThemeMediaQuery.matches;
            document.documentElement.setAttribute('data-theme', prefersDark ? 'dark' : 'light');
            return;
        }

        if (this.autoThemeMediaQuery && this.autoThemeListener) {
            this.autoThemeMediaQuery.removeEventListener('change', this.autoThemeListener);
            this.autoThemeMediaQuery = null;
            this.autoThemeListener = null;
        }

        document.documentElement.setAttribute('data-theme', theme);
    }

    async loadLibraries() {
        state.setLoading('libraries', true);
        try {
            const [music, photos, videos] = await Promise.all([
                api.listMusic('').catch(() => []),
                api.listPhotos('').catch(() => []),
                api.listVideos('').catch(() => [])
            ]);

            state.set('musicLibrary', music);
            state.set('photoLibrary', photos);
            state.set('videoLibrary', videos);

            const playable = music.filter(item => !item.isDir && item.fileType === 'audio');
            if (playable.length) {
                state.set('queue', playable);
                if (!state.get('currentTrack')) {
                    state.set('currentTrack', playable[0]);
                }
            }
        } catch (error) {
            console.error('Failed to load libraries:', error);
            state.addNotification('error', 'Failed to load libraries');
        } finally {
            state.setLoading('libraries', false);
        }
    }

    render() {
        this.container.innerHTML = '';

        // Create layout
        const layout = createElement('div', { class: 'app-layout' }, [
            this.renderSidebar(),
            this.renderMain()
        ]);

        this.container.appendChild(layout);

        // Load initial view
        this.loadView(state.get('currentView'));
    }

    renderSidebar() {
        const currentView = state.get('currentView');
        const user = state.get('user');

        return createElement('aside', { class: 'sidebar' }, [
            // Logo
            createElement('div', { class: 'sidebar-logo' }, [
                createElement('h2', {}, [
                    icon(icons.film, { size: 24, style: 'margin-right: 8px' }),
                    ' MediaServer'
                ])
            ]),

            // Navigation
            createElement('nav', { class: 'sidebar-nav' }, [
                this.renderNavItem('dashboard', icons.dashboard, 'Dashboard'),
                this.renderNavItem('music', icons.music, 'Music'),
                this.renderNavItem('photos', icons.photos, 'Photos'),
                this.renderNavItem('videos', icons.videos, 'Videos'),
                this.renderNavItem('files', icons.files, 'Files'),
                this.renderNavItem('settings', icons.settings, 'Settings')
            ]),

            // User Info
            createElement('div', { class: 'sidebar-user' }, [
                createElement('div', { class: 'user-avatar' }, [
                    user?.username?.charAt(0).toUpperCase() || 'U'
                ]),
                createElement('div', { class: 'user-info' }, [
                    createElement('p', { class: 'user-name' }, [user?.username || 'User']),
                    createElement('button', {
                        class: 'btn-link',
                        onClick: () => this.logout()
                    }, ['Logout'])
                ])
            ])
        ]);
    }

    renderNavItem(view, iconName, label) {
        const currentView = state.get('currentView');
        const isActive = currentView === view;

        return createElement('a', {
            class: `nav-item ${isActive ? 'active' : ''}`,
            onClick: (e) => {
                e.preventDefault();
                state.set('currentView', view);
            }
        }, [
            createElement('span', { class: 'nav-icon' }, [icon(iconName, { size: 20 })]),
            createElement('span', { class: 'nav-label' }, [label])
        ]);
    }

    renderMain() {
        return createElement('main', { class: 'main-content' }, [
            createElement('div', {
                id: 'view-container',
                class: 'view-container'
            })
        ]);
    }

    loadView(view) {
        // Unmount current module
        if (this.currentModule) {
            this.currentModule.unmount();
            this.currentModule = null;
        }

        const container = document.getElementById('view-container');
        if (!container) return;

        // Load new module
        switch (view) {
            case 'dashboard':
                this.currentModule = new Dashboard(container);
                break;
            case 'music':
                this.currentModule = new MusicPlayer(container);
                break;
            case 'photos':
                this.currentModule = new PhotoGallery(container);
                break;
            case 'videos':
                this.currentModule = new VideoPlayer(container);
                break;
            case 'files':
                this.currentModule = new FileExplorer(container);
                break;
            case 'settings':
                this.currentModule = new Settings(container);
                break;
            default:
                container.innerHTML = '<div class="error">View not found</div>';
                return;
        }

        if (this.currentModule) {
            this.currentModule.mount();
        }
    }

    renderLogin() {
        this.container.innerHTML = '';

        const loginForm = createElement('div', { class: 'login-container' }, [
            createElement('div', { class: 'login-card' }, [
                createElement('h1', {}, [
                    icon(icons.film, { size: 32, style: 'margin-right: 12px' }),
                    'MediaServer'
                ]),
                createElement('p', { class: 'text-muted' }, ['Sign in to continue']),

                createElement('form', {
                    id: 'login-form',
                    onSubmit: (e) => {
                        e.preventDefault();
                        this.handleLogin(e);
                    }
                }, [
                    createElement('div', { class: 'form-group' }, [
                        createElement('label', { for: 'username' }, ['Username']),
                        createElement('input', {
                            type: 'text',
                            id: 'username',
                            name: 'username',
                            required: true,
                            autocomplete: 'username'
                        })
                    ]),
                    createElement('div', { class: 'form-group' }, [
                        createElement('label', { for: 'password' }, ['Password']),
                        createElement('input', {
                            type: 'password',
                            id: 'password',
                            name: 'password',
                            required: true,
                            autocomplete: 'current-password'
                        })
                    ]),
                    createElement('button', {
                        type: 'submit',
                        class: 'btn btn-primary btn-block'
                    }, ['Login']),
                    createElement('p', { class: 'text-center text-muted', style: { marginTop: '1rem' } }, [
                        "Don't have an account? ",
                        createElement('a', {
                            href: '#',
                            onClick: (e) => {
                                e.preventDefault();
                                this.renderRegister();
                            }
                        }, ['Register'])
                    ])
                ])
            ])
        ]);

        this.container.appendChild(loginForm);
    }

    renderRegister() {
        this.container.innerHTML = '';

        const registerForm = createElement('div', { class: 'login-container' }, [
            createElement('div', { class: 'login-card' }, [
                createElement('h1', {}, ['Create Account']),
                createElement('p', { class: 'text-muted' }, ['Sign up to get started']),

                createElement('form', {
                    id: 'register-form',
                    onSubmit: (e) => {
                        e.preventDefault();
                        this.handleRegister(e);
                    }
                }, [
                    createElement('div', { class: 'form-group' }, [
                        createElement('label', { for: 'username' }, ['Username']),
                        createElement('input', {
                            type: 'text',
                            id: 'username',
                            name: 'username',
                            required: true,
                            autocomplete: 'username'
                        })
                    ]),
                    createElement('div', { class: 'form-group' }, [
                        createElement('label', { for: 'password' }, ['Password']),
                        createElement('input', {
                            type: 'password',
                            id: 'password',
                            name: 'password',
                            required: true,
                            autocomplete: 'new-password'
                        })
                    ]),
                    createElement('div', { class: 'form-group' }, [
                        createElement('label', { for: 'confirm-password' }, ['Confirm Password']),
                        createElement('input', {
                            type: 'password',
                            id: 'confirm-password',
                            name: 'confirm-password',
                            required: true,
                            autocomplete: 'new-password'
                        })
                    ]),
                    createElement('button', {
                        type: 'submit',
                        class: 'btn btn-primary btn-block'
                    }, ['Register']),
                    createElement('p', { class: 'text-center text-muted', style: { marginTop: '1rem' } }, [
                        'Already have an account? ',
                        createElement('a', {
                            href: '#',
                            onClick: (e) => {
                                e.preventDefault();
                                this.renderLogin();
                            }
                        }, ['Login'])
                    ])
                ])
            ])
        ]);

        this.container.appendChild(registerForm);
    }

    async handleLogin(e) {
        const formData = new FormData(e.target);
        const username = formData.get('username');
        const password = formData.get('password');

        try {
            const response = await api.login(username, password);
            state.set('authToken', response.token);
            state.set('user', response.user || { username });
            state.addNotification('success', 'Login successful!');
            await this.loadLibraries();
            this.render();
        } catch (error) {
            state.addNotification('error', 'Login failed: ' + error.message);
        }
    }

    async handleRegister(e) {
        const formData = new FormData(e.target);
        const username = formData.get('username');
        const password = formData.get('password');
        const confirmPassword = formData.get('confirm-password');

        if (password !== confirmPassword) {
            state.addNotification('error', 'Passwords do not match');
            return;
        }

        try {
            await api.register(username, password);
            state.addNotification('success', 'Registration successful! Please login.');
            this.renderLogin();
        } catch (error) {
            state.addNotification('error', 'Registration failed: ' + error.message);
        }
    }

    async logout() {
        try {
            await api.logout();
        } catch (error) {
            state.addNotification('error', 'Logout failed');
        } finally {
            state.set('authToken', '');
            state.set('user', null);
            state.set('musicLibrary', []);
            state.set('photoLibrary', []);
            state.set('videoLibrary', []);
            state.set('queue', []);
            state.set('currentTrack', null);
            state.set('currentView', 'dashboard');
            state.addNotification('success', 'Logged out successfully');
            this.renderLogin();
        }
    }
}

const initialView = window.__INITIAL_VIEW;
if (initialView) {
    state.set('currentView', initialView);
}

function boot() {
    try {
        new App();
    } catch (error) {
        console.error('MediaServer UI failed to initialize', error);
        const container = document.getElementById('app');
        if (container) {
            container.innerHTML = '<div class="error">Failed to load interface. Check console for details.</div>';
        }
    }
}

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot);
} else {
    boot();
}
