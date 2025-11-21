// API Base URL
const API_BASE = '/api/v1';

// State
let authToken = localStorage.getItem('auth_token');
let currentPage = 'dashboard';

// Utility Functions
function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
}

function formatDate(dateString) {
    if (!dateString) return 'N/A';
    const date = new Date(dateString);
    return date.toLocaleString();
}

// API Functions
async function apiCall(endpoint, options = {}) {
    const headers = {
        'Content-Type': 'application/json',
        ...options.headers
    };
    
    if (authToken) {
        headers['Authorization'] = `Bearer ${authToken}`;
    }
    
    const response = await fetch(`${API_BASE}${endpoint}`, {
        ...options,
        headers
    });
    
    if (response.status === 401) {
        logout();
        throw new Error('Unauthorized');
    }
    
    const data = await response.json();
    
    if (!response.ok) {
        throw new Error(data.error || 'Request failed');
    }
    
    return data;
}

// Authentication
async function login(username, password) {
    try {
        const data = await apiCall('/auth/login', {
            method: 'POST',
            body: JSON.stringify({ username, password })
        });
        
        authToken = data.token;
        localStorage.setItem('auth_token', authToken);
        showDashboard();
    } catch (error) {
        document.getElementById('login-error').textContent = error.message;
    }
}

function logout() {
    authToken = null;
    localStorage.removeItem('auth_token');
    showLogin();
}

function showLogin() {
    document.getElementById('login-page').classList.add('active');
    document.getElementById('dashboard-page').classList.remove('active');
}

function showDashboard() {
    document.getElementById('login-page').classList.remove('active');
    document.getElementById('dashboard-page').classList.add('active');
    loadDashboard();
}

// Dashboard Functions
async function loadDashboard() {
    try {
        const stats = await apiCall('/stats/overview');
        document.getElementById('active-sessions').textContent = stats.active_sessions;
        document.getElementById('total-users').textContent = stats.total_users;
        document.getElementById('active-users').textContent = stats.active_users;
        document.getElementById('today-traffic').textContent = formatBytes(stats.today_traffic);
    } catch (error) {
        console.error('Failed to load dashboard:', error);
    }
}

async function loadUsers() {
    try {
        const users = await apiCall('/users');
        const tbody = document.querySelector('#users-table tbody');
        tbody.innerHTML = '';
        
        users.forEach(user => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${user.id}</td>
                <td>${user.username}</td>
                <td>${user.email || 'N/A'}</td>
                <td>
                    <span class="badge ${user.active ? 'badge-success' : 'badge-danger'}">
                        ${user.active ? 'Active' : 'Inactive'}
                    </span>
                </td>
                <td>${formatBytes(user.traffic_used)}</td>
                <td>${user.traffic_limit === 0 ? 'Unlimited' : formatBytes(user.traffic_limit)}</td>
                <td>${formatDate(user.expires_at)}</td>
                <td>
                    <button class="btn btn-sm btn-primary" onclick="editUser(${user.id})">Edit</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteUser(${user.id})">Delete</button>
                </td>
            `;
            tbody.appendChild(row);
        });
    } catch (error) {
        console.error('Failed to load users:', error);
    }
}

async function loadSessions() {
    try {
        const sessions = await apiCall('/logs/sessions');
        const tbody = document.querySelector('#sessions-table tbody');
        tbody.innerHTML = '';
        
        sessions.forEach(session => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${session.user?.username || 'N/A'}</td>
                <td>${session.ip_address}</td>
                <td>${session.client_addr}</td>
                <td>${formatDate(session.connected_at)}</td>
                <td>${formatBytes(session.bytes_sent)}</td>
                <td>${formatBytes(session.bytes_received)}</td>
            `;
            tbody.appendChild(row);
        });
    } catch (error) {
        console.error('Failed to load sessions:', error);
    }
}

