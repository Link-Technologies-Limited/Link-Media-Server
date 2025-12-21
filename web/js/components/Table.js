/**
 * Table Component
 * Data table with sorting, filtering, selection
 */

import { BaseComponent } from './BaseComponent.js';
import { createElement } from '../core/utils.js';

export class Table extends BaseComponent {
    constructor(container, props = {}) {
        super(container, props);
        this.sortColumn = null;
        this.sortOrder = 'asc';
        this.selectedRows = new Set();
    }

    render() {
        const {
            columns = [],
            data = [],
            selectable = false,
            striped = true,
            hoverable = true,
            onRowClick = null
        } = this.props;

        const sortedData = this.getSortedData(data);

        const tableClasses = [
            'table',
            striped ? 'table-striped' : '',
            hoverable ? 'table-hover' : ''
        ].filter(Boolean).join(' ');

        return createElement('div', { class: 'table-container' }, [
            createElement('table', { class: tableClasses }, [
                // Header
                createElement('thead', {}, [
                    createElement('tr', {}, [
                        selectable && createElement('th', { class: 'table-select' }, [
                            createElement('input', {
                                type: 'checkbox',
                                onChange: (e) => this.toggleAllRows(e.target.checked, data)
                            })
                        ]),
                        ...columns.map(col =>
                            createElement('th', {
                                class: col.sortable !== false ? 'sortable' : '',
                                onClick: () => col.sortable !== false && this.sort(col.key)
                            }, [
                                col.label,
                                this.sortColumn === col.key && createElement('span', {
                                    class: 'sort-indicator'
                                }, [this.sortOrder === 'asc' ? ' ▲' : ' ▼'])
                            ].filter(Boolean))
                        )
                    ].filter(Boolean))
                ]),
                // Body
                createElement('tbody', {},
                    sortedData.map((row, idx) =>
                        createElement('tr', {
                            class: this.selectedRows.has(idx) ? 'selected' : '',
                            onClick: () => onRowClick && onRowClick(row, idx)
                        }, [
                            selectable && createElement('td', { class: 'table-select' }, [
                                createElement('input', {
                                    type: 'checkbox',
                                    checked: this.selectedRows.has(idx),
                                    onChange: (e) => {
                                        e.stopPropagation();
                                        this.toggleRow(idx);
                                    }
                                })
                            ]),
                            ...columns.map(col => {
                                const value = row[col.key];
                                const rendered = col.render
                                    ? col.render(value, row, idx)
                                    : value;

                                return createElement('td', {}, [
                                    typeof rendered === 'string' || typeof rendered === 'number'
                                        ? String(rendered)
                                        : rendered
                                ]);
                            })
                        ].filter(Boolean))
                    )
                )
            ])
        ]);
    }

    sort(column) {
        if (this.sortColumn === column) {
            this.sortOrder = this.sortOrder === 'asc' ? 'desc' : 'asc';
        } else {
            this.sortColumn = column;
            this.sortOrder = 'asc';
        }
        this.rerender();
    }

    getSortedData(data) {
        if (!this.sortColumn) return data;

        return [...data].sort((a, b) => {
            const aVal = a[this.sortColumn];
            const bVal = b[this.sortColumn];

            if (aVal < bVal) return this.sortOrder === 'asc' ? -1 : 1;
            if (aVal > bVal) return this.sortOrder === 'asc' ? 1 : -1;
            return 0;
        });
    }

    toggleRow(index) {
        if (this.selectedRows.has(index)) {
            this.selectedRows.delete(index);
        } else {
            this.selectedRows.add(index);
        }
        this.rerender();
    }

    toggleAllRows(checked, data) {
        if (checked) {
            data.forEach((_, idx) => this.selectedRows.add(idx));
        } else {
            this.selectedRows.clear();
        }
        this.rerender();
    }

    getSelectedRows() {
        return Array.from(this.selectedRows);
    }

    clearSelection() {
        this.selectedRows.clear();
        this.rerender();
    }
}
