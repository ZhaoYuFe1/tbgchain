package keeper

import (
	"context"
    	sdk "github.com/cosmos/cosmos-sdk/types"
    	"fmt"
	"tbgchain/x/trust/types"

	errorsmod "cosmossdk.io/errors"
)

func (k msgServer) PunishNode(ctx context.Context, msg *types.MsgPunishNode) (*types.MsgPunishNodeResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message
    	// Unwrap context
    	sdkCtx := sdk.UnwrapSDKContext(ctx)

    	nodeID := msg.NodeId
    	reason := msg.Reason

    	// 获取当前信誉值（不存在则默认为 100）
    	oldRep := k.GetReputation(sdkCtx, nodeID)
    	if oldRep < 0 {
        	oldRep = 100
    	}

    	// 惩罚力度
    	penalty := int64(20)
    	newRep := oldRep - penalty
    	if newRep < 0 {
        	newRep = 0
    	}

    	// 保存新的信誉值
    	if err := k.SetReputation(sdkCtx, nodeID, newRep); err != nil {
        	return nil, err
    	}

    	// 写入审计日志
    	log := fmt.Sprintf("Punished %s: -%d (old=%d, new=%d), reason=%s", nodeID, penalty, oldRep, newRep, reason)
    	if err := k.AppendBehaviorLog(sdkCtx, nodeID, log); err != nil {
        	return nil, err
    	}

	return &types.MsgPunishNodeResponse{}, nil
}
