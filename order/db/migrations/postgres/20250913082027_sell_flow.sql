-- +goose Up
-- +goose StatementBegin
create or replace function start_sell(
  _trader_account  varchar,
  _token_address   varchar,
  _amount          int       -- amount to sell
)
returns table(order_id int, action_id int)
language plpgsql as $$
declare
  v_order_id int;
  v_remaining int;
begin
  -- Serialize per (trader, token)
  perform lock_pair(_trader_account, _token_address);

  -- Find OPENED orders and lock it
  select id into v_order_id
  from "orders"
  where trader_account = _trader_account
    and token_address  = _token_address
    and status = 'OPENED'
  for update;

  if v_order_id is null then
    raise exception 'No OPENED orders for %, %', _trader_account, _token_address;
  end if;

  -- Ensure totals are up-to-date and check remaining
  perform recalc_order_totals(v_order_id);

  select (buy_amount - sell_amount) into v_remaining
  from "orders"
  where id = v_order_id;

  if v_remaining is null or v_remaining < _amount then
    raise exception 'Insufficient remaining amount: available=%, requested=%', v_remaining, _amount;
  end if;

  -- Create exactly one PENDING action (unique idx enforces this)
  insert into order_action (order_id, action, amount, price_in_usd, status)
  values (v_order_id, 'SELL', _amount, 0, 'PENDING')
  returning id into action_id;

  order_id := v_order_id;
  RETURN QUERY SELECT v_order_id, action_id;
  return;
end $$;


create or replace function complete_sell_success(
    _action_id int,
    _price_in_usd    numeric         -- unit price (USD per token)
    )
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

  -- action -> EXECUTED
  update order_action
  set status = 'EXECUTED', price_in_usd = _price_in_usd
  where id = _action_id and status = 'PENDING';

  -- Recompute totals
  perform recalc_order_totals(v_order_id);

  -- Close the orders if fully sold
  update "orders"
  set status = case when (buy_amount - sell_amount) = 0 then 'CLOSED' else status end
  where id = v_order_id;
end $$;


create or replace function complete_sell_fail(_action_id int)
returns void language plpgsql as $$
begin
  update order_action
  set status = 'FAILED'
  where id = _action_id and status = 'PENDING';
end $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
