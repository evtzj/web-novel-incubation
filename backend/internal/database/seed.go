package database

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"web-novel-incubation/backend/internal/domain"
)

const demoNovelText = `雨刚停，电车从德辅道中缓缓驶过。

许澄站在骑楼下，看见那封没有署名的信静静躺在旧书店门口。信封上只有一句话：今晚十一点，来维港找回你遗失的故事。

她本来不信这些。可当海风吹开信角，一张二十年前的渡轮票掉了出来——日期正是她出生的那一天。`

func SeedDemo(db *gorm.DB) error {
	var first domain.Work
	err := db.First(&first).Error
	if err == nil {
		return refreshDemoMetrics(db)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	now := time.Now().UTC()
	novel := domain.Work{
		Title: "维港拾光者", Description: "一封来自二十年前的信，把旧书店女孩带进香港夜色中的记忆迷局。",
		AuthorName: "南风写字", Category: strPtr("都市悬疑"), ContentType: domain.ContentNovel, Status: domain.StatusPublished, ViewCount: 28640, FavoriteCount: 3821,
		Chapters: []domain.Chapter{
			{Title: "第一章 没有署名的信", SortOrder: 1, Content: demoNovelText, WordCount: countText(demoNovelText), Status: domain.StatusPublished, PublishedAt: &now},
			{Title: "第二章 十一点的渡轮", SortOrder: 2, Content: strings.ReplaceAll(demoNovelText, "旧书店", "天星码头"), WordCount: countText(demoNovelText), Status: domain.StatusPublished, PublishedAt: &now},
		},
	}
	comic := domain.Work{
		Title: "霓虹守夜人", Description: "当城市入睡，能看见情绪颜色的少年开始修补藏在霓虹灯后的裂缝。",
		AuthorName: "九龙绘梦社", Category: strPtr("奇幻冒险"), ContentType: domain.ContentComic, Status: domain.StatusPublished, ViewCount: 42380, FavoriteCount: 5960,
		ComicEpisodes: []domain.ComicEpisode{{
			Title: "第1话 雨夜异色", SortOrder: 1, Status: domain.StatusPublished, PublishedAt: &now,
			Pages: []domain.ComicPage{
				{ImageURL: "/comic-demo/page-1.svg", PageOrder: 1},
				{ImageURL: "/comic-demo/page-2.svg", PageOrder: 2},
				{ImageURL: "/comic-demo/page-3.svg", PageOrder: 3},
			},
		}},
	}
	more := []domain.Work{
		{Title: "城寨最后一班车", Description: "消失的路线，只在午夜重新出现。", AuthorName: "陈墨", Category: strPtr("都市奇谈"), ContentType: domain.ContentNovel, Status: domain.StatusPublished, ViewCount: 19840, FavoriteCount: 2130},
		{Title: "海风便利店", Description: "每位深夜客人，都留下一段没有说完的故事。", AuthorName: "岛屿汽水", Category: strPtr("治愈"), ContentType: domain.ContentNovel, Status: domain.StatusPublished, ViewCount: 16220, FavoriteCount: 2805},
		{Title: "九龙幻兽录", Description: "旧城区里，神兽与人类共享同一片屋檐。", AuthorName: "纸上维港", Category: strPtr("奇幻"), ContentType: domain.ContentComic, Status: domain.StatusPublished, ViewCount: 36710, FavoriteCount: 4880},
		{Title: "月台尽头", Description: "一场跨越时间的青春重逢。", AuthorName: "白昼灯", Category: strPtr("青春"), ContentType: domain.ContentComic, Status: domain.StatusPublished, ViewCount: 23950, FavoriteCount: 3102},
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&novel).Error; err != nil {
			return err
		}
		if err := tx.Create(&comic).Error; err != nil {
			return err
		}
		return tx.Create(&more).Error
	})
}

func refreshDemoMetrics(db *gorm.DB) error {
	metrics := map[string][2]int64{
		"维港拾光者":   {28640, 3821},
		"霓虹守夜人":   {42380, 5960},
		"城寨最后一班车": {19840, 2130},
		"海风便利店":   {16220, 2805},
		"九龙幻兽录":   {36710, 4880},
		"月台尽头":    {23950, 3102},
	}
	for title, values := range metrics {
		if err := db.Model(&domain.Work{}).Where("title = ?", title).Updates(map[string]any{
			"view_count": values[0], "favorite_count": values[1],
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func strPtr(value string) *string { return &value }

func countText(value string) int { return len([]rune(strings.Join(strings.Fields(value), ""))) }
