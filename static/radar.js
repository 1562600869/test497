function drawRadarChart(canvas, data, options) {
    const ctx = canvas.getContext('2d');
    const dpr = window.devicePixelRatio || 1;

    const size = options.size || 300;
    canvas.width = size * dpr;
    canvas.height = size * dpr;
    canvas.style.width = size + 'px';
    canvas.style.height = size + 'px';
    ctx.scale(dpr, dpr);

    const center = size / 2;
    const radius = options.radius || (size * 0.4);
    const levels = options.levels || 5;
    const maxValue = options.maxValue || 10;
    const lineColor = options.lineColor || '#e2e8f0';
    const axisColor = options.axisColor || '#cbd5e0';
    const textColor = options.textColor || '#4a5568';
    const fillColor = options.fillColor || 'rgba(102, 126, 234, 0.3)';
    const strokeColor = options.strokeColor || '#667eea';

    ctx.clearRect(0, 0, size, size);

    const labels = data.map(d => d.name);
    const values = data.map(d => Math.min(d.value, maxValue));
    const n = labels.length;

    for (let level = levels; level > 0; level--) {
        const r = radius * level / levels;
        ctx.beginPath();
        for (let i = 0; i < n; i++) {
            const angle = (Math.PI * 2 * i / n) - Math.PI / 2;
            const x = center + r * Math.cos(angle);
            const y = center + r * Math.sin(angle);
            if (i === 0) {
                ctx.moveTo(x, y);
            } else {
                ctx.lineTo(x, y);
            }
        }
        ctx.closePath();
        ctx.strokeStyle = lineColor;
        ctx.lineWidth = 1;
        ctx.stroke();
    }

    for (let i = 0; i < n; i++) {
        const angle = (Math.PI * 2 * i / n) - Math.PI / 2;
        ctx.beginPath();
        ctx.moveTo(center, center);
        ctx.lineTo(center + radius * Math.cos(angle), center + radius * Math.sin(angle));
        ctx.strokeStyle = axisColor;
        ctx.lineWidth = 1;
        ctx.stroke();
    }

    for (let level = 1; level <= levels; level++) {
        const r = radius * level / levels;
        const value = (maxValue * level / levels).toFixed(0);
        ctx.font = '10px sans-serif';
        ctx.fillStyle = textColor;
        ctx.textAlign = 'center';
        ctx.fillText(value, center + 4, center - r + 4);
    }

    ctx.beginPath();
    for (let i = 0; i < n; i++) {
        const angle = (Math.PI * 2 * i / n) - Math.PI / 2;
        const value = values[i] / maxValue;
        const x = center + radius * value * Math.cos(angle);
        const y = center + radius * value * Math.sin(angle);
        if (i === 0) {
            ctx.moveTo(x, y);
        } else {
            ctx.lineTo(x, y);
        }
    }
    ctx.closePath();
    ctx.fillStyle = fillColor;
    ctx.fill();
    ctx.strokeStyle = strokeColor;
    ctx.lineWidth = 2;
    ctx.stroke();

    for (let i = 0; i < n; i++) {
        const angle = (Math.PI * 2 * i / n) - Math.PI / 2;
        const value = values[i] / maxValue;
        const x = center + radius * value * Math.cos(angle);
        const y = center + radius * value * Math.sin(angle);
        ctx.beginPath();
        ctx.arc(x, y, 4, 0, Math.PI * 2);
        ctx.fillStyle = strokeColor;
        ctx.fill();
    }

    for (let i = 0; i < n; i++) {
        const angle = (Math.PI * 2 * i / n) - Math.PI / 2;
        const labelRadius = radius + 25;
        const x = center + labelRadius * Math.cos(angle);
        const y = center + labelRadius * Math.sin(angle);

        ctx.font = '12px sans-serif';
        ctx.fillStyle = textColor;
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';

        if (Math.abs(Math.cos(angle)) < 0.1) {
            ctx.textBaseline = Math.sin(angle) > 0 ? 'top' : 'bottom';
        } else if (Math.cos(angle) > 0) {
            ctx.textAlign = 'left';
        } else {
            ctx.textAlign = 'right';
        }

        const label = labels[i];
        const displayLabel = label.length > 6 ? label.substring(0, 6) + '...' : label;
        ctx.fillText(displayLabel, x, y);
    }
}
