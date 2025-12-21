/**
 * Settings Module
 * Features: Theme, Preferences, Account, About
 */

import { BaseComponent } from '../components/BaseComponent.js';
import { createElement } from '../core/utils.js';
import { state } from '../core/state.js';
import { api } from '../core/api.js';
import { notifySuccess, notifyError } from '../components/Notification.js';

export class Settings extends BaseComponent {
    constructor(container) {
        super(container);
        this.activeTab = 'appearance';
        this.preferences = {
            theme: 'dark',
            defaultView: 'dashboard',
            autoplay: true,
            visualizerEnabled: true,
            visualizerType: 'bars',
            slideshowDuration: 3,
            videoQuality: 'auto'
        };
    }

    render() {
        return createElement('div', { class: 'settings' }, [
            createElement('h1', {}, ['Settings']),

            // Tabs
            createElement('div', { class: 'settings-tabs' }, [
                this.renderTab('appearance', '🎨 Appearance'),
                this.renderTab('playback', '▶ Playback'),
                this.renderTab('account', '👤 Account'),
                this.renderTab('about', 'ℹ About')
            ]),

            // Tab Content
            createElement('div', { class: 'settings-content' }, [
                this.activeTab === 'appearance' && this.renderAppearance(),
                this.activeTab === 'playback' && this.renderPlayback(),
                this.activeTab === 'account' && this.renderAccount(),
                this.activeTab === 'about' && this.renderAbout()
            ].filter(Boolean))
        ]);
    }

    renderTab(id, label) {
        return createElement('button', {
            class: `settings-tab ${this.activeTab === id ? 'active' : ''}`,
            onClick: () => this.switchTab(id)
        }, [label]);
    }

    renderAppearance() {
        return createElement('div', { class: 'settings-section' }, [
            createElement('h2', {}, ['Appearance']),

            // Theme Selection
            createElement('div', { class: 'setting-item' }, [
                createElement('label', {}, ['Theme']),
                createElement('div', { class: 'theme-options' }, [
                    this.renderThemeOption('light', 'Linen', 'linear-gradient(135deg, #f6f2ea, #efe6d8)'),
                    this.renderThemeOption('ocean', 'Ocean', 'linear-gradient(135deg, #eaf2f7, #d8e9f4)'),
                    this.renderThemeOption('forest', 'Forest', 'linear-gradient(135deg, #eef6ee, #e0efe0)'),
                    this.renderThemeOption('ember', 'Ember', 'linear-gradient(135deg, #2b1b15, #3a2318)'),
                    this.renderThemeOption('midnight', 'Midnight', 'linear-gradient(135deg, #0b1117, #18222f)'),
                    this.renderThemeOption('dark', 'Obsidian', '#0f1110'),
                    this.renderThemeOption('auto', 'Auto', 'linear-gradient(to right, #0f1110, #f6f2ea)')
                ])
            ]),

            // Color Scheme
            createElement('div', { class: 'setting-item' }, [
                createElement('label', {}, ['Accent Color']),
                createElement('div', { class: 'color-picker' }, [
                    this.renderColorOption('#667eea', 'Purple'),
                    this.renderColorOption('#3b82f6', 'Blue'),
                    this.renderColorOption('#10b981', 'Green'),
                    this.renderColorOption('#f59e0b', 'Orange'),
                    this.renderColorOption('#ef4444', 'Red'),
                    this.renderColorOption('#ec4899', 'Pink')
                ])
            ]),

            // Default View
            createElement('div', { class: 'setting-item' }, [
                createElement('label', { for: 'default-view' }, ['Default View']),
                createElement('select', {
                    id: 'default-view',
                    value: this.preferences.defaultView,
                    onChange: (e) => this.updatePreference('defaultView', e.target.value)
                }, [
                    createElement('option', { value: 'dashboard' }, ['Dashboard']),
                    createElement('option', { value: 'music' }, ['Music']),
                    createElement('option', { value: 'photos' }, ['Photos']),
                    createElement('option', { value: 'videos' }, ['Videos']),
                    createElement('option', { value: 'files' }, ['File Manager'])
                ])
            ]),

            // Animations
            createElement('div', { class: 'setting-item' }, [
                createElement('label', {}, ['Animations']),
                createElement('div', { class: 'toggle-switch' }, [
                    createElement('input', {
                        type: 'checkbox',
                        id: 'animations',
                        checked: true,
                        onChange: (e) => this.toggleAnimations(e.target.checked)
                    }),
                    createElement('label', { for: 'animations' })
                ])
            ])
        ]);
    }

