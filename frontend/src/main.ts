import "./style.css";
import { Window } from "@wailsio/runtime";
import { CalculatorService, type CalculatorState } from "../bindings/calculatorfarsi";

const BASE_WIDTH = 420;
const PANEL_OPEN_WIDTH = 760;

const app = document.getElementById("app")!;
const sidePanel = document.getElementById("sidePanel")! as HTMLElement;
const scrim = document.getElementById("scrim")! as HTMLElement;
const expressionElement = document.getElementById("expression")!;
const resultElement = document.getElementById("result")!;
const resultRow = resultElement.parentElement!;
const historyList = document.getElementById("historyList")!;
const memoryList = document.getElementById("memoryList")!;
const historyEmpty = document.getElementById("historyEmpty")! as HTMLElement;
const memoryEmpty = document.getElementById("memoryEmpty")! as HTMLElement;
const historyPanel = document.getElementById("historyPanel")! as HTMLElement;
const memoryPanel = document.getElementById("memoryPanel")! as HTMLElement;
const historyTab = document.getElementById("historyTab")! as HTMLButtonElement;
const memoryTab = document.getElementById("memoryTab")! as HTMLButtonElement;
const historyButton = document.getElementById("historyButton")! as HTMLButtonElement;
const memoryButton = document.getElementById("memoryButton")! as HTMLButtonElement;
const memoryListButton = document.getElementById("memoryListButton")! as HTMLButtonElement;
const memoryBadge = document.getElementById("memoryBadge")! as HTMLElement;
const themeButton = document.getElementById("themeButton")! as HTMLButtonElement;
const clearHistoryButton = document.getElementById("clearHistoryButton")! as HTMLButtonElement;
const clearMemoryButton = document.getElementById("clearMemoryButton")! as HTMLButtonElement;

type PanelTab = "history" | "memory";

let state: CalculatorState | null = null;
let activePanel: PanelTab | null = null;
let previousWindowWidth: number | null = null;
let resizeToken = 0;
let queue: Promise<void> = Promise.resolve();
let fitFrame = 0;
let appliedTheme = "";

const ready = init();

async function init(): Promise<void> {
    try {
        state = await CalculatorService.GetState();
        applyTheme(state.theme);
        render();
    } catch (error) {
        console.error("Could not load calculator state", error);
    }
}

function send(command: string): void {
    queue = queue.then(async () => {
        try {
            await ready;
            state = await CalculatorService.Press(command);
            render();
        } catch (error) {
            console.error("Calculator command failed", command, error);
        }
    });
}

function render(): void {
    if (!state) {
        return;
    }
    expressionElement.textContent = state.expression;
    resultElement.textContent = state.display;
    resultElement.dir = state.error ? "rtl" : "ltr";
    resultElement.classList.toggle("is-error", state.error);
    applyTheme(state.theme);

    const activeOperator = state.activeOperator;
    document.querySelectorAll<HTMLElement>("[data-op]").forEach((button) => {
        button.classList.toggle("is-active", button.dataset.op === activeOperator);
    });

    const hasMemory = Boolean(state.hasMemory);
    document.querySelectorAll<HTMLButtonElement>('[data-cmd="memory:clear"], [data-cmd="memory:recall"]').forEach((button) => {
        button.disabled = !hasMemory || state!.error;
    });
    document.querySelectorAll<HTMLButtonElement>('[data-cmd="memory:add"], [data-cmd="memory:subtract"], [data-cmd="memory:store"]').forEach((button) => {
        button.disabled = state!.error;
    });

    const history = state.history ?? [];
    const memory = state.memory ?? [];
    historyEmpty.hidden = history.length > 0;
    memoryEmpty.hidden = memory.length > 0;
    clearHistoryButton.disabled = history.length === 0;
    clearMemoryButton.disabled = memory.length === 0;
    memoryBadge.hidden = memory.length === 0;
    memoryBadge.textContent = toPersianNumber(memory.length);
    memoryButton.title = memory.length > 0 ? `حافظه (${toPersianNumber(memory.length)})` : "حافظه";

    renderHistory(history);
    renderMemory(memory);
    fitResult();
}

function renderHistory(history: NonNullable<CalculatorState["history"]>): void {
    const fragment = document.createDocumentFragment();
    for (const entry of history) {
        const button = document.createElement("button");
        button.type = "button";
        button.className = "history-item";
        button.dataset.cmd = `history:recall:${entry.id}`;
        button.title = "بازیابی این محاسبه";

        const expression = document.createElement("span");
        expression.className = "history-expr";
        expression.dir = "ltr";
        expression.textContent = entry.expression;

        const result = document.createElement("span");
        result.className = "history-value";
        result.dir = "ltr";
        result.textContent = entry.result;

        button.append(expression, result);
        fragment.append(button);
    }
    historyList.replaceChildren(fragment);
}

