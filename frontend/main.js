const boardEl = document.getElementById('board');
const diffEl = document.getElementById('difficulty');
const newBtn = document.getElementById('new-game');
const revealBtn = document.getElementById('reveal');
const statusEl = document.getElementById('status');


let state = null; // { grid, fixed, level }


function cellId(r, c) {
	return `r${r}c${c}`;
}


function renderBoard(gs) {
	boardEl.innerHTML = '';
	for (let r = 0; r < 9; r++) {
		for (let c = 0; c < 9; c++) {
			const div = document.createElement('div');
			div.className = 'cell';
			div.id = cellId(r, c);
			const v = gs.grid[r][c];
			const fixed = gs.fixed[r][c];
			if (fixed) div.classList.add('fixed');
			div.tabIndex = 0; // focusable
			div.textContent = v === 0 ? '' : String(v);
			div.addEventListener('keydown', (e) => handleKey(e, r, c, fixed));
			boardEl.appendChild(div);
		}
	}
	statusEl.textContent = `Level: ${gs.level}`;
}


async function newGame() {
	console.log("its hgere")
	try {
		const level = diffEl.value;
		const gs = await window.backend.App.NewGame(level);
		state = gs;
		renderBoard(gs);
		statusEl.textContent = `Level: ${gs.level} — Good luck!`;
	} catch (err) {
		console.error(err);
		statusEl.textContent = 'Error creating game';
	}
}


async function setCell(r, c, val) {
	try {
		const gs = await window.backend.App.SetCell(r, c, val);
		state = gs;
		const cell = document.getElementById(cellId(r, c));
		cell.classList.remove('invalid');
		cell.textContent = val === 0 ? '' : String(val);
		checkSolved();
	} catch (err) {
		// invalid move -> flash red
		const cell = document.getElementById(cellId(r, c));
		cell.classList.add('invalid');
		setTimeout(() => cell.classList.remove('invalid'), 450);
	}
}


async function reveal() {
	state = await window.backend.App.RevealSolution();
	renderBoard(state);
	statusEl.textContent = 'Solution revealed';
}


async function checkSolved() {
	// quick optimistic check: if no zeros left, ask backend
	if (!state) return;
	let anyZero = false;
	outer: for (let r = 0; r < 9; r++) {
		for (let c = 0; c < 9; c++) {
			if (state.grid[r][c] === 0) {
				anyZero = true;
				break outer;
			}
		}
	}
	if (!anyZero) {
		const solved = await window.backend.App.CheckSolved();
		if (solved) {
			statusEl.textContent = '🎉 Solved! Nice job!';
		}
	}
}


function handleKey(e, r, c, fixed) {
	if (fixed) return; // ignore keystrokes on fixed cells
	const key = e.key;
	if (key === 'Backspace' || key === 'Delete' || key === '0') {
		e.preventDefault();
		setCell(r, c, 0);
		return;
	}
	if (key >= '1' && key <= '9') {
		e.preventDefault();
		const v = parseInt(key, 10);
		setCell(r, c, v);
		return;
	}
}


// Init
newBtn.addEventListener('click', newGame);
revealBtn.addEventListener('click', reveal);


// auto-start with an easy game
// newGame();
console.log(window.backend);
window.addEventListener("DOMContentLoaded", () => {
  window.wails.Events.On("wails:ready", () => {
    newGame();
  });
});