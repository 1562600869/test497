let currentActivityId = null;
let editingGroupId = null;
let editingActivityId = null;

const API_BASE = '/api';

async function api(url, options = {}) {
    try {
        const res = await fetch(url, {
            headers: { 'Content-Type': 'application/json', ...options.headers },
            ...options
        });
        const data = await res.json().catch(() => ({}));
        if (!res.ok) {
            throw new Error(data.error || '请求失败');
        }
        return data;
    } catch (e) {
        showToast(e.message, 'error');
        throw e;
    }
}

function showToast(message, type = 'success') {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = `toast show ${type}`;
    setTimeout(() => toast.classList.remove('show'), 3000);
}

function showModal(id) {
    document.getElementById(id).classList.add('show');
}

function closeModal(id) {
    document.getElementById(id).classList.remove('show');
}

function switchView(viewName) {
    document.querySelectorAll('.view').forEach(v => v.classList.remove('active'));
    document.getElementById(`view-${viewName}`).classList.add('active');
}

document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        const tab = btn.dataset.tab;
        document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
        document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
        btn.classList.add('active');
        document.getElementById(`tab-${tab}`).classList.add('active');

        if (tab === 'groups') loadGroups();
        if (tab === 'relations') loadRelations();
        if (tab === 'score') loadScorePage();
        if (tab === 'results') loadResults();
    });
});

