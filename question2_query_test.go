package homework03

import (
	"gohomework03/testutil"
	"testing"
)

// 查询某个用户发布的所有文章及其对应的评论信息。
func TestGetUserPostsAndComments(t *testing.T) {
	db := testutil.NewTestDB(t, "setup.db")
	var result User
	if err := db.Preload("Posts").
		Preload("Posts.Comments").Where("username = ?", "Alice").Find(&result).Error; err != nil {
		t.Fatalf("preload query: %v", err)
	}

	if len(result.Posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(result.Posts))
	}

	if len(result.Posts[0].Comments) == 0 {
		t.Fatalf("expected more comments, got %d", len(result.Posts))

	}
}

// 查询评论数量最多的文章
func TestMostCommentPost(t *testing.T) {
	db := testutil.NewTestDB(t, "setup.db")

	type PostComment struct {
		Count  uint
		PostID uint
	}

	var result []PostComment
	//先查询评论最多的文章id
	if err := db.Raw(`
		select post_id, count(*) as count
		from comment 
		group by post_id
		order by count desc limit 1
	`).Scan(&result).Error; err != nil {
		t.Fatalf(" query: %v", err)
	}

	if len(result) == 0 {
		t.Fatalf("expected at least 1 post, got %d", len(result))
	}

	var postByID Post
	if err := db.First(&postByID, result[0].PostID).Error; err != nil {
		t.Fatalf("query post by id:%v", err)
	}

	t.Logf("post by Id %+v:", postByID)

}
