-- Create a stored procedure to process transactions
-- This procedure handles transaction creation with business logic
CREATE OR REPLACE FUNCTION process_transaction(
    p_account_id BIGINT,
    p_operation_type_id INTEGER,
    p_amount NUMERIC(20, 2)
) RETURNS BIGINT AS $$
DECLARE
    v_transaction_id BIGINT;
    v_account_exists BOOLEAN;
BEGIN
    -- Validate account exists
    SELECT EXISTS(SELECT 1 FROM accounts WHERE account_id = p_account_id) INTO v_account_exists;

    IF NOT v_account_exists THEN
        RAISE EXCEPTION 'Account with ID % does not exist', p_account_id;
    END IF;

    -- Validate operation type
    IF p_operation_type_id < 1 OR p_operation_type_id > 4 THEN
        RAISE EXCEPTION 'Invalid operation type: %', p_operation_type_id;
    END IF;

    -- For withdrawal and purchase operations (types 1, 2, 3), amount should be negative
    -- For credit voucher (type 4), amount should be positive
    IF p_operation_type_id IN (1, 2, 3) THEN
        p_amount := -ABS(p_amount);
    ELSIF p_operation_type_id = 4 THEN
        p_amount := ABS(p_amount);
    END IF;

    -- Insert transaction
    INSERT INTO transactions (account_id, operation_type_id, amount, event_date)
    VALUES (p_account_id, p_operation_type_id, p_amount, CURRENT_TIMESTAMP)
    RETURNING transaction_id INTO v_transaction_id;

    RETURN v_transaction_id;
END;
$$ LANGUAGE plpgsql;
