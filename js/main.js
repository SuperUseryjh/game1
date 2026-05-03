const canvas = document.getElementById('gameCanvas');
const ctx = canvas.getContext('2d');

canvas.width = 800;
canvas.height = 600;

let gameInitialized = false;

function initComplete() {
	gameInitialized = true;
	console.log('Game initialized');
}

function startGameLoop() {
	if (!gameInitialized) {
		setTimeout(startGameLoop, 100);
		return;
	}
	
	go.startGame();
	requestAnimationFrame(gameLoop);
}

function gameLoop() {
	go.updateGame();
	requestAnimationFrame(gameLoop);
}

canvas.addEventListener('click', (e) => {
	const rect = canvas.getBoundingClientRect();
	const x = e.clientX - rect.left;
	const y = e.clientY - rect.top;
	go.handleClick(x, y);
});

document.addEventListener('keydown', (e) => {
	go.handleKeydown(e.key);
});

window.addEventListener('load', () => {
	startGameLoop();
});
