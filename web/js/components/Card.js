/**
 * Card Component
 * Reusable card container
 */

import { BaseComponent } from './BaseComponent.js';
import { createElement } from '../core/utils.js';

export class Card extends BaseComponent {
    render() {
        const {
            title = '',
            subtitle = '',
            image = '',
            content = '',
            actions = [],
            variant = 'default', // default, highlighted, glass
            clickable = false,
            onClick = null
        } = this.props;

        const cardClasses = [
            'card',
            `card-${variant}`,
            clickable ? 'card-clickable' : ''
        ].filter(Boolean).join(' ');

        const cardElement = createElement('div', {
            class: cardClasses,
            onClick: onClick || (() => {})
        }, [
            image && createElement('div', { class: 'card-image' }, [
                createElement('img', { src: image, alt: title })
            ]),
            (title || subtitle) && createElement('div', { class: 'card-header' }, [
                title && createElement('h3', { class: 'card-title' }, [title]),
                subtitle && createElement('p', { class: 'card-subtitle' }, [subtitle])
            ].filter(Boolean)),
            content && createElement('div', { class: 'card-body' }, [
                typeof content === 'string'
                    ? createElement('p', {}, [content])
                    : content
            ]),
            actions.length > 0 && createElement('div', { class: 'card-actions' },
                actions.map(action =>
                    createElement('button', {
                        class: `btn btn-${action.variant || 'secondary'}`,
                        onClick: action.onClick
                    }, [action.label])
                )
            )
        ].filter(Boolean));

        return cardElement;
    }
}

export class CardGrid extends BaseComponent {
    render() {
        const {
            items = [],
            columns = 3,
            gap = '1rem',
            renderCard = null
        } = this.props;

        return createElement('div', {
            class: 'card-grid',
            style: {
                gridTemplateColumns: `repeat(${columns}, 1fr)`,
                gap
            }
        }, items.map(item => {
            if (renderCard) {
                return renderCard(item);
            }
            return new Card(null, item).render();
        }));
    }
}
