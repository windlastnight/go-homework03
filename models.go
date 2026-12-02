package homework03

import (
	"fmt"

	"gorm.io/gorm"
)

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"size:64;uniqueIndex;not null"`
	Email    string `gorm:"size:128;uniqueIndex;not null"`
	Posts    []Post
	PostNum  uint `gorm:"default:0"`
}

func (User) TableName() string {
	return "users"
}

type Post struct {
	ID       uint   `gorm:"primaryKey"`
	Title    string `gorm:"size:64;not null"`
	Content  string `gorm:"size:1024;not null"`
	UserID   uint   `gorm:"not null"`
	Status   string `gorm:"size:16;default:无评论"`
	Comments []Comment
}

func (Post) TableName() string {
	return "post"
}

func (p *Post) AfterCreate(tx *gorm.DB) error {
	fmt.Println("do after create hook")
	// 查询文章数量
	var count int64
	if err := tx.Model(&Post{}).Where("user_id = ?", p.UserID).
		Count(&count).Error; err != nil {
		fmt.Printf("query fail： %v", err)
		return nil
	}
	//更新文章数量
	if err := tx.Model(&User{}).Where("id= ?", p.UserID).
		Updates(map[string]any{"post_num": count}).Error; err != nil {
		fmt.Printf("update fail： %v", err)
		return nil
	}
	return nil
}

type Comment struct {
	ID      uint   `gorm:"primaryKey"`
	Content string `gorm:"size:1024;not null"`
	PostID  uint
}

func (Comment) TableName() string {
	return "comment"
}

func (c *Comment) AfterDelete(tx *gorm.DB) error {
	fmt.Printf("删除的评论信息， %v", c)
	var count int64
	//先查询文章数量
	if err := tx.Model(&Comment{}).Where("post_id = ?", c.PostID).
		Count(&count).Error; err != nil {
		fmt.Printf("query fail： %v", err)
		return nil
	}
	//更新评论状态
	if count == 0 {
		tx.Model(&Post{}).Where("id = ?", c.PostID).
			Updates(map[string]any{"status": "无评论"})
	}
	return nil
}
