CREATE TABLE likes (
  `post_id` BIGINT NOT NULL COMMENT '帖子ID',
  `user_id` BIGINT NOT NULL COMMENT '用户ID',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '点赞状态:1-点赞,0-取消',
  `create_time` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  INDEX `idx_post_id` (`post_id`),
  INDEX `idx_user_id` (`user_id`)
) 
    collate = utf8mb4_general_ci;
    create index idx_post_id
    on likes (post_id);
    create index idx_user_id
    on likes (user_id);
    ALTER TABLE likes ADD UNIQUE INDEX idx_user_post (user_id, post_id);

create table like_counts
(
    id          bigint auto_increment
        primary key,
    post_id        bigint                         not null,
    count          int                            default 0,
    create_time timestamp default CURRENT_TIMESTAMP null,
    update_time timestamp default CURRENT_TIMESTAMP null on update CURRENT_TIMESTAMP
)
    collate = utf8mb4_general_ci;
    create index idx_post_id
    on like_counts (post_id);
   