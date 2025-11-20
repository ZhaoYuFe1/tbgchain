package keeper

import (
	"context"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"fmt"
	"tbgchain/x/trust/types"

	errorsmod "cosmossdk.io/errors"
)

func (k msgServer) ReportBehavior(ctx context.Context, msg *types.MsgReportBehavior) (*types.MsgReportBehaviorResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message
    	// Unwrap context
    	sdkCtx := sdk.UnwrapSDKContext(ctx)

    	nodeID := msg.NodeId

    	// 1. 行为日志审计
    	logStr := fmt.Sprintf("latency=%d,accuracy=%d,cpu=%d", msg.Latency, msg.Accuracy, msg.Cpu)
    	if err := k.AppendBehaviorLog(sdkCtx, nodeID, logStr); err != nil {
        	return nil, err
    	}

    	// 2. 获取当前信誉
    	oldRep, _ := k.GetReputation(sdkCtx, nodeID)
    	newRep := oldRep

    	// 3. 异常检测 + 动态评分
    	if msg.Latency > 200 {
        	newRep -= 5
    	}
    	if msg.Accuracy < 80 {
        	newRep -= 3
    	}
    	if msg.Cpu > 90 {
        	newRep -= 2
    	}

    	// 正常情况奖励 +1
    	if msg.Latency <= 200 && msg.Accuracy >= 80 && msg.Cpu <= 90 {
        	newRep += 1
    	}

    	// 信誉上下限控制
    	if newRep < 0 {
        	newRep = 0
    	}
    	if newRep > 100 {
        	newRep = 100
    	}

    	// 4. 保存新的信誉值
    	if err := k.SetReputation(sdkCtx, nodeID, newRep); err != nil {
        	return nil, err
    	}

	return &types.MsgReportBehaviorResponse{}, nil
}
