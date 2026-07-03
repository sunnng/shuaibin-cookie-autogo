package pages

// Page 表示游戏当前页面
type Page string

const (
	PageUnknown     Page = "unknown"
	PageKingdomHome Page = "kingdom_home"
	PageLoading     Page = "loading"
	PageBattle      Page = "battle"
	PageArena       Page = "arena"
)