async function loadLogs() {
    try {
        const logs = await apiCall('/logs/traffic?limit=50');
        const tbody = document.querySelector('#logs-table tbody');
        tbody.innerHTML = '';
        
        logs.forEach(log => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${formatDate(log.timestamp)}</td>
                <td>${log.user?.username || 'N/A'}</td>
                <td>${log.protocol.toUpperCase()}</td>
                <td>${log.src_ip}:${log.src_port || ''}</td>
                <td>${log.dst_ip}:${log.dst_port || ''} ${log.domain ? '(' + log.domain + ')' : ''}</td>
                <td>${formatBytes(log.bytes)}</td>
            `;
            tbody.appendChild(row);
        });
    } catch (error) {
        console.error('Failed to load logs:', error);
    }
}

async function createUser(formData) {
    try {
        // Convert GB to bytes
        const trafficLimitGB = formData.traffic_limit || 0;
        const trafficLimit = trafficLimitGB * 1024 * 1024 * 1024;
        
        await apiCall('/users', {
            method: 'POST',
            body: JSON.stringify({
                username: formData.username,
                password: formData.password,
                email: formData.email,
                traffic_limit: trafficLimit,
                expires_at: formData.expires_at || null
            })
        });
        
        document.getElementById('add-user-modal').classList.remove('active');
        loadUsers();
    } catch (error) {
        alert('Failed to create user: ' + error.message);
    }
}

async function deleteUser(id) {
    if (!confirm('Are you sure you want to delete this user?')) return;
    
    try {
        await apiCall(`/users/${id}`, { method: 'DELETE' });
        loadUsers();
    } catch (error) {
        alert('Failed to delete user: ' + error.message);
    }
}

function editUser(id) {
    alert('Edit user functionality coming soon!');
}

// Navigation
function navigateTo(page) {
    // Update nav links
    document.querySelectorAll('.nav-link').forEach(link => {
        link.classList.remove('active');
        if (link.dataset.page === page) {
            link.classList.add('active');
        }
    });
    
    // Update content
    document.querySelectorAll('.content').forEach(content => {
        content.classList.remove('active');
    });
    document.getElementById(`${page}-content`).classList.add('active');
    
    // Load data
    switch(page) {
        case 'dashboard':
            loadDashboard();
            break;
        case 'users':
            loadUsers();
            break;
        case 'sessions':
            loadSessions();
            break;
        case 'logs':
            loadLogs();
            break;
    }
    
    currentPage = page;
}

// Event Listeners
document.addEventListener('DOMContentLoaded', () => {
    // Check if already logged in
    if (authToken) {
        showDashboard();
    } else {
        showLogin();
    }
    
    // Login form
    document.getElementById('login-form').addEventListener('submit', (e) => {
        e.preventDefault();
        const username = document.getElementById('username').value;
        const password = document.getElementById('password').value;
        login(username, password);
    });
    
    // Logout
    document.getElementById('logout-btn').addEventListener('click', (e) => {
        e.preventDefault();
        logout();
    });
    
    // Navigation
    document.querySelectorAll('.nav-link[data-page]').forEach(link => {
        link.addEventListener('click', (e) => {
            e.preventDefault();
            navigateTo(link.dataset.page);
        });
    });
    
    // Add user button
    document.getElementById('add-user-btn').addEventListener('click', () => {
        document.getElementById('add-user-modal').classList.add('active');
    });
    
    // Close modal
    document.querySelector('.close').addEventListener('click', () => {
        document.getElementById('add-user-modal').classList.remove('active');
    });
    
    // Add user form
    document.getElementById('add-user-form').addEventListener('submit', (e) => {
        e.preventDefault();
        const formData = new FormData(e.target);
        const data = Object.fromEntries(formData);
        createUser(data);
    });
    
    // Refresh logs
    document.getElementById('refresh-logs-btn').addEventListener('click', loadLogs);
    
    // Auto refresh dashboard every 5 seconds
    if (authToken) {
        setInterval(() => {
            if (currentPage === 'dashboard') {
                loadDashboard();
            }
        }, 5000);
    }
});

