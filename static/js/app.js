const API_BASE = '/api';
let currentUser = null;

// 拦截 fetch，统一处理 Token 过期
const originalFetch = window.fetch;
window.fetch = async function(...args) {
    const response = await originalFetch.apply(this, args);
    if (response.status === 401) {
        const contentType = response.headers.get('content-type');
        if (contentType && contentType.includes('application/json')) {
            try {
                const clone = response.clone();
                const data = await clone.json();
                if (data.error === 'Token expired') {
                    console.log('Token expired, redirecting to login page');
                    alert('Token 过期，请重新登录');
                    localStorage.removeItem('token');
                    localStorage.removeItem('user');
                    window.location.href = '/';
                    return response;
                }
            } catch (e) {}
        }
    }
    return response;
};

// 转义 HTML 特殊字符，防止 XSS
function escapeHtml(text) {
    if (text === null || text === undefined) return '';
    const div = document.createElement('div');
    div.textContent = String(text);
    return div.innerHTML;
}

// 处理Keycloak回调
async function handleKeycloakCallback() {
    const urlParams = new URLSearchParams(window.location.search);
    const code = urlParams.get('code');

    if (code) {
        try {
            const response = await fetch(`${API_BASE}/auth/callback?code=${code}`, {
                method: 'GET'
            });

            if (response.ok) {
                const data = await response.json();
                localStorage.setItem('token', data.token);
                localStorage.setItem('user', JSON.stringify(data.user));
                // 清除URL中的code参数
                window.history.replaceState({}, document.title, '/app');
                return true;
            } else {
                console.error('Keycloak callback failed');
                window.location.href = '/';
                return false;
            }
        } catch (error) {
            console.error('Keycloak callback error:', error);
            window.location.href = '/';
            return false;
        }
    }
    return false;
}

// 检查登录状态
async function checkAuth() {
    // 先处理Keycloak回调
    const callbackHandled = await handleKeycloakCallback();
    if (callbackHandled) {
        // 回调处理成功，重新检查认证状态
        return checkAuth();
    }

    const token = localStorage.getItem('token');
    if (!token) {
        window.location.href = '/';
        return false;
    }

    try {
        const response = await fetch(`${API_BASE}/me`, {
            headers: { 'Authorization': `Bearer ${token}` }
        });

        if (response.ok) {
            currentUser = await response.json();
            updateUIForUser(currentUser);
            return true;
        } else {
            // Token invalid, redirect to login
            localStorage.removeItem('token');
            localStorage.removeItem('user');
            window.location.href = '/';
            return false;
        }
    } catch (error) {
        console.error('Auth check failed:', error);
        window.location.href = '/';
        return false;
    }
}

// 更新UI以适应用户角色
function updateUIForUser(user) {
    // 显示当前用户名
    const usernameElement = document.getElementById('currentUsername');
    if (usernameElement) {
        usernameElement.textContent = user.preferred_name || user.username;
    }

    // 根据角色显示/隐藏菜单项
    const hasAdminRole = user.role_names && user.role_names.includes('role_admin');
    const hasManagementRole = user.role_names && user.role_names.includes('role_management');

    const auditNavItem = document.getElementById('auditNavItem');
    const usersNavItem = document.getElementById('usersNavItem');
    const rolesNavItem = document.getElementById('rolesNavItem');
    const apiKeysNavItem = document.getElementById('apiKeysNavItem');

    if (auditNavItem && usersNavItem && rolesNavItem && apiKeysNavItem) {
        if (hasAdminRole) {
            auditNavItem.style.display = 'flex';
            usersNavItem.style.display = 'flex';
            rolesNavItem.style.display = 'flex';
            apiKeysNavItem.style.display = 'flex';
        } else if (hasManagementRole) {
            auditNavItem.style.display = 'flex';
            usersNavItem.style.display = 'none';
            rolesNavItem.style.display = 'none';
            apiKeysNavItem.style.display = 'none';  // 运维人员不再显示API密钥
        } else {
            auditNavItem.style.display = 'flex';
            usersNavItem.style.display = 'none';
            rolesNavItem.style.display = 'none';
            apiKeysNavItem.style.display = 'none';
        }
    }
}

function getRolesText(roles) {
    if (!roles || roles.length === 0) return '-';
    return roles.map(role => getRoleText(role)).join(', ');
}

function getRoleText(role) {
    const roleMap = {
        'role_admin': '管理员',
        'role_management': '运维人员',
        'role_user': '普通用户'
    };
    return roleMap[role] || role;
}

