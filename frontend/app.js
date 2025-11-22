const canvas = document.getElementById('fractalCanvas');
const ctx = canvas.getContext('2d', { alpha: false });
const zoomInBtn = document.getElementById('zoomIn');
const zoomOutBtn = document.getElementById('zoomOut');
const resetBtn = document.getElementById('reset');
const fractalSelect = document.getElementById('fractalSelect');
const paletteSelect = document.getElementById('paletteSelect');
const zoomBoxBtn = document.getElementById('zoomBox');
const colorCycleCheckbox = document.getElementById('colorCycle');
const controlsPanel = document.querySelector('.controls');
const collapseControlsBtn = document.getElementById('collapseControls');
const overlayCanvas = document.getElementById('zoomOverlay');
const overlayCtx = overlayCanvas.getContext('2d', { alpha: true });

const state = {
    centerX: -0.75,
    centerY: 0.0,
    scale: 3.5,
    maxIter: 500,
    fractal: 'mandelbrot',
    isDragging: false,
    dragX: 0,
    dragY: 0,
    palette: 'classic',
    zoomBoxEnabled: false,
    zoomBoxActive: false,
    zoomStartX: 0,
    zoomStartY: 0,
    zoomCurrentX: 0,
    zoomCurrentY: 0,
    colorCycle: false,
};

const wasm = {
    ready: false,
    compute: null,
    setMode: null,
};

let renderQueued = false;
let colorCycleFrameId = null;

function updateControlsToggleLabel() {
    if (!collapseControlsBtn || !controlsPanel) {
        return;
    }
    const collapsed = controlsPanel.classList.contains('collapsed');
    collapseControlsBtn.textContent = collapsed ? 'Show Controls' : 'Hide Controls';
    collapseControlsBtn.setAttribute('aria-expanded', (!collapsed).toString());
}

function toggleControlsPanel() {
    if (!controlsPanel) {
        return;
    }
    controlsPanel.classList.toggle('collapsed');
    updateControlsToggleLabel();
}

function scheduleRender() {
    if (!wasm.ready || renderQueued) {
        return;
    }

    renderQueued = true;
    requestAnimationFrame(() => {
        renderQueued = false;
        drawFractal();
    });
}

function clearOverlay() {
    overlayCtx.clearRect(0, 0, overlayCanvas.width, overlayCanvas.height);
}

function drawZoomBox() {
    if (!state.zoomBoxActive) {
        clearOverlay();
        return;
    }

    clearOverlay();
    const x = Math.min(state.zoomStartX, state.zoomCurrentX);
    const y = Math.min(state.zoomStartY, state.zoomCurrentY);
    const width = Math.abs(state.zoomCurrentX - state.zoomStartX);
    const height = Math.abs(state.zoomCurrentY - state.zoomStartY);

    if (width < 4 || height < 4) {
        return;
    }

    overlayCtx.save();
    overlayCtx.lineWidth = 2;
    overlayCtx.setLineDash([6, 4]);
    overlayCtx.strokeStyle = 'rgba(108, 240, 255, 0.9)';
    overlayCtx.fillStyle = 'rgba(108, 240, 255, 0.15)';
    overlayCtx.strokeRect(x + 1, y + 1, width - 2, height - 2);
    overlayCtx.setLineDash([]);
    overlayCtx.fillRect(x, y, width, height);
    overlayCtx.restore();
}

function getCanvasCoords(event) {
    const dpr = window.devicePixelRatio || 1;
    return {
        x: event.offsetX * dpr,
        y: event.offsetY * dpr,
    };
}

function deviceToComplex(px, py) {
    const horizontalSpan = state.scale;
    const aspect = canvas.height / canvas.width;
    const verticalSpan = horizontalSpan * aspect;
    const left = state.centerX - horizontalSpan / 2;
    const top = state.centerY + verticalSpan / 2;

    const worldX = left + (px / canvas.width) * horizontalSpan;
    const worldY = top - (py / canvas.height) * verticalSpan;
    return { x: worldX, y: worldY };
}

function setZoomBoxEnabled(enabled) {
    state.zoomBoxEnabled = enabled;
    zoomBoxBtn.classList.toggle('active', enabled);
    if (!enabled) {
        resetZoomBoxSelection();
    }
}

function resetZoomBoxSelection() {
    state.zoomBoxActive = false;
    clearOverlay();
}