async function loadActivities() {
    const activities = await api(`${API_BASE}/activities`);
    const container = document.getElementById('activities-list');

    if (activities.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <div class="icon">📋</div>
                <p>暂无评测活动，点击右上角创建第一个活动</p>
            </div>
        `;
        return;
    }

    container.innerHTML = activities.map(a => `
        <div class="card">
            <h3>
                ${a.name}
                ${a.status === 'active' ? '<span class="badge badge-active">进行中</span>' : '<span class="badge badge-closed">已结束</span>'}
                ${a.anonymous ? '<span class="badge badge-anonymous">匿名</span>' : ''}
            </h3>
            <div class="meta">创建时间：${a.created_at.substring(0, 16).replace('T', ' ')}</div>
            <p class="description">${a.description || '暂无描述'}</p>
            <div class="actions">
                <button class="btn btn-primary btn-sm" onclick="enterActivity(${a.id})">进入活动</button>
                <button class="btn btn-sm" onclick="showEditActivityModal(${a.id})">编辑</button>
                <button class="btn btn-danger btn-sm" onclick="deleteActivity(${a.id})">删除</button>
            </div>
        </div>
    `).join('');
}

function showCreateActivityModal() {
    editingActivityId = null;
    document.getElementById('modal-activity-title').textContent = '创建评测活动';
    document.getElementById('activity-name').value = '';
    document.getElementById('activity-desc').value = '';
    document.getElementById('activity-anonymous').checked = false;
    showModal('modal-activity');
}

async function showEditActivityModal(id) {
    const activity = await api(`${API_BASE}/activities/${id}`);
    editingActivityId = id;
    document.getElementById('modal-activity-title').textContent = '编辑活动';
    document.getElementById('activity-name').value = activity.name;
    document.getElementById('activity-desc').value = activity.description || '';
    document.getElementById('activity-anonymous').checked = activity.anonymous;
    showModal('modal-activity');
}

async function saveActivity() {
    const name = document.getElementById('activity-name').value.trim();
    if (!name) {
        showToast('请输入活动名称', 'error');
        return;
    }

    const data = {
        name,
        description: document.getElementById('activity-desc').value.trim(),
        anonymous: document.getElementById('activity-anonymous').checked,
        status: 'active'
    };

    if (editingActivityId) {
        const old = await api(`${API_BASE}/activities/${editingActivityId}`);
        data.status = old.status;
        await api(`${API_BASE}/activities/${editingActivityId}`, {
            method: 'PUT',
            body: JSON.stringify(data)
        });
        showToast('更新成功');
    } else {
        await api(`${API_BASE}/activities`, {
            method: 'POST',
            body: JSON.stringify(data)
        });
        showToast('创建成功');
    }

    closeModal('modal-activity');
    loadActivities();
}

async function deleteActivity(id) {
    if (!confirm('确定要删除这个活动吗？所有相关数据将被清除。')) return;
    await api(`${API_BASE}/activities/${id}`, { method: 'DELETE' });
    showToast('删除成功');
    loadActivities();
}

async function enterActivity(id) {
    currentActivityId = id;
    const activity = await api(`${API_BASE}/activities/${id}`);
    document.getElementById('activity-title').textContent = activity.name;

    const actionsHTML = activity.status === 'active'
        ? `<button class="btn btn-warning" onclick="closeActivity(${id})">结束活动</button>`
        : `<span class="badge badge-closed">已结束</span>`;
    document.getElementById('activity-actions').innerHTML = actionsHTML;

    loadActivityInfo();
    loadDimensions();
    switchView('activity-detail');
}

function goBack() {
    currentActivityId = null;
    switchView('activities');
    loadActivities();
}

async function closeActivity(id) {
    if (!confirm('确定要结束这个活动吗？结束后将无法继续评分。')) return;
    await api(`${API_BASE}/activities/${id}`, {
        method: 'PUT',
        body: JSON.stringify({ status: 'closed' })
    });
    showToast('活动已结束');
    enterActivity(id);
}

async function loadActivityInfo() {
    const activity = await api(`${API_BASE}/activities/${currentActivityId}`);
    document.getElementById('activity-info').innerHTML = `
        <div class="info-grid">
            <span class="label">活动名称：</span>
            <span class="value">${activity.name}</span>
            <span class="label">活动描述：</span>
            <span class="value">${activity.description || '暂无'}</span>
            <span class="label">匿名模式：</span>
            <span class="value">${activity.anonymous ? '是' : '否'}</span>
            <span class="label">活动状态：</span>
            <span class="value">${activity.status === 'active' ? '进行中' : '已结束'}</span>
            <span class="label">创建时间：</span>
            <span class="value">${activity.created_at.substring(0, 16).replace('T', ' ')}</span>
        </div>
    `;
}

async function loadDimensions() {
    const dimensions = await api(`${API_BASE}/activities/${currentActivityId}/dimensions`);
    const editor = document.getElementById('dimensions-editor');

    if (dimensions.length === 0) {
        editor.innerHTML = '';
        addDimensionRow();
        addDimensionRow();
        addDimensionRow();
        return;
    }

    editor.innerHTML = dimensions.map(d => `
        <div class="dimension-row">
            <input type="text" value="${d.name}" placeholder="维度名称" class="dim-name">
            <input type="number" value="${d.weight}" step="0.01" min="0" max="1" placeholder="权重" class="dim-weight">
            <button class="btn-remove" onclick="this.parentElement.remove()">×</button>
        </div>
    `).join('');
}

function addDimensionRow() {
    const editor = document.getElementById('dimensions-editor');
    const row = document.createElement('div');
    row.className = 'dimension-row';
    row.innerHTML = `
        <input type="text" placeholder="维度名称" class="dim-name">
        <input type="number" value="0" step="0.01" min="0" max="1" placeholder="权重" class="dim-weight">
        <button class="btn-remove" onclick="this.parentElement.remove()">×</button>
    `;
    editor.appendChild(row);
}

async function saveDimensions() {
    const rows = document.querySelectorAll('.dimension-row');
    const dimensions = [];
    for (const row of rows) {
        const name = row.querySelector('.dim-name').value.trim();
        const weight = parseFloat(row.querySelector('.dim-weight').value) || 0;
        if (name) {
            dimensions.push({ name, weight });
        }
    }

    if (dimensions.length === 0) {
        showToast('请至少添加一个评分维度', 'error');
        return;
    }

    await api(`${API_BASE}/activities/${currentActivityId}/dimensions`, {
        method: 'POST',
        body: JSON.stringify(dimensions)
    });
    showToast('维度保存成功');
    loadDimensions();
}

async function loadGroups() {
    const groups = await api(`${API_BASE}/activities/${currentActivityId}/groups`);
    const container = document.getElementById('groups-list');

    if (groups.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <div class="icon">👥</div>
                <p>暂无小组，点击右上角添加小组</p>
            </div>
        `;
        return;
    }

    container.innerHTML = groups.map(g => `
        <div class="card">
            <h3>${g.name}</h3>
            <div class="meta">${g.members.length} 名成员</div>
            <div class="members-list">
                ${g.members.map(m => `<span>${m}</span>`).join('')}
            </div>
            <div class="actions">
                <button class="btn btn-sm" onclick="showEditGroupModal(${g.id}, '${escapeHtml(g.name)}', '${escapeHtml(g.members.join('\\n'))}')">编辑</button>
                <button class="btn btn-danger btn-sm" onclick="deleteGroup(${g.id})">删除</button>
            </div>
        </div>
    `).join('');
}

