package gameService

type GameView struct {
	ID     string
	Player string
	Cells  []string
	Moves  int
	Ore    int
	Status string
}

func (g *Game) View() *GameView {
	view := &GameView{ID: g.ID, Player: g.Player, Moves: g.Moves, Ore: g.Ore, Status: g.Status, Cells: make([]string, len(g.Cells))}
	for i, cell := range g.Cells {
		switch {
		case !cell.Open:
			view.Cells[i] = "hidden"
		case cell.Ore:
			view.Cells[i] = "ore"
		default:
			view.Cells[i] = "empty"
		}
	}
	return view
}
