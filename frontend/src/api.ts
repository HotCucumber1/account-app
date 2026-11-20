export type Account = {
    id: string
    email: string
    name: string
    createdAt: string
}

export type Tokens = {
    accessToken: string
    accessTokenExpiresAt: string
    accountID: string
    sessionID: string
}

export type Permission = {
    id: string
    resource: string
    action: string
}

export type Role = {
    id: string
    name: string
    description: string
    permissions: Permission[]
}

export type Group = {
    id: string
    name: string
    createdAt: string
    memberIds: string[]
}

export type SubjectType = 'user' | 'group'

export class ApiError extends Error {
    constructor(
        readonly status: number,
        message: string,
    ) {
        super(message)
    }
}

async function request<T>(method: string, path: string, token?: string, body?: unknown): Promise<T> {
    const headers: Record<string, string> = {}
    if (body !== undefined) {
        headers['Content-Type'] = 'application/json'
    }
    if (token) {
        headers.Authorization = `Bearer ${token}`
    }
    const response = await fetch(path, {
        method,
        headers,
        body: body === undefined ? undefined : JSON.stringify(body),
    })
    const text = await response.text()
    const data = text ? safeParse(text) : undefined
    if (!response.ok) {
        const message = (data as { message?: string } | undefined)?.message ?? (text.trim() || response.statusText)
        throw new ApiError(response.status, message)
    }
    return data as T
}

function safeParse(text: string): unknown {
    try {
        return JSON.parse(text)
    } catch {
        return undefined
    }
}

const auth = '/auth/api/public/v1/auth'
const access = '/access/api/public/v1'
const groups = '/group/api/public/v1/groups'

export const api = {
    register: (email: string, password: string, name: string) =>
        request<{ accountID: string }>('POST', `${auth}/register`, undefined, {email, password, name}),
    login: (email: string, password: string) =>
        request<Tokens>('POST', `${auth}/login`, undefined, {email, password}),
    logout: (token: string) => request<void>('POST', `${auth}/logout`, token),
    changePassword: (token: string, oldPassword: string, newPassword: string) =>
        request<void>('POST', `${auth}/password/change`, token, {oldPassword, newPassword}),
    getMe: (token: string) => request<Account>('GET', '/account/api/public/v1/accounts/me', token),
    updateMe: (token: string, name: string) =>
        request<Account>('PATCH', '/account/api/public/v1/accounts/me', token, {name}),
    listAccounts: (token: string) => request<Account[]>('GET', '/account/api/public/v1/accounts', token),

    listRoles: (token: string) => request<Role[]>('GET', `${access}/roles`, token),
    createRole: (token: string, name: string, description: string) =>
        request<Role>('POST', `${access}/roles`, token, {name, description}),
    listPermissions: (token: string) => request<Permission[]>('GET', `${access}/permissions`, token),
    createPermission: (token: string, resource: string, action: string) =>
        request<Permission>('POST', `${access}/permissions`, token, {resource, action}),
    attachPermission: (token: string, roleId: string, permissionId: string) =>
        request<void>('PUT', `${access}/roles/${roleId}/permissions/${permissionId}`, token),
    detachPermission: (token: string, roleId: string, permissionId: string) =>
        request<void>('DELETE', `${access}/roles/${roleId}/permissions/${permissionId}`, token),
    listSubjectRoles: (token: string, subjectType: SubjectType, subjectId: string) =>
        request<Role[]>('GET', `${access}/subjects/${subjectType}/${subjectId}/roles`, token),
    grantRole: (token: string, subjectType: SubjectType, subjectId: string, roleId: string) =>
        request<void>('PUT', `${access}/subjects/${subjectType}/${subjectId}/roles/${roleId}`, token),
    revokeRole: (token: string, subjectType: SubjectType, subjectId: string, roleId: string) =>
        request<void>('DELETE', `${access}/subjects/${subjectType}/${subjectId}/roles/${roleId}`, token),
    createModuleShare: (token: string, groupName: string, accountIds: string[], roleId: string) =>
        request<{ groupId: string }>('POST', `${access}/module-shares`, token, {groupName, accountIds, roleId}),

    listGroups: (token: string) => request<Group[]>('GET', groups, token),
    createGroup: (token: string, name: string) => request<Group>('POST', groups, token, {name}),
    getGroup: (token: string, id: string) => request<Group>('GET', `${groups}/${id}`, token),
    deleteGroup: (token: string, id: string) => request<void>('DELETE', `${groups}/${id}`, token),
    addGroupMember: (token: string, id: string, accountId: string) =>
        request<void>('POST', `${groups}/${id}/members`, token, {accountId}),
    removeGroupMember: (token: string, id: string, memberId: string) =>
        request<void>('DELETE', `${groups}/${id}/members/${memberId}`, token),
}
