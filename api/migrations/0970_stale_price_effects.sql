-- +goose Up
-- Before the sign fix a price cut was stored with a plus effect (the whole price). The next engine run writes it again with its true sign.
update suggestion set state = 'expired'
where kind = 'price' and state = 'open' and expected_effect > 0
  and (change->>'to')::numeric < (change->>'from')::numeric;

-- +goose Down
select 1;
