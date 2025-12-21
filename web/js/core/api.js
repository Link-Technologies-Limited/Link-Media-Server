/**
 * API Client
 * Centralized API communication layer
 */

import { state } from './state.js';

class APIClient {
    constructor() {
        this.baseURL = window.location.origin;
        this.authToken = state.get('authToken') || '';
        state.subscribe('authToken', (token) => {
            this.authToken = token || '';
        });
    }

    isFormData(value) {
        return typeof FormData !== 'undefined' && value instanceof FormData;
    }

    buildHeaders(body, customHeaders = {}) {
        const headers = { ...(customHeaders || {}) };

        if (!this.isFormData(body) && !headers['Content-Type']) {
            headers['Content-Type'] = 'application/json';
        }

        if (this.authToken) {
            headers['Authorization'] = this.authToken;
        }

        return headers;
    }

    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const config = {
            ...options,
            headers: this.buildHeaders(options.body, options.headers)
        };

        try {
            const response = await fetch(url, config);
            const contentType = response.headers.get('content-type');
            let data;

            if (contentType && contentType.includes('application/json')) {
                data = await response.json();
            } else {
                data = await response.text();
            }

            if (!response.ok) {
                const message = typeof data === 'string' ? data : (data?.error || `HTTP ${response.status}`);
                throw new Error(message);
            }

            return data;
        } catch (error) {
            console.error(`API Error [${endpoint}]:`, error);
            throw error;
        }
    }

    parsePath(target, fallbackLocation = '') {
        if (!target) {
            return { location: fallbackLocation, relativePath: '' };
        }

        if (typeof target === 'object') {
            const location = target.location || fallbackLocation;
            if (target.relativePath) {
                return { location, relativePath: target.relativePath };
            }
            if (target.path) {
                return this.parsePath(target.path, location);
            }
            return { location, relativePath: '' };
        }

        if (typeof target === 'string') {
            if (target.startsWith('/files/')) {
                const [, , location, ...rest] = target.split('/');
                const relativePath = decodeURIComponent(rest.join('/'));
                return {
                    location: location || fallbackLocation,
                    relativePath
                };
            }

            return {
                location: fallbackLocation,
                relativePath: target.replace(/^\/+/, '')
            };
        }

        return { location: fallbackLocation, relativePath: '' };
    }

    encodeRelativePath(relativePath = '') {
        if (!relativePath) return '';
        return relativePath
            .split('/')
            .filter(Boolean)
            .map(segment => encodeURIComponent(segment))
            .join('/');
    }

    async fetchList(location, relativePath = '') {
        const query = relativePath ? `?path=${encodeURIComponent(relativePath)}` : '';
        return this.request(`/api/${location}/list${query}`);
    }

    async listMedia(location, path = '', options = {}, visited = null) {
        const relPath = this.parsePath(path, location).relativePath;
        const items = await this.fetchList(location, relPath);

        if (!options.recursive) {
            return items;
        }

        const tracker = visited || new Set();
        const key = `${location}:${relPath || '.'}`;
        tracker.add(key);

        const all = [...items];
        for (const item of items) {
            if (!item.isDir) continue;
            const childKey = `${location}:${item.relativePath || '.'}`;
            if (tracker.has(childKey)) continue;

            try {
                const descendants = await this.listMedia(location, item.relativePath, { recursive: true }, tracker);
                all.push(...descendants);
            } catch (error) {
                console.error('Failed to traverse directory', item.relativePath, error);
            }
        }

        return all;
    }

    async listMusic(path = '', options = {}) {
        return this.listMedia('music', path, options);
    }

    async listMusicDirectory(path = '') {
        return this.fetchList('music', this.parsePath(path, 'music').relativePath);
    }

    async listPhotos(path = '', options = {}) {
        return this.listMedia('pictures', path, options);
    }

    async listPhotoDirectory(path = '') {
        return this.fetchList('pictures', this.parsePath(path, 'pictures').relativePath);
    }

    async listVideos(path = '', options = {}) {
        return this.listMedia('videos', path, options);
    }

    async listVideoDirectory(path = '') {
        return this.fetchList('videos', this.parsePath(path, 'videos').relativePath);
    }

    async uploadMedia(location, file, destination = '') {
        const formData = new FormData();
        formData.append('file', file);

        const relPath = this.parsePath(destination, location).relativePath;
        const query = relPath ? `?path=${encodeURIComponent(relPath)}` : '';

        return this.request(`/api/${location}/upload${query}`, {
            method: 'POST',
            body: formData
        });
    }

    async uploadMusic(file, destination = '') {
        return this.uploadMedia('music', file, destination);
    }

    async uploadPhoto(file, destination = '') {
        return this.uploadMedia('pictures', file, destination);
    }

    async uploadVideo(file, destination = '') {
        return this.uploadMedia('videos', file, destination);
    }

    async deleteMedia(location, target) {
        const { relativePath } = this.parsePath(target, location);
        if (!relativePath) {
            throw new Error('Path required');
        }
        return this.request(`/api/${location}/delete?path=${encodeURIComponent(relativePath)}`, {
            method: 'DELETE'
        });
    }

    async deleteMusic(target) {
        return this.deleteMedia('music', target);
    }

    async deletePhoto(target) {
        return this.deleteMedia('pictures', target);
    }

    async deleteVideo(target) {
        return this.deleteMedia('videos', target);
    }

    async renameMedia(location, target, newName) {
        const { relativePath } = this.parsePath(target, location);
        if (!relativePath) {
            throw new Error('Path required');
        }
        return this.request(`/api/${location}/rename`, {
            method: 'POST',
            body: JSON.stringify({ path: relativePath, newName })
        });
    }

    async renameMusic(target, newName) {
        return this.renameMedia('music', target, newName);
    }

    async renamePhoto(target, newName) {
        return this.renameMedia('pictures', target, newName);
    }

    async renameVideo(target, newName) {
        return this.renameMedia('videos', target, newName);
    }

    async transferMedia(location, sources, destination, copyOnly = false) {
        const sourceList = Array.isArray(sources) ? sources : [sources];
        const normalizedSources = sourceList.map(src => this.parsePath(src, location).relativePath);
        const destRel = this.parsePath(destination, location).relativePath;

        return this.request(`/api/${location}/${copyOnly ? 'copy' : 'move'}`, {
            method: 'POST',
            body: JSON.stringify({
                sources: normalizedSources,
                destination: destRel
            })
        });
    }

    async moveMusic(sources, destination) {
        return this.transferMedia('music', sources, destination, false);
    }

    async copyMusic(sources, destination) {
        return this.transferMedia('music', sources, destination, true);
    }

    async movePhoto(sources, destination) {
        return this.transferMedia('pictures', sources, destination, false);
    }

    async copyPhoto(sources, destination) {
        return this.transferMedia('pictures', sources, destination, true);
    }

    async moveVideo(sources, destination) {
        return this.transferMedia('videos', sources, destination, false);
    }

    async copyVideo(sources, destination) {
        return this.transferMedia('videos', sources, destination, true);
    }

    async createFolder(location, parentPath, name) {
        const { relativePath } = this.parsePath(parentPath, location);
        return this.request(`/api/${location}/mkdir`, {
            method: 'POST',
            body: JSON.stringify({ path: relativePath, name })
        });
    }

    // Auth APIs
    async login(username, password) {
        return this.request('/api/auth/login', {
            method: 'POST',
            body: JSON.stringify({ username, password })
        });
    }

    async register(username, password) {
        return this.request('/api/auth/register', {
            method: 'POST',
            body: JSON.stringify({ username, password })
        });
    }

    async logout() {
        return this.request('/api/auth/logout', { method: 'POST' });
    }

    async getCurrentUser() {
        return this.request('/api/auth/current');
    }

    // Metadata APIs
    async updateMetadata(target, metadata, fields = []) {
        const { location, relativePath } = this.parsePath(target, 'music');
        return this.request('/api/metadata/update', {
            method: 'POST',
            body: JSON.stringify({
                location,
                path: relativePath,
                metadata,
                fields
            })
        });
    }

    // Search & Tags
    async search(query, { location = 'music', type = '', tag = '' } = {}) {
        const params = new URLSearchParams();
        if (query) params.set('q', query);
        if (location) params.set('location', location);
        if (type) params.set('type', type);
        if (tag) params.set('tag', tag);
        return this.request(`/api/search?${params.toString()}`);
    }

    async addTags(target, tags = [], location = 'music') {
        const parsed = this.parsePath(target, location);
        return this.request('/api/tags/add', {
            method: 'POST',
            body: JSON.stringify({
                location: parsed.location,
                path: parsed.relativePath,
                tags
            })
        });
    }

    async getTags(target, location = 'music') {
        const parsed = this.parsePath(target, location);
        const params = new URLSearchParams({
            location: parsed.location,
            path: parsed.relativePath
        });
        return this.request(`/api/tags/get?${params.toString()}`);
    }

    // User Preferences
    async updatePreferences(preferences) {
        return this.request('/api/user/preferences', {
            method: 'POST',
            body: JSON.stringify(preferences)
        });
    }

    // Playlists
    async createPlaylist(name) {
        return this.request('/api/user/playlist/create', {
            method: 'POST',
            body: JSON.stringify({ name })
        });
    }

    async getPlaylists() {
        return this.request('/api/user/playlists');
    }

    async updatePlaylist(id, items) {
        return this.request('/api/user/playlist/update', {
            method: 'POST',
            body: JSON.stringify({ id, items })
        });
    }

    async deletePlaylist(id) {
        return this.request(`/api/user/playlist/delete?id=${encodeURIComponent(id)}`, {
            method: 'DELETE'
        });
    }

    // Activity Logs
    async getActivityLogs(limit = 50) {
        return this.request(`/api/activity/logs?limit=${limit}`);
    }

    // Directory Tree
    async getDirectoryTree(location = 'music', path = '') {
        const relPath = this.parsePath(path, location).relativePath;
        const params = new URLSearchParams({
            location,
            path: relPath
        });
        return this.request(`/api/directory/tree?${params.toString()}`);
    }

    // File URLs
    getFileURL(target, fallbackLocation) {
        if (typeof target === 'object' && target.path) {
            return target.path;
        }
        if (typeof target === 'string' && target.startsWith('/files/')) {
            return target;
        }
        const { location, relativePath } = this.parsePath(target, fallbackLocation);
        const encoded = this.encodeRelativePath(relativePath);
        return encoded ? `/files/${location}/${encoded}` : `/files/${location}`;
    }

    getMusicURL(target) {
        return this.getFileURL(target, 'music');
    }

    getPhotoURL(target) {
        return this.getFileURL(target, 'pictures');
    }

    getVideoURL(target) {
        return this.getFileURL(target, 'videos');
    }

    getThumbnailURL(target, fallback = 'pictures') {
        const parsed = this.parsePath(target, fallback);
        const params = new URLSearchParams({
            location: parsed.location,
            path: parsed.relativePath
        });
        return `/api/thumbnail?${params.toString()}`;
    }

    getAlbumArtURL(target, fallback = 'music') {
        const parsed = this.parsePath(target, fallback);
        const params = new URLSearchParams({
            location: parsed.location,
            path: parsed.relativePath
        });
        return `/api/albumart?${params.toString()}`;
    }
}

export const api = new APIClient();
