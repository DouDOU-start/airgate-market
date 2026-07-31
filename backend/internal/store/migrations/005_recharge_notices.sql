ALTER TABLE market_site_settings
    ADD COLUMN IF NOT EXISTS recharge_notices TEXT[] NOT NULL DEFAULT ARRAY[
        '请在充值订单有效期内完成支付，订单过期后请重新发起。',
        '支付成功后余额会自动到账，如未更新可前往余额明细刷新查看。',
        '充值订单由 Core 统一结算，请勿重复支付同一订单。'
    ]::TEXT[];
