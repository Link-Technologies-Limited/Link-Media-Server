/**
 * Base Component Class
 * All UI components extend from this
 */

import { state } from '../core/state.js';
import { createElement } from '../core/utils.js';

export class BaseComponent {
    constructor(container, props = {}) {
        this.container = typeof container === 'string'
            ? document.querySelector(container)
            : container;
        this.props = props;
        this.subscriptions = [];
        this.element = null;
        this.mounted = false;
    }

    /**
     * Render component (override in child classes)
     */
    render() {
        return createElement('div', { class: 'component' }, ['Base Component']);
    }

    /**
     * Mount component to DOM
     */
    mount() {
        if (this.mounted) return;

        this.element = this.render();
        if (this.container) {
            this.container.appendChild(this.element);
        }

        this.mounted = true;
        this.onMount();
    }

    /**
     * Unmount component from DOM
     */
    unmount() {
        if (!this.mounted) return;

        this.onUnmount();
        this.subscriptions.forEach(unsub => unsub());
        this.subscriptions = [];

        if (this.element && this.element.parentNode) {
            this.element.parentNode.removeChild(this.element);
        }

        this.mounted = false;
    }

    /**
     * Update component
     */
    update(newProps = {}) {
        this.props = { ...this.props, ...newProps };
        this.rerender();
    }

    /**
     * Rerender component
     */
    rerender() {
        if (!this.mounted) return;

        const newElement = this.render();
        if (this.element && this.element.parentNode) {
            this.element.parentNode.replaceChild(newElement, this.element);
        }
        this.element = newElement;
    }

    /**
     * Subscribe to state changes
     */
    subscribe(key, callback) {
        const unsub = state.subscribe(key, callback);
        this.subscriptions.push(unsub);
        return unsub;
    }

    /**
     * Get element by selector within component
     */
    $(selector) {
        return this.element ? this.element.querySelector(selector) : null;
    }

    /**
     * Get all elements by selector within component
     */
    $$(selector) {
        return this.element ? this.element.querySelectorAll(selector) : [];
    }

    /**
     * Lifecycle: Called after mount
     */
    onMount() {}

    /**
     * Lifecycle: Called before unmount
     */
    onUnmount() {}

    /**
     * Destroy component
     */
    destroy() {
        this.unmount();
        this.container = null;
        this.props = null;
        this.element = null;
    }
}
