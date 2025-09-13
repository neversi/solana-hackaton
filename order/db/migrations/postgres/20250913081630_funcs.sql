-- +goose Up
-- +goose StatementBegin

create or replace function set_updated_at()
returns trigger language plpgsql as $$
begin
  new.updated_at := now();
  return new;
end $$;

drop trigger if exists trg_order_updated on "orders";
create trigger trg_order_updated
before update on "orders"
for each row execute function set_updated_at();

drop trigger if exists trg_order_action_updated on order_action;
create trigger trg_order_action_updated
before update on order_action
for each row execute function set_updated_at();


create unique index if not exists order_action_one_pending_per_order_uidx
  on order_action(order_id)
  where status = 'PENDING';

create or replace function lock_pair(_trader text, _token text)
returns void language sql as $$
  select pg_advisory_xact_lock(
    ('x' || substr(md5(_trader || ':' || _token), 1, 16))::bit(64)::bigint
  );
$$;

create or replace function recalc_order_totals(_order_id int)
returns void language sql as $$
  update "orders" o
  set
    buy_amount = coalesce((
      select sum(a.amount)
      from order_action a
      where a.order_id = _order_id and a.status = 'EXECUTED' and a.action = 'BUY'
    ), 0),
    buy_amount_in_usd = coalesce((
      select sum(a.amount * a.price_in_usd)
      from order_action a
      where a.order_id = _order_id and a.status = 'EXECUTED' and a.action = 'BUY'
    ), 0),
    sell_amount = coalesce((
      select sum(a.amount)
      from order_action a
      where a.order_id = _order_id and a.status = 'EXECUTED' and a.action = 'SELL'
    ), 0),
    sell_amount_in_usd = coalesce((
      select sum(a.amount * a.price_in_usd)
      from order_action a
      where a.order_id = _order_id and a.status = 'EXECUTED' and a.action = 'SELL'
    ), 0)
  where o.id = _order_id;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
