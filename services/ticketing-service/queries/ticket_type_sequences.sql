-- name: NextTicketTypeSequence :one
INSERT INTO ticket_type_sequences (ticket_type_id, last_seq)
VALUES ($1, 1)
ON CONFLICT (ticket_type_id) DO UPDATE SET last_seq = ticket_type_sequences.last_seq + 1
RETURNING last_seq;
