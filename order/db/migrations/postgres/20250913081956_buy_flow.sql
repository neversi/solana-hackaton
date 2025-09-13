-- +goose Up
-- +goose StatementBegin
create or replace function start_buy(
  _trader_account  varchar,
  _token_address   varchar
)
returns table(order_id int, action_id int)
language plpgsql as $$
declare
  v_order_id int;
begin
  -- Serialize per (trader, token) to avoid duplicate orders/actions
  perform lock_pair(_trader_account, _token_address);

  -- Try to reuse existing active orders; otherwise create a new PENDING orders
  select id into v_order_id
  from "orders"
  where trader_account = _trader_account
    and token_address  = _token_address
    and status in ('PENDING','OPENED')
  for update;

  if v_order_id is null then
    insert into "orders" (trader_account, token_address, status,
                         buy_amount, buy_amount_in_usd, sell_amount, sell_amount_in_usd)
    values (_trader_account, _token_address, 'PENDING', 0,0,0,0)
    returning id into v_order_id;
  end if;

  -- Create exactly one PENDING action (unique idx will prevent duplicates)
  insert into order_action (order_id, action, amount, price_in_usd, status)
  values (v_order_id, 'BUY', 0, 0, 'PENDING')
  returning id into action_id;

  order_id := v_order_id;
  RETURN QUERY SELECT v_order_id, action_id;
  return;
end $$;


create or replace function complete_buy_success(
    _action_id int,
    _amount int,
    _price_in_usd    numeric           -- unit price (USD per token) at quote time
    )
returns void language plpgsql as $$
declare
  v_order_id int;
begin
  -- Lock the action row
  select order_id into v_order_id
  from order_action
  where id = _action_id
  for update;

  if v_order_id is null then
    raise exception 'action % not found', _action_id;
  end if;

  -- Mark executed (idempotent—only flips if still PENDING)
  update order_action
  set status = 'EXECUTED', price_in_usd = _price_in_usd, amount = _amount
  where id = _action_id and status = 'PENDING';

  -- Recompute totals and open the orders if it was PENDING
  perform recalc_order_totals(v_order_id);

  update "orders"
  set status = case when status = 'PENDING' then 'OPENED' else status end
  where id = v_order_id;
end $$;


create or replace function complete_buy_fail(_action_id int)
returns void language plpgsql as $$
declare
  v_order_id int;
begin
  select order_id into v_order_id
  from order_action
  where id = _action_id
  for update;

  if v_order_id is null then
    raise exception 'action % not found', _action_id;
  end if;

  -- 1) action -> FAILED
  update order_action
  set status = 'FAILED'
  where id = _action_id and status = 'PENDING';

  -- 2) If orders is still PENDING -> FAILED (otherwise do nothing)
  update "orders"
  set status = 'FAILED'
  where id = v_order_id and status = 'PENDING';
end $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
