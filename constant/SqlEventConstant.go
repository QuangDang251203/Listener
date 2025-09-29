package constant

const (
	SQL_INSERT_EVENT = `INSERT INTO events (tx_hash, block_number, log_index, contract_addr, topic0, indexed_args, data, removed, created_at)
	VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7::jsonb,$8, now())
	ON CONFLICT (tx_hash, block_number, log_index) DO UPDATE
	  SET indexed_args = COALESCE(EXCLUDED.indexed_args, events.indexed_args),
		  data = COALESCE(EXCLUDED.data, events.data),
		  contract_addr = EXCLUDED.contract_addr,
		  topic0 = EXCLUDED.topic0,
		  removed = EXCLUDED.removed
	RETURNING id;`
	SQL_UPDATE_EVENT    = `UPDATE events SET removed=true WHERE tx_hash=$1 AND block_number=$2 AND log_index=$3`
	SQL_GET_EVENT_BY_ID = `SELECT id, tx_hash, block_number, log_index, contract_addr, topic0, indexed_args::text, data::text, removed, created_at
		 FROM events WHERE id=$1`
	SQL_BASE_EVENT_SELECT = `
		 SELECT id, tx_hash, block_number, log_index, contract_addr, topic0, indexed_args::text, data::text, removed, created_at
		 FROM events
	 `

	// SQL_BASE_EVENT_COUNT is the base COUNT statement for counting filtered events.
	SQL_BASE_EVENT_COUNT = `
		 SELECT count(1) FROM events
	 `
)
