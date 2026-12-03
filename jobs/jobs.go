package jobs

import "app/boardexport"

var All = []any{
	SendDailyDigests{},
	boardexport.Job{},
}
