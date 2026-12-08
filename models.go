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
	PostNum  int `gorm:"default:0"`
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
	//更新文章数量
	if err := tx.Model(&User{}).Where("id= ?", p.UserID).
		Update("post_num", gorm.Expr("post_num + 1")).Error; err != nil {
		fmt.Printf("update fail： %v", err)
		return err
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
	if c.PostID == 0 {
		if err := tx.Unscoped().Where("id = ?", c.ID).First(c).Error; err != nil {
			return err
		}
	}
	var count int64
	//先查询文章数量
	if err := tx.Model(&Comment{}).Where("post_id = ?", c.PostID).
		Count(&count).Error; err != nil {
		fmt.Printf("query fail： %v", err)
		return err
	}
	//更新评论状态
	if count == 0 {
		tx.Model(&Post{}).Where("id = ?", c.PostID).
			Updates(map[string]any{"status": "无评论"})
	}
	return nil
}
