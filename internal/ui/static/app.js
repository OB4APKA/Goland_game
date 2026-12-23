const player = document.getElementById('player');
const board = document.getElementById('board');
const info = document.getElementById('info');
const message = document.getElementById('message');
const result = document.getElementById('result');
let game = null;
let busy = false;

async function request(path, data) {
    const options = data === undefined ? {} : {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify(data)
    };
    const response = await fetch(path, options);
    const body = await response.json();
    if (!response.ok) throw new Error(body.message || 'Ошибка запроса');
    return body;
}

function draw() {
    board.replaceChildren();
    if (!game) return;
    info.textContent = `Ходы: ${game.moves}/5 | Руда: ${game.ore}/2`;
    game.cells.forEach((cell, i) => {
        const button = document.createElement('button');
        button.className = 'cell ' + cell;
        button.textContent = cell === 'hidden' ? '?' : cell === 'ore' ? '◆' : '·';
        button.setAttribute('aria-label', `Клетка ${i + 1}`);
        button.disabled = busy || game.status !== 'playing' || cell !== 'hidden';
        button.onclick = () => dig(i % 3, Math.floor(i / 3));
        board.append(button);
    });
    if (game.status === 'won') message.textContent = 'Победа!';
    if (game.status === 'lost') message.textContent = 'Ходы закончились.';
}

async function start() {
    if (busy) return;
    busy = true;
    message.textContent = '';
    draw();
    try {
        game = await request('/games', {player: player.value.trim()});
        player.value = game.player;
    } catch (error) {
        message.textContent = error.message;
    } finally {
        busy = false;
        draw();
    }
}

async function dig(x, y) {
    if (!game || busy) return;
    busy = true;
    message.textContent = '';
    draw();
    try {
        game = await request(`/games/${game.id}/dig`, {x, y});
    } catch (error) {
        message.textContent = error.message + '. Попробуй ещё раз.';
    } finally {
        busy = false;
        draw();
    }
}

async function stats() {
    if (!player.value.trim()) {
        result.textContent = 'Введите имя.';
        return;
    }
    try {
        const s = await request('/games/stats/' + encodeURIComponent(player.value.trim()));
        result.textContent = `Игры: ${s.games} | Победы: ${s.won} | Поражения: ${s.lost} | Руда: ${s.ore}`;
    } catch (error) {
        result.textContent = error.message;
    }
}

document.getElementById('start').onclick = start;
document.getElementById('stats').onclick = stats;
