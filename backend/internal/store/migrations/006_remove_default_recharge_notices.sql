ALTER TABLE market_site_settings
    ALTER COLUMN recharge_notices SET DEFAULT ARRAY[]::TEXT[];

UPDATE market_site_settings
SET recharge_notices = ARRAY(
    SELECT item.notice
    FROM unnest(recharge_notices) WITH ORDINALITY AS item(notice, position)
    WHERE item.notice NOT IN (
        '请在充值订单有效期内完成支付，订单过期后请重新发起。',
        '支付成功后余额会自动到账，如未更新可前往余额明细刷新查看。',
        '充值订单由 Core 统一结算，请勿重复支付同一订单。'
    )
    ORDER BY item.position
)
WHERE recharge_notices && ARRAY[
    '请在充值订单有效期内完成支付，订单过期后请重新发起。',
    '支付成功后余额会自动到账，如未更新可前往余额明细刷新查看。',
    '充值订单由 Core 统一结算，请勿重复支付同一订单。'
]::TEXT[];
