import { get, post, put, del } from './client';
import type { User } from '$lib/stores/auth';

export interface Role {
    id?: string;
    name: string;
    description?: string;
    permissions: Array<{
        collection_slug: string;
        actions: string[]; // "create", "read", "update", "delete"
    }>;
}

export interface ResetLinkResponse {
    token: string;
    reset_path: string;
    expires_at: string;
}

export interface UpdateUserPayload {
    username?: string;
    email?: string;
    avatar_url?: string;
    password?: string;
    role_id?: string;
    role_ids?: string[];
    active_status?: boolean;
}

export const adminApi = {
    // Users
    getUsers: () => get<User[]>('/admin/users'),
    createUser: (data: any) => post<User>('/admin/users', data),
    updateUser: (id: string, data: UpdateUserPayload) => put<User>(`/admin/users/${id}`, data),
    deleteUser: (id: string) => del(`/admin/users/${id}`),
    createResetLink: (id: string) => post<ResetLinkResponse>(`/admin/users/${id}/reset-link`, {}),

    // Roles
    getRoles: () => get<Role[]>('/admin/roles'),
    createRole: (role: Role) => post<Role>('/admin/roles', role),
    updateRole: (id: string, role: Role) => put<Role>(`/admin/roles/${id}`, role),
    deleteRole: (id: string) => del(`/admin/roles/${id}`),

    // Stats
    getStats: () => get<Record<string, number>>('/admin/stats')
};