// 退出登录
async function logout() {
    try {
        await fetch(`${API_BASE}/auth/logout`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
    } catch (error) {
        console.error('Logout error:', error);
    }

    localStorage.removeItem('token');
    localStorage.removeItem('user');
    window.location.href = '/';
}

// 切换用户下拉菜单
function toggleUserDropdown() {
    const dropdown = document.getElementById('userDropdown');
    if (dropdown) {
        dropdown.style.display = dropdown.style.display === 'block' ? 'none' : 'block';
    }
}

// 点击页面其他地方关闭下拉菜单
document.addEventListener('click', function(event) {
    const dropdown = document.getElementById('userDropdown');
    const userInfo = document.querySelector('.user-info');
    if (dropdown && userInfo && !userInfo.contains(event.target) && !dropdown.contains(event.target)) {
        dropdown.style.display = 'none';
    }
});

// 全局复制辅助函数
function copyToClipboard(inputId) {
    const copyText = document.getElementById(inputId);
    copyText.select();
    copyText.setSelectionRange(0, 99999); // 对移动端友好
    
    if (navigator.clipboard) {
        navigator.clipboard.writeText(copyText.value).then(() => {
            alert('已复制到剪贴板！');
        }).catch(err => {
            console.error('复制失败', err);
        });
    } else {
        // 垫片备份方案
        document.execCommand('copy');
        alert('已复制到剪贴板！');
    }
}

// 页面导航（基于 hash 路由，刷新后 URL 自带当前页面）
document.querySelectorAll('.nav-item').forEach(link => {
    link.addEventListener('click', function(e) {
        e.preventDefault();
        navigateTo(this.getAttribute('data-page'));
    });
});

// 根据 hash 切换页面；hash 不变时直接激活，避免不触发 hashchange
function navigateTo(page) {
    if (window.location.hash !== '#' + page) {
        window.location.hash = page;
    } else {
        activatePage(page);
    }
}

// hash 变化即切换页面
window.addEventListener('hashchange', function() {
    const page = (window.location.hash || '').replace(/^#/, '') || 'subnets';
    activatePage(page);
});

// 切换并加载指定页面，同时记录上次访问的页面
function activatePage(page) {
    const navItem = document.querySelector(`.nav-item[data-page="${page}"]`);
    if (!navItem || getComputedStyle(navItem).display === 'none') {
        return; // 当前角色无权限访问该页面
    }

    document.querySelectorAll('.nav-item').forEach(l => l.classList.remove('active'));
    navItem.classList.add('active');

    document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
    const pageEl = document.getElementById(page);
    if (pageEl) pageEl.classList.add('active');

    try {
        localStorage.setItem('ipam_last_page', page);
    } catch (e) {}

    if (page === 'subnets') {
        loadSubnets();
    } else if (page === 'ips') {
        loadSubnetsForSelect();
    } else if (page === 'requests') {
        loadRequests();
    } else if (page === 'audit') {
        loadAuditLogs();
    } else if (page === 'users') {
        loadUsers();
    } else if (page === 'roles') {
        loadRoles();
    } else if (page === 'api-keys') {
        loadAPIKeys();
    }
}

// 加载子网列表
async function loadSubnets() {
    console.log('loadSubnets called');
    try {
        const response = await fetch(`${API_BASE}/subnets`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const subnets = await response.json();
        console.log('Subnets loaded:', subnets);
        
        const tbody = document.querySelector('#subnetsTable tbody');
        tbody.innerHTML = subnets.map(subnet => `
            <tr>
                <td>${subnet.id}</td>
                <td>${escapeHtml(subnet.cidr)}</td>
                <td>${escapeHtml(subnet.name)}</td>
                <td>${escapeHtml(subnet.description) || '-'}</td>
                <td><span class="status-badge ${subnet.enabled ? 'status-enabled' : 'status-disabled'}">${subnet.enabled ? '启用' : '未启用'}</span></td>
                <td>${new Date(subnet.created_at).toLocaleString()}</td>
                <td class="actions">
                    <button class="btn btn-sm btn-primary" onclick="viewSubnetIPs(${subnet.id})">查看IP</button>
                    <button class="btn btn-sm ${subnet.enabled ? 'btn-warning' : 'btn-success'}" onclick="toggleSubnet(${subnet.id}, ${!subnet.enabled})">
                        ${subnet.enabled ? '禁用' : '启用'}
                    </button>
                    <button class="btn btn-sm btn-danger" onclick="deleteSubnet(${subnet.id})">删除</button>
                </td>
            </tr>
        `).join('');
    } catch (error) {
        console.error('加载子网失败:', error);
        alert('加载子网失败');
    }
}

// 加载子网选择器
async function loadSubnetsForSelect() {
    try {
        const response = await fetch(`${API_BASE}/subnets`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const subnets = await response.json();
        
        const select = document.getElementById('subnetSelect');
        select.innerHTML = '<option value="">选择子网</option>' + 
            subnets.map(subnet => `<option value="${subnet.id}">${escapeHtml(subnet.name)} (${escapeHtml(subnet.cidr)})</option>`).join('');
    } catch (error) {
        console.error('加载子网失败:', error);
    }
}

// 加载子网选择器（用于申请表单）
async function loadSubnetsForRequest() {
    try {
        const response = await fetch(`${API_BASE}/subnets`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const subnets = await response.json();
        
        const select = document.getElementById('requestSubnetSelect');
        select.innerHTML = '<option value="">选择子网</option>' + 
            subnets.filter(s => s.enabled).map(subnet => `<option value="${subnet.id}">${escapeHtml(subnet.name)} (${escapeHtml(subnet.cidr)})</option>`).join('');
    } catch (error) {
        console.error('加载子网失败:', error);
    }
}

// 加载可用IP（用于申请表单）
async function loadAvailableIPsForRequest() {
    const subnetId = document.getElementById('requestSubnetSelect').value;
    const ipSelect = document.getElementById('requestIPSelect');
    
    if (!subnetId) {
        ipSelect.innerHTML = '<option value="">请先选择子网</option>';
        return;
    }
    
    try {
        const response = await fetch(`${API_BASE}/subnets/${subnetId}/ips/available`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const ips = await response.json();

        // 1. 【新增】对 IP 地址进行正确排序（按网络序/数值大小）
        ips.sort((a, b) => {
            const ipA = a.ip.split('/')[0];
            const ipB = b.ip.split('/')[0];
            const numA = ipA.split('.').map(Number);
            const numB = ipB.split('.').map(Number);
            
            for (let i = 0; i < 4; i++) {
                if (numA[i] !== numB[i]) {
                    return numA[i] - numB[i];
                }
            }
            return 0;
        });

        // 1. 默认的空选项
        let optionsHtml = '<option value="" selected disabled hidden>选择IP地址</option>';
        
        // 2. 根据状态动态拼接带样式的 option
        optionsHtml += ips.map(ip => {
            let style = '';
            let statusText = '';

            if (ip.status === 'available') {
                style = 'class="status-available"'; 
                statusText = ' (可用)';
            } else if (ip.status === 'used') {
                style = 'class="status-used"';
                statusText = ' (已使用)';
            }

            return `<option value="${escapeHtml(ip.ip)}" ${style}>${escapeHtml(ip.ip)}${statusText}</option>`;
        }).join('');
        
        ipSelect.innerHTML = optionsHtml;
        
        // ipSelect.innerHTML = '<option value="">选择IP地址</option>' + 
        //     ips.map(ip => `<option value="${ip.ip}">${ip.ip}</option>`).join('');
    } catch (error) {
        console.error('加载可用IP失败:', error);
        ipSelect.innerHTML = '<option value="">加载失败</option>';
    }
}

// 全局存储IP数据
let allIPs = [];

// 加载IP列表
async function loadIPs() {
    const subnetId = document.getElementById('subnetSelect').value;
    if (!subnetId) {
        document.querySelector('#ipsTable tbody').innerHTML = '';
        allIPs = [];
        return;
    }
    
    try {
        const response = await fetch(`${API_BASE}/subnets/${subnetId}/ips`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const ips = await response.json();
        
        allIPs = ips;
        filterIPs();
    } catch (error) {
        console.error('加载IP失败:', error);
        alert('加载IP失败');
    }
}

// 筛选和排序IP
function filterIPs() {
    const statusFilter = document.getElementById('statusFilter').value;
    const ipFilter = document.getElementById('ipFilter').value.toLowerCase();
    const sortBy = document.getElementById('sortBy').value;
    
    // 筛选
    let filteredIPs = allIPs.filter(ip => {
        const statusMatch = !statusFilter || ip.status === statusFilter;
        const ipMatch = !ipFilter || ip.ip.toLowerCase().includes(ipFilter);
        return statusMatch && ipMatch;
    });
    
    // 排序
    filteredIPs.sort((a, b) => {
        switch (sortBy) {
            case 'ip_asc': {
                const ipA = a.ip.split('/')[0];
                const ipB = b.ip.split('/')[0];
                const numA = ipA.split('.').map(Number);
                const numB = ipB.split('.').map(Number);
                for (let i = 0; i < 4; i++) {
                    if (numA[i] !== numB[i]) {
                        return numA[i] - numB[i];
                    }
                }
                return 0;
            }
            case 'ip_desc': {
                const ipA = a.ip.split('/')[0];
                const ipB = b.ip.split('/')[0];
                const numA = ipA.split('.').map(Number);
                const numB = ipB.split('.').map(Number);
                for (let i = 0; i < 4; i++) {
                    if (numA[i] !== numB[i]) {
                        return numB[i] - numA[i];
                    }
                }
                return 0;
            }
            case 'status_asc':
                return a.status.localeCompare(b.status);
            case 'status_desc':
                return b.status.localeCompare(a.status);
            case 'created_asc':
                return new Date(a.created_at) - new Date(b.created_at);
            case 'created_desc':
                return new Date(b.created_at) - new Date(a.created_at);
            default:
                return 0;
        }
    });
    
    // 渲染
    const tbody = document.querySelector('#ipsTable tbody');
    tbody.innerHTML = filteredIPs.map(ip => `
        <tr>
            <td>${ip.id}</td>
            <td>${escapeHtml(ip.ip)}</td>
            <td><span class="status-badge status-${escapeHtml(ip.status)}">${getStatusText(ip.status)}</span></td>
            <td>${ip.request_id || '-'}</td>
            <td>${ip.last_scanned_at ? new Date(ip.last_scanned_at).toLocaleString() : '未扫描'}</td>
            <td>${new Date(ip.created_at).toLocaleString()}</td>
            <td class="actions">
                ${ip.status === 'manual_locked' ? 
                    `<button class="btn btn-sm btn-success" onclick="unlockIP(${ip.id})">解锁</button>` : 
                    ip.status === 'available' ? 
                    `<button class="btn btn-sm btn-warning" onclick="lockIP(${ip.id})">锁定</button>` : 
                    ip.status === 'allocated' ? 
                    `<button class="btn btn-sm btn-info" onclick="reclaimIP(${ip.id})">回收</button>` :
                    '-'
                }
                <button class="btn btn-sm btn-secondary" onclick="scanSingleIP(${ip.id})" title="扫描单个IP">
                    <i class="fas fa-search"></i>
                </button>
                ${isAdmin() ? `
                <button class="btn btn-sm btn-primary" onclick="showChangeIPStatusModal(${ip.id}, '${ip.status}')" title="修改状态（仅管理员）">
                    <i class="fas fa-exchange-alt"></i>
                </button>` : ''}
            </td>
        </tr>
    `).join('');
}

// 加载申请列表
async function loadRequests() {
    try {
        const response = await fetch(`${API_BASE}/requests`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const requests = await response.json();

        const tbody = document.querySelector('#requestsTable tbody');
        tbody.innerHTML = requests.map(request => {
            let actions = '-';
            if (request.status === 'pending') {
                    const isOwner = currentUser && request.username === currentUser.username;
                    const userRoles = currentUser && (currentUser.role_names || currentUser.roles || []);
                    const canReview = currentUser && (userRoles.includes('role_admin') || userRoles.includes('role_management'));
                    
                    let actionButtons = '';
                    if (isOwner) {
                        actionButtons += '<button class="btn btn-sm btn-warning" onclick="cancelRequest(' + request.id + ')">取消</button>';
                    }
                    if (canReview) {
                        actionButtons += '<button class="btn btn-sm btn-success" onclick="showReviewModal(' + request.id + ', \'approve\')">通过</button>';
                        actionButtons += '<button class="btn btn-sm btn-danger" onclick="showReviewModal(' + request.id + ', \'reject\')">驳回</button>';
                    }
                    actions = actionButtons || '-';
                }
            return `
                <tr>
                    <td>${request.id}</td>
                    <td>${escapeHtml(request.username)}</td>
                    <td>${escapeHtml(request.ip_address)}</td>
                    <td>${escapeHtml(request.description)}</td>
                    <td><span class="status-badge status-${escapeHtml(request.status)}">${getRequestStatusText(request.status)}</span></td>
                    <td>${escapeHtml(request.reviewed_by) || '-'}</td>
                    <td>${new Date(request.created_at).toLocaleString()}</td>
                    <td class="actions">${actions}</td>
                </tr>
            `;
        }).join('');
    } catch (error) {
        console.error('加载申请失败:', error);
        alert('加载申请失败');
    }
}

// 审计日志分页状态
let auditCurrentPage = 1;
let auditPageSize = 10;
let auditTotal = 0;
let auditTotalPages = 1;

// 加载审计日志
async function loadAuditLogs() {
    try {
        const response = await fetch(`${API_BASE}/audit?page=${auditCurrentPage}&page_size=${auditPageSize}`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });

        if (!response.ok) {
            const err = await response.json();
            throw new Error(err.error || `HTTP ${response.status}`);
        }

        const data = await response.json();

        if (!data.logs || !Array.isArray(data.logs)) {
            throw new Error('返回数据格式错误');
        }

        auditTotal = data.total || 0;
        auditTotalPages = data.total_pages || 1;
        auditCurrentPage = data.page || 1;

        // 更新分页信息
        document.getElementById('auditTotal').textContent = auditTotal;
        document.getElementById('auditCurrentPage').textContent = auditCurrentPage;
        document.getElementById('auditTotalPages').textContent = auditTotalPages;
        document.getElementById('auditPageSize').value = data.page_size || auditPageSize;

        // 更新按钮状态
        document.getElementById('auditPrevBtn').disabled = auditCurrentPage <= 1;
        document.getElementById('auditNextBtn').disabled = auditCurrentPage >= auditTotalPages;

        const tbody = document.querySelector('#auditTable tbody');
        if (data.logs.length === 0) {
            tbody.innerHTML = '<tr><td colspan="8" style="text-align:center;color:#999;">暂无记录</td></tr>';
        } else {
            tbody.innerHTML = data.logs.map(log => `
                <tr>
                    <td>${log.id}</td>
                    <td>${escapeHtml(log.username) || '-'}</td>
                    <td>${escapeHtml(log.action)}</td>
                    <td>${escapeHtml(log.resource)}</td>
                    <td>${escapeHtml(log.resource_name) || '-'}</td>
                    <td>${escapeHtml(log.ip_address) || '-'}</td>
                    <td>${escapeHtml(log.details) || '-'}</td>
                    <td>${log.created_at ? new Date(log.created_at).toLocaleString() : '-'}</td>
                </tr>
            `).join('');
        }
    } catch (error) {
        console.error('加载审计日志失败:', error);
        const tbody = document.querySelector('#auditTable tbody');
        tbody.innerHTML = `<tr><td colspan="8" style="text-align:center;color:#dc3545;">加载失败: ${escapeHtml(error.message)}</td></tr>`;
    }
}

function changeAuditPageSize() {
    auditPageSize = parseInt(document.getElementById('auditPageSize').value);
    auditCurrentPage = 1;
    loadAuditLogs();
}

function prevAuditPage() {
    if (auditCurrentPage > 1) {
        auditCurrentPage--;
        loadAuditLogs();
    }
}

function nextAuditPage() {
    if (auditCurrentPage < auditTotalPages) {
        auditCurrentPage++;
        loadAuditLogs();
    }
}

// 加载用户列表
async function loadUsers() {
    try {
        const response = await fetch(`${API_BASE}/users`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const users = await response.json();

        const tbody = document.querySelector('#usersTable tbody');
        tbody.innerHTML = users.map(user => `
            <tr>
                <td>${user.id}</td>
                <td>${escapeHtml(user.username)}</td>
                <td>${escapeHtml(user.preferred_name) || '-'}</td>
                <td>${escapeHtml(user.email)}</td>
                <td>${user.roles ? user.roles.map(r => escapeHtml(r.name)).join(', ') : '-'}</td>
                <td>${user.is_active ? '启用' : '禁用'}</td>
                <td>${new Date(user.created_at).toLocaleString()}</td>
                <td class="actions">
                    <button class="btn btn-sm btn-primary" onclick="showEditRoleModal(${user.id})">修改角色</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteUser(${user.id})">删除</button>
                </td>
            </tr>
        `).join('');
    } catch (error) {
        console.error('加载用户列表失败:', error);
        alert('加载用户列表失败');
    }
}

// 显示创建用户模态框
async function showCreateUserModal() {
    document.getElementById('createUserForm').reset();
    await loadRolesForSelect('createUserRoles');
    showModal('createUserModal');
}

// 显示修改角色模态框
async function showEditRoleModal(userId) {
    try {
        const response = await fetch(`${API_BASE}/users/${userId}`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const user = await response.json();

        document.getElementById('editUserId').value = userId;
        await loadRolesForSelect('editUserRoles');

        const roleSelect = document.getElementById('editUserRoles');
        roleSelect.value = '';

        if (user.roles && user.roles.length > 0) {
            roleSelect.value = user.roles[0].name;
        }

        showModal('editRoleModal');
    } catch (error) {
        console.error('获取用户信息失败:', error);
        alert('获取用户信息失败');
    }
}

// 加载角色到下拉选择框
async function loadRolesForSelect(selectId) {
    try {
        const response = await fetch(`${API_BASE}/roles`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const roles = await response.json();

        const select = document.getElementById(selectId);
        // 1. 先生成默认的空选项（或者“请选择”提示）
        const defaultOption = '<option value="" selected disabled hidden>请选择角色</option>';
        
        // 2. 将空选项与请求到的角色列表拼接起来
        select.innerHTML = defaultOption + roles.map(role => `
            <option value="${escapeHtml(role.name)}">${escapeHtml(role.name)}</option>
        `).join('');
        
        // select.innerHTML = roles.map(role => `
        //     <option value="${role.name}">${role.name}</option>
        // `).join('');
    } catch (error) {
        console.error('加载角色列表失败:', error);
        const select = document.getElementById(selectId);
        select.innerHTML = '<option value="">加载失败</option>';
    }
}

// 删除用户
async function deleteUser(userId) {
    if (!confirm('确定要删除此用户吗？')) {
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/users/${userId}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });

        if (response.ok) {
            alert('用户删除成功');
            loadUsers();
        } else {
            const error = await response.json();
            alert('删除用户失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('删除用户失败:', error);
        alert('删除用户失败');
    }
}

// 加载角色列表
async function loadRoles() {
    try {
        const response = await fetch(`${API_BASE}/roles`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const roles = await response.json();

        const tbody = document.querySelector('#rolesTable tbody');
        tbody.innerHTML = roles.map(role => `
            <tr>
                <td>${role.id}</td>
                <td>${escapeHtml(role.name)}</td>
                <td>${escapeHtml(role.description) || '-'}</td>
                <td>${new Date(role.created_at).toLocaleString()}</td>
                <td class="actions">
                    <button class="btn btn-sm btn-primary" onclick="showEditRoleInfoModal(${role.id})">编辑</button>
                    <button class="btn btn-sm btn-info" onclick="showRolePermissionsModal(${role.id}, '${escapeHtml(role.name).replace(/'/g, '\\\'')}')">权限</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteRole(${role.id})">删除</button>
                </td>
            </tr>
        `).join('');
    } catch (error) {
        console.error('加载角色列表失败:', error);
        alert('加载角色列表失败');
    }
}

// 显示创建角色模态框
function showCreateRoleModal() {
    document.getElementById('createRoleForm').reset();
    showModal('createRoleModal');
}

// 显示编辑角色模态框
async function showEditRoleInfoModal(roleId) {
    try {
        const response = await fetch(`${API_BASE}/roles/${roleId}`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const role = await response.json();

        document.getElementById('editRoleId').value = roleId;
        const form = document.getElementById('editRoleInfoForm');
        form.querySelector('[name="name"]').value = role.name;
        form.querySelector('[name="description"]').value = role.description || '';

        showModal('editRoleInfoModal');
    } catch (error) {
        console.error('获取角色信息失败:', error);
        alert('获取角色信息失败');
    }
}

// 删除角色
async function deleteRole(roleId) {
    if (!confirm('确定要删除此角色吗？')) {
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/roles/${roleId}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });

        if (response.ok) {
            alert('角色删除成功');
            loadRoles();
        } else {
            const error = await response.json();
            alert('删除角色失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('删除角色失败:', error);
        alert('删除角色失败');
    }
}

// 显示角色权限管理模态框
async function showRolePermissionsModal(roleId, roleName) {
    document.getElementById('rolePermissionsRoleId').value = roleId;
    document.getElementById('rolePermissionsRoleName').textContent = `角色: ${roleName}`;
    await loadPermissionsForRole(roleId);
    showModal('rolePermissionsModal');
}

// 加载角色的权限
async function loadPermissionsForRole(roleId) {
    try {
        const [permissionsRes, roleRes] = await Promise.all([
            fetch(`${API_BASE}/permissions`, {
                headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
            }),
            fetch(`${API_BASE}/roles/${roleId}`, {
                headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
            })
        ]);

        const allPermissions = await permissionsRes.json();
        const role = await roleRes.json();

        const rolePermissionIds = role.permissions ? role.permissions.map(p => p.id) : [];

        const groupedPermissions = {};
        allPermissions.forEach(perm => {
            if (!groupedPermissions[perm.resource]) {
                groupedPermissions[perm.resource] = [];
            }
            groupedPermissions[perm.resource].push(perm);
        });

        const container = document.getElementById('permissionsContainer');
        let html = '';
        
        const resourceNames = {
            'users': '用户管理',
            'roles': '角色管理',
            'permissions': '权限管理',
            'api_keys': 'API密钥',
            'subnets': '子网管理',
            'ips': 'IP管理',
            'requests': 'IP申请',
            'audit': '审计日志'
        };

        const actionNames = {
            'create': '创建',
            'read': '读取',
            'update': '更新',
            'delete': '删除',
            'approve': '批准',
            'reject': '拒绝',
            'lock': '锁定',
            'unlock': '解锁',
            'scan': '扫描',
            'reclaim': '回收',
            'allocate': '分配',
            'update_status': '修改状态'
        };

        Object.keys(groupedPermissions).forEach(resource => {
            const perms = groupedPermissions[resource];
            html += `
                <div class="permission-group">
                    <h5><input type="checkbox" class="group-checkbox" data-resource="${escapeHtml(resource)}"> ${escapeHtml(resourceNames[resource] || resource)}</h5>
                    <div class="permission-items">
            `;
            
            perms.forEach(perm => {
                const isChecked = rolePermissionIds.includes(perm.id);
                html += `
                    <label class="permission-item">
                        <input type="checkbox" class="permission-checkbox" data-permission-id="${perm.id}" ${isChecked ? 'checked' : ''}>
                        <span>${escapeHtml(actionNames[perm.action] || perm.action)}</span>
                    </label>
                `;
            });
            
            html += `
                    </div>
                </div>
            `;
        });

        container.innerHTML = html;

        // 更新组复选框状态
        function updateGroupCheckbox(groupCheckbox) {
            const groupElement = groupCheckbox.closest('.permission-group');
            const allCheckboxes = groupElement.querySelectorAll('.permission-checkbox');
            const checkedCount = groupElement.querySelectorAll('.permission-checkbox:checked').length;
            groupCheckbox.checked = checkedCount === allCheckboxes.length;
            groupCheckbox.indeterminate = checkedCount > 0 && checkedCount < allCheckboxes.length;
        }

        document.querySelectorAll('.group-checkbox').forEach(checkbox => {
            // 初始化组复选框状态
            updateGroupCheckbox(checkbox);
            
            checkbox.addEventListener('change', function() {
                const groupElement = this.closest('.permission-group');
                groupElement.querySelectorAll('.permission-checkbox').forEach(cb => {
                    cb.checked = this.checked;
                });
            });
        });

        document.querySelectorAll('.permission-checkbox').forEach(checkbox => {
            checkbox.addEventListener('change', function() {
                const groupCheckbox = this.closest('.permission-group').querySelector('.group-checkbox');
                updateGroupCheckbox(groupCheckbox);
            });
        });
    } catch (error) {
        console.error('加载权限失败:', error);
        alert('加载权限失败');
    }
}

// 保存角色权限
async function saveRolePermissions() {
    const roleId = parseInt(document.getElementById('rolePermissionsRoleId').value);
    const selectedPermissions = [];

    document.querySelectorAll('.permission-checkbox:checked').forEach(cb => {
        selectedPermissions.push(parseInt(cb.dataset.permissionId));
    });

    try {
        const response = await fetch(`${API_BASE}/permissions/role`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                role_id: roleId,
                permission_ids: selectedPermissions
            })
        });

        if (response.ok) {
            alert('权限保存成功');
            closeModal('rolePermissionsModal');
        } else {
            const error = await response.json();
            alert('保存权限失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('保存权限失败:', error);
        alert('保存权限失败');
    }
}

// 加载API密钥列表
async function loadAPIKeys() {
    try {
        const response = await fetch(`${API_BASE}/api-keys`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const apiKeys = await response.json();

        // 返回错误信息直接显示异常信息
        if (apiKeys.error) {
            alert(apiKeys.error);
            return;
        }
        
        const tbody = document.querySelector('#apiKeysTable tbody');
        tbody.innerHTML = apiKeys.map(key => `
            <tr>
                <td>${key.id}</td>
                <td>${escapeHtml(key.name)}</td>
                <td>${key.role ? escapeHtml(key.role.name) : '-'}</td>
                <td><code>${escapeHtml(key.access_key.substring(0, 20))}...</code></td>
                <td><code>••••••••••••••</code></td>
                <td><span class="status-badge ${key.is_active ? 'status-enabled' : 'status-disabled'}">${key.is_active ? '启用' : '禁用'}</span></td>
                <td>${key.expires_at ? new Date(key.expires_at).toLocaleString() : '永久'}</td>
                <td>${new Date(key.created_at).toLocaleString()}</td>
                <td class="actions">
                    <button class="btn btn-sm ${key.is_active ? 'btn-warning' : 'btn-success'}" onclick="toggleAPIKeyStatus(${key.id}, ${!key.is_active})">
                        ${key.is_active ? '禁用' : '启用'}
                    </button>
                    <button class="btn btn-sm btn-primary" onclick="editAPIKey(${key.id})">编辑</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteAPIKey(${key.id})">删除</button>
                </td>
            </tr>
        `).join('');
    } catch (error) {
        console.error('加载API密钥列表失败:', error);
        alert('加载API密钥列表失败');
    }
}

// 切换API密钥状态
async function toggleAPIKeyStatus(keyId, isActive) {
    const action = isActive ? '启用' : '禁用';
    if (!confirm(`确定要${action}此API密钥吗？`)) {
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/api-keys/${keyId}`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ is_active: isActive })
        });

        if (response.ok) {
            alert(`API密钥${action}成功`);
            loadAPIKeys();
        } else {
            const error = await response.json();
            alert(`${action}API密钥失败: ` + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error(`${action}API密钥失败:`, error);
        alert(`${action}API密钥失败`);
    }
}

// 显示创建API密钥模态框
async function showCreateAPIKeyModal() {
    document.getElementById('createAPIKeyForm').reset();
    await loadRolesForSelect('apiKeyRoleSelect');
    showModal('createAPIKeyModal');
}

// 删除API密钥
async function deleteAPIKey(keyId) {
    if (!confirm('确定要删除此API密钥吗？')) {
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/api-keys/${keyId}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });

        if (response.ok) {
            alert('API密钥删除成功');
            loadAPIKeys();
        } else {
            const error = await response.json();
            alert('删除API密钥失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('删除API密钥失败:', error);
        alert('删除API密钥失败');
    }
}

// 显示编辑API密钥模态框
async function editAPIKey(keyId) {
    try {
        const response = await fetch(`${API_BASE}/api-keys/${keyId}`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        
        if (!response.ok) {
            throw new Error('获取API密钥失败');
        }
        
        const apiKey = await response.json();
        
        // 填充表单数据
        document.getElementById('editKeyId').value = apiKey.id;
        document.getElementById('editKeyName').value = apiKey.name;
        document.getElementById('editKeyIsActive').value = apiKey.is_active.toString();
        
        // 计算剩余天数（如果有过期时间）
        let expiresDays = '';
        if (apiKey.expires_at) {
            const expiresAt = new Date(apiKey.expires_at);
            const now = new Date();
            const diffTime = expiresAt - now;
            const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
            expiresDays = diffDays > 0 ? diffDays : '';
        }
        document.getElementById('editKeyExpires').value = expiresDays;
        
        // 加载角色列表并选中当前角色
        await loadRolesForSelect('editKeyRoleSelect');
        if (apiKey.role) {
            document.getElementById('editKeyRoleSelect').value = apiKey.role.name;
        }
        
        showModal('editAPIKeyModal');
    } catch (error) {
        console.error('获取API密钥失败:', error);
        alert('获取API密钥失败');
    }
}

// 编辑API密钥表单提交
document.getElementById('editAPIKeyForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    
    const keyId = document.getElementById('editKeyId').value;
    const formData = new FormData(this);
    
    const expiresInDays = formData.get('expires_in_days');
    const data = {
        name: formData.get('name'),
        role_name: formData.get('role_name'),
        is_active: formData.get('is_active') === 'true',
        expires_in_days: expiresInDays ? parseInt(expiresInDays) : null
    };
    
    // 如果expires_in_days为null或0，从请求中移除它，让后端设为永久
    if (data.expires_in_days === null || data.expires_in_days <= 0) {
        data.expires_in_days = 0;
    }
    
    try {
        const response = await fetch(`${API_BASE}/api-keys/${keyId}`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        if (response.ok) {
            alert('API密钥更新成功');
            closeModal('editAPIKeyModal');
            loadAPIKeys();
        } else {
            const error = await response.json();
            alert('API密钥更新失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('API密钥更新失败:', error);
        alert('API密钥更新失败');
    }
});


// 显示模态框
function showModal(modalId) {
    document.getElementById(modalId).style.display = 'block';
}

function closeModal(modalId) {
    document.getElementById(modalId).style.display = 'none';
}

function showCreateSubnetModal() {
    document.getElementById('createSubnetForm').reset();
    showModal('createSubnetModal');
}

function showCreateRequestModal() {
    document.getElementById('createRequestForm').reset();
    loadSubnetsForRequest();
    showModal('createRequestModal');
}

function showReviewModal(requestId, action) {
    document.getElementById('reviewRequestId').value = requestId;
    document.getElementById('reviewAction').value = action;
    document.getElementById('reviewForm').reset();
    showModal('reviewModal');
}

// 表单提交
document.getElementById('createSubnetForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);
    const data = {
        cidr: formData.get('cidr'),
        name: formData.get('name'),
        description: formData.get('description'),
        excluded_ips: formData.get('excluded_ips'),
        enabled: formData.get('enabled') === 'on'
    };
    
    try {
        const response = await fetch(`${API_BASE}/subnets`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });
        
        if (response.ok) {
            alert('子网创建成功');
            closeModal('createSubnetModal');
            loadSubnets();
        } else {
            const error = await response.json();
            alert('子网创建失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('创建子网失败:', error);
        alert('创建子网失败');
    }
});

document.getElementById('createRequestForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);
    const data = {
        ip_address: formData.get('ip_address'),
        description: formData.get('description')
    };
    
    try {
        const response = await fetch(`${API_BASE}/requests`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });
        
        if (response.ok) {
            alert('申请提交成功');
            closeModal('createRequestModal');
            loadRequests();
        } else {
            const error = await response.json();
            alert('申请提交失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('提交申请失败:', error);
        alert('提交申请失败');
    }
});

document.getElementById('reviewForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);
    const requestId = document.getElementById('reviewRequestId').value;
    const action = document.getElementById('reviewAction').value;
    const data = {
        comment: formData.get('comment') || null
    };

    try {
        const response = await fetch(`${API_BASE}/requests/${requestId}/${action}`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        if (response.ok) {
            closeModal('reviewModal');
            loadRequests();
        } else {
            const error = await response.json();
            alert('操作失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('操作失败:', error);
        alert('操作失败');
    }
});

// 取消申请
async function cancelRequest(requestId) {
    if (!confirm('确定要取消这个申请吗？')) {
        return;
    }

    try {
        const response = await fetch(`${API_BASE}/requests/${requestId}`, {
            method: 'DELETE',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`
            }
        });

        if (response.ok) {
            loadRequests();
        } else {
            const error = await response.json();
            alert('取消失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('取消申请失败:', error);
        alert('取消申请失败');
    }
}

document.getElementById('createUserForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);

    const data = {
        username: formData.get('username'),
        email: formData.get('email'),
        preferred_name: formData.get('preferred_name'),
        password: formData.get('password'),
        roles: [formData.get('role')]
    };

    try {
        const response = await fetch(`${API_BASE}/users`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        if (response.ok) {
            alert('用户创建成功');
            closeModal('createUserModal');
            loadUsers();
        } else {
            const error = await response.json();
            alert('用户创建失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('用户创建失败:', error);
        alert('用户创建失败');
    }
});

document.getElementById('editRoleForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);
    const userId = document.getElementById('editUserId').value;

    const data = {
        roles: [formData.get('role')]
    };

    try {
        const response = await fetch(`${API_BASE}/users/${userId}/role`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        if (response.ok) {
            alert('角色修改成功');
            closeModal('editRoleModal');
            loadUsers();
        } else {
            const error = await response.json();
            alert('角色修改失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('角色修改失败:', error);
        alert('角色修改失败');
    }
});

document.getElementById('createRoleForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);

    const data = {
        name: formData.get('name'),
        description: formData.get('description')
    };

    try {
        const response = await fetch(`${API_BASE}/roles`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        if (response.ok) {
            alert('角色创建成功');
            closeModal('createRoleModal');
            loadRoles();
        } else {
            const error = await response.json();
            alert('角色创建失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('角色创建失败:', error);
        alert('角色创建失败');
    }
});

document.getElementById('editRoleInfoForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);
    const roleId = document.getElementById('editRoleId').value;

    const data = {
        name: formData.get('name'),
        description: formData.get('description')
    };

    try {
        const response = await fetch(`${API_BASE}/roles/${roleId}`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        if (response.ok) {
            alert('角色更新成功');
            closeModal('editRoleInfoModal');
            loadRoles();
        } else {
            const error = await response.json();
            alert('角色更新失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('角色更新失败:', error);
        alert('角色更新失败');
    }
});

document.getElementById('createAPIKeyForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    const formData = new FormData(this);

    console.log(formData.get('role_name'));

    const expiresInDays = formData.get('expires_in_days');
    const data = {
        name: formData.get('name'),
        role_name: formData.get('role_id'), // 这里实际上是角色名称
        expires_in_days: expiresInDays ? parseInt(expiresInDays) : 0
    };

    console.log(data);

    try {
        const response = await fetch(`${API_BASE}/api-keys`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        if (response.ok) {
            const apiKey = await response.json();
            closeModal('createAPIKeyModal');
            this.reset();

            document.getElementById('resultAccessKey').value = apiKey.access_key;
            document.getElementById('resultSecretKey').value = apiKey.secret_key;

            if (typeof openModal === 'function') {
                openModal('showKeyModal');
            } else {
                document.getElementById('showKeyModal').style.display = 'block';
            }
            loadAPIKeys();
        } else {
            const error = await response.json();
            alert('API密钥创建失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('API密钥创建失败:', error);
        alert('API密钥创建失败');
    }
});



// 子网操作
async function toggleSubnet(id, enabled) {
    try {
        const response = await fetch(`${API_BASE}/subnets/${id}/enabled`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ enabled })
        });
        
        if (response.ok) {
            loadSubnets();
        } else {
            const error = await response.json();
            alert('操作失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('操作失败:', error);
        alert('操作失败');
    }
}

async function deleteSubnet(id) {
    if (!confirm('确定要删除这个子网吗？')) return;

    try {
        const response = await fetch(`${API_BASE}/subnets/${id}`, {
            method: 'DELETE',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        
        if (response.ok) {
            loadSubnets();
        } else {
            const error = await response.json();
            alert('删除失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('删除失败:', error);
        alert('删除失败');
    }
}

function viewSubnetIPs(id) {
    document.getElementById('subnetSelect').value = id;
    document.querySelectorAll('.nav-item').forEach(l => l.classList.remove('active'));
    document.querySelector('[data-page="ips"]').classList.add('active');
    document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
    document.getElementById('ips').classList.add('active');
    loadIPs();
}

// 显示IP详情
async function showIPDetail(ipId) {
    try {
        const response = await fetch(`${API_BASE}/ips/${ipId}`, {
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        const ip = await response.json();
        
        const content = document.getElementById('ipDetailContent');
        content.innerHTML = `
            <div class="ip-detail">
                <div class="detail-item">
                    <label>IP地址:</label>
                    <span>${escapeHtml(ip.ip)}</span>
                </div>
                <div class="detail-item">
                    <label>状态:</label>
                    <span class="status-badge status-${escapeHtml(ip.status)}">${getStatusText(ip.status)}</span>
                </div>
                <div class="detail-item">
                    <label>子网ID:</label>
                    <span>${ip.subnet_id}</span>
                </div>
                <div class="detail-item">
                    <label>申请ID:</label>
                    <span>${ip.request_id || '-'}</span>
                </div>
                <div class="detail-item">
                    <label>最后扫描时间:</label>
                    <span>${ip.last_scanned_at ? new Date(ip.last_scanned_at).toLocaleString() : '未扫描'}</span>
                </div>
                <div class="detail-item">
                    <label>创建时间:</label>
                    <span>${new Date(ip.created_at).toLocaleString()}</span>
                </div>
                <div class="detail-item">
                    <label>更新时间:</label>
                    <span>${new Date(ip.updated_at).toLocaleString()}</span>
                </div>
            </div>
        `;
        
        showModal('ipDetailModal');
    } catch (error) {
        console.error('加载IP详情失败:', error);
        alert('加载IP详情失败');
    }
}

// IP操作
async function lockIP(id) {
    try {
        const response = await fetch(`${API_BASE}/ips/${id}/lock`, {
            method: 'PUT',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        
        if (response.ok) {
            loadIPs();
        } else {
            const error = await response.json();
            alert('锁定失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('锁定失败:', error);
        alert('锁定失败');
    }
}

async function unlockIP(id) {
    try {
        const response = await fetch(`${API_BASE}/ips/${id}/unlock`, {
            method: 'PUT',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        
        if (response.ok) {
            loadIPs();
        } else {
            const error = await response.json();
            alert('解锁失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('解锁失败:', error);
        alert('解锁失败');
    }
}

async function reclaimIP(id) {
    try {
        const response = await fetch(`${API_BASE}/ips/${id}/reclaim`, {
            method: 'PUT',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        
        if (response.ok) {
            alert('回收成功');
            loadIPs();
        } else {
            const error = await response.json();
            alert('回收失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('回收失败:', error);
        alert('回收失败');
    }
}

// 是否管理员（修改IP状态仅管理员可用）
function isAdmin() {
    const roles = currentUser && (currentUser.role_names || currentUser.roles || []);
    return !!roles && roles.includes('role_admin');
}

// 打开「修改状态」弹窗
function showChangeIPStatusModal(id, currentStatus) {
    if (!isAdmin()) {
        alert('仅管理员可修改 IP 状态');
        return;
    }
    const ip = allIPs.find(item => item.id === id);
    document.getElementById('changeIPStatusAddress').value = ip ? ip.ip : '';
    const target = currentStatus || 'available';
    document.getElementById('changeIPStatusSelect').value = target;
    document.querySelectorAll('input[name="targetStatus"]').forEach(r => {
        r.checked = (r.value === target);
    });
    document.getElementById('changeIPStatusModal').dataset.ipId = id;
    showModal('changeIPStatusModal');
}

// 提交状态修改
async function submitIPStatusChange() {
    const id = document.getElementById('changeIPStatusModal').dataset.ipId;
    const status = document.getElementById('changeIPStatusSelect').value;
    if (!id || !status) return;

    try {
        const response = await fetch(`${API_BASE}/ips/${id}/status`, {
            method: 'PUT',
            headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ status })
        });

        if (response.ok) {
            alert('状态修改成功');
            closeModal('changeIPStatusModal');
            loadIPs();
        } else if (response.status === 403) {
            alert('无权限：仅管理员可修改 IP 状态');
        } else {
            const error = await response.json();
            alert('状态修改失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('状态修改失败:', error);
        alert('状态修改失败');
    }
}

async function scanSubnet() {
    const subnetId = document.getElementById('subnetSelect').value;
    if (!subnetId) {
        alert('请先选择子网');
        return;
    }
    
    if (!confirm('确定要扫描子网占用情况吗？这可能需要一些时间。')) return;
    
    try {
        const startResponse = await fetch(`${API_BASE}/subnets/${subnetId}/ips/scan/start`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        
        if (!startResponse.ok) {
            const error = await startResponse.json();
            if (startResponse.status === 409) {
                alert('扫描任务正在进行中，请等待完成');
            } else {
                alert('启动扫描失败: ' + (error.error || '未知错误'));
            }
            return;
        }
        
        const startResult = await startResponse.json();
        const taskId = startResult.task_id;
        
        // Show progress indicator
        const progressDiv = document.createElement('div');
        progressDiv.id = 'scanProgress';
        progressDiv.style.cssText = 'position: fixed; top: 50%; left: 50%; transform: translate(-50%, -50%); background: white; padding: 30px; border-radius: 12px; box-shadow: 0 4px 20px rgba(0,0,0,0.2); z-index: 2000; min-width: 350px;';
        progressDiv.innerHTML = `
            <div style="text-align: center;">
                <h4 style="margin: 0 0 15px 0; color: #333;">正在扫描IP地址</h4>
                <div style="background: #e5e7eb; border-radius: 10px; height: 20px; overflow: hidden; margin-bottom: 10px;">
                    <div id="scanProgressBar" style="background: linear-gradient(90deg, #667eea 0%, #764ba2 100%); height: 100%; width: 0%; transition: width 0.3s ease;"></div>
                </div>
                <p id="scanProgressText" style="margin: 0; color: #666; font-size: 14px;">0 / ${startResult.total}</p>
            </div>
        `;
        document.body.appendChild(progressDiv);
        
        // Poll for progress
        const pollProgress = async () => {
            try {
                const progressResponse = await fetch(`${API_BASE}/subnets/${subnetId}/ips/scan/progress/${taskId}`, {
                    headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
                });
                
                if (progressResponse.ok) {
                    const progress = await progressResponse.json();
                    
                    const percent = progress.percent;
                    const scanned = progress.scanned;
                    const total = progress.total;
                    
                    document.getElementById('scanProgressBar').style.width = percent + '%';
                    document.getElementById('scanProgressText').textContent = `${scanned} / ${total} (${percent}%)`;
                    
                    if (progress.status === 'completed') {
                        document.body.removeChild(progressDiv);
                        alert(`扫描完成，发现 ${progress.occupied_ips ? progress.occupied_ips.length : 0} 个被占用的IP`);
                        loadIPs();
                        return;
                    } else if (progress.status === 'failed') {
                        document.body.removeChild(progressDiv);
                        alert('扫描失败: ' + (progress.error || '未知错误'));
                        return;
                    }
                    
                    setTimeout(pollProgress, 1000);
                } else {
                    setTimeout(pollProgress, 3000);
                }
            } catch (error) {
                setTimeout(pollProgress, 3000);
            }
        };
        
        pollProgress();
        
    } catch (error) {
        console.error('扫描失败:', error);
        alert('扫描失败');
    }
}

// 扫描单个IP
async function scanSingleIP(ipId) {
    if (!confirm('确定要扫描这个IP吗？')) return;
    
    try {
        const response = await fetch(`${API_BASE}/ips/${ipId}/scan`, {
            method: 'POST',
            headers: { 'Authorization': `Bearer ${localStorage.getItem('token')}` }
        });
        
        if (response.ok) {
            const ip = await response.json();
            alert(`扫描完成，IP ${ip.ip} 状态: ${getStatusText(ip.status)}`);
            loadIPs();
        } else {
            const error = await response.json();
            alert('扫描失败: ' + (error.error || '未知错误'));
        }
    } catch (error) {
        console.error('扫描失败:', error);
        alert('扫描失败');
    }
}

// 辅助函数
function getStatusText(status) {
    const statusMap = {
        'available': '可用',
        'allocated': '已分配',
        'occupied': '已占用',
        'used': '已使用',
        'manual_locked': '手动锁定'
    };
    return statusMap[status] || status;
}

function getRequestStatusText(status) {
    const statusMap = {
        'pending': '待审批',
        'approved': '已通过',
        'rejected': '已驳回',
        'cancelled': '已取消'
    };
    return statusMap[status] || status;
}

// 初始化
checkAuth().then(isAuthenticated => {
    if (isAuthenticated) {
        // 按 URL hash 恢复页面；无 hash 时默认子网管理并补全 hash
        let page = (window.location.hash || '').replace(/^#/, '') || 'subnets';
        if (!activateIfAllowed(page)) {
            page = 'subnets';
            activateIfAllowed(page);
        }
        if (!window.location.hash) {
            window.location.hash = page;
        }
    }
});

// 激活页面；若当前角色无权限访问该页面则返回 false 并回退
function activateIfAllowed(page) {
    const nav = document.querySelector('.nav-item[data-page="' + page + '"]');
    if (nav && getComputedStyle(nav).display !== 'none') {
        activatePage(page);
        return true;
    }
    return false;
}