function escapeHtml(str) {
    const div = document.createElement('div');
    div.textContent = str;
    return div.innerHTML.replace(/'/g, "\\'").replace(/"/g, '\\"');
}

function showCreateGroupModal() {
    editingGroupId = null;
    document.getElementById('modal-group-title').textContent = '添加小组';
    document.getElementById('group-name').value = '';
    document.getElementById('group-members').value = '';
    showModal('modal-group');
}

function showEditGroupModal(id, name, members) {
    editingGroupId = id;
    document.getElementById('modal-group-title').textContent = '编辑小组';
    document.getElementById('group-name').value = name;
    document.getElementById('group-members').value = members;
    showModal('modal-group');
}

async function saveGroup() {
    const name = document.getElementById('group-name').value.trim();
    if (!name) {
        showToast('请输入小组名称', 'error');
        return;
    }

    const members = document.getElementById('group-members').value
        .split('\n')
        .map(m => m.trim())
        .filter(m => m);

    const data = { name, members };

    if (editingGroupId) {
        await api(`${API_BASE}/activities/${currentActivityId}/groups/${editingGroupId}`, {
            method: 'PUT',
            body: JSON.stringify(data)
        });
        showToast('更新成功');
    } else {
        await api(`${API_BASE}/activities/${currentActivityId}/groups`, {
            method: 'POST',
            body: JSON.stringify(data)
        });
        showToast('添加成功');
    }

    closeModal('modal-group');
    loadGroups();
}

async function deleteGroup(id) {
    if (!confirm('确定要删除这个小组吗？')) return;
    await api(`${API_BASE}/activities/${currentActivityId}/groups/${id}`, { method: 'DELETE' });
    showToast('删除成功');
    loadGroups();
    loadRelations();
}

async function loadRelations() {
    const [groups, relations] = await Promise.all([
        api(`${API_BASE}/activities/${currentActivityId}/groups`),
        api(`${API_BASE}/activities/${currentActivityId}/relations`)
    ]);

    if (groups.length === 0) {
        document.getElementById('relations-editor').innerHTML = `
            <div class="empty-state">
                <p>请先添加小组</p>
            </div>
        `;
        return;
    }

    const relMap = new Map();
    relations.forEach(r => {
        relMap.set(`${r.reviewer_group_id}-${r.reviewee_group_id}`, true);
    });

    let html = `
        <table class="relations-table">
            <thead>
                <tr>
                    <th>评审小组 ↓ / 被评小组 →</th>
                    ${groups.map(g => `<th>${g.name}</th>`).join('')}
                </tr>
            </thead>
            <tbody>
    `;

    groups.forEach(reviewer => {
        html += `<tr><td>${reviewer.name}</td>`;
        groups.forEach(reviewee => {
            if (reviewer.id === reviewee.id) {
                html += `<td class="disabled-cell">-</td>`;
            } else {
                const checked = relMap.has(`${reviewer.id}-${reviewee.id}`) ? 'checked' : '';
                html += `<td><input type="checkbox" class="rel-checkbox" 
                    data-reviewer="${reviewer.id}" data-reviewee="${reviewee.id}" ${checked}></td>`;
            }
        });
        html += `</tr>`;
    });

    html += `</tbody></table>`;
    document.getElementById('relations-editor').innerHTML = html;

    const hasAny = relations.length > 0;
    if (!hasAny && groups.length >= 2) {
        document.getElementById('auto-relations').checked = true;
        toggleAutoRelations();
    }
}