function applyZoomBoxSelection() {
    const width = Math.abs(state.zoomCurrentX - state.zoomStartX);
    const height = Math.abs(state.zoomCurrentY - state.zoomStartY);

    if (width < 10 || height < 10) {
        resetZoomBoxSelection();
        return;
    }

    const start = deviceToComplex(state.zoomStartX, state.zoomStartY);
    const end = deviceToComplex(state.zoomCurrentX, state.zoomCurrentY);
    const xMin = Math.min(start.x, end.x);
    const xMax = Math.max(start.x, end.x);
    const yMin = Math.min(start.y, end.y);
    const yMax = Math.max(start.y, end.y);
    const centerX = (xMin + xMax) / 2;
    const centerY = (yMin + yMax) / 2;

    const worldWidth = xMax - xMin;
    const worldHeight = yMax - yMin;
    const requiredScaleX = worldWidth;
    const requiredScaleY = worldHeight * (canvas.width / canvas.height);
    const newScale = Math.max(requiredScaleX, requiredScaleY);
    if (!Number.isFinite(newScale) || newScale <= 0) {
        resetZoomBoxSelection();
        return;
    }

    state.centerX = centerX;
    state.centerY = centerY;
    state.scale = Math.max(newScale, Number.EPSILON);

    resetZoomBoxSelection();
    scheduleRender();
}

function resizeCanvas() {
    const dpr = window.devicePixelRatio || 1;
    const width = Math.floor(window.innerWidth * dpr);
    const height = Math.floor(window.innerHeight * dpr);

    if (canvas.width !== width || canvas.height !== height) {
        canvas.width = width;
        canvas.height = height;
        canvas.style.width = '100%';
        canvas.style.height = '100%';
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        scheduleRender();
    }

    if (overlayCanvas.width !== width || overlayCanvas.height !== height) {
        overlayCanvas.width = width;
        overlayCanvas.height = height;
    }
    overlayCanvas.style.width = '100%';
    overlayCanvas.style.height = '100%';
    clearOverlay();
}

function adjustZoom(amount, focusX, focusY) {
    const preScale = state.scale;
    state.scale *= amount;

    const dpr = window.devicePixelRatio || 1;
    const widthCss = canvas.width / dpr;
    const heightCss = canvas.height / dpr;

    if (Number.isFinite(focusX) && Number.isFinite(focusY)) {
        const normalizedX = focusX / widthCss - 0.5;
        const normalizedY = focusY / heightCss - 0.5;
        const dx = normalizedX * preScale;
        const dy = normalizedY * preScale;
        const dxNew = normalizedX * state.scale;
        const dyNew = normalizedY * state.scale;

        state.centerX += dx - dxNew;
        state.centerY += dy - dyNew;
    }

    scheduleRender();
}

function resetView() {
    state.centerX = -0.75;
    state.centerY = 0.0;
    state.scale = 3.5;
    state.maxIter = 500;
    scheduleRender();
}

function handleWheel(event) {
    event.preventDefault();
    const zoomFactor = event.deltaY > 0 ? 1.15 : 0.85;
    adjustZoom(zoomFactor, event.offsetX, event.offsetY);
}

function handlePointerDown(event) {
    if (state.zoomBoxEnabled && event.button === 0) {
        const coords = getCanvasCoords(event);
        state.zoomBoxActive = true;
        state.zoomStartX = coords.x;
        state.zoomStartY = coords.y;
        state.zoomCurrentX = coords.x;
        state.zoomCurrentY = coords.y;
        drawZoomBox();
        canvas.setPointerCapture(event.pointerId);
        return;
    }

    state.isDragging = true;
    state.dragX = event.clientX;
    state.dragY = event.clientY;
    canvas.classList.add('dragging');
    canvas.setPointerCapture(event.pointerId);
}

function handlePointerMove(event) {
    if (state.zoomBoxActive) {
        const coords = getCanvasCoords(event);
        state.zoomCurrentX = coords.x;
        state.zoomCurrentY = coords.y;
        drawZoomBox();
        return;
    }

    if (!state.isDragging) {
        return;
    }

    const dx = event.clientX - state.dragX;
    const dy = event.clientY - state.dragY;
    state.dragX = event.clientX;
    state.dragY = event.clientY;

    const dpr = window.devicePixelRatio || 1;
    const cssWidth = canvas.width / dpr;
    const cssHeight = canvas.height / dpr;
    const pixelWidth = state.scale / cssWidth;
    const pixelHeight = state.scale / cssHeight;

    state.centerX -= dx * pixelWidth;
    state.centerY -= dy * pixelHeight;

    scheduleRender();
}

function handlePointerUp(event) {
    if (state.zoomBoxActive) {
        const coords = getCanvasCoords(event);
        state.zoomCurrentX = coords.x;
        state.zoomCurrentY = coords.y;
        applyZoomBoxSelection();
        if (canvas.hasPointerCapture?.(event.pointerId)) {
            canvas.releasePointerCapture(event.pointerId);
        }
        return;
    }

    if (!state.isDragging) {
        return;
    }
    state.isDragging = false;
    canvas.classList.remove('dragging');
    if (canvas.hasPointerCapture?.(event.pointerId)) {
        canvas.releasePointerCapture(event.pointerId);
    }
}

