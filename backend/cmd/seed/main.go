// Command seed 向开发库写入示例分类、商品与库存。
//
// 用法：
//
//	go run ./cmd/seed            # 幂等补种（已有同名分类/商品会更新）
//	go run ./cmd/seed --reset    # 清空商城业务数据后重种（保留会话与站点设置；不动 Core 余额）
//
// 不再写入假订单：假 core_debit_id 在 Core 中不存在，管理员点退款会报「原交易不存在」。
// 退款请用真实下单产生的订单验证。
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/DouDOU-start/airgate-market/internal/config"
	"github.com/DouDOU-start/airgate-market/internal/cryptox"
	"github.com/DouDOU-start/airgate-market/internal/money"
	"github.com/DouDOU-start/airgate-market/internal/store"
)

type seedCategory struct {
	Name      string
	SortOrder int
}

type seedProduct struct {
	Slug        string
	Name        string
	Category    string
	Description string
	Price       string
	SortOrder   int
	Stock       int
	PayloadFmt  string // fmt with %02d index
}

func main() {
	reset := false
	for _, arg := range os.Args[1:] {
		if arg == "--reset" || arg == "-reset" {
			reset = true
		}
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	ctx := context.Background()
	dataStore, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer dataStore.Close()
	if err := dataStore.Migrate(ctx); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	cipher, err := cryptox.New(cfg.EncryptionKey)
	if err != nil {
		log.Fatalf("cipher: %v", err)
	}

	db := dataStore.DB()
	if reset {
		if err := resetBusinessData(ctx, db); err != nil {
			log.Fatalf("reset failed: %v", err)
		}
		fmt.Println("cleared market business data (sessions & site_settings kept; Core wallet untouched)")
	}
	if err := seed(ctx, db, cipher); err != nil {
		log.Fatalf("seed failed: %v", err)
	}
	fmt.Println("seed completed")
}

// resetBusinessData 清空订单/库存/商品/分类，保留登录会话与站点设置。
// 余额在 Core，Market 库本就不存可写余额副本。
func resetBusinessData(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		TRUNCATE TABLE
			market_inventory_items,
			market_orders,
			market_products,
			market_categories
		RESTART IDENTITY CASCADE`)
	return err
}

func seed(ctx context.Context, db *sql.DB, cipher *cryptox.Cipher) error {
	categories := []seedCategory{
		{Name: "ChatGPT", SortOrder: 10},
		{Name: "Claude", SortOrder: 20},
		{Name: "API 资源", SortOrder: 30},
		{Name: "邮箱账号", SortOrder: 40},
	}
	categoryIDs := map[string]int64{}
	for _, item := range categories {
		var id int64
		err := db.QueryRowContext(ctx, `
			INSERT INTO market_categories (name, enabled, sort_order)
			VALUES ($1, TRUE, $2)
			ON CONFLICT (name) DO UPDATE SET enabled = TRUE, sort_order = EXCLUDED.sort_order, updated_at = NOW()
			RETURNING id`, item.Name, item.SortOrder).Scan(&id)
		if err != nil {
			return fmt.Errorf("category %s: %w", item.Name, err)
		}
		categoryIDs[item.Name] = id
	}

	products := []seedProduct{
		{
			Slug: "chatgpt-plus-ready", Name: "ChatGPT Plus 成品号", Category: "ChatGPT",
			Description: "已开通 Plus，交付邮箱与密码，支持接码换绑。\n购买后自动发货。",
			Price:       "9.90", SortOrder: 10, Stock: 18,
			PayloadFmt: "plus%02d@demo.airgate.local----Passw0rd!%02d----otp-ready",
		},
		{
			Slug: "chatgpt-team-invite", Name: "ChatGPT Team 邀请席位", Category: "ChatGPT",
			Description: "Team 工作区邀请链接，有效期 48 小时。",
			Price:       "19.90", SortOrder: 20, Stock: 12,
			PayloadFmt: "https://chat.openai.com/invite/team-demo-%02d----seat-%02d",
		},
		{
			Slug: "claude-pro-account", Name: "Claude Pro 成品账号", Category: "Claude",
			Description: "Claude Pro 月卡账号，含邮箱密码，建议立即修改密码。",
			Price:       "12.50", SortOrder: 10, Stock: 15,
			PayloadFmt: "claude%02d@demo.airgate.local----Cl@ude%02d----pro",
		},
		{
			Slug: "claude-api-key", Name: "Claude API Key（官方）", Category: "API 资源",
			Description: "官方 API Key，可用于 Anthropic API 调用。按条交付。",
			Price:       "5.00", SortOrder: 10, Stock: 25,
			PayloadFmt: "sk-ant-demo-%02d-xxxxxxxxxxxxxxxxxxxxxxxx",
		},
		{
			Slug: "openai-api-key", Name: "OpenAI API Key", Category: "API 资源",
			Description: "OpenAI API Key，适合开发调试。",
			Price:       "6.80", SortOrder: 20, Stock: 20,
			PayloadFmt: "sk-demo-openai-%02d-yyyyyyyyyyyyyyyyyyyy",
		},
		{
			Slug: "outlook-mail-bulk", Name: "Outlook 邮箱（可登录）", Category: "邮箱账号",
			Description: "Outlook 成品邮箱，账号密码格式交付。",
			Price:       "2.00", SortOrder: 10, Stock: 30,
			PayloadFmt: "outlook%02d@outlook.com----MailPass%02d",
		},
		{
			Slug: "gmail-high-weight", Name: "Gmail 高权重邮箱", Category: "邮箱账号",
			Description: "注册时间较长、权重较好的 Gmail，适合业务注册。",
			Price:       "8.00", SortOrder: 20, Stock: 10,
			PayloadFmt: "gmail.hw.%02d@gmail.com----Gmail!%02d----recovery@demo.local",
		},
	}

	for _, item := range products {
		priceUnits, err := money.Parse(item.Price)
		if err != nil {
			return fmt.Errorf("price %s: %w", item.Slug, err)
		}
		categoryID := categoryIDs[item.Category]
		var id int64
		err = db.QueryRowContext(ctx, `
			INSERT INTO market_products
				(slug, name, category_id, description, image_url, price_units, enabled, sort_order)
			VALUES ($1, $2, $3, $4, '', $5, TRUE, $6)
			ON CONFLICT (slug) WHERE deleted_at IS NULL DO UPDATE SET
				name = EXCLUDED.name,
				category_id = EXCLUDED.category_id,
				description = EXCLUDED.description,
				price_units = EXCLUDED.price_units,
				enabled = TRUE,
				sort_order = EXCLUDED.sort_order,
				updated_at = NOW()
			RETURNING id`,
			item.Slug, item.Name, categoryID, item.Description, priceUnits, item.SortOrder,
		).Scan(&id)
		if err != nil {
			// partial unique index may not support ON CONFLICT in older paths — fallback
			err = db.QueryRowContext(ctx, `
				SELECT id FROM market_products WHERE slug = $1 AND deleted_at IS NULL`, item.Slug).Scan(&id)
			if err != nil {
				return fmt.Errorf("product upsert %s: %w", item.Slug, err)
			}
			if _, err := db.ExecContext(ctx, `
				UPDATE market_products
				SET name = $2, category_id = $3, description = $4, price_units = $5,
				    enabled = TRUE, sort_order = $6, updated_at = NOW()
				WHERE id = $1`, id, item.Name, categoryID, item.Description, priceUnits, item.SortOrder); err != nil {
				return err
			}
		}

		var available int
		if err := db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM market_inventory_items
			WHERE product_id = $1 AND status = 'available'`, id).Scan(&available); err != nil {
			return err
		}
		need := item.Stock - available
		for i := 0; i < need; i++ {
			idx := available + i + 1
			plain, err := formatPayload(item.PayloadFmt, idx)
			if err != nil {
				return err
			}
			enc, err := cipher.Encrypt(plain)
			if err != nil {
				return err
			}
			if _, err := db.ExecContext(ctx, `
				INSERT INTO market_inventory_items (product_id, payload_enc, status)
				VALUES ($1, $2, 'available')`, id, enc); err != nil {
				return err
			}
		}
		fmt.Printf("product %-24s id=%d stock+=%d\n", item.Slug, id, maxInt(0, need))
	}

	return nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func formatPayload(format string, idx int) (string, error) {
	switch strings.Count(format, "%") {
	case 1:
		return fmt.Sprintf(format, idx), nil
	case 2:
		return fmt.Sprintf(format, idx, idx), nil
	default:
		return "", fmt.Errorf("unsupported payload format: %q", format)
	}
}
