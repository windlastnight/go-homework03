package homework03

import (
	"gohomework03/testutil"
	"testing"

	"gorm.io/gorm"
)

// 文章更新时最新更新用户的文章数量

func TestPostHook(t *testing.T) {
	db := testutil.NewTestDB(t, "hook.db")

	//模型初始化
	if err := migrate(db); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	//数据初始化
	if err := seedData(db); err != nil {
		t.Fatalf("seed data: %v", err)
	}

	var result User
	if err := db.Preload("Posts").
		Preload("Posts.Comments").Where("username = ?", "Alice").Find(&result).Error; err != nil {
		t.Fatalf("preload query: %v", err)
	}

	if len(result.Posts) != result.PostNum {
		t.Fatalf("expected %d posts, got %d", result.PostNum, len(result.Posts))
	}

}

func TestCommentDeleteHook(t *testing.T) {
	db := testutil.NewTestDB(t, "hook.db")

	//模型初始化
	if err := migrate(db); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	//数据初始化
	if err := seedData(db); err != nil {
		t.Fatalf("seed data: %v", err)
	}

	// 查询只有一个评论的文章信息
	var post Post
	if err := db.Where("title = ?", "golang 精通之路").First(&post).Error; err != nil {
		t.Fatalf("查询文章失败")
	}
	if post.Status != "有评论" {
		t.Fatalf("unexpected values: %+v", post)
	}

	//查询文章的评论
	var comment Comment
	if err := db.Where("post_id = ?", post.ID).First(&comment).Error; err != nil {
		t.Fatalf("查询文章评论失败，id=%d", post.ID)
	}
	//删除文章的评论
	if err := db.Delete(&comment).Error; err != nil {
		t.Fatalf("删除文章评论失败，id=%d", post.ID)
	}

	//再次查询文章信息
	var updatedPost Post
	if err := db.Where("title = ?", "golang 精通之路").First(&updatedPost).Error; err != nil {
		t.Fatalf("查询文章失败")
	}
	if updatedPost.Status != "无评论" {
		t.Fatalf("unexpected values: %+v", updatedPost)
	}
}

func migrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{}, &Post{}, &Comment{})
}

func seedData(db *gorm.DB) error {
	db.Exec("PRAGMA foreign_keys = OFF")
	db.Exec("DELETE FROM users")
	db.Exec("DELETE FROM post")
	db.Exec("DELETE FROM comment")
	db.Exec("PRAGMA foreign_keys = OFF")

	user1 := User{
		Username: "Alice",
		Email:    "alice@example.com",
		Posts: []Post{
			{
				Title:   "程序员的自我修养",
				Content: "努力赚钱是第一要务",
				Status:  "有评论",
				Comments: []Comment{
					{
						Content: "同意",
					},
					{
						Content: "顶",
					},
				},
			},
			{
				Title:   "财富自由之路",
				Content: "做梦",
				Status:  "有评论",
				Comments: []Comment{
					{
						Content: "顶呱呱",
					},
					{
						Content: "good",
					},
					{
						Content: "厉害",
					},
				},
			},
		},
	}

	user2 := User{
		Username: "Bob",
		Email:    "bob@example.com",
		Posts: []Post{
			{
				Title:   "golang 精通之路",
				Content: "xxxx",
				Status:  "有评论",
				Comments: []Comment{
					{
						Content: "顶",
					},
				},
			},
		},
	}

	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&user1).Error; err != nil {
		return err
	}

	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&user2).Error; err != nil {
		return err
	}
	var count int64
	if err := db.Model(&User{}).Count(&count).Error; err != nil {
		return err
	}
	return nil

}