function renderMemory(memory: NonNullable<CalculatorState["memory"]>): void {
    const fragment = document.createDocumentFragment();
    for (const item of memory) {
        const row = document.createElement("div");
        row.className = "memory-item";

        const value = document.createElement("button");
        value.type = "button";
        value.className = "memory-value";
        value.dataset.cmd = `memory:recall:${item.index}`;
        value.title = "بازیابی مقدار";
        value.dir = "ltr";
        value.textContent = item.value;

        const remove = document.createElement("button");
        remove.type = "button";
        remove.className = "memory-remove";
        remove.dataset.cmd = `memory:remove:${item.index}`;
        remove.title = "حذف از حافظه";
        remove.setAttribute("aria-label", "حذف از حافظه");
        remove.append(closeIcon());

        row.append(value, remove);
        fragment.append(row);
    }
    memoryList.replaceChildren(fragment);
}

function closeIcon(): SVGElement {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("fill", "none");
    svg.setAttribute("aria-hidden", "true");
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute("d", "M18 6 6 18");
    path.setAttribute("stroke", "currentColor");
    path.setAttribute("stroke-width", "1.5");
    path.setAttribute("stroke-linecap", "round");
    const second = document.createElementNS("http://www.w3.org/2000/svg", "path");
    second.setAttribute("d", "m6 6 12 12");
    second.setAttribute("stroke", "currentColor");
    second.setAttribute("stroke-width", "1.5");
    second.setAttribute("stroke-linecap", "round");
    svg.append(path, second);
    return svg;
}

function applyTheme(theme: string): void {
    const mode = theme === "dark" ? "dark" : "light";
    const dark = mode === "dark";
    document.documentElement.dataset.theme = mode;
    const title = dark ? "پوستهٔ روشن" : "پوستهٔ تاریک";
    themeButton.title = title;
    themeButton.setAttribute("aria-label", title);
    if (appliedTheme === mode) {
        return;
    }
    appliedTheme = mode;
    const shade = dark ? 32 : 243;
    void Window.SetBackgroundColour(shade, shade, shade, 255).catch(() => {
        // The colour is cosmetic; the webview already shows the right theme.
    });
}

function fitResult(): void {
    cancelAnimationFrame(fitFrame);
    fitFrame = requestAnimationFrame(() => {
        resultElement.style.removeProperty("font-size");
        if (resultElement.classList.contains("is-error")) {
            return;
        }
        const maxWidth = resultRow.clientWidth;
        let size = window.innerHeight <= 660 ? 48 : 56;
        resultElement.style.fontSize = `${size}px`;
        while (size > 24 && resultElement.scrollWidth > maxWidth) {
            size -= 2;
            resultElement.style.fontSize = `${size}px`;
        }
    });
}

function applyPanel(): void {
    const open = activePanel !== null;
    app.classList.toggle("panel-open", open);
    sidePanel.hidden = !open;
    scrim.hidden = !open;
    historyButton.classList.toggle("is-active", activePanel === "history");
    memoryButton.classList.toggle("is-active", activePanel === "memory");

    const showHistory = activePanel === "history";
    historyPanel.hidden = !showHistory;
    memoryPanel.hidden = showHistory || activePanel === null;
    historyTab.classList.toggle("is-active", showHistory);
    memoryTab.classList.toggle("is-active", activePanel === "memory");
    historyTab.setAttribute("aria-selected", String(showHistory));
    memoryTab.setAttribute("aria-selected", String(activePanel === "memory"));

    void resizeForPanel(open);
}

function togglePanel(tab: PanelTab): void {
    activePanel = activePanel === tab ? null : tab;
    applyPanel();
}

function selectTab(tab: PanelTab): void {
    if (activePanel !== tab) {
        activePanel = tab;
        applyPanel();
    }
}

function closePanel(): void {
    if (activePanel === null) {
        return;
    }
    activePanel = null;
    applyPanel();
}

async function resizeForPanel(open: boolean): Promise<void> {
    const token = ++resizeToken;
    try {
        const size = await Window.Size();
        if (token !== resizeToken) {
            return;
        }
        if (open) {
            if (size.width < PANEL_OPEN_WIDTH) {
                previousWindowWidth = size.width;
                await Window.SetSize(PANEL_OPEN_WIDTH, size.height);
            }
        } else {
            const target = previousWindowWidth ?? BASE_WIDTH;
            if (size.width > target) {
                await Window.SetSize(target, size.height);
            }
        }
    } catch (error) {
        console.error("Could not resize the window", error);
    }
}

