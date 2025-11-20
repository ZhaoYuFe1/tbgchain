package trust

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"tbgchain/x/trust/types"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				// this line is used by ignite scaffolding # autocli/query
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "ReportBehavior",
					Use:            "report-behavior [node-id] [latency] [accuracy] [cpu]",
					Short:          "Send a report-behavior tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "node_id"}, {ProtoField: "latency"}, {ProtoField: "accuracy"}, {ProtoField: "cpu"}},
				},
				{
					RpcMethod:      "UpdateReputation",
					Use:            "update-reputation [node-id] [reputation]",
					Short:          "Send a update-reputation tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "node_id"}, {ProtoField: "reputation"}},
				},
				{
					RpcMethod:      "PunishNode",
					Use:            "punish-node [node-id] [reason]",
					Short:          "Send a punish-node tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "node_id"}, {ProtoField: "reason"}},
				},
				// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
