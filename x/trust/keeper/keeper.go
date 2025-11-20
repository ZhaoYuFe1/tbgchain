package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"tbgchain/x/trust/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte

	Schema collections.Schema
	Params collections.Item[types.Params]
    	// --- Custom stores for trust module ---

    	// ReputationStore: node_id → reputation(int64)
    	ReputationStore collections.Map[string, int64]

    	// BehaviorLogStore: node_id → list of behavior logs
    	// (latency, accuracy, cpu stored as serialized strings)
    	BehaviorLogStore collections.Map[string, []byte]

    	// PunishLogStore: node_id → list of punish reason strings
    	PunishLogStore collections.Map[string, []byte]

}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,

) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,

		Params: collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),

		// Custom trust module stores
        	ReputationStore:  collections.NewMap(sb, []byte("reputation"), "reputation"),
        	BehaviorLogStore: collections.NewMap(sb, []byte("behavior_log"), "behavior_log"),
        	PunishLogStore:   collections.NewMap(sb, []byte("punish_log"), "punish_log"),

	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}

// GetAuthority returns the module's authority.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}
// -----------------------------
// Reputation getter / setter
// -----------------------------

func (k Keeper) SetReputation(ctx context.Context, nodeID string, reputation int64) error {
    return k.ReputationStore.Set(ctx, nodeID, reputation)
}

func (k Keeper) GetReputation(ctx context.Context, nodeID string) (int64, error) {
    rep, err := k.ReputationStore.Get(ctx, nodeID)
    if err != nil {
        // 如果没有记录，视为默认信誉 0
        return 0, nil
    }
    return rep, nil
}
// -----------------------------
// Behavior log append / get
// -----------------------------

func (k Keeper) AppendBehaviorLog(ctx context.Context, nodeID string, log string) error {
    old, _ := k.BehaviorLogStore.Get(ctx, nodeID)

    newLog := append(old, []byte(log+"\n")...)

    return k.BehaviorLogStore.Set(ctx, nodeID, newLog)
}

func (k Keeper) GetBehaviorLog(ctx context.Context, nodeID string) (string, error) {
    raw, err := k.BehaviorLogStore.Get(ctx, nodeID)
    if err != nil {
        return "", nil
    }
    return string(raw), nil
}
// -----------------------------
// Punish log append / get
// -----------------------------

func (k Keeper) AppendPunishLog(ctx context.Context, nodeID string, reason string) error {
    old, _ := k.PunishLogStore.Get(ctx, nodeID)

    newLog := append(old, []byte(reason+"\n")...)

    return k.PunishLogStore.Set(ctx, nodeID, newLog)
}

func (k Keeper) GetPunishLog(ctx context.Context, nodeID string) (string, error) {
    raw, err := k.PunishLogStore.Get(ctx, nodeID)
    if err != nil {
        return "", nil
    }
    return string(raw), nil
}