async function drawFractal() {
    if (!wasm.compute) {
        return;
    }

    try {
        const buffer = wasm.compute(
            canvas.width,
            canvas.height,
            state.centerX,
            state.centerY,
            state.scale,
            state.maxIter
        );

        if (!buffer) {
            return;
        }

        const imageData = new ImageData(new Uint8ClampedArray(buffer), canvas.width, canvas.height);
        ctx.putImageData(imageData, 0, 0);
    } catch (error) {
        console.error('Fractal draw failed', error);
    }
}

function applyFractalMode() {
    if (!wasm.setMode) {
        return;
    }

    if (state.fractal === 'julia') {
        wasm.setMode('julia', -0.70176, -0.3842);
    } else {
        wasm.setMode('mandelbrot', 0, 0);
    }
}

function applyPalette() {
    if (!wasm.setPalette) {
        return;
    }
    wasm.setPalette(state.palette);
}

function applyColorCycle() {
    if (!wasm.setColorCycle) {
        return;
    }
    wasm.setColorCycle(state.colorCycle);
    if (state.colorCycle) {
        startColorCycleLoop();
    } else {
        stopColorCycleLoop();
    }
}

function startColorCycleLoop() {
    if (colorCycleFrameId !== null) {
        return;
    }

    const loop = (timestamp) => {
        if (!state.colorCycle) {
            colorCycleFrameId = null;
            return;
        }

        if (wasm.setCyclePhase) {
            const phase = (timestamp / 5000) % (Math.PI * 2);
            wasm.setCyclePhase(phase);
        }
        drawFractal();
        colorCycleFrameId = requestAnimationFrame(loop);
    };

    colorCycleFrameId = requestAnimationFrame(loop);
}

function stopColorCycleLoop() {
    if (colorCycleFrameId !== null) {
        cancelAnimationFrame(colorCycleFrameId);
        colorCycleFrameId = null;
    }
    if (wasm.setCyclePhase) {
        wasm.setCyclePhase(0);
    }
    scheduleRender();
}

async function initWasm() {
    if (typeof Go === 'undefined') {
        throw new Error('wasm_exec.js was not loaded. Did you run build.sh?');
    }

    const go = new Go();
    const response = await fetch('wasm/fractal.wasm', { cache: 'no-cache' });
    const bytes = await response.arrayBuffer();
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);

    go.run(instance);

    wasm.compute = (width, height, centerX, centerY, scale, maxIter) => {
        if (!globalThis.goFractalCompute) {
            throw new Error('goFractalCompute is not available');
        }
        return globalThis.goFractalCompute(width, height, centerX, centerY, scale, maxIter);
    };

    wasm.setMode = (mode, re, im) => {
        if (!globalThis.goFractalSetMode) {
            return;
        }
        globalThis.goFractalSetMode(mode, re, im);
    };

    wasm.setPalette = (palette) => {
        if (!globalThis.goFractalSetPalette) {
            return;
        }
        globalThis.goFractalSetPalette(palette);
    };

    wasm.setColorCycle = (enabled) => {
        if (!globalThis.goFractalSetColorCycle) {
            return;
        }
        globalThis.goFractalSetColorCycle(Boolean(enabled));
    };

    wasm.setCyclePhase = (phase) => {
        if (!globalThis.goFractalSetCyclePhase) {
            return;
        }
        globalThis.goFractalSetCyclePhase(phase);
    };

    wasm.ready = true;
    applyFractalMode();
    applyPalette();
    applyColorCycle();
    scheduleRender();
}

function attachEvents() {
    window.addEventListener('resize', resizeCanvas);
    canvas.addEventListener('wheel', handleWheel, { passive: false });
    canvas.addEventListener('pointerdown', handlePointerDown);
    canvas.addEventListener('pointermove', handlePointerMove);
    canvas.addEventListener('pointerup', handlePointerUp);
    canvas.addEventListener('pointerleave', handlePointerUp);

    zoomInBtn.addEventListener('click', () => adjustZoom(0.85));
    zoomOutBtn.addEventListener('click', () => adjustZoom(1.15));
    resetBtn.addEventListener('click', resetView);

    fractalSelect.addEventListener('change', (event) => {
        state.fractal = event.target.value;
        applyFractalMode();
        scheduleRender();
    });

    paletteSelect.addEventListener('change', (event) => {
        state.palette = event.target.value;
        applyPalette();
        scheduleRender();
    });

    colorCycleCheckbox.addEventListener('change', (event) => {
        state.colorCycle = event.target.checked;
        applyColorCycle();
    });

    zoomBoxBtn.addEventListener('click', () => {
        setZoomBoxEnabled(!state.zoomBoxEnabled);
    });

    if (collapseControlsBtn) {
        collapseControlsBtn.addEventListener('click', toggleControlsPanel);
        updateControlsToggleLabel();
    }
}

async function init() {
    attachEvents();
    resizeCanvas();
    await initWasm();
}

init().catch((err) => {
    console.error('Initialization failed', err);
    alert('Failed to load WASM module. See console for details.');
});
