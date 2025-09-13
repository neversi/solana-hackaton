package shard

// func BlackListStage() Stager {
// 	return Stager{Stage: func(ctx context.Context, job *Job, respCh chan<- *Job) {
// 		defer func() {
// 			respCh <- job
// 		}()
// 		if _, ok := job.Skip["lookup_table_reapply"]; ok {
// 			return
// 		}
// 	},
// 		Name: "BlackListStage",
// 	}
// }
