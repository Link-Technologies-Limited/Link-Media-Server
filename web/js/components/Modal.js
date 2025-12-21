/**
 * Modal Component
 * Reusable modal dialog
 */

import { BaseComponent } from './BaseComponent.js';
import { createElement } from '../core/utils.js';

export class Modal extends BaseComponent {
    constructor(props = {}) {
        super(document.body, props);
        this.onClose = props.onClose || (() => {});
        this.onConfirm = props.onConfirm || (() => {});
    }

    render() {
        const {
            title = 'Modal',
            content = '',
            size = 'medium', // small, medium, large
            showFooter = true,
            confirmText = 'Confirm',
            cancelText = 'Cancel',
            variant = 'default' // default, danger, success
        } = this.props;

        const modal = createElement('div', {
            class: 'modal-overlay',
            onClick: (e) => {
                if (e.target === modal) this.close();
            }
        }, [
            createElement('div', { class: `modal modal-${size}` }, [
                // Header
                createElement('div', { class: 'modal-header' }, [
                    createElement('h2', { class: 'modal-title' }, [title]),
                    createElement('button', {
                        class: 'modal-close',
                        onClick: () => this.close()
                    }, ['×'])
                ]),
                // Body
                createElement('div', { class: 'modal-body' }, [
                    typeof content === 'string'
                        ? createElement('p', {}, [content])
                        : content
                ]),
                // Footer
                showFooter ? createElement('div', { class: 'modal-footer' }, [
                    createElement('button', {
                        class: 'btn btn-secondary',
                        onClick: () => this.close()
                    }, [cancelText]),
                    createElement('button', {
                        class: `btn btn-${variant === 'danger' ? 'danger' : 'primary'}`,
                        onClick: () => this.confirm()
                    }, [confirmText])
                ]) : null
            ].filter(Boolean))
        ]);

        return modal;
    }

    close() {
        this.onClose();
        this.unmount();
    }

    confirm() {
        this.onConfirm();
        this.unmount();
    }

    onMount() {
        // Prevent body scroll
        document.body.style.overflow = 'hidden';

        // ESC to close
        this.escHandler = (e) => {
            if (e.key === 'Escape') this.close();
        };
        document.addEventListener('keydown', this.escHandler);
    }

    onUnmount() {
        document.body.style.overflow = '';
        if (this.escHandler) {
            document.removeEventListener('keydown', this.escHandler);
        }
    }

    static confirm(title, content, onConfirm) {
        const modal = new Modal({
            title,
            content,
            variant: 'primary',
            onConfirm
        });
        modal.mount();
        return modal;
    }

    static alert(title, content) {
        const modal = new Modal({
            title,
            content,
            showFooter: false
        });
        modal.mount();
        return modal;
    }

    static danger(title, content, onConfirm) {
        const modal = new Modal({
            title,
            content,
            variant: 'danger',
            confirmText: 'Delete',
            onConfirm
        });
        modal.mount();
        return modal;
    }
}
