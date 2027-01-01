let UUID = "";
let IsPlayer1Turn = true;
let gameOver = true;
let thinking = false;       // the computer is choosing a move
let computerSide = "none";  // "white", "black" or "none"

function setStatus(text) {
    document.getElementById("IsPlayer1Turn").textContent = text
}

function computerToMove() {
    return !gameOver && computerSide === (IsPlayer1Turn ? "white" : "black")
}

// Show a position sent by the server
function showPosition(pos) {
    UUID = pos["uuid"]
    IsPlayer1Turn = pos["isPlayer1Turn"]
    gameOver = pos["checkmate"] || pos["draw"] !== ""
    if (pos["checkmate"]) {
        setStatus("Checkmate! " + (pos["winner"] === "Player 1" ? "White" : "Black") + " wins!")
    } else if (pos["draw"]) {
        setStatus("Draw: " + pos["draw"])
    } else {
        setStatus(IsPlayer1Turn ? "White's turn!" : "Black's turn!")
    }
    let p = {}
    for (let k in pos) {
        // only squares: a1 to h8
        if (/^[a-h][1-8]$/.test(k) && pos[k] !== "empty") {
            p[k] = pos[k]
        }
    }
    board.position(p, false)
    labelSquares(pos["flipped"])
}

// The server turns the pieces round, not the board itself, so relabel the edges to match
function labelSquares(flipped) {
    const files = flipped ? "hgfedcba" : "abcdefgh"
    $("#board1 [class*=alpha-]").each((i, el) => { el.textContent = files[i] })
    $("#board1 [class*=numeric-]").each((i, el) => { el.textContent = flipped ? i + 1 : 8 - i })
}

async function send(url, body) {
    const response = await fetch(url, {
        method: body ? "POST" : "GET",
        body: body ? JSON.stringify(body) : undefined,
        headers: {
            "Content-Type": "application/json"
        }
    })
    const data = await response.json()
    if (!response.ok) {
        throw new Error(data.error || "The server couldn't do that.")
    }
    return data.BoardPosition
}

// Ask for a computer move if it's the computer's turn
async function playComputer() {
    if (!computerToMove()) {
        return
    }
    const game = UUID
    thinking = true
    setStatus("Computer is thinking...")
    try {
        const pos = await send("/computer", {uuid: game})
        if (game === UUID) {
            showPosition(pos)
        }
    } catch (err) {
        if (game === UUID) {
            setStatus("Computer couldn't move: " + err.message)
        }
    } finally {
        if (game === UUID) {
            thinking = false
        }
    }
}

function onDragStart() {
    return !gameOver && !thinking && !computerToMove()
}

function onDrop(oldPos, newPos) {
    if (newPos === "offboard" || newPos === oldPos) {
        return "snapback"
    }
    const game = UUID
    let boardPosition = board.position()
    boardPosition["uuid"] = game
    thinking = true  // no second move until the server answers
    send("/move", {start: oldPos, end: newPos, board: boardPosition})
        .then((pos) => {
            if (game === UUID) {
                showPosition(pos)
            }
        })
        .catch((err) => setStatus(err.message))
        .then(() => {
            if (game === UUID) {
                thinking = false
                return playComputer()
            }
        })
}

async function flipBoard() {
    if (!UUID || thinking) {
        return
    }
    let boardPosition = board.position()
    boardPosition["uuid"] = UUID
    showPosition(await send("/flip", {board: boardPosition}))
}

async function initBoard() {
    computerSide = document.getElementById("opponent").value
    thinking = false
    showPosition(await send("/init"))
    if (computerSide === "white") {
        await flipBoard()  // put your own pieces at the bottom
    }
    await playComputer()
}


let board = Chessboard('board1', {
    draggable: true,
    dropOffBoard: 'snapback',
    onDragStart: onDragStart,
    onDrop: onDrop,
})

$('#startBtn').on('click', initBoard)
$('#flipBoardBtn').on('click', flipBoard)