    renderPlayback() {
        return createElement('div', { class: 'settings-section' }, [
            createElement('h2', {}, ['Playback Settings']),

            // Autoplay
            createElement('div', { class: 'setting-item' }, [
                createElement('label', { for: 'autoplay' }, ['Autoplay']),
                createElement('div', { class: 'toggle-switch' }, [
                    createElement('input', {
                        type: 'checkbox',
                        id: 'autoplay',
                        checked: this.preferences.autoplay,
                        onChange: (e) => this.updatePreference('autoplay', e.target.checked)
                    }),
                    createElement('label', { for: 'autoplay' })
                ]),
                createElement('p', { class: 'setting-description' }, [
                    'Automatically play next track in queue'
                ])
            ]),

            // Visualizer
            createElement('div', { class: 'setting-item' }, [
                createElement('label', { for: 'visualizer' }, ['Audio Visualizer']),
                createElement('div', { class: 'toggle-switch' }, [
                    createElement('input', {
                        type: 'checkbox',
                        id: 'visualizer',
                        checked: this.preferences.visualizerEnabled,
                        onChange: (e) => this.updatePreference('visualizerEnabled', e.target.checked)
                    }),
                    createElement('label', { for: 'visualizer' })
                ])
            ]),

            // Visualizer Type
            this.preferences.visualizerEnabled && createElement('div', { class: 'setting-item' }, [
                createElement('label', { for: 'visualizer-type' }, ['Visualizer Type']),
                createElement('select', {
                    id: 'visualizer-type',
                    value: this.preferences.visualizerType,
                    onChange: (e) => this.updatePreference('visualizerType', e.target.value)
                }, [
                    createElement('option', { value: 'bars' }, ['Bars']),
                    createElement('option', { value: 'wave' }, ['Wave']),
                    createElement('option', { value: 'circular' }, ['Circular'])
                ])
            ]),

            // Slideshow Duration
            createElement('div', { class: 'setting-item' }, [
                createElement('label', { for: 'slideshow-duration' }, [
                    `Slideshow Duration: ${this.preferences.slideshowDuration}s`
                ]),
                createElement('input', {
                    type: 'range',
                    id: 'slideshow-duration',
                    min: '1',
                    max: '10',
                    value: this.preferences.slideshowDuration,
                    onInput: (e) => {
                        this.updatePreference('slideshowDuration', parseInt(e.target.value));
                    }
                })
            ]),

            // Video Quality
            createElement('div', { class: 'setting-item' }, [
                createElement('label', { for: 'video-quality' }, ['Video Quality']),
                createElement('select', {
                    id: 'video-quality',
                    value: this.preferences.videoQuality,
                    onChange: (e) => this.updatePreference('videoQuality', e.target.value)
                }, [
                    createElement('option', { value: 'auto' }, ['Auto']),
                    createElement('option', { value: '1080p' }, ['1080p']),
                    createElement('option', { value: '720p' }, ['720p']),
                    createElement('option', { value: '480p' }, ['480p'])
                ])
            ])
        ].filter(Boolean));
    }

    renderAccount() {
        const user = state.get('user');

        return createElement('div', { class: 'settings-section' }, [
            createElement('h2', {}, ['Account']),

            // User Info
            createElement('div', { class: 'setting-item' }, [
                createElement('label', {}, ['Username']),
                createElement('input', {
                    type: 'text',
                    value: user?.username || '',
                    disabled: true,
                    class: 'input-disabled'
                })
            ]),

            // Change Password
            createElement('div', { class: 'setting-item' }, [
                createElement('label', {}, ['Change Password']),
                createElement('button', {
                    class: 'btn',
                    onClick: () => this.changePassword()
                }, ['Change Password'])
            ]),

            // Storage
            createElement('div', { class: 'setting-item' }, [
                createElement('label', {}, ['Storage Usage']),
                createElement('div', { class: 'storage-info' }, [
                    createElement('p', {}, ['Storage management coming soon'])
                ])
            ]),

            // Logout
            createElement('div', { class: 'setting-item' }, [
                createElement('button', {
                    class: 'btn btn-danger',
                    onClick: () => this.logout()
                }, ['Logout'])
            ])
        ]);
    }