function toggleAutoRelations() {
    const auto = document.getElementById('auto-relations').checked;
    document.querySelectorAll('.rel-checkbox').forEach(cb => {
        cb.disabled = auto;
        if (auto) cb.checked = true;
    });
}

async function saveRelations() {
    const checkboxes = document.querySelectorAll('.rel-checkbox:checked');
    const relations = Array.from(checkboxes).map(cb => ({
        reviewer_group_id: parseInt(cb.dataset.reviewer),
        reviewee_group_id: parseInt(cb.dataset.reviewee)
    }));

    await api(`${API_BASE}/activities/${currentActivityId}/relations`, {
        method: 'POST',
        body: JSON.stringify(relations)
    });
    showToast('评审关系保存成功');
}

async function loadScorePage() {
    const activity = await api(`${API_BASE}/activities/${currentActivityId}`);
    const groups = await api(`${API_BASE}/activities/${currentActivityId}/groups`);

    const reviewerSelect = document.getElementById('reviewer-select');
    reviewerSelect.innerHTML = '<option value="">请选择您的小组</option>' +
        groups.map(g => `<option value="${g.id}">${g.name}</option>`).join('');

    document.getElementById('reviewee-select').innerHTML = '<option value="">请选择要评审的小组</option>';
    document.getElementById('score-form').innerHTML = '';

    if (activity.status === 'closed') {
        document.getElementById('score-form').innerHTML = `
            <div class="empty-state">
                <p>活动已结束，无法继续评分</p>
            </div>
        `;
    }
}

async function loadReviewees() {
    const reviewerId = document.getElementById('reviewer-select').value;
    document.getElementById('reviewee-select').innerHTML = '<option value="">请选择要评审的小组</option>';
    document.getElementById('score-form').innerHTML = '';

    if (!reviewerId) return;

    await api(`${API_BASE}/activities/${currentActivityId}/set-reviewer`, {
        method: 'POST',
        body: JSON.stringify({ group_id: parseInt(reviewerId) })
    });

    const reviewees = await api(`${API_BASE}/activities/${currentActivityId}/reviewees/${reviewerId}`);

    if (reviewees.length === 0) {
        document.getElementById('score-form').innerHTML = `
            <div class="empty-state">
                <p>当前没有设置您需要评审的小组，请联系管理员设置评审关系</p>
            </div>
        `;
        return;
    }

    document.getElementById('reviewee-select').innerHTML =
        '<option value="">请选择要评审的小组</option>' +
        reviewees.map(g => `<option value="${g.id}">${g.name}</option>`).join('');
}

