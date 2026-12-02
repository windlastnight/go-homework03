package homework03

import (
	"gohomework03/testutil"
	"testing"

	"gorm.io/gorm"
)

func TestSetupDemo(t *testing.T) {
	db := testutil.NewTestDB(t, "setup.db")

	if err := db.AutoMigrate(&User{}, &Post{}, &Comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	db.Exec("PRAGMA foreign_keys = OFF")
	db.Exec("DELETE FROM users")
	db.Exec("DELETE FROM post")
	db.Exec("DELETE FROM comment")
	db.Exec("PRAGMA foreign_keys = OFF")

	user1 := User{
		Username: "Alice",
		Email:    "alice@example.com",
		PostNum:  2,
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
		PostNum:  1,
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
		t.Fatalf("create user1: %v", err)
	}

	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&user2).Error; err != nil {
		t.Fatalf("create user2: %v", err)
	}
	var count int64
	if err := db.Model(&User{}).Count(&count).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected %d users, got %d", 2, count)
	}

	t.Logf("created %d users", count)
}
