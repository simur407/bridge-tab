package tournament_management

import (
	domain "bridge-tab/internal/tournament-management/domain"
)

type ResetBoardHandsCommand struct {
	TournamentId string
	BoardNo      int
}

func (c *ResetBoardHandsCommand) Execute(repo domain.TournamentRepository) error {
	tournamentId := domain.TournamentId(c.TournamentId)
	t, err := repo.Load(&tournamentId)
	if err != nil {
		return err
	}

	if err := t.ResetBoardHands(c.BoardNo); err != nil {
		return err
	}

	return repo.Save(t)
}