function toPersianNumber(value: number): string {
    return String(value).replace(/[0-9]/g, (digit) => "۰۱۲۳۴۵۶۷۸۹"[Number(digit)]);
}

function flash(command: string): void {
    const button = document.querySelector<HTMLElement>(`[data-cmd="${command}"]`);
    if (!button) {
        return;
    }
    button.classList.add("is-pressed");
    window.setTimeout(() => button.classList.remove("is-pressed"), 120);
}

document.addEventListener("click", (event) => {
    const target = (event.target as HTMLElement).closest<HTMLElement>("[data-cmd]");
    if (!target) {
        return;
    }
    event.preventDefault();
    send(target.dataset.cmd!);
    if (event.detail > 0) {
        target.blur();
    }
});

historyButton.addEventListener("click", () => togglePanel("history"));
memoryButton.addEventListener("click", () => togglePanel("memory"));
memoryListButton.addEventListener("click", () => togglePanel("memory"));
document.getElementById("closePanelButton")!.addEventListener("click", closePanel);
scrim.addEventListener("click", closePanel);
historyTab.addEventListener("click", () => selectTab("history"));
memoryTab.addEventListener("click", () => selectTab("memory"));
clearHistoryButton.addEventListener("click", () => send("clearHistory"));
clearMemoryButton.addEventListener("click", () => send("memory:clear"));
themeButton.addEventListener("click", () => send("theme:toggle"));

historyTab.addEventListener("keydown", (event) => {
    if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
        event.preventDefault();
        selectTab("memory");
        memoryTab.focus();
    }
});
memoryTab.addEventListener("keydown", (event) => {
    if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
        event.preventDefault();
        selectTab("history");
        historyTab.focus();
    }
});

window.addEventListener("keydown", (event) => {
    if (event.defaultPrevented || event.isComposing) {
        return;
    }

    const modifier = event.ctrlKey || event.metaKey;
    if (modifier) {
        switch (event.key.toLowerCase()) {
            case "h":
                event.preventDefault();
                togglePanel("history");
                return;
            case "m":
                event.preventDefault();
                send("memory:store");
                flash("memory:store");
                return;
            case "p":
                event.preventDefault();
                send("memory:add");
                flash("memory:add");
                return;
            case "q":
                event.preventDefault();
                send("memory:subtract");
                flash("memory:subtract");
                return;
            case "r":
                event.preventDefault();
                send("memory:recall");
                flash("memory:recall");
                return;
            case "l":
                event.preventDefault();
                send("memory:clear");
                flash("memory:clear");
                return;
            case "d":
                if (event.shiftKey) {
                    event.preventDefault();
                    send("clearHistory");
                }
                return;
        }
        return;
    }

    const target = event.target as HTMLElement | null;
    if (target?.closest("button") && (event.key === "Enter" || event.key === " ")) {
        return;
    }

    let command: string | null = null;
    const key = event.key;

    if (/^[0-9]$/.test(key)) {
        command = `digit:${key}`;
    } else if (/^[۰-۹]$/.test(key)) {
        command = `digit:${key.charCodeAt(0) - 0x06f0}`;
    } else if (/^[٠-٩]$/.test(key)) {
        command = `digit:${key.charCodeAt(0) - 0x0660}`;
    } else {
        switch (key) {
            case ".":
            case ",":
            case "٫":
                command = "decimal";
                break;
            case "+":
                command = "op:+";
                break;
            case "-":
            case "−":
                command = "op:-";
                break;
            case "*":
            case "x":
            case "X":
            case "×":
                command = "op:*";
                break;
            case "/":
            case "÷":
                command = "op:/";
                break;
            case "=":
            case "Enter":
                command = "equals";
                break;
            case "Escape":
                if (activePanel !== null) {
                    closePanel();
                    event.preventDefault();
                    return;
                }
                command = "clear";
                break;
            case "Delete":
                command = "clearEntry";
                break;
            case "Backspace":
                command = "backspace";
                break;
            case "%":
            case "٪":
                command = "percent";
                break;
            case "F9":
                command = "negate";
                break;
            case "r":
            case "R":
                command = "reciprocal";
                break;
            case "@":
            case "√":
                command = "sqrt";
                break;
        }
    }

    if (command) {
        event.preventDefault();
        send(command);
        flash(command);
    }
});

new ResizeObserver(() => fitResult()).observe(resultRow);