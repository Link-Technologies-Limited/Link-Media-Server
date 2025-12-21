/**
 * Central State Management
 * Reactive state store with pub/sub pattern
 */

class StateManager {
    constructor() {
        this.state = {
            user: null,
            authToken: localStorage.getItem('authToken') || '',
            currentView: 'dashboard',
            theme: localStorage.getItem('theme') || 'light',
            musicLibrary: [],
            photoLibrary: [],
            videoLibrary: [],
            playlists: [],
            currentTrack: null,
            queue: [],
            volume: parseFloat(localStorage.getItem('volume')) || 0.7,
            searchQuery: '',
            searchResults: [],
            notifications: [],
            loading: {},
            selectedFiles: new Set()
        };

        this.listeners = {};
        this.middleware = [];
    }

    /**
     * Get current state
     */
    get(key) {
        return key ? this.state[key] : this.state;
    }

    /**
     * Update state and notify listeners
     */
    set(key, value) {
        const oldValue = this.state[key];

        // Run middleware
        for (const middleware of this.middleware) {
            value = middleware(key, value, oldValue);
        }

        this.state[key] = value;
        this.notify(key, value, oldValue);

        // Persist certain values
        if (key === 'theme') localStorage.setItem('theme', value);
        if (key === 'volume') localStorage.setItem('volume', value);
        if (key === 'authToken') {
            if (value) {
                localStorage.setItem('authToken', value);
            } else {
                localStorage.removeItem('authToken');
            }
        }
    }

    /**
     * Update nested state
     */
    update(key, updater) {
        const current = this.get(key);
        const updated = typeof updater === 'function' ? updater(current) : updater;
        this.set(key, updated);
    }

    /**
     * Subscribe to state changes
     */
    subscribe(key, callback) {
        if (!this.listeners[key]) {
            this.listeners[key] = [];
        }
        this.listeners[key].push(callback);

        // Return unsubscribe function
        return () => {
            this.listeners[key] = this.listeners[key].filter(cb => cb !== callback);
        };
    }

    /**
     * Notify listeners of state change
     */
    notify(key, value, oldValue) {
        if (this.listeners[key]) {
            this.listeners[key].forEach(callback => callback(value, oldValue));
        }

        // Notify wildcard listeners
        if (this.listeners['*']) {
            this.listeners['*'].forEach(callback => callback(key, value, oldValue));
        }
    }

    /**
     * Add middleware for state transformations
     */
    use(middleware) {
        this.middleware.push(middleware);
    }

    /**
     * Set loading state
     */
    setLoading(key, isLoading) {
        this.update('loading', loading => ({
            ...loading,
            [key]: isLoading
        }));
    }

    /**
     * Add notification
     */
    addNotification(type, message, duration = 5000) {
        const notification = {
            id: Date.now() + Math.random(),
            type, // 'success', 'error', 'warning', 'info'
            message,
            timestamp: Date.now()
        };

        this.update('notifications', notifications => [...notifications, notification]);

        if (duration > 0) {
            setTimeout(() => this.removeNotification(notification.id), duration);
        }

        return notification.id;
    }

    /**
     * Remove notification
     */
    removeNotification(id) {
        this.update('notifications', notifications =>
            notifications.filter(n => n.id !== id)
        );
    }
}

// Export singleton instance
export const state = new StateManager();