async function loadScores() {
    const reviewerId = document.getElementById('reviewer-select').value;
    const revieweeId = document.getElementById('reviewee-select').value;
    const form = document.getElementById('score-form');

    if (!reviewerId || !revieweeId) {
        form.innerHTML = '';
        return;
    }

    const [dimensions, existingScores] = await Promise.all([
        api(`${API_BASE}/activities/${currentActivityId}/dimensions`),
        api(`${API_BASE}/activities/${currentActivityId}/scores?reviewerId=${reviewerId}&revieweeId=${revieweeId}`)
    ]);

    if (dimensions.length === 0) {
        form.innerHTML = '<p class="hint">请先在活动设置中添加评分维度</p>';
        return;
    }

    const scoreMap = new Map();
    existingScores.forEach(s => scoreMap.set(s.dimension_id, s));

    let html = `<div id="score-dimensions">`;
    dimensions.forEach((dim, idx) => {
        const existing = scoreMap.get(dim.id);
        const score = existing ? existing.score : 5;
        const comment = existing ? existing.comment : '';
        html += `
            <div class="score-item">
                <label>
                    ${dim.name}
                    <span class="weight">权重: ${dim.weight}</span>
                </label>
                <div style="display: flex; align-items: center; gap: 1rem;">
                    <input type="range" class="score-slider" min="1" max="10" value="${score}" 
                        data-dim="${dim.id}" oninput="updateScoreValue(this)">
                    <span class="score-value" id="score-val-${dim.id}">${score}</span>
                </div>
                <div class="score-labels">
                    <span>1</span><span>2</span><span>3</span><span>4</span><span>5</span>
                    <span>6</span><span>7</span><span>8</span><span>9</span><span>10</span>
                </div>
                <textarea class="score-comment" placeholder="评语（可选）" data-dim="${dim.id}">${comment}</textarea>
            </div>
        `;
    });
    html += `</div>`;
    html += `<button class="btn btn-primary" onclick="submitScores(${revieweeId})">提交评分</button>`;

    form.innerHTML = html;
}

function updateScoreValue(slider) {
    const dimId = slider.dataset.dim;
    document.getElementById(`score-val-${dimId}`).textContent = slider.value;
}

async function submitScores(revieweeId) {
    const dimensions = document.querySelectorAll('.score-item');
    const scores = [];

    dimensions.forEach(item => {
        const slider = item.querySelector('.score-slider');
        const comment = item.querySelector('.score-comment');
        scores.push({
            reviewee_group_id: revieweeId,
            dimension_id: parseInt(slider.dataset.dim),
            score: parseInt(slider.value),
            comment: comment.value.trim()
        });
    });

    await api(`${API_BASE}/activities/${currentActivityId}/scores`, {
        method: 'POST',
        body: JSON.stringify(scores)
    });
    showToast('评分提交成功');
    loadScores();
}