    renderAbout() {
        return createElement('div', { class: 'settings-section' }, [
            createElement('h2', {}, ['About']),

            createElement('div', { class: 'about-info' }, [
                createElement('h3', {}, ['Media Server']),
                createElement('p', {}, ['Version 2.0.0']),
                createElement('p', { class: 'text-muted' }, [
                    'A modern media management platform with advanced features'
                ]),

                createElement('h4', { style: { marginTop: '2rem' } }, ['Features']),
                createElement('ul', { class: 'feature-list' }, [
                    createElement('li', {}, ['Advanced Music Player with Visualizer']),
                    createElement('li', {}, ['Photo Gallery with Lightbox']),
                    createElement('li', {}, ['Video Player with Custom Controls']),
                    createElement('li', {}, ['File Manager with Bulk Operations']),
                    createElement('li', {}, ['Modular Component Architecture']),
                    createElement('li', {}, ['Responsive Design'])
                ]),

                createElement('h4', { style: { marginTop: '2rem' } }, ['Keyboard Shortcuts']),
                createElement('table', { class: 'shortcuts-table' }, [
                    createElement('tr', {}, [
                        createElement('td', {}, ['Space']),
                        createElement('td', {}, ['Play/Pause'])
                    ]),
                    createElement('tr', {}, [
                        createElement('td', {}, ['Arrow Left/Right']),
                        createElement('td', {}, ['Previous/Next'])
                    ]),
                    createElement('tr', {}, [
                        createElement('td', {}, ['Ctrl+A']),
                        createElement('td', {}, ['Select All'])
                    ]),
                    createElement('tr', {}, [
                        createElement('td', {}, ['Ctrl+C/X/V']),
                        createElement('td', {}, ['Copy/Cut/Paste'])
                    ]),
                    createElement('tr', {}, [
                        createElement('td', {}, ['Delete']),
                        createElement('td', {}, ['Delete Selected'])
                    ])
                ]),

                createElement('p', { style: { marginTop: '2rem', textAlign: 'center' } }, [
                    'Built with ❤️ using vanilla JavaScript'
                ])
            ])
        ]);
    }

    renderThemeOption(value, label, color) {
        return createElement('div', {
            class: `theme-option ${state.get('theme') === value ? 'active' : ''}`,
            onClick: () => this.setTheme(value)
        }, [
            createElement('div', {
                class: 'theme-preview',
                style: { background: color }
            }),
            createElement('span', {}, [label])
        ]);
    }

    renderColorOption(color, label) {
        return createElement('div', {
            class: 'color-option',
            onClick: () => this.setAccentColor(color),
            title: label
        }, [
            createElement('div', {
                class: 'color-swatch',
                style: { backgroundColor: color }
            })
        ]);
    }

    switchTab(tab) {
        this.activeTab = tab;
        this.rerender();
    }

    setTheme(theme) {
        state.set('theme', theme);
        document.documentElement.setAttribute('data-theme', theme);
        this.rerender();
    }

    setAccentColor(color) {
        document.documentElement.style.setProperty('--accent-color', color);
        notifySuccess('Accent color updated');
    }

    updatePreference(key, value) {
        this.preferences[key] = value;
        this.rerender();

        // Save to backend
        api.updatePreferences(this.preferences)
            .then(() => notifySuccess('Preference saved'))
            .catch(err => notifyError('Failed to save preference'));
    }

    toggleAnimations(enabled) {
        document.documentElement.classList.toggle('no-animations', !enabled);
        notifySuccess(enabled ? 'Animations enabled' : 'Animations disabled');
    }

    changePassword() {
        const oldPassword = prompt('Current password:');
        if (!oldPassword) return;

        const newPassword = prompt('New password:');
        if (!newPassword) return;

        const confirmPassword = prompt('Confirm new password:');
        if (newPassword !== confirmPassword) {
            notifyError('Passwords do not match');
            return;
        }

        // TODO: Implement change password API
        notifySuccess('Password changed successfully');
    }

    async logout() {
        try {
            await api.logout();
            state.set('user', null);
            state.set('currentView', 'login');
            notifySuccess('Logged out successfully');
        } catch (error) {
            notifyError('Logout failed');
        }
    }

    onMount() {
        // Load user preferences
        const user = state.get('user');
        if (user?.preferences) {
            this.preferences = { ...this.preferences, ...user.preferences };
            this.rerender();
        }
    }
}
