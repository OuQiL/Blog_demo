package redis

const (
	likeStatusKey  = "like:status:%d"   // 点赞状态 key: like:status:{post_id} 后续再转为字符串
	likeCountKey   = "like:count:%d"    // 点赞计数 key: like:count:{post_id}
	userLikeKey    = "user:like:%d:%d"  // 用户点赞记录 key: user:like:{user_id}:{post_id}
	likeQueueKey   = "mq:like:sync"     // 点赞同步队列
	bloomFilterKey = "bloom:like:%s:%d" // 布隆过滤器 key: bloom:like:{date}:{user_id}
)
