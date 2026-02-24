package outbound

import (
	db "git.worten.net/digital/backend/wrcintegrationlayer/internal/tools/database"
	// oracle driver
	//godror "github.com/godror/godror"
)

type CommandRepoOutbound struct {
	db    db.SqlDB
	table string
}

type SaveCmdRepoOutbound struct {
	CommandRepoOutbound
}

/*
type CmdRepoWriteModelPlan[R any] struct {
	getModel func(R) godror.Column
}

type UpsertCmdRepoOutbound[W port.PersistTypes] struct {
	CommandRepoOutbound
	CmdRepoWriteModelPlan[W]
}

func (g GetOneCmdRepoOutbound[F, R]) Get(ctx context.Context, filter F) (obj R, err error) {
	singleResult := g.docdb.FindOne(ctx, g.collection, g.buildFilter(filter), g.hint)
	if singleResult.Err() != nil {
		return obj, singleResult.Err()
	}

	obj, err = g.decode(ctx, singleResult)
	if err != nil {
		return obj, err
	}

	return obj, nil
}

*/
func NewCommandRepoOutbound(table string, db db.SqlDB) CommandRepoOutbound {

	//db.DB.QueryRow()

	return CommandRepoOutbound{
		table: table,
		db:    db,
	}
}
