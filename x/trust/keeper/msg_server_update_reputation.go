package keeper

import (
	"context"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"fmt"
	"tbgchain/x/trust/types"

	errorsmod "cosmossdk.io/errors"
)

func (k msgServer) UpdateReputation(ctx context.Context, msg *types.MsgUpdateReputation) (*types.MsgUpdateReputationResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message
    	// Unwrap context
    	sdkCtx := sdk.UnwrapSDKContext(ctx)

    	nodeID := msg.NodeId
    	newRep := msg.Reputation

    	// 1. 校验信誉范围合法
    	if newRep < 0 || newRep > 100 {
        	return nil, fmt.Errorf("invalid reputation value (must be 0~100)")
    	}

    	// 2. 更新信誉
    	if err := k.SetReputation(sdkCtx, nodeID, newRep); err != nil {
        	return nil, err
    	}

    	// 3. 可选：写入日志（用于审计）
    	log := fmt.Sprintf("Admin updated reputation of %s to %d", nodeID, newRep)
    	if err := k.AppendBehaviorLog(sdkCtx, nodeID, log); err != nil {
        	return nil, err
    	}

	return &types.MsgUpdateReputationResponse{}, nil
}