async function loadResults() {
    const data = await api(`${API_BASE}/activities/${currentActivityId}/results`);
    const container = document.getElementById('results-container');
    const { dimensions, results } = data;
    const dimensionCount = dimensions.length;
    const useRadar = dimensionCount >= 3;

    if (results.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <div class="icon">📊</div>
                <p>暂无评分数据</p>
            </div>
        `;
        return;
    }

    const sortedResults = [...results].sort((a, b) => {
        const aVal = a.weighted_total !== null ? a.weighted_total : -1;
        const bVal = b.weighted_total !== null ? b.weighted_total : -1;
        return bVal - aVal;
    });

    let html = `
        <div class="card">
            <h3>总排名</h3>
            <table class="results-table">
                <thead>
                    <tr>
                        <th>排名</th>
                        <th>小组</th>
                        ${dimensions.map(d => `<th>${d.name}</th>`).join('')}
                        <th>综合加权分</th>
                        <th>参评数</th>
                    </tr>
                </thead>
                <tbody>
    `;

    sortedResults.forEach((r, idx) => {
        const weightedDisplay = r.weighted_total !== null ? r.weighted_total.toFixed(2) : '-';
        html += `
            <tr>
                <td>${idx + 1}</td>
                <td>${r.group_name}</td>
                ${r.dimension_scores.map(ds => `<td>${ds.avg_score.toFixed(2)}</td>`).join('')}
                <td class="total-score">${weightedDisplay}</td>
                <td>${r.review_count}</td>
            </tr>
        `;
    });

    html += `</tbody></table></div>`;

    results.forEach(r => {
        const weightedDisplay = r.weighted_total !== null ? r.weighted_total.toFixed(2) : '-';
        const weightedWidth = r.weighted_total !== null ? r.weighted_total * 10 : 0;

        if (useRadar) {
            html += `
                <div class="result-card">
                    <div class="result-card-header">
                        <div>
                            <h4>${r.group_name}</h4>
                            <div class="members-list">
                                ${r.members.map(m => `<span>${m}</span>`).join('')}
                            </div>
                        </div>
                        <div class="total-score">综合: ${weightedDisplay}</div>
                    </div>
                    <div class="result-card-body">
                        <div class="radar-container">
                            <canvas id="radar-${r.group_id}"></canvas>
                        </div>
                        <div class="dimension-scores">
                            ${r.dimension_scores.map(ds => `
                                <div class="dimension-score-row">
                                    <span>${ds.name}</span>
                                    <div class="score-bar">
                                        <div class="score-bar-fill" style="width: ${ds.avg_score * 10}%"></div>
                                    </div>
                                    <span style="width: 40px; text-align: right;">${ds.avg_score.toFixed(2)}</span>
                                </div>
                            `).join('')}
                            ${r.weighted_total !== null ? `
                            <div class="dimension-score-row" style="margin-top: 0.5rem; padding-top: 0.5rem; border-top: 1px solid #e2e8f0;">
                                <strong>综合加权分</strong>
                                <div class="score-bar">
                                    <div class="score-bar-fill" style="width: ${weightedWidth}%; background: linear-gradient(90deg, #f56565 0%, #ed8936 100%);"></div>
                                </div>
                                <strong style="width: 40px; text-align: right;">${weightedDisplay}</strong>
                            </div>
                            ` : ''}
                        </div>
                    </div>
                </div>
            `;
        } else {
            html += `
                <div class="result-card">
                    <div class="result-card-header">
                        <div>
                            <h4>${r.group_name}</h4>
                            <div class="members-list">
                                ${r.members.map(m => `<span>${m}</span>`).join('')}
                            </div>
                        </div>
                        <div class="total-score">综合: ${weightedDisplay}</div>
                    </div>
                    <div class="result-card-body">
                        <div class="dimension-scores" style="grid-column: 1 / -1;">
                            ${r.dimension_scores.map(ds => `
                                <div class="dimension-score-row">
                                    <span style="width: 120px;">${ds.name}</span>
                                    <div class="score-bar">
                                        <div class="score-bar-fill" style="width: ${ds.avg_score * 10}%"></div>
                                    </div>
                                    <span style="width: 60px; text-align: right;">${ds.avg_score.toFixed(2)}</span>
                                </div>
                            `).join('')}
                            ${r.weighted_total !== null ? `
                            <div class="dimension-score-row" style="margin-top: 0.5rem; padding-top: 0.5rem; border-top: 1px solid #e2e8f0;">
                                <strong style="width: 120px;">综合加权分</strong>
                                <div class="score-bar">
                                    <div class="score-bar-fill" style="width: ${weightedWidth}%; background: linear-gradient(90deg, #f56565 0%, #ed8936 100%);"></div>
                                </div>
                                <strong style="width: 60px; text-align: right;">${weightedDisplay}</strong>
                            </div>
                            ` : ''}
                        </div>
                    </div>
                </div>
            `;
        }
    });

    container.innerHTML = html;

    if (useRadar) {
        setTimeout(() => {
            results.forEach(r => {
                const canvas = document.getElementById(`radar-${r.group_id}`);
                if (canvas) {
                    const radarData = r.dimension_scores.map(ds => ({
                        name: ds.name,
                        value: ds.avg_score
                    }));
                    drawRadarChart(canvas, radarData, { size: 280 });
                }
            });
        }, 100);
    }
}

function exportCSV() {
    window.open(`${API_BASE}/activities/${currentActivityId}/export`, '_blank');
}

document.addEventListener('DOMContentLoaded', () => {
    loadActivities();
});
