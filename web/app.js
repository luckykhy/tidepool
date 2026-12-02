function app() {
    return {
        // 状态
        token: localStorage.getItem('tidepool_token') || '',
        currentPage: 'dashboard',
        loading: false,
        sidebarOpen: false,
        showAccountModal: false,

        // 数据
        stats: {},
        accounts: [],
        users: [],
        auditLogs: [],
        recentLogs: [],

        // 筛选
        accountFilter: '',

        // 表单
        loginForm: { username: '', password: '' },
        accountForm: { ide_type: 'qoder', email: '', token: '', total_quota: 100 },

        // Toast
        toasts: [],

        // 确认对话框
        confirmDialog: { show: false, title: '', message: '', onConfirm: () => {} },

        // 导航项
        navItems: [
            { id: 'dashboard', label: '仪表盘', icon: '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zm10 0a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zm10 0a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"/></svg>' },
            { id: 'accounts', label: '账号管理', icon: '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 10h18M7 15h1m4 0h1m-7 4h12a3 3 0 003-3V8a3 3 0 00-3-3H6a3 3 0 00-3 3v8a3 3 0 003 3z"/></svg>' },
            { id: 'users', label: '用户管理', icon: '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197m13.5-9a2.5 2.5 0 11-5 0 2.5 2.5 0 015 0z"/></svg>' },
            { id: 'audit', label: '操作日志', icon: '<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"/></svg>' }
        ],

        // ========== 方法 ==========

        // 初始化
        init() {
            if (this.token) {
                this.fetchStats();
                this.fetchRecentLogs();
            }
        },

        // 导航
        navigate(page) {
            this.currentPage = page;
            switch (page) {
                case 'dashboard':
                    this.fetchStats();
                    this.fetchRecentLogs();
                    break;
                case 'accounts':
                    this.fetchAccounts(this.accountFilter);
                    break;
                case 'users':
                    this.fetchUsers();
                    break;
                case 'audit':
                    this.fetchAuditLogs();
                    break;
            }
        },

        // 登录
        async login() {
            this.loading = true;
            try {
                const res = await fetch('/api/v1/auth/login', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(this.loginForm)
                });
                const data = await res.json();
                if (res.ok && data.token) {
                    this.token = data.token;
                    localStorage.setItem('tidepool_token', data.token);
                    this.loginForm = { username: '', password: '' };
                    this.showToast('登录成功', 'success');
                    this.fetchStats();
                    this.fetchRecentLogs();
                } else {
                    this.showToast(data.error || '登录失败，请检查用户名和密码', 'error');
                }
            } catch (e) {
                this.showToast('网络错误，请检查服务是否运行', 'error');
            } finally {
                this.loading = false;
            }
        },

        // 退出登录
        logout() {
            this.token = '';
            localStorage.removeItem('tidepool_token');
            this.currentPage = 'dashboard';
            this.stats = {};
            this.accounts = [];
            this.users = [];
            this.auditLogs = [];
            this.recentLogs = [];
        },

        // 获取统计
        async fetchStats() {
            const data = await this.api('GET', '/admin/stats?type=all');
            if (data) {
                this.stats = data.stats || data;
            }
        },

        // 获取最近日志
        async fetchRecentLogs() {
            const data = await this.api('GET', '/admin/audit?limit=10');
            if (data) {
                this.recentLogs = data.logs || data || [];
            }
        },

        // 获取账号列表
        async fetchAccounts(ideType) {
            this.loading = true;
            try {
                const query = ideType ? '?type=' + ideType : '';
                const data = await this.api('GET', '/admin/accounts' + query);
                if (data) {
                    this.accounts = data.accounts || data || [];
                }
            } finally {
                this.loading = false;
            }
        },

        // 添加账号
        async addAccount() {
            this.loading = true;
            try {
                const data = await this.api('POST', '/admin/accounts', this.accountForm);
                if (data) {
                    this.showToast('账号添加成功', 'success');
                    this.showAccountModal = false;
                    this.fetchAccounts(this.accountFilter);
                }
            } finally {
                this.loading = false;
            }
        },

        // 删除账号
        async deleteAccount(ideType, email) {
            const data = await this.api('DELETE', '/admin/accounts?type=' + ideType + '&email=' + encodeURIComponent(email));
            if (data !== null) {
                this.showToast('账号已删除', 'success');
                this.fetchAccounts(this.accountFilter);
            }
        },

        // 切换账号状态
        async toggleAccountStatus(ideType, email, newStatus) {
            const data = await this.api('PUT', '/admin/accounts/status', {
                ide_type: ideType,
                email: email,
                status: newStatus
            });
            if (data !== null) {
                this.showToast('状态已更新', 'success');
                this.fetchAccounts(this.accountFilter);
            }
        },

        // 获取用户列表
        async fetchUsers() {
            this.loading = true;
            try {
                const data = await this.api('GET', '/admin/users');
                if (data) {
                    this.users = data.users || data || [];
                }
            } finally {
                this.loading = false;
            }
        },

        // 获取审计日志
        async fetchAuditLogs() {
            this.loading = true;
            try {
                const data = await this.api('GET', '/admin/audit?limit=50');
                if (data) {
                    this.auditLogs = data.logs || data || [];
                }
            } finally {
                this.loading = false;
            }
        },

        // ========== 辅助方法 ==========

        // API 请求
        async api(method, path, body) {
            try {
                const options = {
                    method,
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': 'Bearer ' + this.token
                    }
                };
                if (body) {
                    options.body = JSON.stringify(body);
                }
                const res = await fetch('/api/v1' + path, options);
                if (res.status === 401) {
                    this.showToast('会话已过期，请重新登录', 'warning');
                    this.logout();
                    return null;
                }
                if (!res.ok) {
                    const err = await res.json().catch(() => ({}));
                    this.showToast(err.error || '请求失败 (' + res.status + ')', 'error');
                    return null;
                }
                return await res.json();
            } catch (e) {
                this.showToast('网络错误: ' + e.message, 'error');
                return null;
            }
        },

        // Toast 通知
        showToast(message, type) {
            type = type || 'info';
            const toast = { message, type, show: true };
            this.toasts.push(toast);
            setTimeout(() => {
                toast.show = false;
                setTimeout(() => {
                    this.toasts = this.toasts.filter(function(t) { return t !== toast; });
                }, 300);
            }, 3000);
        },

        // 确认对话框
        showConfirm(title, message, onConfirm) {
            this.confirmDialog = { show: true, title, message, onConfirm };
        },

        // 重置账号表单
        resetAccountForm() {
            this.accountForm = { ide_type: 'qoder', email: '', token: '', total_quota: 100 };
        },

        // 格式化时间
        formatTime(timeStr) {
            if (!timeStr) return '-';
            var d = new Date(timeStr);
            if (isNaN(d.getTime())) return timeStr;
            var pad = function(n) { return String(n).padStart(2, '0'); };
            return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate()) +
                   ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
        },

        // 状态标签
        statusLabel(status) {
            var map = { active: '正常', exhausted: '耗尽', banned: '禁用' };
            return map[status] || status;
        }
    };
}
