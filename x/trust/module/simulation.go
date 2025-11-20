package trust

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	trustsimulation "tbgchain/x/trust/simulation"
	"tbgchain/x/trust/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	trustGenesis := types.GenesisState{
		Params: types.DefaultParams(),
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&trustGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgReportBehavior          = "op_weight_msg_trust"
		defaultWeightMsgReportBehavior int = 100
	)

	var weightMsgReportBehavior int
	simState.AppParams.GetOrGenerate(opWeightMsgReportBehavior, &weightMsgReportBehavior, nil,
		func(_ *rand.Rand) {
			weightMsgReportBehavior = defaultWeightMsgReportBehavior
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgReportBehavior,
		trustsimulation.SimulateMsgReportBehavior(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdateReputation          = "op_weight_msg_trust"
		defaultWeightMsgUpdateReputation int = 100
	)

	var weightMsgUpdateReputation int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateReputation, &weightMsgUpdateReputation, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateReputation = defaultWeightMsgUpdateReputation
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateReputation,
		trustsimulation.SimulateMsgUpdateReputation(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgPunishNode          = "op_weight_msg_trust"
		defaultWeightMsgPunishNode int = 100
	)

	var weightMsgPunishNode int
	simState.AppParams.GetOrGenerate(opWeightMsgPunishNode, &weightMsgPunishNode, nil,
		func(_ *rand.Rand) {
			weightMsgPunishNode = defaultWeightMsgPunishNode
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgPunishNode,
		trustsimulation.SimulateMsgPunishNode(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
