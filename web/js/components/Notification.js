/**
 * Notification Component
 * Toast notifications system
 */

import { BaseComponent } from './BaseComponent.js';
import { createElement } from '../core/utils.js';
import { state } from '../core/state.js';

export class NotificationContainer extends BaseComponent {
    constructor() {
        super(document.body);
    }

    render() {
        const notifications = state.get('notifications');

        return createElement('div', { class: 'notification-container' },
            notifications.map(notification =>
                this.renderNotification(notification)
            )
        );
    }

    renderNotification(notification) {
        const icons = {
            success: '✓',
            error: '✕',
            warning: '⚠',
            info: 'ℹ'
        };

        return createElement('div', {
            class: `notification notification-${notification.type}`,
            onClick: () => state.removeNotification(notification.id)
        }, [
            createElement('div', { class: 'notification-icon' }, [
                icons[notification.type] || 'ℹ'
            ]),
            createElement('div', { class: 'notification-content' }, [
                createElement('p', {}, [notification.message])
            ]),
            createElement('button', {
                class: 'notification-close',
                onClick: () => state.removeNotification(notification.id)
            }, ['×'])
        ]);
    }

    onMount() {
        this.subscribe('notifications', () => {
            this.rerender();
        });
    }
}

// Helper functions
export function notify(type, message, duration) {
    state.addNotification(type, message, duration);
}

export function notifySuccess(message, duration) {
    notify('success', message, duration);
}

export function notifyError(message, duration) {
    notify('error', message, duration);
}

export function notifyWarning(message, duration) {
    notify('warning', message, duration);
}

export function notifyInfo(message, duration) {
    notify('info', message, duration);
}
